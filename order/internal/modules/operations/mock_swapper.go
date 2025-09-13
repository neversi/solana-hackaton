package operations

import (
	"context"
	"errors"
)

type MockSwapper struct{}

func (ms *MockSwapper) BuyToken(ctx context.Context, traderAddress, tokenAddress string, amount int64, decimals int64) (float64, int64, error) {
	if tokenAddress == "TEST" {
		return 1.0, amount, nil
	}

	if tokenAddress == "TEST2" {
		return 0, 0, errors.New("test error")
	}

	return 2.0, amount / 2, nil
}

func (ms *MockSwapper) SellToken(ctx context.Context, traderAddress, tokenAddress string, amount int64, decimals int64) (float64, error) {
	if tokenAddress == "TEST" {
		return 1.0, nil
	}

	if tokenAddress == "TEST2" {
		return 1.5, nil
	}

	return 0, errors.New("test error")
}
