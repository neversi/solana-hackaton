package data

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/neversi/solana-hackaton/dexscreener/internal/config"
	"github.com/neversi/solana-hackaton/dexscreener/internal/models"
)

type Adapter struct {
	baseURL    string
	userAgent  string
	httpClient *http.Client
}

func NewAdapter(cfg *config.Config) *Adapter {
	return &Adapter{
		baseURL:   cfg.DexScreener.BaseURL,
		userAgent: cfg.DexScreener.UserAgent,
		httpClient: &http.Client{
			Timeout: cfg.DexScreener.Timeout,
		},
	}
}

func (a *Adapter) FetchTokenPair(chainId, tokenAddress string) ([]models.DexScreenerResponse, error) {
	url := fmt.Sprintf("%s/%s/%s", a.baseURL, chainId, tokenAddress)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", a.userAgent)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data []models.DexScreenerResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	if len(data) <= 0 {
		return nil, fmt.Errorf("dexscreener data is empty")
	}

	return data, nil
}
