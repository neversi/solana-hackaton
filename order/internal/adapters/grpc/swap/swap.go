package swap

import (
	"context"
	"fmt"

	pb "github.com/neversi/solana-hackaton/swaps/pkg/pb/swaps"
	// "github.com/neversi/solana-hackaton/swaps/pkg/types"
)

// SignSwap calls SignSwap gRPC method from billing service
func (c *ClientGRPC) BuyToken(ctx context.Context, trader, token string, amount int64, decimals int64) (float64, int64, error) {
	const op = "grpc.billing.BuyToken"
	log := c.logger.GetSlogLogger().With("op", op)

	resp, err := c.client.SignSwap(c.createAuthContext(ctx), &pb.SignSwapRequest{
		InputCoin: &pb.Coin{
			Address: c.baseToken,
			Decimal: 6,
		},
		OutputCoin: &pb.Coin{
			Address: token,
			Decimal: uint32(decimals),
		},
		Amount:       fmt.Sprintf("%d", amount*1_000_000),
		AutoSlippage: true,
		OwnerAddress: trader,
	})
	if err != nil {
		log.ErrorContext(ctx, "failed to sign swap", "error", err)
		return 0, 0, err
	}

	dec := float64(1)
	for i := int64(0); i < decimals; i++ {
		dec *= 10
	}

	price := resp.UsdValue / float64(amount) * dec

	return price, resp.ReceivedAmount, nil
}

// SignSwap calls SignSwap gRPC method from billing service
func (c *ClientGRPC) SellToken(ctx context.Context, trader, token string, amount int64, decimals int64) (float64, error) {
	const op = "grpc.billing.SellToken"
	log := c.logger.GetSlogLogger().With("op", op)

	resp, err := c.client.SignSwap(c.createAuthContext(ctx), &pb.SignSwapRequest{
		InputCoin: &pb.Coin{
			Address: token,
			Decimal: uint32(decimals),
		},
		OutputCoin: &pb.Coin{
			Address: c.baseToken,
			Decimal: 6, // todo fixme
		},
		Amount:       fmt.Sprintf("%d", amount),
		AutoSlippage: true,
		OwnerAddress: trader,
	})
	if err != nil {
		log.ErrorContext(ctx, "failed to sign swap", "error", err)
		return 0, err
	}

	dec := float64(1)
	for i := int64(0); i < decimals; i++ {
		dec *= 10
	}

	price := resp.UsdValue / float64(amount) * dec

	return price, nil
}
