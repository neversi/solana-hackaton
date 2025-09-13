package models

type SOLTokenPriceResponse struct {
	TokenAddress              string      `json:"tokenAddress,omitempty"`
	PairAddress               string      `json:"pairAddress,omitempty"`
	ExchangeName              string      `json:"exchangeName,omitempty"`
	ExchangeAddress           string      `json:"exchangeAddress,omitempty"`
	NativePrice               NativePrice `json:"nativePrice,omitempty"`
	UsdPrice                  float64     `json:"usdPrice,omitempty"`
	UsdPrice24H               float64     `json:"usdPrice24h,omitempty"`
	UsdPrice24HrUsdChange     float64     `json:"usdPrice24hrUsdChange,omitempty"`
	UsdPrice24HrPercentChange float64     `json:"usdPrice24hrPercentChange,omitempty"`
	Logo                      string      `json:"logo,omitempty"`
	Name                      string      `json:"name,omitempty"`
	Symbol                    string      `json:"symbol,omitempty"`
}

type ERCTokenPriceResponse struct {
	TokenName                 string  `json:"tokenName,omitempty"`
	TokenSymbol               string  `json:"tokenSymbol,omitempty"`
	TokenLogo                 string  `json:"tokenLogo,omitempty"`
	TokenDecimals             string  `json:"tokenDecimals,omitempty"`
	UsdPrice                  float64 `json:"usdPrice,omitempty"`
	UsdPriceFormatted         string  `json:"usdPriceFormatted,omitempty"`
	ExchangeName              string  `json:"exchangeName,omitempty"`
	ExchangeAddress           string  `json:"exchangeAddress,omitempty"`
	TokenAddress              string  `json:"tokenAddress,omitempty"`
	PriceLastChangedAtBlock   string  `json:"priceLastChangedAtBlock,omitempty"`
	BlockTimestamp            string  `json:"blockTimestamp,omitempty"`
	PossibleSpam              bool    `json:"possibleSpam,omitempty"`
	VerifiedContract          bool    `json:"verifiedContract,omitempty"`
	PairAddress               string  `json:"pairAddress,omitempty"`
	PairTotalLiquidityUsd     string  `json:"pairTotalLiquidityUsd,omitempty"`
	SecurityScore             int     `json:"securityScore,omitempty"`
	UsdPrice24Hr              float64 `json:"usdPrice24hr,omitempty"`
	UsdPrice24HrUsdChange     float64 `json:"usdPrice24hrUsdChange,omitempty"`
	UsdPrice24HrPercentChange float64 `json:"usdPrice24hrPercentChange,omitempty"`
	HrPercentChange           string  `json:"24hrPercentChange,omitempty"`
}

type NativePrice struct {
	Value    string `json:"value,omitempty"`
	Symbol   string `json:"symbol,omitempty"`
	Name     string `json:"name,omitempty"`
	Decimals int    `json:"decimals,omitempty"`
	Address  string `json:"address,omitempty"`
}
