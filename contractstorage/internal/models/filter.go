package models

import "github.com/neversi/solana-hackaton/contractstorage/internal/types"

type FilterPresent struct {
	ID               types.FilterID
	BlockchainSymbol string
	Address          string
}
