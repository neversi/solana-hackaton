package converter

import (
	"math/big"

	"github.com/ethereum/go-ethereum/log"
	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
	"github.com/neversi/solana-hackaton/priceconverter/internal/types"
	"github.com/neversi/solana-hackaton/priceconverter/internal/utils"
)

const USDTAddress = "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"
const USDCAddress = "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"

func (c *Converter) GetSOLTokenInfo(tokenAddress string) (*models.SOLTokenPriceResponse, error) {
	resp, err := c.moralisClient.GetUSDTokenPrice(types.Solana, tokenAddress)
	if err != nil {
		return nil, err
	}

	response, err := utils.GetSOLTokenPriceResponse(resp)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Converter) GetSOLTokenAmount(tokenAddress, usdAmount string, timestamp uint64) (string, error) {
	price, ok := c.pg.FindBestPrice(USDTAddress, tokenAddress, timestamp)
	if !ok {
		log.Warn("no such route for %s/%s", USDTAddress, tokenAddress)
		return "0", nil
	}

	amountFloat, err := utils.StringToBigFloat(usdAmount)
	if err != nil {
		return "", err
	}

	result := new(big.Float).Quo(amountFloat, price)

	return result.String(), nil
}

func (c *Converter) GetSOLUSDAmount(tokenAddress, tokenAmount string, timestamp uint64) (string, error) {
	var price *big.Float
	var ok bool

	if tokenAddress == USDTAddress || tokenAddress == USDCAddress {
		price = big.NewFloat(1)
	} else {
		price, ok = c.pg.FindBestPrice(tokenAddress, USDTAddress, timestamp)
		if !ok {
			log.Warn("no such route for %s/%s", tokenAddress, USDTAddress)
			return "0", nil
		}
	}

	amountFloat, err := utils.StringToBigFloat(tokenAmount)
	if err != nil {
		return "", err
	}

	result := new(big.Float).Mul(amountFloat, price)

	return result.String(), nil
}
