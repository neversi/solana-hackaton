package model

type WalletActivityRequest struct {
	WalletAddress string `json:"wallet_address"`
}

type WalletActivityResponse struct {
	Code    int32              `json:"code"`
	Reason  string             `json:"reason"`
	Message string             `json:"message"`
	Data    WalletActivityData `json:"data"`
}

type WalletActivityData struct {
	Activities []ActivityItem `json:"activities"`
	Next       string         `json:"next"`
}

type ActivityItem struct {
	Wallet        string            `json:"wallet"`
	Chain         string            `json:"chain"`
	TxHash        string            `json:"tx_hash"`
	Timestamp     int64             `json:"timestamp"`
	EventType     string            `json:"event_type"`
	Token         ActivityTokenInfo `json:"token"`
	TokenAmount   string            `json:"token_amount"`
	QuoteAmount   string            `json:"quote_amount"`
	CostUSD       string            `json:"cost_usd"`
	BuyCostUSD    string            `json:"buy_cost_usd"`
	PriceUSD      string            `json:"price_usd"`
	Price         string            `json:"price"`
	IsOpenOrClose int32             `json:"is_open_or_close"`
	QuoteToken    QuoteToken        `json:"quote_token"`
	QuoteAddress  string            `json:"quote_address"`
	FromAddress   string            `json:"from_address"`
	ToAddress     string            `json:"to_address"`
	GasNative     string            `json:"gas_native"`
	GasUSD        string            `json:"gas_usd"`
}

type ActivityTokenInfo struct {
	Address     string `json:"address"`
	Symbol      string `json:"symbol"`
	Logo        string `json:"logo"`
	TotalSupply string `json:"total_supply"`
}

type QuoteToken struct {
	TokenAddress string `json:"token_address"`
	Name         string `json:"name"`
	Symbol       string `json:"symbol"`
	Decimals     int32  `json:"decimals"`
	Logo         string `json:"logo"`
}
