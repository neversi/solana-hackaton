package solanafilter

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/internal/priceconvertorgrpc"
	"github.com/neversi/solana-hackaton/solanafilter/internal/shard"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/pb/accountmanager"
	"github.com/neversi/solana-hackaton/userfilter/pkg/models"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"gitlab.owlidar.com/owl/scratch/pkg/cache"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/credis"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/lru"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
	"golang.org/x/time/rate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// 5EEX7ip15Jm2Cjn8xEGCLVNF9T4n4KZu5DVLrKkwT1zBpYqiJTE9vcNQrqBBicw2Q2GctW3Q54grDMriXeU8nRzj
// 41qcJuC4SvyzqfBrhprVU9j5vFXo9TneH2gpufDr5PeX4wWfWScavuqaYhAstx1ubCq9qBtEFVmWZjWnLtjSvCPZ
const transferTx = "41qcJuC4SvyzqfBrhprVU9j5vFXo9TneH2gpufDr5PeX4wWfWScavuqaYhAstx1ubCq9qBtEFVmWZjWnLtjSvCPZ"

func TestTransferHandler(t *testing.T) {
	l := logger.InitLogger(context.Background(), "DEBUG")
	shard.InitStageMetrics()

	redisCache, err := credis.NewRedisCache(credis.Config{
		Address:  "localhost:6379",
		Password: "strongpassword",
	})
	if err != nil {
		log.Fatalf("fatal create redis cache: %v", err)
	}

	lruCache, err := lru.NewLRUCache(10000)
	if err != nil {
		log.Fatalf("fatal create lru cache: %v", err)
	}

	mcache := cache.NewMultiCache(lruCache, redisCache)

	ocli, err := osolana.NewSolanaClient(l, osolana.SolanaClientConfig{
		Cluster: osolana.Cluster{
			Name: "custom",
			RPC:  "https://orbital-nameless-sanctuary.solana-mainnet.quiknode.pro/fff3cdc8e0c631163fd5022a51111a97cea0586b",
		},
		RPS:       30,
		WSEnabled: false,
	}, mcache)
	if err != nil {
		t.Error(err)
	}

	conn, err := grpc.NewClient("localhost:9049", grpc.WithTransportCredentials(
		insecure.NewCredentials(),
	))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := accountmanager.NewAccountManagerClient(conn)

	// https://www.quicknode.com/docs/solana/getMultipleAccounts
	accountPoller := accountpoller.NewAccountPoller(10, 100, ocli, client)

	tf := shard.NewTxFilter(slog.Default(), &MockDB{}, config.SolanaTxFilter{WorkersCount: 1})

	sh := NewTransferHandler(
		slog.Default(),
		ocli,
		&priceconvertorgrpc.MockPriceConverter{},
	)

	stages := shard.Stages{}

	done := make(chan *shard.Job, 1)

	stages = WithTransferFilterStage(stages, accountPoller, ocli, sh)
	stages = append(stages, testStage(done))

	// sh.filterByAddress["So11111111111111111111111111111111111111112"] = types.FilterID(1)
	// sh.usersByFilter[1] = []types.UserID{1, 2}

	// cctx, cancel := context.WithCancel(context.Background())
	// defer cancel()

	go func() {
		if err := accountPoller.Run(context.Background()); err != nil {
			log.Fatalf("error running account poller: %v", err)
		}
	}()

	go func() {
		// TODO graceful shutdown
		if err := tf.Run(context.Background(), stages...); err != nil {
			log.Fatalf("error running workers: %v", err)
		}
	}()

	cli := rpc.NewWithCustomRPCClient(rpc.NewWithLimiter("https://orbital-nameless-sanctuary.solana-mainnet.quiknode.pro/fff3cdc8e0c631163fd5022a51111a97cea0586b", rate.Every(2), 10))

	out, err := cli.GetTransaction(context.TODO(), solana.MustSignatureFromBase58(transferTx), &rpc.GetTransactionOpts{
		Encoding:                       solana.EncodingBase64,
		MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
		Commitment:                     rpc.CommitmentFinalized,
	})
	if err != nil {
		t.Error(err)
	}

	tx, err := out.Transaction.GetTransaction()

	ttx := model.Tx{
		Transaction:       tx,
		InnerInstructions: out.Meta.InnerInstructions,
	}

	if err := tf.HandleTxs(context.Background(), []*model.Tx{&ttx}); err != nil {
		t.Error(err)
	}
	job := <-done
	fmt.Println(job)
}

