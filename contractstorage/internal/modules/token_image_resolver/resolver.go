package token_image_resolver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	"github.com/neversi/solana-hackaton/contractstorage/internal/modules/solana_metadata"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

const (
	// Jupiter API endpoint для получения списка токенов
	JupiterTokensAPI = "https://tokens.jup.ag/tokens"

	// Время кеширования Jupiter данных (4 часа)
	JupiterCacheTTL = 4 * time.Hour
)

// JupiterToken представляет токен из Jupiter API
type JupiterToken struct {
	Address  string   `json:"address"`
	ChainID  int      `json:"chainId"`
	Decimals int      `json:"decimals"`
	Name     string   `json:"name"`
	Symbol   string   `json:"symbol"`
	LogoURI  string   `json:"logoURI"`
	Tags     []string `json:"tags"`
}

// TokenImageResolver отвечает за получение изображений токенов из разных источников
type TokenImageResolver struct {
	httpClient       *http.Client
	logger           scratchLogger.Logger
	metadataFetcher  *solana_metadata.MetadataFetcher
	jupiterCache     map[string]*JupiterToken
	jupiterCacheTime time.Time
	fallbackImages   map[string]string
}

// NewTokenImageResolver создает новый resolver
func NewTokenImageResolver(rpcEndpoint string, logger scratchLogger.Logger) *TokenImageResolver {
	return &TokenImageResolver{
		httpClient: &http.Client{
			Timeout: 10 * time.Second, // Сокращаем timeout
		},
		logger:          logger,
		metadataFetcher: solana_metadata.NewMetadataFetcher(rpcEndpoint, logger),
		jupiterCache:    make(map[string]*JupiterToken),
		fallbackImages:  createFallbackImageMap(),
	}
}

// createFallbackImageMap создает мапинг популярных токенов к их изображениям
func createFallbackImageMap() map[string]string {
	return map[string]string{
		// Основные стейблкоины
		"EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v": "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v/logo.png", // USDC
		"Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB": "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB/logo.png", // USDT

		// SOL и его варианты
		"So11111111111111111111111111111111111111112":  "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/So11111111111111111111111111111111111111112/logo.png",  // SOL
		"mSoLzYCxHdYgdzU16g5QSh3i5K3z3KZK7ytfqcJm7So":  "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/mSoLzYCxHdYgdzU16g5QSh3i5K3z3KZK7ytfqcJm7So/logo.png",  // mSOL
		"7Q2afV64in6N6SeZsAAB81TJzwDoD6zpqmHkzi9Dcavn": "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/7Q2afV64in6N6SeZsAAB81TJzwDoD6zpqmHkzi9Dcavn/logo.png", // jitoSOL

		// Мостовые токены
		"7vfCXTUXx5WJV5JADk17DUJ4ksgau7utNKj4b963voxs": "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/7vfCXTUXx5WJV5JADk17DUJ4ksgau7utNKj4b963voxs/logo.png", // ETH
		"9n4nbM75f5Ui33ZbPYXn59EwSgE8CGsHtAeTH5YFeJ9E": "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/9n4nbM75f5Ui33ZbPYXn59EwSgE8CGsHtAeTH5YFeJ9E/logo.png", // BTC

		// Популярные DeFi токены
		"4k3Dyjzvzp8eMZWUXbBCjEvwSkkk59S5iCNLY3QrkX6R": "https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/4k3Dyjzvzp8eMZWUXbBCjEvwSkkk59S5iCNLY3QrkX6R/logo.png", // RAY
	}
}

