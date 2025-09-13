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

// swap = 5E773FjrBcPGhJH7Hzz8Dg74ViNa8hdbZvevsHi3RmDBwnAwscnSpwrX5oV6RpUzVME7Yy3uRbEw3xAb24ZpaBQN
// twoHopSwap = 4vxqeGvt26tgCevfU7nWuGaB3iEwR4uWGpaPbwLBNQVaCuiBuCbivCncxdHSTrKKvW88oQM4ioUWgqHnJz5vyNyL

func TestParseLogOrca(t *testing.T) {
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

	// op, _ := NewOrcaPool(ocli, accountPoller)

	// pss, err := op.FetchPoolState(solana.MustPublicKeyFromBase58("9N6C4WCxWKk9f7URFFTpZmBQSH78vEkpy1rCC9ZTGiD"))
	// if err != nil {
	// 	panic(err)
	// }

	// for _, ps := range pss {
	// 	fmt.Println(*ps)
	// }

	cli := rpc.NewWithCustomRPCClient(rpc.NewWithLimiter(rpc.MainNetBeta.RPC, rate.Every(1), 10))

	out, err := cli.GetParsedTransaction(context.TODO(), solana.MustSignatureFromBase58(
		"5E773FjrBcPGhJH7Hzz8Dg74ViNa8hdbZvevsHi3RmDBwnAwscnSpwrX5oV6RpUzVME7Yy3uRbEw3xAb24ZpaBQN",
	), &rpc.GetParsedTransactionOpts{
		MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
		Commitment:                     rpc.CommitmentFinalized,
	})
	if err != nil {
		panic(err)
	}

	ses := osolana.ParseOrcaSwapEvents(out.Meta.LogMessages)
	if err != nil {
		t.Log(err)
	}
	fmt.Printf("\n%+v\n", ses)
	fmt.Println("--------")
	fmt.Println("--------")

	op, _ := NewOrcaPool(ocli, accountPoller)

	// cp, err := NewCLMMPool(ocli, accountPoller)
	// if err != nil {
	// 	t.Error(err)
	// }

	// ps, err := cp.FetchPoolState(ses[0].PoolState)
	// if err != nil {
	// 	t.Error(err)
	// }

	ptx := model.ParsedTx{
		Slot:        1,
		Transaction: out.Transaction,
		Meta:        out.Meta,
	}

	txx := ptx.ToTx()

	txx.FlatInstructions()

	fmt.Println("--------")

	pis, err := op.ApplySwaps(txx)
	if err != nil {
		t.Error(err)
	}
	for i := range pis {
		fmt.Println(pis[i].Token0Mint.String(), pis[i].Token1Mint.String(), pis[i].Price.String())
	}
}
