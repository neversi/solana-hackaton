package model

type WalletsResponse struct {
	Code int32               `json:"code"`
	Msg  string              `json:"msg"`
	Data WalletsResponseData `json:"data"`
}

type WalletsResponseData struct {
	Rank []WalletsRank `json:"rank"`
}

type ProfitEntry struct {
	Timestamp int64   `json:"timestamp"`
	Profit    float64 `json:"profit"`
}

type TagRank struct {
	SnipeBot      int64 `json:"snipe_bot"`
	Trojan        int64 `json:"trojan"`
	PepeBoost     int64 `json:"pepeboost"`
	BluechipOwner int64 `json:"bluechip_owner"`
	Photon        int64 `json:"photon"`
	SmartDegen    int64 `json:"smart_degen"`
}

type RiskStats struct {
	TokenActive        string  `json:"token_active"`
	TokenHoneypot      string  `json:"token_honeypot"`
	TokenHoneypotRatio float64 `json:"token_honeypot_ratio"`
	NoBuyHold          string  `json:"no_buy_hold"`
	NoBuyHoldRatio     float64 `json:"no_buy_hold_ratio"`
	SellPassBuy        string  `json:"sell_pass_buy"`
	SellPassBuyRatio   float64 `json:"sell_pass_buy_ratio"`
	FastTx             string  `json:"fast_tx"`
	FastTxRatio        float64 `json:"fast_tx_ratio"`
}

type WalletsRank struct {
	WalletAddress  string  `json:"wallet_address"`
	Address        string  `json:"address"`
	RealizedProfit float64 `json:"realized_profit"`
	Buy            int64   `json:"buy"`
	Sell           int64   `json:"sell"`
	LastActive     float64 `json:"last_active"`

	RealizedProfit1d           float32       `json:"realized_profit_1d"`
	RealizedProfit7d           float32       `json:"realized_profit_7d"`
	RealizedProfit30d          float32       `json:"realized_profit_30d"`
	Pnl30d                     float32       `json:"pnl_30d"`
	Pnl7d                      float32       `json:"pnl_7d"`
	Pnl1d                      float32       `json:"pnl_1d"`
	Txs30d                     int64         `json:"txs_30d"`
	Buy30d                     int64         `json:"buy_30d"`
	Sell30d                    int64         `json:"sell_30d"`
	Balance                    float32       `json:"balance"`
	EthBalance                 float32       `json:"eth_balance"`
	SolBalance                 float32       `json:"sol_balance"`
	TrxBalance                 float32       `json:"trx_balance"`
	TwitterUsername            string        `json:"twitter_username"`
	Avatar                     string        `json:"avatar"`
	Ens                        string        `json:"ens"`
	Tag                        string        `json:"tag"`
	Nickname                   string        `json:"nickname"`
	TagRank                    TagRank       `json:"tag_rank"`
	Tags                       []string      `json:"tags"`
	TwitterName                string        `json:"twitter_name"`
	FollowersCount             int64         `json:"followers_count"`
	IsBlueVerified             interface{}   `json:"is_blue_verified"`
	TwitterDescription         string        `json:"twitter_description"`
	Name                       string        `json:"name"`
	AvgHoldTime                float64       `json:"avg_hold_time"`
	RecentBuyTokens            []string      `json:"recent_buy_tokens"`
	Winrate7d                  float64       `json:"winrate_7d"`
	AvgCost7d                  float64       `json:"avg_cost_7d"`
	PnlLtMinusDot5Num7d        int64         `json:"pnl_lt_minus_dot5_num_7d"`
	PnlMinusDot5To0xNum7d      int64         `json:"pnl_minus_dot5_0x_num_7d"`
	PnlLt2xNum7d               int64         `json:"pnl_lt_2x_num_7d"`
	Pnl2xTo5xNum7d             int64         `json:"pnl_2x_5x_num_7d"`
	PnlGt5xNum7d               int64         `json:"pnl_gt_5x_num_7d"`
	PnlLtMinusDot5Num7dRatio   float64       `json:"pnl_lt_minus_dot5_num_7d_ratio"`
	PnlMinusDot5To0xNum7dRatio float64       `json:"pnl_minus_dot5_0x_num_7d_ratio"`
	PnlLt2xNum7dRatio          float64       `json:"pnl_lt_2x_num_7d_ratio"`
	Pnl2xTo5xNum7dRatio        float64       `json:"pnl_2x_5x_num_7d_ratio"`
	PnlGt5xNum7dRatio          float64       `json:"pnl_gt_5x_num_7d_ratio"`
	DailyProfit7d              []ProfitEntry `json:"daily_profit_7d"`
	Risk                       RiskStats     `json:"risk"`
	Txs                        float64       `json:"txs"`
	TokenNum7d                 float64       `json:"token_num_7d"`
	AvgHoldingPeriod7d         float64       `json:"avg_holding_period_7d"`
}