// GetTokenImageURL получает URL изображения токена используя fallback стратегию
func (r *TokenImageResolver) GetTokenImageURL(ctx context.Context, mintAddress string) (string, error) {
	log := r.logger.GetSlogLogger().With("mint", mintAddress)

	// 1. Сначала проверяем fallback для популярных токенов (быстрее всего)
	if imageURL, exists := r.fallbackImages[mintAddress]; exists {
		log.Debug("Got image from fallback", "image_url", imageURL)
		return imageURL, nil
	}

	// 2. Пробуем Jupiter API (только если не популярный токен)
	if imageURL, err := r.getImageFromJupiter(ctx, mintAddress); err == nil && imageURL != "" {
		log.Debug("Got image from Jupiter API", "image_url", imageURL)
		return imageURL, nil
	}

	// 3. Пробуем Metaplex метаданные
	if imageURL, err := r.getImageFromMetaplex(ctx, mintAddress); err == nil && imageURL != "" {
		log.Debug("Got image from Metaplex", "image_url", imageURL)
		return imageURL, nil
	}

	log.Warn("No image found for token")
	return "", fmt.Errorf("no image found for token %s", mintAddress)
}

// getImageFromJupiter получает изображение из Jupiter API
func (r *TokenImageResolver) getImageFromJupiter(ctx context.Context, mintAddress string) (string, error) {
	// Проверяем нужно ли обновить кеш
	if time.Since(r.jupiterCacheTime) > JupiterCacheTTL || len(r.jupiterCache) == 0 {
		if err := r.refreshJupiterCache(ctx); err != nil {
			return "", fmt.Errorf("failed to refresh Jupiter cache: %w", err)
		}
	}

	// Ищем токен в кеше
	if token, exists := r.jupiterCache[mintAddress]; exists {
		return token.LogoURI, nil
	}

	return "", fmt.Errorf("token not found in Jupiter API")
}

// refreshJupiterCache обновляет кеш Jupiter токенов
func (r *TokenImageResolver) refreshJupiterCache(ctx context.Context) error {
	log := r.logger.GetSlogLogger().With("operation", "refreshJupiterCache")
	log.Debug("Refreshing Jupiter tokens cache")

	req, err := http.NewRequestWithContext(ctx, "GET", JupiterTokensAPI, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch Jupiter tokens: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Jupiter API returned status %d", resp.StatusCode)
	}

	var tokens []JupiterToken
	if err := json.NewDecoder(resp.Body).Decode(&tokens); err != nil {
		return fmt.Errorf("failed to decode Jupiter response: %w", err)
	}

	// Обновляем кеш
	newCache := make(map[string]*JupiterToken, len(tokens))
	for i := range tokens {
		token := &tokens[i]
		newCache[token.Address] = token
	}

	r.jupiterCache = newCache
	r.jupiterCacheTime = time.Now()

	log.Info("Jupiter cache refreshed", "tokens_count", len(tokens))
	return nil
}

// getImageFromMetaplex получает изображение из Metaplex метаданных
func (r *TokenImageResolver) getImageFromMetaplex(ctx context.Context, mintAddress string) (string, error) {
	metadata, err := r.metadataFetcher.GetTokenMetadata(ctx, mintAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get Metaplex metadata: %w", err)
	}

	if metadata.Data.URI == "" {
		return "", fmt.Errorf("no metadata URI found")
	}

	metaplexData, err := r.metadataFetcher.GetMetaplexMetadata(ctx, metadata.Data.URI)
	if err != nil {
		return "", fmt.Errorf("failed to get Metaplex JSON metadata: %w", err)
	}

	if metaplexData.Image == "" {
		return "", fmt.Errorf("no image URL in Metaplex metadata")
	}

	return metaplexData.Image, nil
}

// GetTokenInfo получает полную информацию о токене включая изображение
func (r *TokenImageResolver) GetTokenInfo(ctx context.Context, mintAddress string) (*models.Token, error) {
	log := r.logger.GetSlogLogger().With("mint", mintAddress)

	// Получаем базовую информацию из метаданных
	metadata, err := r.metadataFetcher.GetTokenMetadata(ctx, mintAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get token metadata: %w", err)
	}

	// Получаем изображение
	imageURL, err := r.GetTokenImageURL(ctx, mintAddress)
	if err != nil {
		log.Warn("Failed to get token image", "error", err)
		imageURL = ""
	}

	// Возвращаем полную информацию о токене
	return &models.Token{
		Name:     metadata.Data.Name,
		Symbol:   metadata.Data.Symbol,
		Decimals: 0, // TODO: получать из mint account
		ImageURL: imageURL,
	}, nil
}
