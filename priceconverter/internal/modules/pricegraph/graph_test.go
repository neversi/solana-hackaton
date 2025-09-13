package pricegraph

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestPriceGraph(t *testing.T) {
	g := NewGraph(&MockStore{}, 100)

	ctx := context.Background()

	g.addEdge(ctx, models.Price{
		Blockchain: "SOL",
		Pool:       "DEX1",
		Token0:     "WSOL",
		Token1:     "USDT",
		Price:      new(big.Float).SetFloat64(130),
		UpdatedAt:  6,
	}, false)

	g.addEdge(ctx, models.Price{
		Blockchain: "SOL",
		Pool:       "DEX2",
		Token0:     "WSOL",
		Token1:     "USDT",
		Price:      new(big.Float).SetFloat64(129),
		UpdatedAt:  3,
	}, false)

	g.addEdge(ctx, models.Price{
		Blockchain: "SOL",
		Pool:       "DEX2",
		Token0:     "WSOL",
		Token1:     "MEME",
		Price:      new(big.Float).SetFloat64(2),
		UpdatedAt:  7,
	}, false)

	g.addEdge(ctx, models.Price{
		Blockchain: "SOL",
		Pool:       "DEX2",
		Token0:     "MEME",
		Token1:     "USDT",
		Price:      new(big.Float).SetFloat64(70),
		UpdatedAt:  8,
	}, false)

	p, ok := g.FindBestPrice("WSOL", "USDT", uint64(time.Now().Add(-time.Minute*5).Unix()))
	assert.Equal(t, true, ok)
	assert.Equal(t, "140", p.String())
}
