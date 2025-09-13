package jupiterworker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/neversi/solana-hackaton/contractstorage/internal/config"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	"github.com/neversi/solana-hackaton/contractstorage/internal/modules/storage"
	"github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type JupiterTokenWorker struct {
	storage    *storage.Storage
	httpClient *http.Client
	logger     scratchLogger.Logger
	config     config.JupiterWorker
	stopCh     chan struct{}
}

func NewJupiterTokenWorker(
	storage *storage.Storage,
	logger scratchLogger.Logger,
	cfg config.JupiterWorker,
) *JupiterTokenWorker {
	return &JupiterTokenWorker{
		storage: storage,
		logger:  logger,
		config:  cfg,
		httpClient: &http.Client{
			Timeout: cfg.HTTPTimeout,
		},
		stopCh: make(chan struct{}),
	}
}

func (w *JupiterTokenWorker) Start(ctx context.Context) error {
	if !w.config.Enabled {
		w.logger.GetSlogLogger().Info("Jupiter token worker is disabled")
		return nil
	}

	w.logger.GetSlogLogger().Info("Starting Jupiter token worker",
		"poll_interval", w.config.PollInterval,
		"batch_size", w.config.BatchSize)

	ticker := time.NewTicker(w.config.PollInterval)
	defer ticker.Stop()

	if err := w.processTokens(ctx); err != nil {
		w.logger.GetSlogLogger().Error("Initial token processing failed", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			w.logger.GetSlogLogger().Info("Jupiter token worker stopped by context")
			return ctx.Err()
		case <-w.stopCh:
			w.logger.GetSlogLogger().Info("Jupiter token worker stopped")
			return nil
		case <-ticker.C:
			if err := w.processTokens(ctx); err != nil {
				w.logger.GetSlogLogger().Error("Token processing failed", "error", err)
			}
		}
	}
}

func (w *JupiterTokenWorker) Stop() {
	close(w.stopCh)
}

func (w *JupiterTokenWorker) processTokens(ctx context.Context) error {
	startTime := time.Now()
	log := w.logger.GetSlogLogger().With("operation", "processTokens")

	tokenAddresses, err := w.fetchTradableTokens(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch tradable tokens: %w", err)
	}

	log.Info("Fetched tradable tokens",
		"count", len(tokenAddresses),
		"fetch_duration", time.Since(startTime))

	totalProcessed := 0
	for i := 0; i < len(tokenAddresses); i += w.config.BatchSize {
		end := i + w.config.BatchSize
		if end > len(tokenAddresses) {
			end = len(tokenAddresses)
		}

		batch := tokenAddresses[i:end]
		processed, err := w.processBatch(ctx, batch)
		if err != nil {
			log.Error("Batch processing failed",
				"batch_start", i,
				"batch_size", len(batch),
				"error", err)
			continue
		}

		totalProcessed += processed
		log.Debug("Processed batch",
			"batch_start", i,
			"batch_size", len(batch),
			"new_tokens", processed)
	}

	log.Info("Token processing completed",
		"total_tokens", len(tokenAddresses),
		"new_tokens", totalProcessed,
		"total_duration", time.Since(startTime))

	return nil
}

func (w *JupiterTokenWorker) fetchTradableTokens(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", w.config.APIEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tokens: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var tokens []string
	if err := json.Unmarshal(body, &tokens); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tokens: %w", err)
	}

	return tokens, nil
}

func (w *JupiterTokenWorker) processBatch(ctx context.Context, addresses []string) (int, error) {
	requests := make([]models.ContractRequest, len(addresses))
	for i, addr := range addresses {
		requests[i] = models.ContractRequest{
			Address: addr,
			Type:    contractstorage.FilterType_Coin.String(),
			Network: "solana",
		}
	}

	existingTokens, err := w.storage.GetSOLContracts(ctx, requests)
	if err != nil {
		return 0, fmt.Errorf("failed to get existing tokens from cache: %w", err)
	}

	existingMap := make(map[string]struct{}, len(existingTokens))
	for _, token := range existingTokens {
		existingMap[token.Address] = struct{}{}
	}

	var missingRequests []models.ContractRequest
	for _, req := range requests {
		if _, exists := existingMap[req.Address]; !exists {
			missingRequests = append(missingRequests, req)
		}
	}

	if len(missingRequests) == 0 {
		w.logger.GetSlogLogger().Debug("All tokens already cached",
			"batch_size", len(addresses))
		return 0, nil
	}

	_, newTokens, err := w.storage.SaveSOLContracts(ctx, missingRequests)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch and save missing tokens: %w", err)
	}

	w.logger.GetSlogLogger().Debug("Processed token batch",
		"total_in_batch", len(addresses),
		"already_cached", len(addresses)-len(missingRequests),
		"newly_fetched", len(newTokens))

	return len(newTokens), nil
}
