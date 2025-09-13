package databus

import (
	"context"
	"fmt"
	"time"

	"github.com/goccy/go-json"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/sender/pkg/pb/sender"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/pb/solanafilter"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"
)

// "context"
// "fmt"
// "time"

// "github.com/goccy/go-json"

// bin "github.com/gagliardetto/binary"
// "github.com/gagliardetto/solana-go"
// "github.com/gagliardetto/solana-go/rpc"
// "github.com/neversi/solana-hackaton/sender/pkg/pb/sender"
// "github.com/neversi/solana-hackaton/solanafilter/internal/model"
// "github.com/neversi/solana-hackaton/solanafilter/pkg/pb/solanafilter"
// "gitlab.owlidar.com/owl/scratch/pkg/databus"

const batchTimeout = 1 * time.Second

func (c *Client) ConsumeSolanaTransactions(
	ctx context.Context,
	group string,
	onNewSlot func(ctx context.Context, txs []*model.Tx) error,
) error {
	return c.d.ConsumeBatch(
		ctx,
		group,
		c.solanaTransactionTopic,
		c.solanaTxBatchSize,
		batchTimeout,
		func(ctx context.Context, payload []databus.TopicMessage) error {
			c.logger.Debug(ctx, "consuming solana transactions", "len(txs)", len(payload))

			txs := []*model.Tx{}

			for i := range payload {
				if len(payload[i].Msg) < 10 {
					fmt.Println("skipping payload")
					return nil
				}
				// TODO optimize (create instantly several objects)
				pbTx := sender.SolanaFullTransaction{}
				if err := pbTx.UnmarshalVT(payload[i].Msg); err != nil {
					return err
				}

				tx, err := pbTxToTx(&pbTx)
				if err != nil {
					return fmt.Errorf("could not parse tx: %w", err)
				}

				txs = append(txs, tx)
			}

			return onNewSlot(ctx, txs)
		})
}

func (c *Client) ConsumeSolanaParsedTransactions(
	ctx context.Context,
	group string,
	onNewSlot func(ctx context.Context, txs []*model.Tx) error,
) error {
	return c.d.ConsumeBatch(
		ctx,
		group,
		c.solanaTransactionTopic,
		c.solanaTxBatchSize,
		batchTimeout,
		func(ctx context.Context, payload []databus.TopicMessage) error {
			c.logger.Debug(ctx, "consuming solana parsed transactions", "len(txs)", len(payload))

			txs := []*model.Tx{}

			for i := range payload {
				if len(payload[i].Msg) < 10 {
					fmt.Println("skipping payload")
					return nil
				}
				// TODO optimize (create instantly several objects)
				pbTx := sender.SolanaParsedFullTransaction{}
				if err := pbTx.UnmarshalVT(payload[i].Msg); err != nil {
					return err
				}

				tx, err := pbTxToParsedTx(&pbTx)
				if err != nil {
					return fmt.Errorf("could not parse tx: %w", err)
				}

				txs = append(txs, tx.ToTx())
			}

			return onNewSlot(ctx, txs)
		})
}

func (c *Client) ConsumeSolanaFilteredTransfer(
	ctx context.Context,
	_ func(ctx context.Context, txs []*model.Tx) error,
) error {
	return c.d.Consume(
		ctx,
		"solana-transfer-listener",
		c.solanaResultTopic,
		func(_ context.Context, payload databus.TopicMessage) error {
			if len(payload.Msg) < 10 {
				fmt.Println("skipping payload")
				return nil
			}
			pbTx := solanafilter.SolanaTransfer{}
			if err := pbTx.UnmarshalVT(payload.Msg); err != nil {
				return err
			}
			fmt.Printf("%v\n", pbTx.String())

			return nil
		})
}

func (c *Client) ConsumeSolanaFilteredTokenTransfer(
	ctx context.Context,
	_ func(ctx context.Context, txs []*model.Tx) error,
) error {
	return c.d.Consume(
		ctx,
		"solana-token-listener",
		c.solanaResultTopic,
		func(_ context.Context, payload databus.TopicMessage) error {
			if len(payload.Msg) < 10 {
				fmt.Println("skipping payload")
				return nil
			}
			pbTx := solanafilter.SolanaTokenTransfers{}
			if err := pbTx.UnmarshalVT(payload.Msg); err != nil {
				return err
			}
			fmt.Printf("%v\n", pbTx.String())

			return nil
		})
}

func (c *Client) ConsumeSolanaFilteredSwaps(
	ctx context.Context,
	_ func(ctx context.Context, txs []*model.Tx) error,
) error {
	return c.d.Consume(
		ctx,
		"solana-swaps-listener",
		c.solanaResultTopic,
		func(_ context.Context, payload databus.TopicMessage) error {
			if len(payload.Msg) < 10 {
				fmt.Println("skipping payload")
				return nil
			}
			pbTx := solanafilter.SolanaSwaps{}
			if err := pbTx.UnmarshalVT(payload.Msg); err != nil {
				return err
			}
			fmt.Printf("%v\n", pbTx.String())

			return nil
		})
}

func pbTxToTx(pbTx *sender.SolanaFullTransaction) (*model.Tx, error) {
	tx, err := solana.TransactionFromDecoder(bin.NewBinDecoder(pbTx.GetRawTx()))
	if err != nil {
		return nil, fmt.Errorf("could not parse raw tx: %w", err)
	}

	innerInstructions := make([]rpc.InnerInstruction, 0, len(pbTx.GetMeta().GetInnerInstructions()))

	for _, pbInner := range pbTx.GetMeta().GetInnerInstructions() {
		inner := rpc.InnerInstruction{
			Index:        uint16(pbInner.GetIndex()),
			Instructions: make([]solana.CompiledInstruction, 0, len(pbInner.GetInstructions())),
		}

		for _, pbInstr := range pbInner.GetInstructions() {
			accs := make([]uint16, 0, len(pbInstr.GetAccounts()))
			for _, acc := range pbInstr.GetAccounts() {
				accs = append(accs, uint16(acc))
			}
			inner.Instructions = append(
				inner.Instructions,
				solana.CompiledInstruction{
					ProgramIDIndex: uint16(pbInstr.GetProgramIndex()),
					Accounts:       accs,
					Data:           pbInstr.GetData(),
				},
			)
		}
		innerInstructions = append(innerInstructions, inner)
	}

	return &model.Tx{
		Slot:              pbTx.Slot,
		Transaction:       tx,
		LogMessages:       pbTx.GetMeta().GetLogMessages(),
		InnerInstructions: innerInstructions,
	}, nil
}

func pbTxToParsedTx(pbTx *sender.SolanaParsedFullTransaction) (*model.ParsedTx, error) {
	txParsed := rpc.ParsedTransaction{}

	if err := json.Unmarshal(pbTx.GetRawTx(), &txParsed); err != nil {
		return nil, err
	}

	metaParsed := rpc.ParsedTransactionMeta{}

	if err := json.Unmarshal(pbTx.GetRawMeta(), &metaParsed); err != nil {
		return nil, err
	}

	return &model.ParsedTx{
		Slot:        pbTx.Slot,
		Transaction: &txParsed,
		Meta:        &metaParsed,
	}, nil
}
