package model

import (
	"math"
	"math/big"

	"github.com/gagliardetto/solana-go"
)

type PoolInfo struct {
	Tx   string
	Pool solana.PublicKey

	Token0Mint solana.PublicKey
	Token1Mint solana.PublicKey

	Reserves0 *big.Int
	Reserves1 *big.Int

	Price *big.Float

	Decimals0 int16
	Decimals1 int16

	LastUpdated     int64
	LastUpdatedSlot uint64
}

func (pi *PoolInfo) CalcPriceFromReserves() {
	if pi.Reserves0 == nil || pi.Reserves1 == nil {
		return
	}

	rf0 := new(big.Float).SetInt(pi.Reserves0)
	rf1 := new(big.Float).SetInt(pi.Reserves1)

	decimals := math.Pow(10, float64(pi.Decimals0-pi.Decimals1))
	ratio := new(big.Float).Quo(rf1, rf0)
	price := new(big.Float).Mul(ratio, big.NewFloat(decimals))

	pi.Price = price
}

// func (pi *PoolInfo) CalculatePrice() *big.Float {
// 	f0, _ := pi.Reserves0.Float64()
// 	f1, _ := pi.Reserves1.Float64()
// }

// func (pi *PoolInfo) ApplySwap()
