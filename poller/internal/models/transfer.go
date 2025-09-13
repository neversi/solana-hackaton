package models

import "time"

// TokenTransferEvent represents a token transfer event
type TokenTransferEvent struct {
	Signature string    `json:"signature"`
	Slot      uint64    `json:"slot"`
	Timestamp time.Time `json:"timestamp"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Amount    uint64    `json:"amount"`
	TokenMint string    `json:"token_mint"`
	Decimals  uint8     `json:"decimals"`
}
