package solanafilter

import (
	"context"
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

// jupiter = "47bJtRqiat1W4DdqVzxfzW7veiYfuMvgSpPQFya3iDZe3dGXP5boVUhuRRGGsfdf3kW5HrJnfUbiam5RMNEtgTHQ"
// raydium = "3GQqrAuPrWix9cr7pxfpxoJt4hDDPFWKUY7W2EEtAFwiYvoCzibMSdEWgCbngR13zXvRtsEAQ9YfN92HV2uUHHkZ"
// meteora = "2opYTTcKr2euwtB5TAq26hFKDLFWYVVAV5nxSbn7KYHNAxNRZjTNtXK6785zc1ygoqCVmEvx3cHo3kuyyPbCJetu"
// arbitrage = "3Ty8nkUarp1Tb5YDuV2LMGvb9fgEZSebw2djKixui9TSd8UQ5mF8zcaXmr2UjfyAcooTWoVdAt6nowvRdiqPfnvZ"
// 65VALAXP21eda698h4qo51rpTgJZuu6MzNYCPJ9HuyReKjCAyCcBxcryW3rywqKotKdbwmrBcMtwpQhRaRqRimGH
// not swap test - 3rF8ZYYWgkWTfoe3ryTyNV5Z4jfHdaPdNJe1E95punMLaRBfwLhu9RZV3Yi8addCumnwJdRazjB4gSn4K9Zx6v6y
// first ever meme currency - 2GA5NsmkUTw8j3uxLznb12YN2ZchYAMynCRV3zQyuv5PWCf9bXj7WGYcACdqBpyM5wZ4Z7uDL7kPWqiWnTzhurq1
// twohop - 4vxqeGvt26tgCevfU7nWuGaB3iEwR4uWGpaPbwLBNQVaCuiBuCbivCncxdHSTrKKvW88oQM4ioUWgqHnJz5vyNyL
// jup jup - 2vDeYAiMWeGsu9iSwC84bfzcuijfUW3BG98Rwv8BN3yrUPjQiJHu88EorrGJqUf4RowUtkzj663kktBp8j3WZFJd
// ?? 3SC7fFUTwKWc7iAKpD8DD4dEMVCSLFVvKXJpHXgu7nviz6X2WssRMx5go3fw7Gw99qSYZ5PBetD4eV799R4JRaav
// 4FTh2bcWSrAowkStt5Hu77Ss4aB6ijJvcCojrW4FfyuS9aLvy5rAbZsRRnk9zURxavmqfBTxdc8m13TPJn47B9QY
// FWOB - 55idZGMUiJNks1KHCFrv3u31Ec8jmh5VA7d1m7DketpQx37QGkruMHyURdfVDMf3voVqPibFiqcDeDRc9jBQaTJh
// ZALA AI - dzfHXaFwq6b3KDEKZqEH9po1bBcKLzE3KptgpBZv7PyGFiYUayHD8nEdsdK9NBXFMdYPFUJWUJ5SBGUHGTpZGTQ
// Euris (wallet + pump Fun sell) - WmX1V4XXBKThVDzGnbcAi2iDwRFT3QUWCUFhhvh93YzbR4HX6chKn6Wtt79DDgUTNR9n3LCSabyb99FBP3esscm
// Euris (wallet + pump fun buy) - MS7D5gpKjHJ393Pweg73yiVGNR6JND4As57gjAb8i9stHDQdSX2QsBgPaxxFztuf1wLoCGxQBgxmRJUoBvMJ8sr
const universalHandlerTx = "5d4vDy7yZsmH5zPWuEeDgCubnAHWZcg3rcPEy1MCZdB4kWEqNy6RpQaGb6wpwN4vauCwv6dfYr9tm68cdhZboEgJ"

func TestUniversalHandler(t *testing.T) {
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
	priceConverter, _ := priceconvertorgrpc.NewClient(l, "localhost:9014")

	sh := NewSwapHandler(
		slog.Default(),
		ocli,
		priceConverter,
	)

	sh.FilterHandler.HandleFilter(models.FilterPresent{
		ID:               1,
		BlockchainSymbol: "SOL",
		Address:          "DfMxre4cKmvogbLrPigxmibVTTQDuzjdXojWzjCXXhzj",
		FilterType:       types.WalletFilter,
		UserID:           1,
		FilterName:       "test",
	})

	stages := shard.Stages{}

	done := make(chan *shard.Job, 1)

	stages = WithTokenSwapFilterStage(stages, accountPoller, ocli, sh)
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

	out, err := cli.GetTransaction(context.TODO(), solana.MustSignatureFromBase58(universalHandlerTx), &rpc.GetTransactionOpts{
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
	_ = job
}

/*
INFO token accounts info owners="
map[
8fQxwRzD6QJBeveE5WaN86FRMfWwfBvwftKCHTwYgPMJ:8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4
8jD2enH63SQeitgo1GQBt4pdy6mW5ycZ8VLQEsQy5ae9:8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4
B5H6JSFWRymAY5oCpcg5T9grzQ58giKJa3Ysc8evVDnb:11111111111111111111111111111111
BtpQ3VFMctNBNqjfQiSFzyRp3SmkuSf6p7ckT9yWSATi:AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz
]"
mints="map[
8fQxwRzD6QJBeveE5WaN86FRMfWwfBvwftKCHTwYgPMJ:So11111111111111111111111111111111111111112
8jD2enH63SQeitgo1GQBt4pdy6mW5ycZ8VLQEsQy5ae9:DXbgoXB71Jfgm3gNEMgGjAyM6D1tTdyZ1yzgVEEfPUMP
B5H6JSFWRymAY5oCpcg5T9grzQ58giKJa3Ysc8evVDnb:So11111111111111111111111111111111111111112
BtpQ3VFMctNBNqjfQiSFzyRp3SmkuSf6p7ckT9yWSATi:DXbgoXB71Jfgm3gNEMgGjAyM6D1tTdyZ1yzgVEEfPUMP]

===


INFO token accounts info owners="
map[
8fQxwRzD6QJBeveE5WaN86FRMfWwfBvwftKCHTwYgPMJ:8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4
8jD2enH63SQeitgo1GQBt4pdy6mW5ycZ8VLQEsQy5ae9:8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4
B5H6JSFWRymAY5oCpcg5T9grzQ58giKJa3Ysc8evVDnb:AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz
BtpQ3VFMctNBNqjfQiSFzyRp3SmkuSf6p7ckT9yWSATi:AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz
]"
mints="map[
8fQxwRzD6QJBeveE5WaN86FRMfWwfBvwftKCHTwYgPMJ:So11111111111111111111111111111111111111112
8jD2enH63SQeitgo1GQBt4pdy6mW5ycZ8VLQEsQy5ae9:DXbgoXB71Jfgm3gNEMgGjAyM6D1tTdyZ1yzgVEEfPUMP
B5H6JSFWRymAY5oCpcg5T9grzQ58giKJa3Ysc8evVDnb:So11111111111111111111111111111111111111112
BtpQ3VFMctNBNqjfQiSFzyRp3SmkuSf6p7ckT9yWSATi:DXbgoXB71Jfgm3gNEMgGjAyM6D1tTdyZ1yzgVEEfPUMP
]"


INFO transfers map[
3:{First Ever Meme Currency 57185497227 6 AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz 8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4 DXbgoXB71Jfgm3gNEMgGjAyM6D1tTdyZ1yzgVEEfPUMP}
4:{Wrapped SOL 517162019 9 8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4 11111111111111111111111111111111 So11111111111111111111111111111111111111112}]

====

INFO transfers map[
1:{Wrapped SOL 0 0 AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz 11111111111111111111111111111111 So11111111111111111111111111111111111111112}
3:{First Ever Meme Currency 57185497227 6 AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz 8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4 DXbgoXB71Jfgm3gNEMgGjAyM6D1tTdyZ1yzgVEEfPUMP}
4:{Wrapped SOL 517162019 9 8jUbhnTK7Hyy9AqMvWg1jCszbZ4qQw9V2iifsSA8Aeg4 AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz So11111111111111111111111111111111111111112}
5:{Wrapped SOL 0 0 AuwtLyx53XxfjcHpZTm3tdwBbmK19BGBKcezYd64yjJz 11111111111111111111111111111111 So11111111111111111111111111111111111111112}]
*/

func TestUniversalParsedHandler(t *testing.T) {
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

	priceConverter, _ := priceconvertorgrpc.NewClient(l, "localhost:9014")

	sh := NewSwapHandler(
		slog.Default(),
		ocli,
		priceConverter,
	)

	sh.FilterHandler.HandleFilter(models.FilterPresent{
		ID:               1,
		BlockchainSymbol: "SOL",
		Address:          "So11111111111111111111111111111111111111112",
		FilterType:       types.CoinFilter,
		UserID:           1,
		FilterName:       "test",
	})

	stages := shard.Stages{}

	done := make(chan *shard.Job, 1)

	stages = WithTokenSwapFilterStage(stages, accountPoller, ocli, sh)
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

	out, err := cli.GetParsedTransaction(context.TODO(), solana.MustSignatureFromBase58(universalHandlerTx), &rpc.GetParsedTransactionOpts{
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
	ttx.FlatInstructions()

	if err := tf.HandleTxs(context.Background(), []*model.Tx{ttx}); err != nil {
		t.Error(err)
	}
	job := <-done
	_ = job
}

func testStage(done chan *shard.Job) shard.Stager {
	return shard.Stager{Stage: func(ctx context.Context, reqCh *shard.Job, sendCh chan<- *shard.Job) {
		done <- reqCh
	},
		Name: "testStage",
	}
}

type MockDB struct {
}

func (m *MockDB) ProduceSolanaResults(ctx context.Context, txs []any) error {
	return nil
}
