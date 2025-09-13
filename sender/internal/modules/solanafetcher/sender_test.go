package solanafetcher

import (
	"context"
	"log"
	"testing"

	"gitlab.owlidar.com/owl/scratch/pkg/cache"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/credis"
	"gitlab.owlidar.com/owl/scratch/pkg/cache/lru"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func TestToken(t *testing.T) {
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
	_ = ocli

	// cli := rpc.NewWithCustomRPCClient(rpc.NewWithLimiter("https://orbital-nameless-sanctuary.solana-mainnet.quiknode.pro/fff3cdc8e0c631163fd5022a51111a97cea0586b", rate.Every(2), 10))

	// out, err := cli.GetTransaction(context.TODO(), solana.MustSignatureFromBase58(tokenTransferTx), &rpc.GetTransactionOpts{
	// 	Encoding:                       solana.EncodingBase64,
	// 	MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
	// 	Commitment:                     rpc.CommitmentFinalized,
	// })
	// if err != nil {
	// 	t.Error(err)
	// }

	// block, err := ocli.GetParsedBlock(context.Background(), 326357666, rpc.CommitmentFinalized)
	// if err != nil {
	// 	panic(err)
	// }
	// for _, tx := range block.Transactions {
	// 	fmt.Println(tx.Transaction.Signatures[0])
	// 	fmt.Printf("%v\n\n\n\n", tx.Transaction.Message.AccountKeys)
	// 	for _, instr := range tx.Transaction.Message.Instructions {
	// 		fmt.Printf("\n%v\n----", instr)
	// 		if instr.Parsed != nil {
	// 			body, err := instr.Parsed.MarshalJSON()
	// 			if err != nil {
	// 				panic(err)
	// 			}
	// 			fmt.Printf("\n%v\n----", string(body))

	// 		}
	// 	}
	// 	fmt.Printf("\n%v\n\n\n\n", tx.Transaction.Message.RecentBlockHash)
	// 	break
	// }
}
