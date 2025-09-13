package pools

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/shard"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
)

func WithPoolManagerStages(stages shard.Stages, manager *PoolManager, accountPoller *accountpoller.AccountPoller) shard.Stages {
	stages = shard.WithLookupStages(stages, accountPoller)
	stages = append(stages, CheckPoolExistenseStage(manager))
	stages = append(stages, GenerateApplySwapsStages(manager)...)
	return stages
}

func CheckPoolExistenseStage(manager *PoolManager) shard.Stager {
	managerPools := solana.PublicKeySlice{}
	for pool := range manager.pools {
		managerPools = append(managerPools, pool)
	}
	return shard.Stager{
		Name: "check_pool_existense_raydium",
		Stage: func(_ context.Context, req *shard.Job, sendCh chan<- *shard.Job) {
			for _, acc := range req.Tx.Transaction.Message.AccountKeys {
				if acc.IsAnyOf(managerPools...) {
					sendCh <- req
					return
				}
			}
		},
	}
}

func GenerateApplySwapsStages(manager *PoolManager) shard.Stages {
	stages := shard.Stages{}
	for pool, pooler := range manager.pools {
		stages = append(stages, shard.Stager{
			Name: fmt.Sprintf("apply_swaps_%s", pool.String()),
			Stage: func(_ context.Context, req *shard.Job, sendCh chan<- *shard.Job) {
				swaps, err := pooler.ApplySwaps(req.Tx)
				if err != nil {
					req.Err = err
					sendCh <- req
					return
				}

				for i := range swaps {
					swaps[i].LastUpdatedSlot = req.Tx.Slot
				}

				res := []any{}

				for _, swap := range swaps {
					res = append(res, swap)
				}

				if req.Res == nil {
					req.Res = res
				} else {
					fres := req.Res.([]any)
					fres = append(fres, res...)
					req.Res = fres
				}

				sendCh <- req
			},
		})
	}

	return stages
}
