package utils

import (
	"errors"
	"math/big"
	"strconv"

	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
)

func GetSOLTokenPriceResponse(resp interface{}) (*models.SOLTokenPriceResponse, error) {
	response, ok := resp.(*models.SOLTokenPriceResponse)
	if !ok {
		return nil, errors.New("cannot convert to SOLTokenPriceResponse")
	}

	return response, nil
}

func GetERCTokenPriceResponse(resp interface{}) (*models.ERCTokenPriceResponse, error) {
	response, ok := resp.(*models.ERCTokenPriceResponse)
	if !ok {
		return nil, errors.New("cannot convert to ERCTokenPriceResponse")
	}

	return response, nil
}

func Float64ToString(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}

func StringToBigFloat(s string) (*big.Float, error) {
	bigFloat := new(big.Float)

	result, ok := bigFloat.SetString(s)
	if !ok {
		return nil, errors.New("cannot convert string to big.Float")
	}

	return result, nil
}
