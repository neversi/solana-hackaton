package types

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"google.golang.org/genproto/googleapis/type/money"
)

type Currency string

const (
	USD Currency = "USD"
)

func (c Currency) String() string {
	return string(c)
}

func (c Currency) ParseMoney(amountStr string) (*money.Money, error) {
	if len(amountStr) == 0 {
		return nil, errors.New("empty money string")
	}

	parts := strings.Split(amountStr, ".")
	if len(parts) > 2 {
		return nil, fmt.Errorf("invalid money format: %s", amountStr)
	}

	units := new(big.Int)
	if _, ok := units.SetString(parts[0], 10); !ok {
		return nil, fmt.Errorf("invalid number format: %s", parts[0])
	}

	nanos := int32(0)
	if len(parts) == 2 {
		fraction := parts[1] + "00"
		fraction = fraction[:2]

		nanosInt, err := strconv.Atoi(fraction)
		if err != nil {
			return nil, fmt.Errorf("invalid fraction: %s", parts[1])
		}

		switch c {
		case USD:
			nanos = int32(nanosInt) * 10_000_000
		}

		if amountStr[0] == '-' {
			nanos = -nanos
		}
	}

	return &money.Money{
		CurrencyCode: c.String(),
		Units:        units.Int64(),
		Nanos:        nanos,
	}, nil
}
