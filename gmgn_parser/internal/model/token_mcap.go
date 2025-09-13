package model

type TokenMcapRequest struct {
	TokenAddress string `json:"token_address"`
	Resolution   string `json:"resolution"`
	Limit        int32  `json:"limit"`
}

type TokenMcapResponse struct {
	Code         int64         `json:"code"`
	Reason       string        `json:"reason"`
	Message      string        `json:"message"`
	Data         TokenMcapData `json:"data"`
	TokenAddress string        `json:"token_address"`
}

type TokenMcapData struct {
	List []TokenMcapCandle `json:"list"`
}

type TokenMcapCandle struct {
	Time   int64  `json:"time"`
	Open   string `json:"open"`
	Close  string `json:"close"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Volume string `json:"volume"`
	Source string `json:"source"`
	Amount string `json:"amount"`
}
