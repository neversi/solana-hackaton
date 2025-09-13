package main

import (
	"context"
	"errors"
	"log"

	"github.com/neversi/solana-hackaton/sender/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	"github.com/neversi/solana-hackaton/sender/internal/modules/solanafetcher"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	solclient "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func main() {
	ctx := context.Background()

	cfg := &config.SolanaFetcher{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	db, err := databus.NewClient(logger, &cfg.Kafka, "")
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}

	defer db.Close()

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	solClient, err := solclient.NewSolanaClient(logger, solclient.SolanaClientConfig{
		Cluster: solclient.Cluster{
			Name: cfg.SolanaCluster.ClusterName,
			RPC:  cfg.SolanaCluster.ClusterRPC,
			WS:   cfg.SolanaCluster.ClusterWS,
		},
		RPS:       cfg.SolanaCluster.RPS,
		WSEnabled: false,
	},
		nil,
	)
	if err != nil {
		log.Fatalf("sol client error: %v", err)
	}

	blockHandler := solanafetcher.NewBlockHandler(
		logger,
		db,
		solClient,
		*cfg,
	)

	cctx, cancel := context.WithCancel(ctx)

	app.AddCloser(func(_ context.Context) error {
		cancel()
		return nil
	})
	app.AddCloser(solClient.Close)
	app.AddCloser(blockHandler.Close)

	go func() {
		if err := blockHandler.Run(cctx, cfg.GetParsedTx); err != nil && !errors.Is(err, context.Canceled) {
			log.Fatalf("solana fetcher error: %v", err)
		}
	}()

	go func() {
		if err := db.ConsumeSolanaSlot(
			cctx,
			cfg.SlotGroup,
			blockHandler.Handle,
		); err != nil && !errors.Is(err, context.Canceled) {
			log.Fatalf("solana fetcher error: %v", err)
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
