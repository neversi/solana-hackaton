package model

type HotWalletsRequest struct {
	WalletAddress string `json:"wallet_address"`
}
type HotWalletsResponse struct {
	Data    []HotWalletsData     `json:"data"`
}

type HotWalletsData struct {
  WalletAddress   string  `json:"walletAddress"`
  WalletName      string  `json:"walletName"`
  HoldTokensCount int32   `json:"holdTokensCount"`
  HoldTokensSum   float64 `json:"holdTokensSum"`
  TotalSwap       int32   `json:"totalSwap"` //buy + sell
  Pnl             float64 `json:"pnl"`
}