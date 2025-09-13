package main

import (
	"context"
	"errors"
	"log"

	"github.com/neversi/solana-hackaton/solanafilter/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"github.com/neversi/solana-hackaton/solanafilter/internal/modules/pools"
	"github.com/neversi/solana-hackaton/solanafilter/internal/shard"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/pb/accountmanager"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	"gitlab.owlidar.com/owl/scratch/pkg/cache"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/credis"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/lru"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()

	cfg := &config.SolanaTxFilter{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	db, err := databus.NewClient(logger, &cfg.Kafka, cfg.Kafka.SolanaPoolsTopic)
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}
	defer db.Close()

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	redisCache, err := credis.NewRedisCache(credis.Config{
		Address:  cfg.Redis.Address,
		Password: cfg.Redis.Password,
	})
	if err != nil {
		log.Fatalf("fatal create redis cache: %v", err)
	}

	lruCache, err := lru.NewLRUCache(1_000_000)
	if err != nil {
		log.Fatalf("fatal create lru cache: %v", err)
	}

	mcache := cache.NewMultiCache(lruCache, redisCache)

	solClient, err := osolana.NewSolanaClient(logger, osolana.SolanaClientConfig{
		Cluster: osolana.Cluster{
			Name: cfg.SolanaCluster.ClusterName,
			RPC:  cfg.SolanaCluster.ClusterRPC,
			WS:   cfg.SolanaCluster.ClusterWS,
		},
		RPS:       cfg.SolanaCluster.RPS,
		WSEnabled: false,
	},
		mcache,
	)

	if err != nil {
		log.Fatalf("sol client error: %v", err)
	}
	defer solClient.Close(ctx)

	conn, err := grpc.NewClient(cfg.AccountManagerAddress, grpc.WithTransportCredentials(
		insecure.NewCredentials(),
	))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	amCli := accountmanager.NewAccountManagerClient(conn)

	// https://www.quicknode.com/docs/solana/getMultipleAccounts
	accountPoller := accountpoller.NewAccountPoller(cfg.SolanaCluster.RPS, 100, solClient, amCli)

	tf := shard.NewTxFilter(logger.GetSlogLogger(), db, *cfg)

	stages := shard.Stages{}

	shard.InitStageMetrics()

	cpmm, err := pools.NewConstantProductPool(solClient, accountPoller)
	if err != nil {
		log.Fatalf("fatal to create a cpmm applier: %v", err)
	}

	clmm, err := pools.NewCLMMPool(solClient, accountPoller)
	if err != nil {
		log.Fatalf("fatal to create a clmm applier: %v", err)
	}

	amm, err := pools.NewAMMPool(solClient, accountPoller)
	if err != nil {
		log.Fatalf("fatal to create a amm applier: %v", err)
	}

	orcaCLMM, err := pools.NewOrcaPool(solClient, accountPoller)
	if err != nil {
		log.Fatalf("fatal to create an orcaCLMM applier: %v", err)
	}

	poolManager := pools.NewPoolManager(logger.GetSlogLogger(), cpmm, clmm, amm, orcaCLMM)

	stages = pools.WithPoolManagerStages(stages, poolManager, accountPoller)

	cctx, cancel := context.WithCancel(ctx)

	app.AddCloser(func(_ context.Context) error {
		cancel()
		return nil
	})

	go func() {
		if err := accountPoller.Run(ctx); err != nil {
			log.Fatalf("error running account poller: %v", err)
		}
	}()

	go func() {
		// TODO graceful shutdown
		if err := tf.Run(cctx, stages...); err != nil {
			log.Fatalf("error running workers: %v", err)
		}
	}()

	go func() {
		if cfg.GetParsedTx {
			if err := db.ConsumeSolanaParsedTransactions(
				cctx,
				cfg.TxGroup,
				tf.HandleTxs,
			); err != nil && !errors.Is(err, context.Canceled) {
				log.Fatalf("error consuming txs: %v", err)
			}
		} else {
			if err := db.ConsumeSolanaTransactions(
				cctx,
				cfg.TxGroup,
				tf.HandleTxs,
			); err != nil && !errors.Is(err, context.Canceled) {
				log.Fatalf("error consuming txs: %v", err)
			}
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
