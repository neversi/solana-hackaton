package model

type WalletHoldingsRequest struct {
	OrderBy       string `json:"order_by"`  // realized_profit, unrealized_profit, total_profit, usd_value, history_bought_cost, history_sold_income
	Direction     string `json:"direction"` // asc, desc
	WalletAddress string `json:"wallet_address"`
}

type WalletHoldingsResponse struct {
	Code    int32                      `json:"code"`
	Reason  string                     `json:"reason"`
	Message string                     `json:"message"`
	Data    WalletHoldingsResponseData `json:"data"`
}

type WalletHoldingsResponseData struct {
	Holdings []WalletHolding `json:"holdings"`
	Next     string          `json:"next"`
}

type TokenInfo struct {
	Address       string `json:"address"`
	TokenAddress  string `json:"token_address"`
	Symbol        string `json:"symbol"`
	Name          string `json:"name"`
	Decimals      int32  `json:"decimals"`
	Logo          string `json:"logo"`
	PriceChange6h string `json:"price_change_6h"`
	IsShowAlert   bool   `json:"is_show_alert"`
	IsHoneypot    bool   `json:"is_honeypot"`
}

type WalletHolding struct {
	Token               TokenInfo `json:"token"`
	Balance             string    `json:"balance"`
	UsdValue            string    `json:"usd_value"`
	RealizedProfit30d   string    `json:"realized_profit_30d"`
	RealizedProfit      string    `json:"realized_profit"`
	RealizedPnl         string    `json:"realized_pnl"`
	RealizedPnl30d      string    `json:"realized_pnl_30d"`
	UnrealizedProfit    string    `json:"unrealized_profit"`
	UnrealizedPnl       string    `json:"unrealized_pnl"`
	TotalProfit         string    `json:"total_profit"`
	TotalProfitPnl      string    `json:"total_profit_pnl"`
	AvgCost             string    `json:"avg_cost"`
	AvgSold             string    `json:"avg_sold"`
	Buy30d              int32     `json:"buy_30d"`
	Sell30d             int32     `json:"sell_30d"`
	Sells               int32     `json:"sells"`
	Price               string    `json:"price"`
	Cost                string    `json:"cost"`
	PositionPercent     string    `json:"position_percent"`
	LastActiveTimestamp int64     `json:"last_active_timestamp"`
	HistorySoldIncome   string    `json:"history_sold_income"`
	HistoryBoughtCost   string    `json:"history_bought_cost"`
	StartHoldingAt      int64     `json:"start_holding_at"`
	EndHoldingAt        int64     `json:"end_holding_at"`
	Liquidity           string    `json:"liquidity"`
	TotalSupply         string    `json:"total_supply"`
	WalletTokenTags     []string  `json:"wallet_token_tags"`
	LastBlock           int64     `json:"last_block"`
}
