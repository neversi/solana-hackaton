package main

import (
	"context"
	"log"

	"github.com/neversi/solana-hackaton/solanafilter/internal/app/grpc/accountmanager"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	amm "github.com/neversi/solana-hackaton/solanafilter/internal/modules/accountmanager"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	"gitlab.owlidar.com/owl/scratch/pkg/cache"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/credis"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/lru"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func main() {
	ctx := context.Background()

	cfg := &config.AccountManager{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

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

	lruCache, err := lru.NewLRUCache(10_000_000)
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

	am := amm.NewAccountManager(logger.GetSlogLogger(), solClient, cfg)

	if err := app.Run(accountmanager.NewServer(logger, am)); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
