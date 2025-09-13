package model

type HoldersResponse struct {
	Code int32
	Msg  string
	Data struct {
		List []HoldersResponseData `json:"list"`
	} `json:"data"`
}

type HoldersResponseData struct {
	Address              string
	AccountAddress       string
	AddrType             int32
	AmountCur            float64
	UsdValue             float64
	CostCur              float64
	SellAmountCur        float64
	SellAmountPercentage int32
	SellVolumeCur        float64
	BuyVolumeCur         float64
	BuyAmountCur         float64
	NetflowUsd           int32
	NetflowAmount        float64
	BuyTxCountCur        float64
	SellTxCountCur       float64
	WalletTagV2          string
	ActiveBetween        string
}
