package shard

import (
	"context"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/accountpoller"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

func WithLookupStages(stages Stages, accountPoller *accountpoller.AccountPoller) Stages {
	return append([]Stager{
		LookupTableParseStage(accountPoller),
		LookupTableApplyStage(),
		LookupTableFixStage(accountPoller),
		LookupTableReapplyStage(),
		flatTxStage(),
	}, stages...)
}

func LookupTableParseStage(accountPoller *accountpoller.AccountPoller) Stager {
	return Stager{
		Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
			if !job.Tx.Transaction.Message.IsVersioned() {
				respCh <- job
				return
			}
			tblKeys := job.Tx.Transaction.Message.GetAddressTableLookups().GetTableIDs()
			if len(tblKeys) == 0 {
				respCh <- job
				return
			}
			numLookups := job.Tx.Transaction.Message.GetAddressTableLookups().NumLookups()
			if numLookups == 0 {
				respCh <- job
				return
			}
			toParse := map[solana.PublicKey]osolana.Unpacker{}
			for _, key := range tblKeys {
				toParse[key] = &osolana.AddressLookup{}
			}

			accountPoller.Request(
				toParse,
				nil,
				func() {
					job.Accs["lookup_tables"] = toParse
					respCh <- job
				},
			)

		},
		Name: "LookupTableParseStage",
	}
}

func LookupTableApplyStage() Stager {
	return Stager{
		Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
			defer func() {
				respCh <- job
			}()
			resolutions := make(map[solana.PublicKey]solana.PublicKeySlice)
			for addr, table := range job.Accs["lookup_tables"] {
				resolutions[addr] = table.(*osolana.AddressLookup).Addresses
			}

			if err := job.Tx.Transaction.Message.SetAddressTables(resolutions); err != nil {
				return
			}

			if err := job.Tx.Transaction.Message.ResolveLookups(); err != nil {
				return
			}

			job.Skip["lookup_table_reapply"] = struct{}{}
			job.Skip["lookup_table_fix"] = struct{}{}
		},
		Name: "LookupTableApplyStage",
	}
}

func LookupTableFixStage(accountPoller *accountpoller.AccountPoller) Stager {
	return Stager{
		Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
			if _, ok := job.Skip["lookup_table_fix"]; ok {
				respCh <- job
				return
			}

			lookupTables := job.Accs["lookup_tables"]
			accountPoller.Request(
				map[solana.PublicKey]osolana.Unpacker{},
				lookupTables,
				func() {
					job.Accs["lookup_tables"] = lookupTables
					respCh <- job
				},
			)
		},
		Name: "LookupTableFixStage",
	}
}

func LookupTableReapplyStage() Stager {
	return Stager{Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
		defer func() {
			respCh <- job
		}()
		if _, ok := job.Skip["lookup_table_reapply"]; ok {
			return
		}

		resolutions := make(map[solana.PublicKey]solana.PublicKeySlice)
		for addr, table := range job.Accs["lookup_tables"] {
			resolutions[addr] = table.(*osolana.AddressLookup).Addresses
		}

		lookups := job.Tx.Transaction.Message.GetAddressTables()
		for key := range lookups {
			delete(lookups, key)
		}

		for key, val := range resolutions {
			lookups[key] = val
		}

		if err := job.Tx.Transaction.Message.ResolveLookups(); err != nil {
			job.Err = err
			return
		}
	},
		Name: "LookupTableReapplyStage",
	}
}

func flatTxStage() Stager {
	return Stager{
		Stage: func(_ context.Context, job *Job, sendCh chan<- *Job) {
			job.Tx.FlatInstructions()
			sendCh <- job
		},
		Name: "flatTxStage",
	}
}
