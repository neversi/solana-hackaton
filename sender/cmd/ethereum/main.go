package main

import (
	"context"
	"flag"
	"log"

	"github.com/neversi/solana-hackaton/sender/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	"github.com/neversi/solana-hackaton/sender/internal/modules/ethreumsender"

	"github.com/neversi/solana-hackaton/common/blockchain"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	ethclient "gitlab.owlidar.com/owl/scratch/pkg/ethereum"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

var blockchainSymbol string
var blockchainURL string

func init() {
	flag.StringVar(&blockchainSymbol, "blockchainSymbol", "", "blockchain symbol for sharding")
}

func main() {
	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	switch blockchain.BlockchainSymbol(blockchainSymbol) {
	case blockchain.EthereumSymbol:
		blockchainURL = cfg.Ethereum.EthAPIURL
	case blockchain.BaseSymbol:
		blockchainURL = cfg.Ethereum.BaseAPIURL
	case blockchain.BinanceSymbol:
		blockchainURL = cfg.Ethereum.BSCAPIURL
	default:
		log.Fatalf("invalid blockchain symbol: %s", blockchainSymbol)
	}
	cfg.Ethereum.BlockchainSymbol = blockchainSymbol

	db, err := databus.NewClient(logger, &cfg.Kafka, blockchain.BlockchainSymbol(blockchainSymbol))
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}

	ethCleint := ethclient.NewBlockchainClient(logger, ethclient.EthClientConfig{
		ApiURL:         blockchainURL,
		ConnectionType: cfg.Ethereum.ConnectionType,
		TickerTime:     cfg.Ethereum.Ticker,
	})

	ethSender := ethreumsender.NewEthereumSender(
		ctx,
		logger,
		db,
		ethCleint,
		cfg.Ethereum.CacheDelay,
		cfg.Ethereum.WorkerCount,
	)
	if err = ethSender.Connect(); err != nil {
		log.Fatalf("eth connect error: %v", err)
	}

	go func() {
		if err := ethSender.Run(ctx); err != nil {
			log.Fatalf("eth run error: %v", err)
		}
	}()
	defer ethSender.Disconnect()

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("app error: %v", err)
	}
}
