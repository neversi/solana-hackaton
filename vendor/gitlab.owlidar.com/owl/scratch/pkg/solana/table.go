package solana

import (
	"context"
	"strings"
	"time"

	"github.com/gagliardetto/solana-go"
	lookup "github.com/gagliardetto/solana-go/programs/address-lookup-table"
	"github.com/gagliardetto/solana-go/rpc"
)

type AddressLookup struct {
	lookup.AddressLookupTableState
}

func (al *AddressLookup) Name() string {
	return "address_lookup"
}

func (al *AddressLookup) Unpack(src []byte) error {
	tableContent, err := lookup.DecodeAddressLookupTableState(src)
	if err != nil {
		return err
	}

	al.AddressLookupTableState = *tableContent

	return nil
}

func (sc *SolanaClient) ProcessTransactionWithAddressLookups(ctx context.Context, tx *solana.Transaction) error {
	if !tx.Message.IsVersioned() {
		return nil
	}
	tblKeys := tx.Message.GetAddressTableLookups().GetTableIDs()
	if len(tblKeys) == 0 {
		return nil
	}
	numLookups := tx.Message.GetAddressTableLookups().NumLookups()
	if numLookups == 0 {
		return nil
	}
	resolutions := make(map[solana.PublicKey]solana.PublicKeySlice)
	toParse := map[solana.PublicKey][]Unpacker{}
	for _, key := range tblKeys {
		toParse[key] = append(toParse[key], &AddressLookup{})
	}
retry:
	err := sc.GetMultipleAccountsData(ctx, toParse, &rpc.GetMultipleAccountsOpts{
		Encoding:   solana.EncodingBase64,
		Commitment: rpc.CommitmentConfirmed,
	})
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return err
	}

	for addr, tables := range toParse {
		for _, table := range tables {
			resolutions[addr] = table.(*AddressLookup).Addresses
		}
	}

	err = tx.Message.SetAddressTables(resolutions)
	if err != nil {
		return err
	}

	err = tx.Message.ResolveLookups()
	if err != nil {
		return err
	}

	return nil
}
