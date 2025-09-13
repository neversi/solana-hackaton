package model

type Trader struct {
	Address              string   `json:"address"`
	AccountAddress       string   `json:"account_address"`
	AddrType             int      `json:"addr_type"`
	AmountCur            float64  `json:"amount_cur"`
	USDValue             float64  `json:"usd_value"`
	CostCur              float64  `json:"cost_cur"`
	SellAmountCur        float64  `json:"sell_amount_cur"`
	SellAmountPercentage float64  `json:"sell_amount_percentage"`
	SellVolumeCur        float64  `json:"sell_volume_cur"`
	BuyVolumeCur         float64  `json:"buy_volume_cur"`
	BuyAmountCur         float64  `json:"buy_amount_cur"`
	NetflowUSD           float64  `json:"netflow_usd"`
	NetflowAmount        float64  `json:"netflow_amount"` // Assuming float64 based on other amounts, though example shows integer
	BuyTxCountCur        int      `json:"buy_tx_count_cur"`
	SellTxCountCur       int      `json:"sell_tx_count_cur"`
	WalletTagV2          string   `json:"wallet_tag_v2"`
	NativeBalance        string   `json:"native_balance"` // String because it's quoted in example
	Balance              float64  `json:"balance"`
	Profit               float64  `json:"profit"`
	RealizedProfit       float64  `json:"realized_profit"`
	ProfitChange         float64  `json:"profit_change"`
	AmountPercentage     float64  `json:"amount_percentage"`
	UnrealizedProfit     float64  `json:"unrealized_profit"`
	UnrealizedPNL        *float64 `json:"unrealized_pnl"` // Pointer to handle null
	AvgCost              float64  `json:"avg_cost"`
	AvgSold              float64  `json:"avg_sold"`
	AccuAmount           float64  `json:"accu_amount"`
	AccuCost             float64  `json:"accu_cost"`
	Cost                 float64  `json:"cost"`
	TotalCost            float64  `json:"total_cost"`
	TransferIn           bool     `json:"transfer_in"`
	IsNew                bool     `json:"is_new"`
	IsSuspicious         bool     `json:"is_suspicious"`
	StartHoldingAt       int64    `json:"start_holding_at"`      // Assuming timestamp, int64
	EndHoldingAt         int64    `json:"end_holding_at"`        // Assuming timestamp, int64
	LastActiveTimestamp  int64    `json:"last_active_timestamp"` // Assuming timestamp, int64
	NativeTransfer       struct {
		Name        *string `json:"name"` // Pointer to handle null
		FromAddress string  `json:"from_address"`
		Timestamp   int64   `json:"timestamp"` // Assuming timestamp, int64
	} `json:"native_transfer"`
	Tags            []string `json:"tags"`
	MakerTokenTags  []string `json:"maker_token_tags"`
	Name            *string  `json:"name"`             // Pointer to handle null
	Avatar          *string  `json:"avatar"`           // Pointer to handle null
	TwitterUsername *string  `json:"twitter_username"` // Pointer to handle null
	TwitterName     *string  `json:"twitter_name"`     // Pointer to handle null
	CreatedAt       int64    `json:"created_at"`       // Assuming timestamp, int64
}

type TradersResponse struct {
	Code    int    `json:"code"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
	Data    struct {
		List []Trader `json:"list"`
	} `json:"data"`
}
