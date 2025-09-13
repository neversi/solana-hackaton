package main

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/dexscreener/internal/adapter/data"
	"github.com/neversi/solana-hackaton/dexscreener/internal/adapter/databus"
	"github.com/neversi/solana-hackaton/dexscreener/internal/config"
	"github.com/neversi/solana-hackaton/dexscreener/internal/modules/dex"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

func main() {
	ctx := context.Background()
	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	db, err := databus.NewClient(logger, &cfg.Kafka)
	if err != nil {
		log.Fatal(err)
	}

	dataAdapter := data.NewAdapter(cfg)
	dexModule := dex.NewService(logger, db, dataAdapter)

	go func() {
		if err := db.ConsumeTaskRequests(ctx, cfg.Kafka.ConsumerGroup, dexModule); err != nil {
			log.Fatalf("fatal consume task requests: %v", err)
		}
	}()

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	logger.Info(ctx, "service initialized")
	if err = app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
