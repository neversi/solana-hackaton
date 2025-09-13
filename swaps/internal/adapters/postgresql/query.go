package postgresql

import (
	"context"

	"github.com/neversi/solana-hackaton/swaps/internal/models"
)

// GetSolanaPrivateKey ...
func (s *Store) GetSolanaPrivateKey(ctx context.Context, uid uint64) (*models.Keys, error) {
	const query = `SELECT public_key, private_key FROM user_wallets WHERE user_id = $1 AND blockchain_symbol = 'SOL'`
	row := s.queryRow(ctx, query, s.Master, uid)

	keys := &models.Keys{}
	if err := row.Scan(&keys.Public, &keys.Private); err != nil {
		s.logger.Error(ctx, "failed to scan keys", "uid", uid, "err", err)
		return nil, err
	}

	return keys, nil
}

func (s *Store) GetSolanaPrivateKeyByPublic(ctx context.Context, publicKey string) (*models.Keys, error) {
	const query = `SELECT public_key, private_key FROM user_wallets WHERE public_key = $1 AND blockchain_symbol = 'SOL'`
	row := s.queryRow(ctx, query, s.Master, publicKey)

	keys := &models.Keys{}
	if err := row.Scan(&keys.Public, &keys.Private); err != nil {
		s.logger.Error(ctx, "failed to scan keys", "public_key", publicKey, "err", err)
		return nil, err
	}

	return keys, nil
}
