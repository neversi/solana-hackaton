package pools

import (
	"context"
	"fmt"
	"log"
	"testing"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/pb/accountmanager"
	"gitlab.owlidar.com/owl/scratch/pkg/cache"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/credis"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/lru"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
	"golang.org/x/time/rate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// func TestPoolStateFetcher(t *testing.T) {
// 	l := logger.InitLogger(context.Background(), "DEBUG")

// 	redisCache, err := credis.NewRedisCache(credis.Config{
// 		Address:  "localhost:6379",
// 		Password: "strongpassword",
// 	})
// 	if err != nil {
// 		log.Fatalf("fatal create redis cache: %v", err)
// 	}

// 	lruCache, err := lru.NewLRUCache(10000)
// 	if err != nil {
// 		log.Fatalf("fatal create lru cache: %v", err)
// 	}

// 	mcache := cache.NewMultiCache(lruCache, redisCache)

// 	ocli, err := osolana.NewSolanaClient(l, osolana.SolanaClientConfig{
// 		Cluster: osolana.Cluster{
// 			Name: "custom",
// 			RPC:  "https://orbital-nameless-sanctuary.solana-mainnet.quiknode.pro/fff3cdc8e0c631163fd5022a51111a97cea0586b",
// 		},
// 		RPS:       10,
// 		WSEnabled: false,
// 	}, mcache)
// 	if err != nil {
// 		t.Error(err)
// 	}

// 	conn, err := grpc.NewClient("localhost:9049", grpc.WithTransportCredentials(
// 		insecure.NewCredentials(),
// 	))
// 	if err != nil {
// 		log.Fatalf("did not connect: %v", err)
// 	}
// 	defer conn.Close()

// 	client := accountmanager.NewAccountManagerClient(conn)

// 	// https://www.quicknode.com/docs/solana/getMultipleAccounts
// 	accountPoller := accountpoller.NewAccountPoller(10, 100, ocli, client)

// 	go accountPoller.Run(context.TODO())

// 	cp, err := NewConstantProductPool(ocli, accountPoller)
// 	if err != nil {
// 		t.Error(err)
// 	}

// 	ps, err := cp.FetchPoolState(solana.MustPublicKeyFromBase58("8pN9qCiZg3KPg79R5cL4AF9xXVTWoJPxaVWf5ormvCwa"))
// 	if err != nil {
// 		t.Error(err)
// 	}

// 	pda, err := osolana.GeneratePoolStatePDA(
// 		solana.MustPublicKeyFromBase58("D4FPEruKEHrG5TenZ2mpDGEfu1iUvTiqBxvpU8HLBvC2"),
// 		solana.MustPublicKeyFromBase58("9VxExA1iRPbuLLdSJ2rB3nyBxsyLReT4aqzZBMaBaY1p"),
// 		solana.MustPublicKeyFromBase58("So11111111111111111111111111111111111111112"),
// 	)
// 	if err != nil {
// 		t.Error(err)
// 	}

// 	fmt.Println(pda.String())

// 	pdaNew, err := cp.FetchTokenPoolStates(solana.MustPublicKeyFromBase58("9VxExA1iRPbuLLdSJ2rB3nyBxsyLReT4aqzZBMaBaY1p"))
// 	if err != nil {
// 		t.Error(err)
// 	}

// 	fmt.Println("new pda amm config", pdaNew[0].AmmConfig)

// 	fmt.Printf("%+v\n", *ps[0])
// }

// func TestDiscriminator(t *testing.T) {
// 	disc := osolana.GetAnchorDiscriminator("global", "swap_base_input")
// 	fmt.Println(disc)

// 	hexData := "8fbe5adac41e33de003ec1e8ca0100000000000000000000"
// 	bytes, err := hex.DecodeString(hexData)
// 	if err != nil {
// 		t.Error(err)
// 	}
// 	fmt.Println(bytes)
// }

func TestParseLogCLMM(t *testing.T) {

	l := logger.InitLogger(context.Background(), "DEBUG")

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
		RPS:       10,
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

	go accountPoller.Run(context.TODO())

	// cp := CLMMPool{
	// 	solCli: ocli,
	// 	poller: accountPoller,
	// }

	// ps, err := cp.FetchPoolState(solana.MustPublicKeyFromBase58("8pN9qCiZg3KPg79R5cL4AF9xXVTWoJPxaVWf5ormvCwa"))
	// if err != nil {
	// 	panic(err)
	// }

	cli := rpc.NewWithCustomRPCClient(rpc.NewWithLimiter(rpc.MainNetBeta.RPC, rate.Every(1), 10))

	out, err := cli.GetParsedTransaction(context.TODO(), solana.MustSignatureFromBase58(
		"2GA5NsmkUTw8j3uxLznb12YN2ZchYAMynCRV3zQyuv5PWCf9bXj7WGYcACdqBpyM5wZ4Z7uDL7kPWqiWnTzhurq1",
	), &rpc.GetParsedTransactionOpts{
		MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
		Commitment:                     rpc.CommitmentFinalized,
	})
	if err != nil {
		panic(err)
	}

	ses, err := osolana.ParseSwapEventsCLMM(out.Meta.LogMessages)
	if err != nil {
		t.Log(err)
	}
	if len(ses) != 0 {
		t.Error("empty logs!")
	}
	fmt.Printf("\n%+v\n", ses)
	fmt.Println("--------")
	fmt.Println("--------")

	cp, err := NewCLMMPool(ocli, accountPoller)
	if err != nil {
		t.Error(err)
	}

	ps, err := cp.FetchPoolState(ses[0].PoolState)
	if err != nil {
		t.Error(err)
	}

	ptx := model.ParsedTx{
		Slot:        1,
		Transaction: out.Transaction,
		Meta:        out.Meta,
	}

	txx := ptx.ToTx()

	txx.FlatInstructions()

	fmt.Println("--------")

	pis, err := cp.ApplySwaps(txx)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(pis[0].Token0Mint.String(), pis[0].Token1Mint.String(), pis[0].Price.String())

	fmt.Println("--------")
	fmt.Printf("%+v", ps[0])
}
