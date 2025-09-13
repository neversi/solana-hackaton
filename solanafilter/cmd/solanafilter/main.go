package main

import (
	"context"
	"errors"
	"log"

	"github.com/neversi/solana-hackaton/solanafilter/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/solanafilter/internal/adapters/nats"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"github.com/neversi/solana-hackaton/solanafilter/internal/dumpgrpc"
	"github.com/neversi/solana-hackaton/solanafilter/internal/modules/solanafilter"
	"github.com/neversi/solana-hackaton/solanafilter/internal/priceconvertorgrpc"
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

	var topic string

	switch cfg.FilterType {
	case config.TransferFilter:
		topic = cfg.Kafka.SolanaTransferTopic
	case config.SwapFilter:
		topic = cfg.Kafka.SolanaDEXTopic
	case config.CoinFilter:
		topic = cfg.Kafka.SolanaTokenTopic
	}

	db, err := databus.NewClient(logger, &cfg.Kafka, topic)
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}
	defer db.Close()

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	natsCli, err := nats.New(logger, &cfg.Nats)
	if err != nil {
		log.Fatalf("fatal create nats client: %v", err)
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

	var filterHandler *shard.FilterHandler
	var dumpLoader dumpgrpc.DumpLoader
	stages := shard.Stages{}

	shard.InitStageMetrics()

	mp, err := priceconvertorgrpc.NewClient(logger, cfg.PriceConvertor.ConnectionURL)
	if err != nil {
		log.Fatalf("fatal to create priceconvertor: %v", err)
	}

	switch cfg.FilterType {
	case config.TransferFilter:
		th := solanafilter.NewTransferHandler(logger.GetSlogLogger(), solClient, mp)

		stages = solanafilter.WithTransferFilterStage(stages, accountPoller, solClient, th)
		filterHandler = th.FilterHandler
		dumpLoader = th
	case config.SwapFilter:
		sh := solanafilter.NewSwapHandler(
			logger.GetSlogLogger(),
			solClient,
			mp,
		)

		stages = solanafilter.WithTokenSwapFilterStage(stages, accountPoller, solClient, sh)
		filterHandler = sh.FilterHandler
		dumpLoader = sh
	case config.CoinFilter:
		th := solanafilter.NewTokenHandler(logger.GetSlogLogger(), solClient, mp)

		stages = solanafilter.WithTokenTransferFilterStage(stages, accountPoller, solClient, th)
		filterHandler = th.FilterHandler
		dumpLoader = th
	}

	dumpClient, err := dumpgrpc.NewClient(ctx, logger, cfg.Dump.ConnectionURL, dumpLoader)
	if err != nil {
		log.Fatalf("fatal to create dump client: %v", err)
	}
	defer dumpClient.Close()

	if !cfg.IsDev {
		if err := dumpClient.RestoreFromDump(ctx, dumpgrpc.RestoreOptions{
			Attempts:      cfg.Dump.Attempts,
			RetryInterval: cfg.Dump.RetryInterval,
		}); err != nil {
			log.Fatalf("fatal to restore filter: %v", err)
		}

		if err := dumpClient.RestoreRulesFromDump(ctx, dumpgrpc.RestoreOptions{
			Attempts:      cfg.Dump.Attempts,
			RetryInterval: cfg.Dump.RetryInterval,
		}); err != nil {
			log.Fatalf("fatal to restore filter rule: %v", err)
		}
	}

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
		if err := natsCli.ConsumeFilters(cctx, cfg.Nats.FilterCreateSubject, filterHandler.HandleFilter); err != nil {
			log.Fatalf("error consuming filters: %v", err)
		}
	}()

	go func() {
		if err := natsCli.ConsumeFilters(cctx, cfg.Nats.FilterDeleteSubject, filterHandler.DeleteFilter); err != nil {
			log.Fatalf("error consuming filters: %v", err)
		}
	}()

	go func() {
		if err := natsCli.ConsumeBatchDeleteFilters(cctx, cfg.Nats.FilterBatchDeleteSubject, filterHandler.BatchDeleteFilter); err != nil {
			log.Fatalf("error consuming filters: %v", err)
		}
	}()

	go func() {
		if err := natsCli.ConsumeFilterRules(cctx, cfg.Nats.SOLFilterRuleSubject, filterHandler.HandleFilterRule); err != nil {
			log.Fatalf("error consuming filter rules: %v", err)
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
