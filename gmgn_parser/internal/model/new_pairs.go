package model

type NewPairsResponse struct {
	Code int32  `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Pairs []Pair `json:"pairs"`
	} `json:"data"`
}

type Pair struct {
	ID                  int64         `json:"id"`
	Address             string        `json:"address"`
	BaseAddress         string        `json:"base_address"`
	QuoteAddress        string        `json:"quote_address"`
	QuoteReserve        interface{}   `json:"quote_reserve"`
	InitialLiquidity    interface{}   `json:"initial_liquidity"`
	InitialQuoteReserve interface{}   `json:"initial_quote_reserve"`
	PoolType            int64         `json:"pool_type"`
	PoolTypeStr         string        `json:"pool_type_str"`
	QuoteSymbol         string        `json:"quote_symbol"`
	BaseTokenInfo       BaseTokenInfo `json:"base_token_info"`
	OpenTimestamp       int64         `json:"open_timestamp"`
	BotDegenCount       interface{}   `json:"bot_degen_count"`
}

type BaseTokenInfo struct {
	Symbol                   string      `json:"symbol"`
	Name                     string      `json:"name"`
	Logo                     string      `json:"logo"`
	TotalSupply              int64       `json:"total_supply"`
	Price                    interface{} `json:"price"`
	HolderCount              int64       `json:"holder_count"`
	PriceChangePercent1m     interface{} `json:"price_change_percent1m"`
	PriceChangePercent5m     interface{} `json:"price_change_percent5m"`
	PriceChangePercent1h     interface{} `json:"price_change_percent1h"`
	BurnRatio                interface{} `json:"burn_ratio"`
	BurnStatus               interface{} `json:"burn_status"`
	IsShowAlert              bool        `json:"is_show_alert"`
	HotLevel                 int64       `json:"hot_level"`
	Liquidity                interface{} `json:"liquidity"`
	Top10HolderRate          interface{} `json:"top_10_holder_rate"`
	RenouncedMint            int64       `json:"renounced_mint"`
	RenouncedFreezeAccount   int64       `json:"renounced_freeze_account"`
	DevTokenBurnAmount       interface{} `json:"dev_token_burn_amount"`
	DevTokenBurnRatio        interface{} `json:"dev_token_burn_ratio"`
	TwitterRenameCount       int64       `json:"twitter_rename_count"`
	RugRatio                 interface{} `json:"rug_ratio"`
	SniperCount              int64       `json:"sniper_count"`
	SmartDegenCount          int64       `json:"smart_degen_count"`
	RenownedCount            int64       `json:"renowned_count"`
	MarketCap                interface{} `json:"market_cap"`
	IsWashTrading            bool        `json:"is_wash_trading"`
	Creator                  string      `json:"creator"`
	CreatorCreatedInnerCount int64       `json:"creator_created_inner_count"`
	CreatorCreatedOpenCount  int64       `json:"creator_created_open_count"`
	CreatorCreatedOpenRatio  interface{} `json:"creator_created_open_ratio"`
	CreatorBalanceRate       interface{} `json:"creator_balance_rate"`
	CreatorTokenStatus       string      `json:"creator_token_status"`
	RatTraderAmountRate      interface{} `json:"rat_trader_amount_rate"`
	BundlerTraderAmountRate  interface{} `json:"bundler_trader_amount_rate"`
	BluechipOwnerPercentage  interface{} `json:"bluechip_owner_percentage"`
	Volume                   interface{} `json:"volume"`
	Swaps                    int64       `json:"swaps"`
	Buys                     int64       `json:"buys"`
	Sells                    int64       `json:"sells"`
	SocialLinks              SocialLinks `json:"social_links"`
	BuyTax                   interface{} `json:"buy_tax"`
	SellTax                  interface{} `json:"sell_tax"`
	IsHoneypot               *bool       `json:"is_honeypot"`
	Renounced                *bool       `json:"renounced"`
	DexscrAd                 int64       `json:"dexscr_ad"`
	DexscrUpdateLink         int64       `json:"dexscr_update_link"`
	CtoFlag                  int64       `json:"cto_flag"`
	TwitterChangeFlag        int64       `json:"twitter_change_flag"`
	Address                  string      `json:"address"`
}

type SocialLinks struct {
	TwitterUsername interface{} `json:"twitter_username"`
	Website         interface{} `json:"website"`
	Telegram        interface{} `json:"telegram"`
}
