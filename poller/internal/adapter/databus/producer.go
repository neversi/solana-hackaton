package databus

import (
	poller "github.com/neversi/solana-hackaton/poller/pkg/pb"
	"google.golang.org/protobuf/encoding/protojson"

	"context"
)

// TODO add dead messages
func (c *Client) ProduceEvent(ctx context.Context, event []byte) error {
	const fn = "ProduceEvent"

	return c.d.ProduceOne(ctx, c.eventTopic, event)
}

type TraderProducer struct {
	Cli *Client
}

func (tp *TraderProducer) ProduceEvent(
	ctx context.Context,
	sender string,
	amount uint64,
	decimals uint32,
) error {
	model := poller.UpdateTradeAccount{
		PublicAddress: sender,
		DepositAmount: amount,
		Decimals:      decimals,
		Status:        poller.TraderWalletStatus_TRADE_WALLET_STATUS_DEPOSIT,
	}

	body, err := protojson.Marshal(&model)
	if err != nil {
		return err
	}

	return tp.Cli.ProduceEvent(ctx, body)
}

type LenderProducer struct {
	Cli *Client
}

func (tp *LenderProducer) ProduceEvent(
	ctx context.Context,
	sender string,
	amount uint64,
	decimals uint32,
) error {
	model := poller.UpdateLenderAccount{
		PublicAddress: sender,
		DepositAmount: amount,
		Decimals:      decimals,
		Status:        poller.LenderStatus_LENDER_STATUS_DEPOSITED,
	}

	body, err := protojson.Marshal(&model)
	if err != nil {
		return err
	}

	return tp.Cli.ProduceEvent(ctx, body)
}
