package main

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/taskmanager/internal/adapters/grpc/taskmanager"
	"github.com/neversi/solana-hackaton/taskmanager/internal/adapters/postgresql"
	"github.com/neversi/solana-hackaton/taskmanager/internal/app/grpc/tmcron"
	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	"github.com/neversi/solana-hackaton/taskmanager/internal/modules/scheduler"
	"github.com/neversi/solana-hackaton/taskmanager/internal/modules/taskdump"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchcron "gitlab.owlidar.com/owl/scratch/pkg/cron"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

func main() {
	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	tmClient, err := taskmanager.NewGRPCClient(ctx, logger, &cfg.Taskmanager)
	if err != nil {
		log.Fatalf("taskmanager.NewGRPCClient error: %v", err)
	}

	store, err := postgresql.NewClient(ctx, logger, cfg)
	if err != nil {
		log.Fatal(err)
	}

	cron := scratchcron.New(func(err any) {
		logger.GetSlogLogger().Error("cron job error", "err", err)
	})

	cron.Start(ctx)
	defer cron.Stop()

	cronTasks := scheduler.NewCronScheduler(logger, tmClient, store, cron)

	tmDumpModule := taskdump.New(logger, cfg.Cron, store, cronTasks)

	logger.Info(ctx, "started dumping all tasks")
	if err = tmDumpModule.DumpAllTasks(ctx); err != nil {
		log.Fatal(err)
	}

	logger.Info(ctx, "finished dumping all tasks")

	server := tmcron.NewServer(logger, cronTasks)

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
