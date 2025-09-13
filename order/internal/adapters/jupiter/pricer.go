package jupiter

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/neversi/solana-hackaton/order/internal/models"
)

type JupiterPricer struct {
	prices  map[string]models.Price
	priceMu sync.RWMutex
}

func NewJupiterPricer() *JupiterPricer {
	return &JupiterPricer{
		prices: make(map[string]models.Price),
	}
}

func (p *JupiterPricer) GetPriceInUSD(tokenAddress string) (models.Price, bool) {
	p.priceMu.RLock()
	defer p.priceMu.RUnlock()
	price, ok := p.prices[tokenAddress]
	return price, ok
}

type Resp struct {
	USD      float64 `json:"usdPrice"`
	Decimals int     `json:"decimals"`
}

func (p *JupiterPricer) UpdatePrices(tokens []string) error {
	resp, err := http.Get("https://lite-api.jup.ag/price/v3?ids=" + strings.Join(tokens, ","))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	priceResp := map[string]Resp{}

	if err := json.NewDecoder(resp.Body).Decode(&priceResp); err != nil {
		return err
	}

	p.priceMu.Lock()
	for token, price := range priceResp {
		p.prices[token] = models.Price{
			USD:      price.USD,
			Decimals: price.Decimals,
		}
	}
	p.priceMu.Unlock()

	return nil
}
