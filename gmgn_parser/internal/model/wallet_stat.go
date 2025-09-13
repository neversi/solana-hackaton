package model

type WalletStatsRequest struct {
	WalletAddress string `json:"wallet_address"`
	Period        string `json:"period"` // "1d", "7d", "30d", "all"
}

type MetaRequest struct {
	WalletAddress string `json:"wallet_address"`
	Period        string `json:"period"` // "1d", "7d", "30d", "all"
}

type WalletStatsResponse struct {
	Code    int64           `json:"code"`
	Reason  string          `json:"reason"`
	Message string          `json:"message"`
	Data    WalletStatsData `json:"data"`
	Meta    MetaRequest     `json:"meta"`
}

type WalletStatsData struct {
	Buy                 int64              `json:"buy"`
	Buy1d               int64              `json:"buy_1d"`
	Buy7d               int64              `json:"buy_7d"`
	Buy30d              int64              `json:"buy_30d"`
	Sell                int64              `json:"sell"`
	Sell1d              int64              `json:"sell_1d"`
	Sell7d              int64              `json:"sell_7d"`
	Sell30d             int64              `json:"sell_30d"`
	PNL                 float64            `json:"pnl"`
	PNL1d               float64            `json:"pnl_1d"`
	PNL7d               float64            `json:"pnl_7d"`
	PNL30d              float64            `json:"pnl_30d"`
	AllPNL              float64            `json:"all_pnl"`
	RealizedProfit      float64            `json:"realized_profit"`
	RealizedProfit1d    float64            `json:"realized_profit_1d"`
	RealizedProfit7d    float64            `json:"realized_profit_7d"`
	RealizedProfit30d   float64            `json:"realized_profit_30d"`
	UnrealizedProfit    float64            `json:"unrealized_profit"`
	UnrealizedPNL       float64            `json:"unrealized_pnl"`
	TotalProfit         float64            `json:"total_profit"`
	TotalProfitPNL      float64            `json:"total_profit_pnl"`
	Balance             string             `json:"balance"`
	ETHBalance          string             `json:"eth_balance"`
	SOLBalance          string             `json:"sol_balance"`
	TRXBalance          string             `json:"trx_balance"`
	BNBBalance          string             `json:"bnb_balance"`
	TotalValue          float64            `json:"total_value"`
	Winrate             float64            `json:"winrate"`
	TokenSoldAvgProfit  float64            `json:"token_sold_avg_profit"`
	HistoryBoughtCost   float64            `json:"history_bought_cost"`
	TokenAvgCost        float64            `json:"token_avg_cost"`
	TokenNum            int64              `json:"token_num"`
	ProfitNum           int64              `json:"profit_num"`
	PNLLtMinusDot5Num   int64              `json:"pnl_lt_minus_dot5_num"`
	PNLMinusDot50xNum   int64              `json:"pnl_minus_dot5_0x_num"`
	PNLLt2xNum          int64              `json:"pnl_lt_2x_num"`
	PNL2x5xNum          int64              `json:"pnl_2x_5x_num"`
	PNLGt5xNum          int64              `json:"pnl_gt_5x_num"`
	GasCost             float64            `json:"gas_cost"`
	Bind                bool               `json:"bind"`
	Avatar              string             `json:"avatar"`
	Name                string             `json:"name"`
	ENS                 string             `json:"ens"`
	Tags                []string           `json:"tags"`
	TagRank             WalletStatsTagRank `json:"tag_rank"`
	TwitterName         string             `json:"twitter_name"`
	TwitterUsername     string             `json:"twitter_username"`
	TwitterBind         bool               `json:"twitter_bind"`
	TwitterFansNum      int64              `json:"twitter_fans_num"`
	FollowersCount      int64              `json:"followers_count"`
	IsContract          bool               `json:"is_contract"`
	LastActiveTimestamp int64              `json:"last_active_timestamp"`
	Risk                Risk               `json:"risk"`
	AvgHoldingPeriod    float64            `json:"avg_holding_peroid"`
	UpdatedAt           int64              `json:"updated_at"`
	RefreshRequestedAt  *int64             `json:"refresh_requested_at"`
	FollowCount         int64              `json:"follow_count"`
	RemarkCount         int64              `json:"remark_count"`
	TotalVolume         float64            `json:"total_volume"`
}

type WalletStatsTagRank struct {
	BluechipOwner int64 `json:"bluechip_owner"`
}

type Risk struct {
	TokenActive        int64   `json:"token_active"`
	TokenHoneypot      int64   `json:"token_honeypot"`
	TokenHoneypotRatio float64 `json:"token_honeypot_ratio"`
	NoBuyHold          int64   `json:"no_buy_hold"`
	NoBuyHoldRatio     float64 `json:"no_buy_hold_ratio"`
	SellPassBuy        int64   `json:"sell_pass_buy"`
	SellPassBuyRatio   float64 `json:"sell_pass_buy_ratio"`
	FastTx             int64   `json:"fast_tx"`
	FastTxRatio        float64 `json:"fast_tx_ratio"`
}
