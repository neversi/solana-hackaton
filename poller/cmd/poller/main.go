package main

import (
	"context"
	"log"
	"os"

	"github.com/neversi/solana-hackaton/poller/internal/adapter/databus"
	postgresql "github.com/neversi/solana-hackaton/poller/internal/adapter/postgres"
	"github.com/neversi/solana-hackaton/poller/internal/adapter/rpc"
	"github.com/neversi/solana-hackaton/poller/internal/config"
	"github.com/neversi/solana-hackaton/poller/internal/modules/poller"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

func main() {

	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Printf("config load error: %v", err)
		os.Exit(1)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	store, err := postgresql.NewClient(ctx, logger, cfg)
	if err != nil {
		log.Fatal(err)
	}

	solana, err := rpc.NewSolanaRPCClient(
		cfg.SolanaCluster.ClusterRPC,
		cfg.SolanaCluster.ClusterWS,
		logger.GetSlogLogger(),
	)
	if err != nil {
		log.Fatalf("fatal create solana rpc client: %v", err)
	}

	db, err := databus.NewClient(logger, &cfg.Kafka, cfg.Kafka.EventTopic)
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}

	var producer poller.Databus

	switch cfg.Polling.Type {
	case "trader":
		producer = &databus.TraderProducer{Cli: db}
	case "lender":
		producer = &databus.LenderProducer{Cli: db}
	default:
		log.Fatalf("unknown polling account type: %s", cfg.Polling.Type)
	}

	pollerInstance := poller.NewAccountPoller(
		logger,
		producer,
		solana,
		store,
		cfg,
	)
	if err != nil {
		log.Fatalf("fatal create poller instance: %v", err)
	}

	cctx, cancel := context.WithCancel(ctx)
	defer cancel()

	if err := pollerInstance.Start(cctx, cfg.Polling.Account, cfg.Polling.Mint); err != nil {
		log.Fatalf("fatal start poller instance: %v", err)
	}

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		logger.Error(ctx, "fatal create app", "error", err)
		os.Exit(1)
	}

	app.AddCloser(func(ctx context.Context) error {
		cancel()
		return nil
	})
	app.AddCloser(solana.Close)
	app.AddCloser(func(ctx context.Context) error {
		store.Close(ctx)
		return nil
	})

	if err = app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
