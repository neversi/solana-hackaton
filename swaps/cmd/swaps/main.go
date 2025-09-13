package main

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/common/middleware"
	"github.com/neversi/solana-hackaton/swaps/internal/adapters/jupiter"
	"github.com/neversi/solana-hackaton/swaps/internal/adapters/postgresql"
	"github.com/neversi/solana-hackaton/swaps/internal/adapters/solanasigner"
	"github.com/neversi/solana-hackaton/swaps/internal/app/grpc/swap"
	"github.com/neversi/solana-hackaton/swaps/internal/config"
	"github.com/neversi/solana-hackaton/swaps/internal/modules/solanaswap"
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

	juputer := jupiter.New(logger, cfg)
	signer := solanasigner.NewSigner(logger, cfg.Solana)

	solanaSwap := solanaswap.NewSwap(logger, cfg, juputer, signer, store)

	grpcServerOptions := []grpc.ServerOption{
		grpc.UnaryInterceptor(authInterceptor.UnaryServerInterceptor()),
	}

	app, err := scratchapp.New(ctx, logger, grpcServerOptions...)
	if err != nil {
		log.Fatalf("scratch init error: %v", err)
	}

	if err := app.Run(
		swap.NewServer(logger, gRPCPort, solanaSwap),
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
