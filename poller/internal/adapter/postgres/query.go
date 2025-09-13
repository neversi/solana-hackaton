package postgresql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/neversi/solana-hackaton/poller/internal/models"
)

func (s *Store) GetLastProcessedSignature(ctx context.Context, account string) (models.Signature, error) {
	const query = `
		SELECT 
			last_signature,
			last_slot
		FROM 
			%s
		WHERE 
			target_account = $1`

	var lastSignature string
	var lastSlot uint64
	err := s.queryRow(ctx, fmt.Sprintf(query, s.table), s.Master, account).Scan(&lastSignature, &lastSlot)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Signature{}, nil
		}
		return models.Signature{}, fmt.Errorf("GetLastProcessedSignature: %w", err)
	}

	return models.Signature{Sig: lastSignature, Slot: lastSlot}, nil
}

// StoreLastProcessedSignature stores the last processed signature for an account
func (s *Store) StoreLastProcessedSignature(ctx context.Context, account string, signature models.Signature) error {
	const query = `
		INSERT INTO %s (target_account, last_signature, last_slot, created_at, last_polled_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		ON CONFLICT (target_account)
		DO UPDATE SET 
			last_signature = EXCLUDED.last_signature,
			last_slot = EXCLUDED.last_slot,
			last_polled_at = NOW()`

	_, err := s.exec(ctx, fmt.Sprintf(query, s.table), s.Master, account, signature.Sig, signature.Slot)
	if err != nil {
		return fmt.Errorf("StoreLastProcessedSignature: %w", err)
	}

	return nil
}
