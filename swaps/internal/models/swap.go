package models

type SwapRequest struct {
	UserPublicKey    string           `json:"userPublicKey"`
	FeeAccount       string           `json:"feeAccount"`
	QuoteSwapRequest QuoteSwapRequest `json:"quoteResponse"`
}

type QuoteSwapRequest struct {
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
}

func NewSwapRequest(quoteResponse *QuoteResponse) *SwapRequest {
	return &SwapRequest{
		QuoteSwapRequest: QuoteSwapRequest{
			InputMint:         quoteResponse.InputMint,
			InAmount:          quoteResponse.InAmount,
			OutputMint:        quoteResponse.OutputMint,
			OutAmount:         quoteResponse.OutAmount,
			OtherAmountThresh: quoteResponse.OtherAmountThresh,
			SwapMode:          quoteResponse.SwapMode,
			SlippageBps:       quoteResponse.SlippageBps,
			PlatformFee:       quoteResponse.PlatformFee,
			PriceImpactPct:    quoteResponse.PriceImpactPct,
			RoutePlan:         quoteResponse.RoutePlan,
		},
	}
}

type SwapResponse struct {
	SwapTransaction           string              `json:"swapTransaction"`
	LastValidBlockHeight      uint64              `json:"lastValidBlockHeight"`
	PrioritizationFeeLamports uint64              `json:"prioritizationFeeLamports"`
	ComputeUnitLimit          uint64              `json:"computeUnitLimit"`
	PrioritizationType        *PrioritizationType `json:"prioritizationType"`
	SimulationSlot            *uint64             `json:"simulationSlot"` // nullable
}

type PrioritizationType struct {
	ComputeBudget *ComputeBudget `json:"computeBudget"`
}

type ComputeBudget struct {
	MicroLamports          uint64 `json:"microLamports"`
	EstimatedMicroLamports uint64 `json:"estimatedMicroLamports"`
}

type SwapResult struct {
	Signature      string  `json:"signature"`
	USDValue       float64 `json:"usdValue,omitempty"`
	ReceivedAmount int64   `json:"receivedAmount,omitempty"`
}
