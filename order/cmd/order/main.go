package main

import (
	"context"
	"log"
	"time"

	"github.com/neversi/solana-hackaton/common/middleware"
	"github.com/neversi/solana-hackaton/order/internal/adapters/jupiter"
	"github.com/neversi/solana-hackaton/order/internal/adapters/postgresql"
	"github.com/neversi/solana-hackaton/order/internal/app/grpc/orders"
	"github.com/neversi/solana-hackaton/order/internal/config"
	"github.com/neversi/solana-hackaton/order/internal/modules/operations"
	"github.com/neversi/solana-hackaton/order/internal/modules/pnl"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"google.golang.org/grpc"
)

const gRPCPort = "0.0.0.0:9049"

func main() {
	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	authInterceptor, err := middleware.NewAuthInterceptor(
		logger,
		middleware.AuthInterceptorConfig{
			PublicKeyPEMBase64: cfg.Auth.JWTPublicKeyPEMBase64,
			BotAPIKey:          cfg.Auth.BotApiKey,
		},
	)

	store, err := postgresql.NewClient(ctx, logger, cfg)
	if err != nil {
		log.Fatalf("postgresql init error: %v", err)
	}

	grpcServerOptions := []grpc.ServerOption{
		grpc.UnaryInterceptor(authInterceptor.UnaryServerInterceptor()),
	}

	// solanaSwapper, err := swap.NewGRPCClient(ctx, logger, &cfg.Swap, cfg.Auth.BotApiKey)
	// if err != nil {
	// 	log.Fatalf("failed to create swap gRPC client: %v", err)
	// }

	solanaSwapper := &operations.MockSwapper{}

	swapSvc := operations.NewService(store, solanaSwapper)

	jupPrice := jupiter.NewJupiterPricer()
	pnler := pnl.NewService(jupPrice, store)

	app, err := scratchapp.New(ctx, logger, grpcServerOptions...)
	if err != nil {
		log.Fatalf("scratch init error: %v", err)
	}

	if err := app.Run(
		orders.NewServer(logger, gRPCPort, swapSvc),
	); err != nil {
		log.Fatalf("scratch run error: %v", err)
	}

	app.AddCloser(func(_ context.Context) error {
		store.Close(ctx)
		return nil
	})

	ctxWithTimeout, cancelFn := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelFn()

	app.Close(ctxWithTimeout)
}
