package collector

import (
	"context"
	"time"

	"github.com/neversi/solana-hackaton/metrics_collector/internal/adapters/clickhouse"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/adapters/postgresql"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/metrics"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

// Service handles metrics collection from databases
type Service struct {
	logger     scratchLogger.Logger
	clickhouse *clickhouse.Store
	postgresql *postgresql.Store
	collectors *metrics.Collectors
	interval   time.Duration
	stopCh     chan struct{}
}

func NewService(
	logger scratchLogger.Logger,
	clickhouseStore *clickhouse.Store,
	postgresqlStore *postgresql.Store,
	interval time.Duration,
) *Service {
	return &Service{
		logger:     logger,
		clickhouse: clickhouseStore,
		postgresql: postgresqlStore,
		collectors: metrics.GetCollectors(),
		interval:   interval,
		stopCh:     make(chan struct{}),
	}
}

func (s *Service) Start(ctx context.Context) {
	s.logger.Info(ctx, "starting metrics collector service", "interval", s.interval)

	s.collectMetrics(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info(ctx, "metrics collector service stopped due to context cancellation")
			return
		case <-s.stopCh:
			s.logger.Info(ctx, "metrics collector service stopped")
			return
		case <-ticker.C:
			s.collectMetrics(ctx)
		}
	}
}

func (s *Service) Stop() {
	close(s.stopCh)
}

func (s *Service) collectMetrics(ctx context.Context) {
	// s.logger.Info(ctx, "collecting metrics from databases")
	s.collectClickHouseMetrics(ctx)
	s.collectPostgreSQLMetrics(ctx)
}

func (s *Service) collectClickHouseMetrics(ctx context.Context) {
	source := "clickhouse"

	if count, err := s.clickhouse.GetTradingInfoUniqueWallets(ctx); err != nil {
		s.logger.Error(ctx, "failed to get trading info unique wallets", "error", err)
	} else {
		s.collectors.SetTradingInfoUniqueWallets(source, "trade_info", float64(count))
		s.logger.Debug(ctx, "collected trading info unique wallets", "count", count)
	}

	if count, err := s.clickhouse.GetTradingInfoOverallRows(ctx); err != nil {
		s.logger.Error(ctx, "failed to get trading info overall rows", "error", err)
	} else {
		s.collectors.SetTradingInfoOverallRows(source, "trade_info", float64(count))
		s.logger.Debug(ctx, "collected trading info overall rows", "count", count)
	}

	if count, err := s.clickhouse.GetTokenMcapDataUniqueTokens(ctx); err != nil {
		s.logger.Error(ctx, "failed to get token mcap data unique tokens", "error", err)
	} else {
		s.collectors.SetTokenMcapDataUniqueTokens(source, "token_mcap_data", float64(count))
		s.logger.Debug(ctx, "collected token mcap data unique tokens", "count", count)
	}
}

func (s *Service) collectPostgreSQLMetrics(ctx context.Context) {
	source := "postgresql"

	if count, err := s.postgresql.GetWalletInfoUniqueWallets(ctx); err != nil {
		s.logger.Error(ctx, "failed to get wallet info unique wallets", "error", err)
	} else {
		s.collectors.SetWalletInfoUniqueWallets(source, "wallet_info", float64(count))
		s.logger.Debug(ctx, "collected wallet info unique wallets", "count", count)
	}

	if count, err := s.postgresql.GetWalletInfoOverallRows(ctx); err != nil {
		s.logger.Error(ctx, "failed to get wallet info overall rows", "error", err)
	} else {
		s.collectors.SetWalletInfoOverallRows(source, "wallet_info", float64(count))
		s.logger.Debug(ctx, "collected wallet info overall rows", "count", count)
	}

	if count, err := s.postgresql.GetEndpointDataUniqueWallets(ctx); err != nil {
		s.logger.Error(ctx, "failed to get endpoint data unique wallets", "error", err)
	} else {
		s.collectors.SetEndpointDataUniqueWallets(source, "endpoint_data", float64(count))
		s.logger.Debug(ctx, "collected endpoint data unique wallets", "count", count)
	}

	if count, err := s.postgresql.GetEndpointDataOverallRows(ctx); err != nil {
		s.logger.Error(ctx, "failed to get endpoint data overall rows", "error", err)
	} else {
		s.collectors.SetEndpointDataOverallRows(source, "endpoint_data", float64(count))
		s.logger.Debug(ctx, "collected endpoint data overall rows", "count", count)
	}

	if count, err := s.postgresql.GetHotWalletsOverallRows(ctx); err != nil {
		s.logger.Error(ctx, "failed to get hot wallets overall rows", "error", err)
	} else {
		s.collectors.SetHotWalletsOverallRows(source, "hot_wallets_info", float64(count))
		s.logger.Debug(ctx, "collected hot wallets overall rows", "count", count)
	}

	if count, err := s.postgresql.GetHotWalletsUniqueWallets(ctx); err != nil {
		s.logger.Error(ctx, "failed to get hot wallets unique wallets", "error", err)
	} else {
		s.collectors.SetHotWalletsUniqueWallets(source, "hot_wallets_info", float64(count))
		s.logger.Debug(ctx, "collected hot wallets unique wallets", "count", count)
	}

}
