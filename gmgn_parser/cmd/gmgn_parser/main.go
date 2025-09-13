package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/adapters/db/postgresql"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/app/grpc/gmgn_parser"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/config"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/browser"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/proxymanager"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	_ "github.com/neversi/solana-hackaton/gmgn_parser/metrics"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

func main() {
	// go run cmd/gmgn_parser/main.go  --config_path "./config/local.yml"

	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Printf("config load error: %v", err)
		os.Exit(1)
	}
	fmt.Println(cfg)

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)
	browser, err := browser.NewBrowser()
	if err != nil {
		logger.Error(ctx, "could not create browser", "error", err)
		os.Exit(1)
	}
	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		logger.Error(ctx, "fatal create app", "error", err)
		if browserCloseErr := browser.Close(); browserCloseErr != nil {
			logger.Error(ctx, "failed to close browser on app creation error", "error", browserCloseErr)
		}
		os.Exit(1)
	}

	store, err := postgresql.NewClient(ctx, logger, cfg)
	if err != nil {
		logger.Error(ctx, "fatal create store client error", "error", err.Error())
		if browserCloseErr := browser.Close(); browserCloseErr != nil {
			logger.Error(ctx, "failed to close browser on app creation error", "error", browserCloseErr)
		}
		os.Exit(1)
	}

	pm, err := proxymanager.New(ctx, logger, store)
	if err != nil {
		logger.Error(ctx, "fatal create proxy manager client error", "error", err.Error())
		if browserCloseErr := browser.Close(); browserCloseErr != nil {
			logger.Error(ctx, "failed to close browser on app creation error", "error", browserCloseErr)
		}
		os.Exit(1)
	}

	worker_pool.InitWorkerPool(ctx, cfg.GmgnParser.WorkerPoolSize, browser.Browser, logger, pm)
	srv := gmgn_parser.NewServer(logger, browser, store)

	consumer, err := databus.NewClient(logger, &cfg.Kafka)
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}

	taskHandler := databus.NewHandler(
		srv,
		consumer, // Pass the databus client as the producer
		logger,
		cfg,
	)
	// Instantiate the mock handler

	go func() {
		// тут в хендлер тоже пока кидаем нил, спросить почему так // Now passing the actual mock handler
		if err := consumer.ConsumeTaskRequests(ctx, cfg.Kafka.ConsumerGroup, taskHandler); err != nil {
			log.Fatalf("fatal consume task requests: %v", err)
		}
	}()

	/////////////

	defer worker_pool.Close()
	defer browser.Close()

	if err := app.Run(srv); err != nil {
		logger.Error(ctx, "app run error", "error", err)
	}
}
