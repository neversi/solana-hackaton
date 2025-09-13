package shard

import (
	"context"
	"log/slog"

	"github.com/goccy/go-json"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func TokenAccountParseStage(accountPoller *accountpoller.AccountPoller, ocli *osolana.SolanaClient) Stager {
	return Stager{Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
		accs := map[solana.PublicKey]osolana.Unpacker{}
		for instrIdx := range job.Tx.Transaction.Message.Instructions {
			if err := job.TokenAccsInfo.Update(ctx, ocli, job.Tx, instrIdx, accs, false); err != nil {
				job.Err = err
				respCh <- job
				return
			}
		}

		accountPoller.Request(
			accs,
			nil,
			func() {
				job.Accs["token_accounts"] = accs
				respCh <- job
			},
		)
	},
		Name: "TokenAccountParseStage",
	}
}

func TokenAccountApplyStage(ocli *osolana.SolanaClient) Stager {
	return Stager{Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
		accs := job.Accs["token_accounts"]
		for instrIdx := range job.Tx.Transaction.Message.Instructions {
			if err := job.TokenAccsInfo.Update(ctx, ocli, job.Tx, instrIdx, accs, true); err != nil {
				job.Err = err
				respCh <- job
				return
			}
		}
		respCh <- job
	},
		Name: "TokenAccountApplyStage",
	}
}

func TokenMintParseStage(accountPoller *accountpoller.AccountPoller, ocli *osolana.SolanaClient) Stager {
	return Stager{Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
		mintsAcc := make(map[solana.PublicKey]osolana.Unpacker)

		for idx, instr := range job.Tx.Transaction.Message.Instructions {
			programID := job.Tx.Transaction.Message.AccountKeys[instr.ProgramIDIndex]
			if !programID.IsAnyOf(model.Token22Program, model.TokenProgram) {
				continue
			}
			tpi := osolana.TokenProgramInstruction{}
			var err error

			if val, ok := job.Tx.InstructionParsed[idx]; ok {
				if err := json.Unmarshal(val, &tpi); err != nil {
					job.Err = err
					respCh <- job
					return
				}

				if !tpi.IsTransfer() {
					continue
				}
			} else {
				if err := tpi.Unpack(instr.Data); err != nil {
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

			mintsAcc[job.TokenAccsInfo.Mints[tpi.Sender]] = &osolana.MintAccountData{}

			mintMetaAcc, err := ocli.GetTokenMetadataPDA(ctx, job.TokenAccsInfo.Mints[tpi.Sender])
			if err != nil {
				job.Err = err
				respCh <- job
				return
			}

			mintsAcc[mintMetaAcc] = &osolana.Metadata{}
		}

		accountPoller.Request(
			mintsAcc,
			nil,
			func() {
				job.Accs["mint_accounts"] = mintsAcc
				respCh <- job
			},
		)
	},
		Name: "TokenMintParseStage",
	}
}

func TokenMintParseMetaStage(accountPoller *accountpoller.AccountPoller, ocli *osolana.SolanaClient) Stager {
	return Stager{Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
		mintsAcc := job.Accs["mint_accounts"]

		for _, val := range mintsAcc {
			switch mAcc := val.(type) {
			case *osolana.MintAccountData:
				metaAcc, err := mAcc.GetMetadataPointer()
				if err != nil {
					job.Err = err
					respCh <- job
					return
				}

				if metaAcc != nil && metaAcc.MetadataAddress != nil {
					if _, ok := mintsAcc[*metaAcc.MetadataAddress]; !ok {
						slog.Debug("found metaAcc diff", "meta acc", *metaAcc.MetadataAddress)
						// TODO what kind of account should we wait for?
						mintsAcc[*metaAcc.MetadataAddress] = &osolana.Metadata{}
					}
				}
			}
		}

		accountPoller.Request(
			mintsAcc,
			nil,
			func() {
				job.Accs["mint_accounts"] = mintsAcc
				respCh <- job
			},
		)
	},
		Name: "TokenMintParseMetaStage",
	}
}
