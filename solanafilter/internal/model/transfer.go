package model

import (
	"math/big"

	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"google.golang.org/genproto/googleapis/type/money"
)

type Transfer struct {
	Filters   []Filters
	UserID    types.UserID
	Amount    *big.Int
	AmountUSD *money.Money
	Decimals  uint8
	From      string
	To        string
	TxHash    string
}
