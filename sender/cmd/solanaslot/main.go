package main

import (
	"context"
	"log"
	"time"

	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/sender/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	"github.com/neversi/solana-hackaton/sender/internal/modules/solanaslot"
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
		RPS:       cfg.SolanaCluster.RPS,
		WSEnabled: true,
	},
		nil)
	if err != nil {
		log.Fatalf("sol client error: %v", err)
	}

	slotHandler, err := solanaslot.NewSlotHandler(logger, redisCli, solClient, db, cfg.Slot)
	if err != nil {
		log.Fatalf("slot handler error: %v", err)
	}

	// first app -> after client
	app.AddCloser(slotHandler.Close)
	app.AddCloser(solClient.Close)

	cctx, cancel := context.WithCancel(ctx)
	app.AddCloser(func(_ context.Context) error {
		cancel()
		return nil
	})

	go func() {
		var currentSlot uint64

		currentSlot, err := solClient.GetSlot(cctx, rpc.CommitmentConfirmed)
		if err != nil {
			log.Fatalf("could not get confirmed slot: %v", err)
		}

		logger.Info(ctx, "starting ticking from slot", "slot", currentSlot)

		getSlotTicker := time.NewTicker(5 * time.Second)
		defer getSlotTicker.Stop()

		ticker := time.NewTicker(450 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-cctx.Done():
				logger.Info(ctx, "stopping ticker", "ctx error", cctx.Err())
				return
			case <-getSlotTicker.C:
				lastSlot := currentSlot
				currentSlot, err = solClient.GetSlot(ctx, rpc.CommitmentConfirmed)
				if err != nil {
					log.Fatalf("could not retrieve current slot: %v", err)
				}
				if currentSlot-lastSlot > 1 {
					slotHandler.SetLastSlot(currentSlot)
				}
			case <-ticker.C:
				if err := slotHandler.Handler(cctx, currentSlot); err != nil {
					log.Fatalf("error while handling slot: %v", err)
				}
				currentSlot++
			}
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
