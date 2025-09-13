package models

import "math/big"

type Price struct {
	Blockchain string
	Pool       string
	Token0     string
	Token1     string
	Price      *big.Float
	UpdatedAt  uint64 // could be slot on solana, or block on ethereum
}
