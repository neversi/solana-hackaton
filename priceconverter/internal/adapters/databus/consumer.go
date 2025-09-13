package databus

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/neversi/solana-hackaton/priceconverter/internal/models"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/pb/pools"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"
)

const batchTimeout = 1 * time.Second

func (c *Client) ConsumeSolanaPrices(
	ctx context.Context,
	group string,
	onNewPrice func(ctx context.Context, price models.Price) error,
) error {
	return c.d.Consume(
		ctx,
		group,
		c.solanaPriceTopic,
		func(ctx context.Context, payload databus.TopicMessage) error {
			c.logger.Debug(ctx, "consuming solana price")
			// TODO optimize (create instantly several objects)
			pbTx := pools.PoolInfo{}
			if err := pbTx.UnmarshalVT(payload.Msg); err != nil {
				return err
			}

			tx, err := pbToPrice(&pbTx)
			if err != nil {
				c.logger.Error(ctx, "could not parse price", "err", err)
				return nil
			}

			return onNewPrice(ctx, *tx)
		})

}

func pbToPrice(tx *pools.PoolInfo) (*models.Price, error) {
	sp, ok := new(big.Float).SetString(tx.Price)
	if !ok {
		return nil, fmt.Errorf("invalid value for price: %s", tx.Price)
	}
	return &models.Price{
		Blockchain: "SOL",
		Pool:       tx.DexAddress,
		Token0:     tx.Token0,
		Token1:     tx.Token1,
		Price:      sp,
		UpdatedAt:  tx.LastUpdatedSlot,
	}, nil
}
