package main

import (
	"context"
	"log"

	redis "github.com/neversi/solana-hackaton/priceconverter/internal/adapters/cache"
	"github.com/neversi/solana-hackaton/priceconverter/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/priceconverter/internal/adapters/moralis"
	"github.com/neversi/solana-hackaton/priceconverter/internal/app/grpc/priceconverter"
	"github.com/neversi/solana-hackaton/priceconverter/internal/config"
	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
	"github.com/neversi/solana-hackaton/priceconverter/internal/modules/converter"
	"github.com/neversi/solana-hackaton/priceconverter/internal/modules/pricegraph"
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

	moralisCl := moralis.NewClient(ctx, cfg)

	redisClient, err := redis.NewStore(ctx, &cfg.Redis, logger)
	if err != nil {
		log.Fatalf("fatal create reddis connection: %v", err)
	}

	// ethCleint := ethclient.NewBlockchainClient(logger, ethclient.EthClientConfig{
	// 	ApiURL:         cfg.Ethereum.EthAPIURL,
	// 	ConnectionType: cfg.Ethereum.ConnectionType,
	// 	TickerTime:     cfg.Ethereum.Ticker,
	// })

	// if err = ethCleint.Connect(); err != nil {
	// 	log.Fatalf("fatal connect ethereum client: %v", err)
	// }

	db, err := databus.NewClient(logger, &cfg.Kafka)
	if err != nil {
		log.Fatalf("fatal connect databus: %v", err)
	}

	priceGraph := pricegraph.NewGraph(redisClient, cfg.TrimLimit)
	if err := priceGraph.LoadEdges(ctx, "SOL"); err != nil {
		log.Fatalf("fatal load edges from redis: %v", err)
	}

	converterModule := converter.New(cfg, &moralisCl, logger, priceGraph, redisClient)

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	go func() {
		if err := db.ConsumeSolanaPrices(
			ctx,
			cfg.Kafka.ConsumerGroup,
			func(ctx context.Context, price models.Price) error {
				if err := priceGraph.AddEdge(ctx, price); err != nil {
					return err
				}
				return nil
			},
		); err != nil {
			log.Fatalf("fatal processing prices: %v", err)
		}
	}()

	if err := app.Run(
		priceconverter.NewServer(logger, cfg, converterModule),
	); err != nil {
		log.Fatalf("app error: %v", err)
	}

	app.AddCloser(func(_ context.Context) error {
		return nil
	})

	ctxWithTimeout, cancelFn := context.WithTimeout(context.Background(), cfg.TimeOuts.GracefulShutdown)
	defer cancelFn()

	app.Close(ctxWithTimeout)
}
