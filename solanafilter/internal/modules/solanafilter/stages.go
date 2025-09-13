package solanafilter

import (
	"github.com/neversi/solana-hackaton/solanafilter/internal/shard"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func WithTokenTransferFilterStage(stages shard.Stages, accountPoller *accountpoller.AccountPoller, ocli *osolana.SolanaClient, th *TokenHandler) shard.Stages {
	stages = shard.WithLookupStages(stages, accountPoller)
	stages = append(stages, hasTokenTransferStage())
	stages = shard.WithTokenTransferStages(stages, accountPoller, ocli)
	stages = append(stages, th.filter())
	return stages
}

func WithTokenSwapFilterStage(stages shard.Stages, accountPoller *accountpoller.AccountPoller, ocli *osolana.SolanaClient, sh *SwapHandler) shard.Stages {
	stages = shard.WithLookupStages(stages, accountPoller)
	stages = append(stages, hasTokenTransferStage())
	stages = append(stages, isSwapTxStage())
	stages = shard.WithTokenTransferStages(stages, accountPoller, ocli)
	stages = append(stages, sh.filter())
	return stages
}

func WithTransferFilterStage(stages shard.Stages, accountPoller *accountpoller.AccountPoller, ocli *osolana.SolanaClient, th *TransferHandler) shard.Stages {
	stages = shard.WithLookupStages(stages, accountPoller)
	stages = append(stages, th.filter())
	return stages
}
