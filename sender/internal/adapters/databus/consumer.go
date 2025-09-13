package databus

import (
	"context"
	"fmt"

	pb "github.com/neversi/solana-hackaton/sender/pkg/pb/sender"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"
)

func (c *Client) ConsumeSolanaSlot(
	ctx context.Context,
	group string,
	onNewSlot func(ctx context.Context, slotInfo pb.SolanaSlot) error,
) error {
	return c.d.Consume(
		ctx,
		group,
		c.solanaSlotTopic,
		func(ctx context.Context, payload databus.TopicMessage) error {
			if len(payload.Msg) < 10 {
				return nil
			}
			slotInfo := pb.SolanaSlot{}

			if err := slotInfo.UnmarshalVT(payload.Msg); err != nil {
				return fmt.Errorf("could not unmarshal slot info: %w", err)
			}

			return onNewSlot(ctx, slotInfo)
		})
}