func TestTransferParsedHandler(t *testing.T) {
	l := logger.InitLogger(context.Background(), "DEBUG")
	shard.InitStageMetrics()

	redisCache, err := credis.NewRedisCache(credis.Config{
		Address:  "localhost:6379",
		Password: "strongpassword",
	})
	if err != nil {
		log.Fatalf("fatal create redis cache: %v", err)
	}

	lruCache, err := lru.NewLRUCache(10000)
	if err != nil {
		log.Fatalf("fatal create lru cache: %v", err)
	}

	mcache := cache.NewMultiCache(lruCache, redisCache)

	ocli, err := osolana.NewSolanaClient(l, osolana.SolanaClientConfig{
		Cluster: osolana.Cluster{
			Name: "custom",
			RPC:  "https://orbital-nameless-sanctuary.solana-mainnet.quiknode.pro/fff3cdc8e0c631163fd5022a51111a97cea0586b",
		},
		RPS:       30,
		WSEnabled: false,
	}, mcache)
	if err != nil {
		t.Error(err)
	}

	conn, err := grpc.NewClient("localhost:9049", grpc.WithTransportCredentials(
		insecure.NewCredentials(),
	))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := accountmanager.NewAccountManagerClient(conn)

	// https://www.quicknode.com/docs/solana/getMultipleAccounts
	accountPoller := accountpoller.NewAccountPoller(10, 100, ocli, client)

	tf := shard.NewTxFilter(slog.Default(), &MockDB{}, config.SolanaTxFilter{WorkersCount: 1})

	priceConverter, err := priceconvertorgrpc.NewClient(l, "localhost:9014")

	sh := NewTransferHandler(
		slog.Default(),
		ocli,
		priceConverter,
	)

	sh.FilterHandler.HandleFilter(models.FilterPresent{
		ID:               1,
		BlockchainSymbol: "SOL",
		Address:          "DSqMPMsMAbEJVNuPKv1ZFdzt6YvJaDPDddfeW7ajtqds",
		FilterType:       types.WalletFilter,
		UserID:           1,
		FilterName:       "test",
	})

	stages := shard.Stages{}

	done := make(chan *shard.Job, 1)

	stages = WithTransferFilterStage(stages, accountPoller, ocli, sh)
	stages = append(stages, testStage(done))

	// sh.filterByAddress["So11111111111111111111111111111111111111112"] = types.FilterID(1)
	// sh.usersByFilter[1] = []types.UserID{1, 2}

	// cctx, cancel := context.WithCancel(context.Background())
	// defer cancel()

	go func() {
		if err := accountPoller.Run(context.Background()); err != nil {
			log.Fatalf("error running account poller: %v", err)
		}
	}()

	go func() {
		// TODO graceful shutdown
		if err := tf.Run(context.Background(), stages...); err != nil {
			log.Fatalf("error running workers: %v", err)
		}
	}()

	cli := rpc.NewWithCustomRPCClient(rpc.NewWithLimiter("https://orbital-nameless-sanctuary.solana-mainnet.quiknode.pro/fff3cdc8e0c631163fd5022a51111a97cea0586b", rate.Every(2), 10))

	out, err := cli.GetParsedTransaction(context.TODO(), solana.MustSignatureFromBase58(transferTx), &rpc.GetParsedTransactionOpts{
		MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
		Commitment:                     rpc.CommitmentFinalized,
	})
	if err != nil {
		t.Error(err)
	}

	parsedTx := model.ParsedTx{
		Slot:        1,
		Transaction: out.Transaction,
		Meta:        out.Meta,
	}

	ttx := parsedTx.ToTx()

	if err := tf.HandleTxs(context.Background(), []*model.Tx{ttx}); err != nil {
		t.Error(err)
	}
	job := <-done
	fmt.Println(job)
}
