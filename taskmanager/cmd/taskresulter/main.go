package main

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/taskmanager/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/taskmanager/internal/adapters/postgresql"
	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	"github.com/neversi/solana-hackaton/taskmanager/internal/modules/tmupdate"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

func main() {
	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchLogger.InitLogger(ctx, cfg.LogLevel)

	consumer, err := databus.NewClient(logger, &cfg.Kafka)
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}

	store, err := postgresql.NewClient(ctx, logger, cfg)
	if err != nil {
		log.Fatal(err)
	}

	updater := tmupdate.New(cfg, logger, store)

	go func() {
		if err := consumer.ConsumeTaskRequests(ctx, cfg.Kafka.ConsumerGroup, updater); err != nil {
			log.Fatalf("fatal consume task requests: %v", err)
		}
	}()

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	if err = app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
