package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/neversi/solana-hackaton/metrics_collector/internal/adapters/clickhouse"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/adapters/postgresql"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/app/grpc/metrics_collector"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/collector"
	"github.com/neversi/solana-hackaton/metrics_collector/internal/config"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchClickHouse "gitlab.owlidar.com/owl/scratch/pkg/database/clickhouse"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Printf("config load error: %v", err)
		os.Exit(1)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	clickhouseConfig := &scratchClickHouse.Config{
		Host:     cfg.ClickHouse.Host,
		Port:     cfg.ClickHouse.Port,
		Database: cfg.ClickHouse.Database,
		Username: cfg.ClickHouse.Username,
		Password: cfg.ClickHouse.Password,
		Protocol: cfg.ClickHouse.Protocol,
	}

	clickhouseStore, err := clickhouse.NewStore(ctx, logger, clickhouseConfig)
	if err != nil {
		logger.Error(ctx, "failed to create ClickHouse store", "error", err)
		log.Fatalf("failed to create ClickHouse store: %v", err)
	}
	defer func() {
		if err := clickhouseStore.Close(); err != nil {
			logger.Error(ctx, "failed to close ClickHouse store", "error", err)
		}
	}()

	postgresqlStore, err := postgresql.NewStore(ctx, logger, &cfg.PostgreSQL)
	if err != nil {
		logger.Error(ctx, "failed to create PostgreSQL store", "error", err)
		log.Fatalf("failed to create PostgreSQL store: %v", err)
	}
	defer postgresqlStore.Close()

	collectorService := collector.NewService(
		logger,
		clickhouseStore,
		postgresqlStore,
		cfg.CollectionInterval,
	)

	server := metrics_collector.NewServer(logger)
	app, err := scratchapp.New(ctx, logger)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := app.Run(server); err != nil && err != http.ErrServerClosed {
			logger.Error(ctx, "HTTP server failed", "error", err)
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		collectorService.Start(ctx)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	logger.Info(ctx, "received shutdown signal, shutting down gracefully...")

	// Stop collector service
	collectorService.Stop()

	// Cancel context to stop other goroutines
	cancel()

	// Wait for all goroutines to finish
	wg.Wait()

	logger.Info(ctx, "metrics collector service stopped")
}
