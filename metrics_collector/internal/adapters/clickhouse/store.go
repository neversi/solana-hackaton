package clickhouse

import (
	"context"
	"fmt"

	scratchClickHouse "gitlab.owlidar.com/owl/scratch/pkg/database/clickhouse"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Store struct {
	client *scratchClickHouse.Client
	logger scratchLogger.Logger
}

func NewStore(ctx context.Context, logger scratchLogger.Logger, config *scratchClickHouse.Config) (*Store, error) {
	client, err := scratchClickHouse.NewClient(ctx, logger, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create ClickHouse client: %w", err)
	}

	return &Store{
		client: client,
		logger: logger,
	}, nil
}

func (s *Store) Close() error {
	return s.client.Close()
}

func (s *Store) GetTradingInfoUniqueWallets(ctx context.Context) (uint64, error) {
	query := "SELECT COUNT(DISTINCT wallet_address) FROM trade_info"

	rows := s.client.QueryRow(ctx, query)
	var count uint64
	if err := rows.Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan unique wallets count from trade_info", "error", err)
		return 0, fmt.Errorf("failed to scan unique wallets count: %w", err)
	}

	return count, nil
}

func (s *Store) GetTradingInfoOverallRows(ctx context.Context) (uint64, error) {
	query := "SELECT COUNT(*) FROM trade_info"

	rows := s.client.QueryRow(ctx, query)
	var count uint64
	if err := rows.Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan total rows count from trade_info", "error", err)
		return 0, fmt.Errorf("failed to scan total rows count: %w", err)
	}

	return count, nil
}

func (s *Store) GetTokenMcapDataUniqueTokens(ctx context.Context) (uint64, error) {
	query := "SELECT COUNT(DISTINCT token_address) FROM token_mcap_data"

	rows := s.client.QueryRow(ctx, query)
	var count uint64
	if err := rows.Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan unique tokens count from token_mcap_data", "error", err)
		return 0, fmt.Errorf("failed to scan unique tokens count: %w", err)
	}

	return count, nil
}
