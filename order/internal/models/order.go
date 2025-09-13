package models

import (
	"time"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending OrderStatus = "PENDING"
	OrderStatusOpened  OrderStatus = "OPENED"
	OrderStatusClosed  OrderStatus = "CLOSED"
	OrderStatusFailed  OrderStatus = "FAILED"
)

type Order struct {
	ID              int       `json:"id" db:"id"`
	TraderAccount   string    `json:"trader_account" db:"trader_account"`
	TokenAddress    string    `json:"token_address" db:"token_address"`
	BuyAmount       int64     `json:"buy_amount" db:"buy_amount"`
	BuyAmountInUSD  float64   `json:"buy_amount_in_usd" db:"buy_amount_in_usd"`
	SellAmount      int64     `json:"sell_amount" db:"sell_amount"`
	SellAmountInUSD float64   `json:"sell_amount_in_usd" db:"sell_amount_in_usd"`
	Decimals        int64     `json:"decimals" db:"decimals"`
	Status          string    `json:"status" db:"status"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type OrderStat struct {
	ID              int     `json:"id" db:"id"`
	TokenAddress    string  `json:"token_address" db:"token_address"`
	BuyAmount       int64   `json:"buy_amount" db:"buy_amount"`
	BuyAmountInUSD  float64 `json:"buy_amount_in_usd" db:"buy_amount_in_usd"`
	SellAmount      int64   `json:"sell_amount" db:"sell_amount"`
	SellAmountInUSD float64 `json:"sell_amount_in_usd" db:"sell_amount_in_usd"`
	PnL             float64 `json:"pnl" db:"pnl"`
	PnLInUSD        float64 `json:"pnl_in_usd" db:"pnl_in_usd"`
}

type Price struct {
	USD      float64
	Decimals int
}
