package converter

import (
	"context"
	"math/big"

	"github.com/neversi/solana-hackaton/priceconverter/internal/adapters/moralis"
	"github.com/neversi/solana-hackaton/priceconverter/internal/config"
	"github.com/neversi/solana-hackaton/priceconverter/internal/modules/pricegraph"
	"github.com/neversi/solana-hackaton/priceconverter/internal/types"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/ethereum/go-ethereum/common"
)

type MoralisClient interface {
	GetUSDTokenPrice(blockchain types.Blockchain, tokenAddress string) (interface{}, error)
}

type ErcClient interface {
	UniswapAmountOut(ctx context.Context, amountIn *big.Int, path []common.Address) ([]*big.Int, error)
}

type Cache interface {
	GetERC_WETH_USDT(ctx context.Context) (uint64, error)
	SetERC_WETH_USDT(ctx context.Context, amount uint64) error
}

type Converter struct {
	logger        scratchLogger.Logger
	cfg           *config.Config
	moralisClient MoralisClient
	cache         Cache
	pg            *pricegraph.Graph
}

func New(
	cfg *config.Config,
	cl *moralis.Client,
	log scratchLogger.Logger,
	pg *pricegraph.Graph,
	cache Cache,
) *Converter {
	return &Converter{
		logger:        log,
		cfg:           cfg,
		moralisClient: cl,
		pg:            pg,
		cache:         cache,
	}
}
