package models

type QuoteParams struct {
	InputMint      string
	OutputMint     string
	Amount         string
	AutoSlippage   bool
	SlippageBps    uint64 // 1% = 100 bps
	PlatformFeeBps uint64 // 1% = 100 bps
}

type QuoteResponse struct {
	InputMint         string         `json:"inputMint"`
	InAmount          string         `json:"inAmount"`
	OutputMint        string         `json:"outputMint"`
	OutAmount         string         `json:"outAmount"`
	OtherAmountThresh string         `json:"otherAmountThreshold"`
	SwapMode          string         `json:"swapMode"`
	SlippageBps       uint64         `json:"slippageBps"`
	PlatformFee       *PlatformFee   `json:"platformFee"`
	PriceImpactPct    string         `json:"priceImpactPct"`
	RoutePlan         []RouteElement `json:"routePlan"`
	ContextSlot       uint64         `json:"contextSlot"`
	TimeTaken         float64        `json:"timeTaken"`
	SwapUsdValue      string         `json:"swapUsdValue"`
	SimplerRouteUsed  bool           `json:"simplerRouteUsed"`
	MostReliableAmms  *MostReliable  `json:"mostReliableAmmsQuoteReport"`
}

type PlatformFee struct {
	Amount string `json:"amount"`
	FeeBps uint64 `json:"feeBps"`
}

type RouteElement struct {
	SwapInfo *SwapInfo `json:"swapInfo"`
	Percent  uint64    `json:"percent"`
	Bps      uint64    `json:"bps"`
}

type SwapInfo struct {
	AmmKey     string `json:"ammKey"`
	Label      string `json:"label"`
	InputMint  string `json:"inputMint"`
	OutputMint string `json:"outputMint"`
	InAmount   string `json:"inAmount"`
	OutAmount  string `json:"outAmount"`
	FeeAmount  string `json:"feeAmount"`
	FeeMint    string `json:"feeMint"`
}

type MostReliable struct {
	Info map[string]string `json:"info"`
}
