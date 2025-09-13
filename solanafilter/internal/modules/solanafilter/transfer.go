package solanafilter

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/neversi/solana-hackaton/ethereumfilter/pkg/format"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/internal/shard"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
	"golang.org/x/exp/maps"
)

// TransferHandler handles tx by System program Transfer method
type TransferHandler struct {
	logger *slog.Logger
	*shard.FilterHandler

	ocli *osolana.SolanaClient
}

func NewTransferHandler(
	logger *slog.Logger,
	ocli *osolana.SolanaClient,
	priceConverter shard.PriceConverter,
) *TransferHandler {
	th := &TransferHandler{
		logger:        logger,
		FilterHandler: shard.NewFilterHandler("solana-transfer-filter", logger, priceConverter),
		ocli:          ocli,
	}

	return th
}

func (th *TransferHandler) filter() shard.Stager {
	return shard.Stager{Stage: func(ctx context.Context, job *shard.Job, respCh chan<- *shard.Job) {
		defer func() {
			if r := recover(); r != nil {
				th.logger.Error("recovered", "r", r, "txHash", job.Tx.Transaction.Signatures[0])
				job.Res = []any{}
			}
			respCh <- job
		}()
		results := []any{}

		for idx, instr := range job.Tx.Transaction.Message.Instructions {
			programID := job.Tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]

			if !programID.Equals(solana.SystemProgramID) {
				continue
			}

			var transfer model.Transfer

			if val, ok := job.Tx.InstructionParsed[idx]; ok {
				si := osolana.SystemInstruction{}

				if err := json.Unmarshal(val, &si); err != nil {
					job.Err = fmt.Errorf("could not parse system instruction: %w", err)
					return
				}

				if si.Type != osolana.SystemTransfer {
					continue
				}

				transfer = model.Transfer{
					From:     si.Transfer.Source.String(),
					To:       si.Transfer.Destination.String(),
					Amount:   big.NewInt(int64(si.Transfer.Lamports)),
					Decimals: 9,
					TxHash:   job.Tx.Transaction.Signatures[0].String(),
				}
			} else {

				accounts, err := instr.ResolveInstructionAccounts(&job.Tx.Transaction.Message)
				if err != nil {
					job.Err = fmt.Errorf("could not parse related accounts: %w", err)
					return
				}

				parsedInstr, err := system.DecodeInstruction(accounts, instr.Data)
				if err != nil {
					job.Err = fmt.Errorf("could not parse the instruction data: %w", err)
					return
				}

				transferInstr, ok := parsedInstr.Impl.(*system.Transfer)
				if !ok {
					continue
				}

				transfer = model.Transfer{
					From:     transferInstr.GetAccounts()[0].PublicKey.String(),
					To:       transferInstr.GetAccounts()[1].PublicKey.String(),
					Amount:   big.NewInt(int64(*transferInstr.Lamports)),
					Decimals: 9,
					TxHash:   job.Tx.Transaction.Signatures[0].String(),
				}
			}

			transferAccs := []string{transfer.From, transfer.To}
			userFilters := map[types.UserID]map[types.FilterID]struct{}{}

			amountUSD, err := th.GetUSDAmount(
				ctx,
				"So11111111111111111111111111111111111111112",
				format.TokenAmount(transfer.Amount, transfer.Decimals), job.Tx.Slot)
			if err != nil {
				th.logger.Error("could not get amount in USD", "err", err)
				return
			}
			transfer.AmountUSD = amountUSD

			for _, acc := range transferAccs {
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
				results = append(results, model.Transfer{
					Filters:   filters,
					UserID:    userID,
					Amount:    transfer.Amount,
					AmountUSD: transfer.AmountUSD,
					Decimals:  transfer.Decimals,
					From:      transfer.From,
					To:        transfer.To,
					TxHash:    transfer.TxHash,
				})
			}
		}

		if len(results) == 0 {
			return
		}

		job.Res = results
	}, Name: "TransferHandlerFilter",
	}
}
