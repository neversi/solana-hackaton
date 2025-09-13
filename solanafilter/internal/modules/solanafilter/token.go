package solanafilter

import (
	"context"
	"log/slog"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/ethereumfilter/pkg/format"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/internal/shard"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
	"golang.org/x/exp/maps"
)

type TokenHandler struct {
	logger *slog.Logger
	*shard.FilterHandler
	ocli *osolana.SolanaClient
}

func NewTokenHandler(
	logger *slog.Logger,
	ocli *osolana.SolanaClient,
	priceConverter shard.PriceConverter,
) *TokenHandler {
	sh := &TokenHandler{
		logger:        logger,
		FilterHandler: shard.NewFilterHandler("solana-token-filter", logger, priceConverter),
		ocli:          ocli,
	}

	// sh.filterByAddress["So11111111111111111111111111111111111111112"] = 1
	// sh.usersByFilter[1] = []types.UserID{1}
	return sh
}

func hasTokenTransferStage() shard.Stager {
	return shard.Stager{Stage: func(ctx context.Context, job *shard.Job, respCh chan<- *shard.Job) {
		if !hasTokenTransfers(job.Tx) {
			return
		}
		respCh <- job
	}, Name: "hasTokenTransferStage",
	}
}

func (th *TokenHandler) filter() shard.Stager {
	return shard.Stager{Stage: func(ctx context.Context, job *shard.Job, respCh chan<- *shard.Job) {
		defer func() {
			if r := recover(); r != nil {
				th.logger.Error("recovered", "r", r, "txHash", job.Tx.Transaction.Signatures[0])
				job.Res = []any{}
			}
		}()

		_, ok := job.Res.(map[int]model.TokenTransferInternal)
		if !ok {
			th.logger.Error("transfers expected", "result", job.Res)
			return
		}

		accs := make(solana.PublicKeySlice, len(job.Tx.Transaction.Message.AccountKeys))
		copy(accs, job.Tx.Transaction.Message.AccountKeys)
		accs = append(accs, maps.Values(job.TokenAccsInfo.Owners)...)
		accs = append(accs, maps.Values(job.TokenAccsInfo.Mints)...)

		accs = accs.Dedupe()

		related := false

		for _, acc := range accs {
			if _, ok := th.GetFilterByAddress(acc.String()); ok {
				related = true
				break
			}
		}

		if !related {
			return
		}

		results := []any{}

		swaps, transfers := detectSwapV2(job)
		if len(swaps) != 0 {
			return
		}

		func() {
			for _, transfer := range transfers {
				accs := []string{transfer.From, transfer.To, transfer.Mint}
				userFilters := map[types.UserID]map[types.FilterID]struct{}{}

				for _, acc := range accs {
					amountUSD, err := th.GetUSDAmount(
						ctx,
						transfer.Mint,
						format.TokenAmount(transfer.Amount, transfer.Decimals),
						job.Tx.Slot,
					)
					if err != nil {
						th.logger.Error("could not get amount in USD", "err", err)
						return
					}
					transfer.AmountUSD = amountUSD
					filterID, users := th.GetUsersByFilterAndRule(acc, amountUSD)
					if len(users) == 0 {
						continue
					}

					for _, user := range users {
						if userFilters[user] == nil {
							userFilters[user] = make(map[types.FilterID]struct{}, len(users))
						}
						userFilters[user][filterID] = struct{}{}
					}

				}

				for userID, filters := range userFilters {
					filterSlice := maps.Keys(filters)
					filters := make([]model.Filters, 0, len(filterSlice))
					for _, filterId := range filterSlice {
						filters = append(filters, model.Filters{
							FilterID:   filterId,
							FilterType: th.GetFilterTypeByFilterID(filterId),
							FilterName: th.GetFilterNameByFilterID(filterId),
						})
					}
					results = append(results, model.TokenTransfers{
						Filters:   filters,
						UserID:    userID,
						TxHash:    job.Tx.Transaction.Signatures[0].String(),
						Transfers: []model.TokenTransfer{transfer},
					})
				}
			}
		}()

		if len(results) == 0 {
			return
		}

		job.Res = results
		respCh <- job
	}, Name: "TokenHandlerFilter",
	}
}
