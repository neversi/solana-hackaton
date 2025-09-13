package main

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/taskproducer/internal/adapter/databus"
	s "github.com/neversi/solana-hackaton/taskproducer/internal/app/grpc/taskproducer"
	"github.com/neversi/solana-hackaton/taskproducer/internal/config"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}
	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	grpcServerOptions := []grpc.ServerOption{}

	app, err := scratchapp.New(ctx, logger, grpcServerOptions...)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	producer, err := databus.NewClient(logger, &cfg.Kafka)
	if err != nil {
		log.Fatal("failed to create producer")
	}

	if err := app.Run(
		s.NewServer(logger, cfg, producer),
	); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
