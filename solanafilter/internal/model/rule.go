package model

import (
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"google.golang.org/genproto/googleapis/type/money"
)

type Rule struct {
	MinAmount *money.Money
	MaxAmount *money.Money
}

type RuleRequest struct {
	FilterID         types.FilterID
	UserID           types.UserID
	BlockchainSymbol string
	Address          string
	FilterType       types.FilterType
	MinAmount        *money.Money
	MaxAmount        *money.Money
}
