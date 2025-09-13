package jupiter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/neversi/solana-hackaton/swaps/internal/config"
	"github.com/neversi/solana-hackaton/swaps/internal/models"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

const solAddress = "So11111111111111111111111111111111111111112"

type Jupiter struct {
	logger scratchLogger.Logger
	cfg    config.Jupiter
	client http.Client
}

func New(logger scratchLogger.Logger, cfg *config.Config) *Jupiter {
	client := http.Client{
		Timeout: cfg.Jupiter.Timeout,
	}

	return &Jupiter{
		logger: logger,
		client: client,
		cfg:    cfg.Jupiter,
	}
}

// GetQuote ...
func (j *Jupiter) GetQuote(ctx context.Context, quote *models.QuoteParams) (*models.QuoteResponse, error) {
	url := fmt.Sprintf(fmt.Sprintf("%s?%s", j.cfg.BaseQuoteUrl, buildJupiterQuoteURL(quote)))

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		j.logger.Error(ctx, "failed to make request", err.Error())
		return nil, err
	}

	rsp, err := j.client.Do(request)
	if err != nil {
		j.logger.Error(ctx, "failed to do request to jupiter", err.Error())
		return nil, err
	}
	defer rsp.Body.Close()

	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		j.logger.Error(ctx, "failed to read response body", err.Error())
		return nil, err
	}

	var quoteRsp models.QuoteResponse
	if err := json.Unmarshal(body, &quoteRsp); err != nil {
		j.logger.Error(ctx, "failed to unmarshal response body", err.Error())
		return nil, err
	}

	return &quoteRsp, nil
}

// SwapRequest ...
func (j *Jupiter) SwapRequest(ctx context.Context, request *models.SwapRequest) (*models.SwapResponse, error) {
	swapJson, err := json.Marshal(request)
	if err != nil {
		j.logger.Error(ctx, "failed to marshal request", err.Error())
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, j.cfg.BaseSwapURL, bytes.NewBuffer(swapJson))
	if err != nil {
		j.logger.Error(ctx, "failed to make request", err.Error())
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	rsp, err := j.client.Do(req)
	if err != nil {
		j.logger.Error(ctx, "failed to do request to jupiter", err.Error())
		return nil, err
	}
	defer rsp.Body.Close()

	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		j.logger.Error(ctx, "failed to read response body", err.Error())
		return nil, err
	}

	var swapRsp models.SwapResponse
	if err := json.Unmarshal(body, &swapRsp); err != nil {
		j.logger.Error(ctx, "failed to unmarshal response body", err.Error())
		return nil, err
	}

	return &swapRsp, nil
}

// buildJupiterQuoteURL ...
func buildJupiterQuoteURL(quote *models.QuoteParams) string {
	values := url.Values{}

	values.Set("inputMint", quote.InputMint)
	values.Set("outputMint", quote.OutputMint)
	values.Set("amount", quote.Amount)
	if !quote.AutoSlippage {
		values.Set("slippageBps", strconv.FormatUint(quote.SlippageBps, 10))
	}

	if quote.PlatformFeeBps > 0 {
		values.Set("platformFeeBps", strconv.FormatUint(quote.PlatformFeeBps, 10))
	}

	if quote.OutputMint == solAddress { // by default ExactIn
		values.Set("swapMode", "ExactOut")
	}

	// optionals
	values.Set("restrictIntermediateTokens", "true")

	return values.Encode()
}
