package postgresql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/config"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Store struct {
	pool   *pgxpool.Pool
	logger scratchLogger.Logger
}

func NewStore(ctx context.Context, logger scratchLogger.Logger, cfg *config.PostgreSQL) (*Store, error) {
	connString := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s pool_max_conns=%d pool_min_conns=%d pool_max_conn_lifetime=%s pool_max_conn_idle_time=%s",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode,
		cfg.MaxConns, cfg.MinConns, cfg.MaxConnLifetime, cfg.MaxConnIdleTime)

	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PostgreSQL config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create PostgreSQL pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	return &Store{
		pool:   pool,
		logger: logger,
	}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) GetWalletInfoUniqueWallets(ctx context.Context) (int64, error) {
	query := "SELECT COUNT(DISTINCT wallet_address) FROM wallet_info"

	var count int64
	if err := s.pool.QueryRow(ctx, query).Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan unique wallets count from wallet_info", "error", err)
		return 0, fmt.Errorf("failed to scan unique wallets count: %w", err)
	}

	return count, nil
}

func (s *Store) GetWalletInfoOverallRows(ctx context.Context) (int64, error) {
	query := "SELECT COUNT(*) FROM wallet_info"

	var count int64
	if err := s.pool.QueryRow(ctx, query).Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan total rows count from wallet_info", "error", err)
		return 0, fmt.Errorf("failed to scan total rows count: %w", err)
	}

	return count, nil
}

func (s *Store) GetEndpointDataUniqueWallets(ctx context.Context) (int64, error) {
	query := "SELECT COUNT(DISTINCT wallet_address) FROM endpoint_data"

	var count int64
	if err := s.pool.QueryRow(ctx, query).Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan unique wallets count from endpoint_data", "error", err)
		return 0, fmt.Errorf("failed to scan unique wallets count: %w", err)
	}

	return count, nil
}

func (s *Store) GetEndpointDataOverallRows(ctx context.Context) (int64, error) {
	query := "SELECT COUNT(*) FROM endpoint_data"

	var count int64
	if err := s.pool.QueryRow(ctx, query).Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan total rows count from endpoint_data", "error", err)
		return 0, fmt.Errorf("failed to scan total rows count: %w", err)
	}

	return count, nil
}

func (s *Store) GetHotWalletsUniqueWallets(ctx context.Context) (int64, error) {
	query := "SELECT COUNT(DISTINCT wallet_address) FROM hot_wallets_info"

	var count int64
	if err := s.pool.QueryRow(ctx, query).Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan unique wallets count from hot_wallets_info", "error", err)
		return 0, fmt.Errorf("failed to scan unique wallets count: %w", err)
	}

	return count, nil
}

func (s *Store) GetHotWalletsOverallRows(ctx context.Context) (int64, error) {
	query := "SELECT COUNT(*) FROM hot_wallets_info"

	var count int64
	if err := s.pool.QueryRow(ctx, query).Scan(&count); err != nil {
		s.logger.Error(ctx, "failed to scan overall rows count from hot_wallets_info", "error", err)
		return 0, fmt.Errorf("failed to scan overall rows count: %w", err)
	}

	return count, nil
}
