package moralis

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/goccy/go-json"

	"github.com/neversi/solana-hackaton/priceconverter/internal/config"
	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
	"github.com/neversi/solana-hackaton/priceconverter/internal/types"
)

const (
	ercBaseUrl            = "https://deep-index.moralis.io/api/v2.2/erc20"
	ercTokenPriceEndpoint = "/%s/price?chain=%s" // %s == token address and token chain
	ethChain              = "eth"
	//baseChain             = "base"

	solBaseUrl            = "https://solana-gateway.moralis.io"
	solTokenPriceEndpoint = "/token/%s/%s/price" // %s == token network and token address
	solNetwork            = "mainnet"
)

type Client struct {
	ctx            context.Context
	httpClient     *http.Client
	apiKey         string
	EthBaseURL     string
	SolBaseURL     string
	RequestTimeout time.Duration
}

// NewClient конструктор для объекта Client
func NewClient(ctx context.Context, cfg *config.Config) Client {
	client := Client{
		ctx: ctx,
		httpClient: &http.Client{
			Timeout: cfg.MoralisClient.Timeout,
		},
		apiKey:     cfg.MoralisClient.ApiKey,
		SolBaseURL: solBaseUrl,
		EthBaseURL: ercBaseUrl,
	}

	return client
}

func (cl *Client) GetUSDTokenPrice(blockchain types.Blockchain, tokenAddress string) (interface{}, error) {
	var url string

	switch blockchain {
	case types.Ethereum:
		url = ercBaseUrl + fmt.Sprintf(ercTokenPriceEndpoint, tokenAddress, ethChain)
		var ercResp models.ERCTokenPriceResponse

		err := cl.doGet(url, &ercResp)
		if err != nil {
			return nil, err
		}

		return &ercResp, nil
	case types.Solana:
		url = solBaseUrl + fmt.Sprintf(solTokenPriceEndpoint, solNetwork, tokenAddress)
		var solResp models.SOLTokenPriceResponse

		err := cl.doGet(url, &solResp)
		if err != nil {
			return nil, err
		}

		return &solResp, nil
	default:
		return nil, errors.New("invalid blockchain")
	}
}

// doGet метод выполнения GET запроса
func (cl *Client) doGet(url string, v interface{}) error {
	req, err := http.NewRequestWithContext(cl.ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Add("Accept", "application/json")
	req.Header.Add("X-API-Key", cl.apiKey)

	resp, err := cl.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to process moralis request. status: %d, body: %s", resp.StatusCode, resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(v)
}
