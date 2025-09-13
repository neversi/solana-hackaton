package model

type SwapsResponse struct {
	Code int32  `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Rank []SwapsRank `json:"rank"`
	} `json:"data"`
}

type SwapsRequest struct {
	period     string
	orderby    string
	direction  string
	platforms  []string
	filter     []string
	add_filers SwapOtherFilters
}

type SwapOtherFilters struct {
	created_range      Age
	liquidity_range    Range
	marketcap_range    Range
	holders_range      Range
	swap_range         Range
	volume_range       Range
	insider_rate_range Range
}

type Age struct {
	min string
	max string
}

type Range struct {
	min float64
	max float64
}

type SwapsRank struct {
	Symbol                 string      `json:"symbol"`
	Address                string      `json:"address"`
	Liquidity              float64     `json:"liquidity"`
	MarketCap              float64     `json:"market_cap"`
	HolderCount            int64       `json:"holder_count"`
	LaunchpadStatus        int64       `json:"launchpad_status"`
	BurnRatio              interface{} `json:"burn_ratio"`
	BurnStatus             string      `json:"burn_status"`
	RenouncedMint          int64       `json:"renounced_mint"`
	RenouncedFreezeAccount int64       `json:"renounced_freeze_account"`
	Top10HolderRate        float64     `json:"top_10_holder_rate"`

	Id                       int64       `json:"id"`
	Chain                    string      `json:"chain"`
	Logo                     string      `json:"logo"`
	Price                    float64     `json:"price"`
	PriceChangePercent       float64     `json:"price_change_percent"`
	Swaps                    int64       `json:"swaps"`
	Volume                   float64     `json:"volume"`
	HotLevel                 int64       `json:"hot_level"`
	PoolCreationTimestamp    int64       `json:"pool_creation_timestamp"`
	PoolType                 int64       `json:"pool_type"`
	PoolTypeStr              string      `json:"pool_type_str"`
	TwitterUsername          string      `json:"twitter_username"`
	Website                  string      `json:"website"`
	Telegram                 string      `json:"telegram"`
	TotalSupply              interface{} `json:"total_supply"`
	OpenTimestamp            int64       `json:"open_timestamp"`
	PriceChangePercent1m     float64     `json:"price_change_percent1m"`
	PriceChangePercent5m     float64     `json:"price_change_percent5m"`
	PriceChangePercent1h     float64     `json:"price_change_percent1h"`
	Buys                     int64       `json:"buys"`
	Sells                    int64       `json:"sells"`
	InitialLiquidity         float64     `json:"initial_liquidity"`
	IsShowAlert              bool        `json:"is_show_alert"`
	Launchpad                string      `json:"launchpad"`
	DevTokenBurnAmount       interface{} `json:"dev_token_burn_amount"`
	DevTokenBurnRatio        *float64    `json:"dev_token_burn_ratio"`
	DexscrAd                 int64       `json:"dexscr_ad"`
	DexscrUpdateLink         int64       `json:"dexscr_update_link"`
	CTOFlag                  int64       `json:"cto_flag"`
	TwitterChangeFlag        int64       `json:"twitter_change_flag"`
	TwitterRenameCount       int64       `json:"twitter_rename_count"`
	CreatorTokenStatus       string      `json:"creator_token_status"`
	CreatorClose             bool        `json:"creator_close"`
	Creator                  string      `json:"creator"`
	RatTraderAmountRate      float64     `json:"rat_trader_amount_rate"`
	CreatorCreatedInnerCount int64       `json:"creator_created_inner_count"`
	CreatorCreatedOpenCount  int64       `json:"creator_created_open_count"`
	CreatorCreatedOpenRatio  interface{} `json:"creator_created_open_ratio"`
	BluechipOwnerPercentage  float64     `json:"bluechip_owner_percentage"`
	RugRatio                 float64     `json:"rug_ratio"`
	SniperCount              int64       `json:"sniper_count"`
	SmartDegenCount          int64       `json:"smart_degen_count"`
	RenownedCount            int64       `json:"renowned_count"`
	IsWashTrading            bool        `json:"is_wash_trading"`
}
