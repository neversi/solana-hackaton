package storage

import (
	"context"

	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
)

func (s *Storage) ListSOLContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error) {
	return s.store.ListSOLContracts(ctx, req)
}

func (s *Storage) ListETHContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error) {
	return s.store.ListETHContracts(ctx, req)
}
