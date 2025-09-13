package model

type DailyProfitRequest struct {
	WalletAddress string `json:"wallet_address"`
	Period        string `json:"period"` // "1d", "7d", "30d", "all"
}
type DailyProfitResponse struct {
	Code    int32              `json:"code"`
	Reason  string             `json:"reason"`
	Message string             `json:"message"`
	Data    []DailyProfitData  `json:"data"`
	Meta    DailyProfitRequest `json:"meta"` // Metadata about the request
}
type DailyProfitData struct {
	Timestamp int64   `json:"timestamp"`
	Profit    float64 `json:"profit"`
}
