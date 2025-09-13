package main

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/taskmanager/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/taskmanager/internal/adapters/postgresql"
	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	"github.com/neversi/solana-hackaton/taskmanager/internal/modules/taskmanager"

	taskmanagerServer "github.com/neversi/solana-hackaton/taskmanager/internal/app/grpc/taskmanager"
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

	store, err := postgresql.NewClient(ctx, logger, cfg)
	if err != nil {
		log.Fatal(err)
	}

	db, err := databus.NewClient(logger, &cfg.Kafka)
	if err != nil {
		log.Fatal(err)
	}

	taskServiceModule := taskmanager.New(ctx, cfg, logger, store, db)
	server := taskmanagerServer.NewServer(logger, taskServiceModule)

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("scratch init error: %v", err)
	}

	if err := app.Run(
		server,
	); err != nil {
		log.Fatalf("scratch run error: %v", err)
	}

	app.AddCloser(func(_ context.Context) error {
		store.Close(ctx)
		return nil
	})

	ctxWithTimeout, cancelFn := context.WithTimeout(context.Background(), cfg.TimeOuts.GracefulShutdown)
	defer cancelFn()

	app.Close(ctxWithTimeout)
}
