package models

import "github.com/neversi/solana-hackaton/common/blockchain"

type Token struct {
	Name     string
	Symbol   string
	Decimals uint8
	ImageURL string
}

type TokenRequest struct {
	Address    string
	Blockchain blockchain.BlockchainSymbol
}
