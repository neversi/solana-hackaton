package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/neversi/solana-hackaton/sender/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	"github.com/neversi/solana-hackaton/sender/internal/modules/solanablock"
	"github.com/neversi/solana-hackaton/sender/metrics"
	"github.com/redis/go-redis/v9"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	solclient "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func main() {
	ctx := context.Background()

	cfg := &config.SolanaSlotConfig{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	metrics.InitSolanaSlotMetrics()

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	if cfg.Slot.LeaderKey == "" {
		log.Fatal("leader key is not set")
	}

	if cfg.Slot.CommitedSlotKey == "" {
		log.Fatal("commited slot is not set")
	}

	redisCli := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Address,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	out := redisCli.Ping(ctx)
	if out.Err() != nil {
		log.Fatalf("redis connection error: %v", out.Err())
	}

	defer redisCli.Close()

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
		WSEnabled: true,
		RPS:       cfg.SolanaCluster.RPS,
	},
		nil)
	if err != nil {
		log.Fatalf("sol client error: %v", err)
	}

	blockHandler, err := solanablock.NewBlockHandler(logger, redisCli, db, solClient, cfg.Slot)
	if err != nil {
		log.Fatalf("slot handler error: %v", err)
	}

	// first app -> after client
	app.AddCloser(blockHandler.Close)
	app.AddCloser(solClient.Close)

	cctx, cancel := context.WithCancel(ctx)
	app.AddCloser(func(_ context.Context) error {
		cancel()
		return nil
	})

	commitmentLevel := config.GetCommitmentFromConfig(cfg.Slot.Commitment)

	fmt.Println(commitmentLevel)

	go func() {
		if err := solClient.SubscribeBlock(
			cctx,
			commitmentLevel,
			blockHandler.Handler,
		); err != nil &&
			(!errors.Is(err, context.Canceled) || !errors.Is(err, ws.ErrSubscriptionClosed)) {
			log.Fatalf("solana slot run error: %v", err)
		}
		logger.Info(ctx, "solana slot runner closed")
	}()

	if err := app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
