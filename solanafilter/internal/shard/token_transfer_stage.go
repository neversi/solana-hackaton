package shard

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"

	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/goccy/go-json"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func WithTokenTransferStages(stages Stages, accountPoller *accountpoller.AccountPoller, ocli *osolana.SolanaClient) Stages {
	return append(stages,
		TokenAccountParseStage(accountPoller, ocli),
		TokenAccountApplyStage(ocli),
		TokenMintParseStage(accountPoller, ocli),
		TokenMintParseMetaStage(accountPoller, ocli),
		TransferParseStage(ocli),
	)
}

func TransferParseStage(ocli *osolana.SolanaClient) Stager {
	return Stager{Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
		mintsAcc := job.Accs["mint_accounts"]

		transfers := map[int]model.TokenTransferInternal{}

		for instrIdx, instr := range job.Tx.Transaction.Message.Instructions {
			programID := job.Tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
			if !programID.IsAnyOf(model.Token22Program, model.TokenProgram, model.ATokenProgram, model.SystemProgram) {
				continue
			}

			if programID.Equals(model.SystemProgram) {
				accounts, err := instr.ResolveInstructionAccounts(&job.Tx.Transaction.Message)
				if err != nil {
					job.Err = fmt.Errorf("could not parse related accounts: %w", err)
					respCh <- job
					return
				}

				parsedInstr, err := system.DecodeInstruction(accounts, instr.Data)
				if err != nil {
					job.Err = fmt.Errorf("could not parse the instruction data: %w", err)
					respCh <- job
					return
				}

				transferInstr, ok := parsedInstr.Impl.(*system.Transfer)
				if !ok {
					continue
				}

				transfer := model.TokenTransferInternal{
					Mint:     model.SolanaToken,
					From:     transferInstr.GetAccounts()[0].PublicKey,
					To:       transferInstr.GetAccounts()[1].PublicKey,
					Symbol:   "SOL",
					Amount:   big.NewInt(int64(*transferInstr.Lamports)),
					Decimals: 9,
				}

				transfers[instrIdx] = transfer

				continue
			}

			tpi := osolana.TokenProgramInstruction{}

			if val, ok := job.Tx.InstructionParsed[instrIdx]; ok {
				if err := json.Unmarshal(val, &tpi); err != nil {
					job.Err = err
					respCh <- job
					return
				}

				if !tpi.IsTransfer() {
					continue
				}
			} else {
				err := tpi.Unpack(instr.Data)
				if err != nil {
					job.Err = err
					respCh <- job
					return
				}

				if !tpi.IsTransfer() {
					continue
				}

				if err := tpi.ParseAccs(job.Tx.Transaction, &instr); err != nil {
					job.Err = err
					respCh <- job
					return
				}
			}

			var receiverOwner solana.PublicKey
			var decimal uint8

			receiverOwner = job.TokenAccsInfo.Owners[tpi.Receiver]

			if tpi.Tag == osolana.TransferTag {
				var mintAcc *osolana.MintAccountData
				acc := mintsAcc[job.TokenAccsInfo.Mints[tpi.Sender]]
				mintAcc = acc.(*osolana.MintAccountData)

				decimal = mintAcc.Decimals
			} else {
				decimal = tpi.Decimals
			}

			var mintMeta *osolana.Metadata
			mintMetaAcc, err := ocli.GetTokenMetadataPDA(ctx, job.TokenAccsInfo.Mints[tpi.Sender])
			if err != nil {
				job.Err = err
				respCh <- job
				return
			}

			acc, ok := mintsAcc[mintMetaAcc]
			if ok {
				mintMeta = acc.(*osolana.Metadata)
			} else {
				mintMeta, err = ocli.GetTokenMetadata(ctx, job.TokenAccsInfo.Mints[tpi.Sender])
				if err != nil {
					job.Err = err
					respCh <- job
					return
				}
			}

			if mintMeta.Key == 0 {
				var mintAcc *osolana.MintAccountData
				acc := mintsAcc[job.TokenAccsInfo.Mints[tpi.Sender]]
				mintAcc = acc.(*osolana.MintAccountData)

				tm, err := mintAcc.GetTokenExtensionMetadata()
				if err != nil {
					job.Err = err
					respCh <- job
					return
				}
				if tm != nil {
					mintMeta.Symbol = tm.Symbol
				} else {
					mp, err := mintAcc.GetMetadataPointer()
					if err != nil {
						job.Err = err
						respCh <- job
						return
					}

					if mp != nil && mp.MetadataAddress != nil {
						mintMeta, ok = mintsAcc[*mp.MetadataAddress].(*osolana.Metadata)
						if !ok {
							slog.Warn("Unknown metadata format", "address", mp.MetadataAddress.String())
						}
					}
				}

			}

			transfer := model.TokenTransferInternal{
				Mint:     job.TokenAccsInfo.Mints[tpi.Sender],
				From:     tpi.Owner,
				To:       receiverOwner,
				Symbol:   mintMeta.Symbol,
				Amount:   big.NewInt(int64(tpi.Amount)),
				Decimals: decimal,
			}

			if transfer.Symbol == "" {
				slog.Debug("empty symbol", "txHash", job.Tx.Transaction.Signatures[0])
			}

			transfers[instrIdx] = transfer
		}

		job.Res = transfers
		respCh <- job
	},
		Name: "TransferParseStage",
	}
}
