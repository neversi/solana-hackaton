package converter

import (
	"math/big"

	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
	"github.com/neversi/solana-hackaton/priceconverter/internal/types"
	"github.com/neversi/solana-hackaton/priceconverter/internal/utils"

	"github.com/ethereum/go-ethereum/common"
)

var (
	wEth = common.HexToAddress("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	usdt = common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
)

func (c *Converter) GetERCTokenInfo(tokenAddress string) (*models.ERCTokenPriceResponse, error) {
	resp, err := c.moralisClient.GetUSDTokenPrice(types.Ethereum, tokenAddress)
	if err != nil {
		return nil, err
	}

	response, err := utils.GetERCTokenPriceResponse(resp)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (c *Converter) GetERCTokenAmount(tokenAddress, usdAmount string) (string, error) {
	resp, err := c.GetERCTokenInfo(tokenAddress)
	if err != nil {
		return "", err
	}

	amountFloat, err := utils.StringToBigFloat(usdAmount)
	if err != nil {
		return "", err
	}

	priceFloat, err := utils.StringToBigFloat(resp.UsdPriceFormatted)
	if err != nil {
		return "", err
	}

	result := new(big.Float).Quo(amountFloat, priceFloat)

	return result.String(), nil
}

// func (c *Converter) GetERCUSDAmount(ctx context.Context, decimal uint8, tokenAddress, tokenAmount string) (string, error) {
// 	// TODO: get pools and search tokenAddress pool

// 	ethPriceInUSDT, err := c.getUSDT(ctx)
// 	if err != nil {
// 		return "", err
// 	}

// 	amountFloat, _, err := new(big.Float).Parse(tokenAmount, 10)
// 	if err != nil {
// 		return "", fmt.Errorf("invalid token amount format: %s", tokenAmount)
// 	}

// 	decimalsExp := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimal)), nil)
// 	amountBig, _ := amountFloat.Int64()
// 	amountInBig := new(big.Int).Mul(new(big.Int).SetInt64(amountBig), decimalsExp)

// 	if tokenAddress == wEth.String() {
// 		totalInUSDT := new(big.Float).Mul(amountFloat, new(big.Float).SetInt64(ethPriceInUSDT.Int64())) // Пример вычислений
// 		totalInUSDTStr := totalInUSDT.String()

// 		return totalInUSDTStr, nil
// 	}

// 	tokenPrice, err := c.getERCUSDAmount(ctx, common.HexToAddress(tokenAddress), wEth, amountInBig)
// 	if err != nil {
// 		return "", err
// 	}

// 	ethAmount := weiToEth(tokenPrice[1])
// 	ethPriceFloat := new(big.Float).SetInt64(ethPriceInUSDT.Int64())
// 	totalInUSDT := new(big.Float).Mul(ethAmount, ethPriceFloat)
// 	totalInUSDTStr := fmt.Sprintf("%.2f", totalInUSDT)

// 	return totalInUSDTStr, nil
// }

// func (c *Converter) getERCUSDAmount(ctx context.Context, tokenAddressA, tokenAddressB common.Address, tokenAmount *big.Int) ([]*big.Int, error) {
// 	addresses := make([]common.Address, 2)
// 	addresses[0] = tokenAddressA
// 	addresses[1] = tokenAddressB

// 	amounts, err := c.ercClient.UniswapAmountOut(ctx, tokenAmount, addresses)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return amounts, nil
// }

// func (c *Converter) getUSDT(ctx context.Context) (*big.Int, error) {
// 	const fn = "getUSDT"

// 	price, err := c.cache.GetERC_WETH_USDT(ctx)
// 	if err != nil {
// 		if errors.Is(err, redis.Nil) {
// 			amounts, err := c.getERCUSDAmount(ctx, wEth, usdt, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
// 			if err != nil {
// 				return nil, err
// 			}

// 			scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(6), nil)
// 			price := new(big.Int).Div(amounts[1], scale)

// 			if err = c.cache.SetERC_WETH_USDT(ctx, price.Uint64()); err != nil {
// 				c.logger.Error(ctx, fn, err.Error())
// 			}

// 			return price, nil
// 		}
// 		return nil, err
// 	}

// 	return big.NewInt(int64(price)), nil
// }

// WeiToEth ...
func weiToEth(wei *big.Int) *big.Float {
	ethFactor := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	weiFloat := new(big.Float).SetInt(wei)
	ethFactorFloat := new(big.Float).SetInt(ethFactor)
	ethAmount := new(big.Float).Quo(weiFloat, ethFactorFloat)
	return ethAmount
}
