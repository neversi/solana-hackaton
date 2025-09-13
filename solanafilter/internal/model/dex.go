package model

import (
	"math/big"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"google.golang.org/genproto/googleapis/type/money"
)

type SwapType uint8

const (
	Begin SwapType = iota + 1
	Intermediate
	Added
	Last
)

type Swap struct {
	DexTypes     []SwapType
	DexAddresses solana.PublicKeySlice
	DexAddress   string
	UserAddress  string

	AmountIn     *big.Int
	DecimalsIn   uint8
	AmountInUSD  *money.Money
	AmountOut    *big.Int
	DecimalsOut  uint8
	AmountOutUSD *money.Money

	TokenIn  string
	TokenOut string

	SymbolIn  string
	SymbolOut string
}

type Swaps struct {
	Filters   []Filters
	UserID    types.UserID
	Swaps     []Swap
	Transfers []TokenTransfer
	TxHash    string
}
