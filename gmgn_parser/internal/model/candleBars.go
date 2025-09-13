package model

type KlineData struct {
	Time   string `json:"time"`
	Open   string `json:"open"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Close  string `json:"close"`
	Volume string `json:"volume"`
}

type CandleResponse struct {
	Code int         `json:"code"`
	Data []KlineData `json:"data"`
	Msg  string      `json:"msg"`
}
type CandlesRequest struct {
	Token      string `json:"token"`
	Resolution string `json:"resolution"` // 1m, 5m, 1h, 4h, 1d
	From       string `json:"from"`       // UNIX timestamp
	To         string `json:"to"`         // UNIX timestamp
	Name       string `json:"name"`       // of the token
}
