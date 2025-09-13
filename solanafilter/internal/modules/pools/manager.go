package pools

import (
	"log/slog"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
)

type Pooler interface {
	Address() solana.PublicKey
	ApplySwaps(tx *model.Tx) ([]*model.PoolInfo, error)
}

type PoolManager struct {
	logger *slog.Logger
	pools  map[solana.PublicKey]Pooler
}

func NewPoolManager(logger *slog.Logger, pools ...Pooler) *PoolManager {
	pm := &PoolManager{
		logger: logger,
		pools:  map[solana.PublicKey]Pooler{},
	}
	for _, pool := range pools {
		pm.pools[pool.Address()] = pool
	}

	return pm
}
