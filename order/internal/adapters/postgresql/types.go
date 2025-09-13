package postgresql

import (
	"context"

	"github.com/neversi/solana-hackaton/userfilter/pkg/models"
)

// SaveTxFn
type SaveFn = func(ctx context.Context, filter *models.FilterPresent) error
