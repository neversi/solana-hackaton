package model

type TokenStatsRequest struct {
	TokenAddress string `json:"token_address"`
}

type TokenStatsResponse struct {
	Code    int64          `json:"code"`
	Reason  string         `json:"reason"`
	Message string         `json:"message"`
	Data    TokenStatsData `json:"data"`
}

type TokenStatsData struct {
	HolderCount                   int64  `json:"holder_count"`
	BluechipOwnerCount            int64  `json:"bluechip_owner_count"`
	BluechipOwnerPercentage       string `json:"bluechip_owner_percentage"`
	SignalCount                   int64  `json:"signal_count"`
	DegenCallCount                int64  `json:"degen_call_count"`
	TopRatTraderPercentage        string `json:"top_rat_trader_percentage"`
	TopBundlerTraderPercentage    string `json:"top_bundler_trader_percentage"`
	TopEntrapmentTraderPercentage string `json:"top_entrapment_trader_percentage"`
	TopBotDegenPercentage         string `json:"top_bot_degen_percentage"`
	CreatorCreatedCount           int64  `json:"creator_created_count"`
}
