package model

import (
	"math/big"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"google.golang.org/genproto/googleapis/type/money"
)

type TokenTransferInternal struct {
	Symbol   string
	Amount   *big.Int
	Decimals uint8
	From     solana.PublicKey
	To       solana.PublicKey
	Mint     solana.PublicKey
}

type TokenTransfer struct {
	Symbol    string
	Amount    *big.Int
	AmountUSD *money.Money
	Decimals  uint8
	From      string
	To        string
	Mint      string
}

type TokenTransfers struct {
	Filters   []Filters
	UserID    types.UserID
	TxHash    string
	Transfers []TokenTransfer
}

type Filters struct {
	FilterID   types.FilterID
	FilterType types.FilterType
	FilterName string
}
