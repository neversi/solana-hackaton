package main

import (
	"context"
	"fmt"
	"log"

	blockhain "github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/contractstorage/internal/adapters/cache/redis"
	"github.com/neversi/solana-hackaton/contractstorage/internal/adapters/contractfetcher"
	"github.com/neversi/solana-hackaton/contractstorage/internal/app/grpc/contractstorage"
	"github.com/neversi/solana-hackaton/contractstorage/internal/config"

	// "github.com/neversi/solana-hackaton/contractstorage/internal/modules/jupiterworker" // Jupiter Worker отключен
	"github.com/neversi/solana-hackaton/contractstorage/internal/modules/jupiter_ingest"
	"github.com/neversi/solana-hackaton/contractstorage/internal/modules/storage"
	scratchapp "gitlab.owlidar.com/owl/scratch/pkg/app"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	ethclient "gitlab.owlidar.com/owl/scratch/pkg/ethereum"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"gitlab.owlidar.com/owl/scratch/pkg/solana"
)

const gRPCPort = "0.0.0.0:9049"

func main() {
	ctx := context.Background()

	cfg := &config.Config{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	redisClient, err := redis.NewStore(ctx, &cfg.Redis, logger)
	if err != nil {
		log.Fatalf("fatal create reddis connection: %v", err)
	}

	solCli, err := solana.NewSolanaClient(logger, solana.SolanaClientConfig{
		Cluster: solana.Cluster{
			Name: cfg.SolanaCluster.ClusterName,
			RPC:  cfg.SolanaCluster.ClusterRPC,
			WS:   cfg.SolanaCluster.ClusterWS,
		},
		RPS:       50,
		WSEnabled: false,
	},
		nil,
	)
	if err != nil {
		log.Fatalf("fatal create solana client: %v", err)
	}

	clients := getEthereumClients(logger, cfg.Ethereum)
	cm := contractfetcher.NewContractFetcher(contractfetcher.EthContractFetcherConfig{
		EthAPIKey:  cfg.ContractManager.EthAPIKey,
		BaseAPIKey: cfg.ContractManager.BaseAPIKey,
		BSCAPIKey:  cfg.ContractManager.BSCAPIKey,
		Timeout:    cfg.ContractManager.Timeout,
	},
		solCli,
		clients,
		logger,
		cfg.SolanaCluster.ClusterRPC,
	)

	storageModule, err := storage.New(ctx, logger, redisClient, cm)
	if err != nil {
		log.Fatalf("fatal create storage module: %v", err)
	}

	// Jupiter Worker отключен - теперь используется GetJupiterTokens API
	// jupiterWorker := jupiterworker.NewJupiterTokenWorker(storageModule, logger, cfg.JupiterWorker)
	// Jupiter Ingest worker
	if cfg.JupiterIngest.Enabled {
		ingestWorker := jupiter_ingest.New(logger, cfg.JupiterIngest, storageModule)
		go func() {
			if err := ingestWorker.Start(ctx); err != nil {
				logger.GetSlogLogger().Error("Jupiter ingest worker error", "error", err)
			}
		}()
	}

	printConfig(cfg)

	app, err := scratchapp.New(ctx, logger)
	if err != nil {
		log.Fatalf("fatal create app: %v", err)
	}

	if err := app.Run(
		contractstorage.NewServer(logger, cfg, storageModule, gRPCPort),
	); err != nil {
		log.Fatalf("app error: %v", err)
	}

	app.AddCloser(func(_ context.Context) error {
		// jupiterWorker.Stop() // Jupiter Worker отключен
		for _, client := range clients {
			client.Disconnect()
		}

		return nil
	})

	ctxWithTimeout, cancelFn := context.WithTimeout(context.Background(), cfg.TimeOuts.GracefulShutdown)
	defer cancelFn()

	app.Close(ctxWithTimeout)
}

// printConfig - красивый вывод конфига в консоль.
func printConfig(cfg *config.Config) {
	projectName := "Careful Owl Contract Storage"
	border := "============================================="
	header := fmt.Sprintf("🔧 CONFIGURATION DETAILS - %s 🔧", projectName)
	fmt.Printf("\n%s\n", border)
	fmt.Printf("  %s\n", header)
	fmt.Printf("%s\n", border)

	fmt.Printf("\n  %s: %s\n", "Log Level", cfg.LogLevel)
	fmt.Printf("  %s: %s\n", "Environment", cfg.Env)

	fmt.Printf("\n  📨 Redis:\n")
	fmt.Printf("    - %s: %s:%d\n", "Redis Host", cfg.Redis.Host, cfg.Redis.Port)
	fmt.Printf("    - %s: %d\n", "Redis DB", cfg.Redis.DB)

	fmt.Printf("\n%s\n", border)
}

// getEthereumClients...
func getEthereumClients(logger scratchlogger.Logger, cfg config.Ethereum) map[blockhain.BlockchainSymbol]*ethclient.BlockchainClient {
	clients := make(map[blockhain.BlockchainSymbol]*ethclient.BlockchainClient)

	ethCleint := ethclient.NewBlockchainClient(logger, ethclient.EthClientConfig{
		ApiURL:         cfg.EthAPIURL,
		ConnectionType: cfg.ConnectionType,
		TickerTime:     cfg.Ticker,
	})
	if err := ethCleint.Connect(); err != nil {
		log.Fatalf("ethcleint connect error: %v", err)
	}

	baseClient := ethclient.NewBlockchainClient(logger, ethclient.EthClientConfig{
		ApiURL:         cfg.BaseAPIURL,
		ConnectionType: cfg.ConnectionType,
		TickerTime:     cfg.Ticker,
	})
	if err := ethCleint.Connect(); err != nil {
		log.Fatalf("baseClient connect error: %v", err)
	}

	bscClient := ethclient.NewBlockchainClient(logger, ethclient.EthClientConfig{
		ApiURL:         cfg.BSCAPIURL,
		ConnectionType: cfg.ConnectionType,
		TickerTime:     cfg.Ticker,
	})
	if err := ethCleint.Connect(); err != nil {
		log.Fatalf("bscClient connect error: %v", err)
	}

	clients[blockhain.EthereumSymbol] = ethCleint
	clients[blockhain.BaseSymbol] = baseClient
	clients[blockhain.BinanceSymbol] = bscClient

	return clients
}
