package validation

import (
	"math/big"

	"github.com/shopspring/decimal"
)

func FormatAmount(raw *big.Int, decimals uint8) string {
	factor := decimal.New(1, int32(decimals))
	value := decimal.NewFromBigInt(raw, 0).Div(factor)
	return value.String()
}
