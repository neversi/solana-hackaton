package solana

import (
	"math"
	"math/big"
)

func SqrtPriceToPrice(sqrtPrice *big.Int, decimalsA, decimalsB int) *big.Float {
	q64 := new(big.Float).SetInt(sqrtPrice)
	scale := new(big.Float).SetFloat64(math.Pow(2, 64))
	sqrtPriceFloat := new(big.Float).Quo(q64, scale)

	priceFloat := new(big.Float).Mul(sqrtPriceFloat, sqrtPriceFloat)

	decimalsAdjust := math.Pow(10, float64(decimalsB-decimalsA))
	adjustedPrice := new(big.Float).Quo(priceFloat, big.NewFloat(decimalsAdjust))

	return adjustedPrice
}
