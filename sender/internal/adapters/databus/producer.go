package databus

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/goccy/go-json"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/common/blockchain"
	pb "github.com/neversi/solana-hackaton/sender/pkg/pb/sender"
	"google.golang.org/protobuf/types/known/timestamppb"

	"google.golang.org/protobuf/proto"
)

func (c *Client) ProduceEthereumTransaction(ctx context.Context, tx *pb.EthereumParsedTransaction) error {
	const fn = "ProduceEthereumTransaction"

	topic, err := c.getEthereumTopic()
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	data, err := proto.Marshal(tx)
	if err != nil {
		return fmt.Errorf("%s : %w", fn, err)
	}

	return c.d.ProduceOne(ctx, topic, data)
}

func (c *Client) getEthereumTopic() (string, error) {
	switch c.symbol {
	case blockchain.EthereumSymbol:
		return c.ethereumTransactionTopic, nil
	case blockchain.BaseSymbol:
		return c.baseTransactionTopic, nil
	case blockchain.BinanceSymbol:
		return c.bscTransactionTopic, nil
	}

	return "", errors.New("invalid topic for blockchain symbol")
}

func (c *Client) ProduceSlot(ctx context.Context, slot uint64, postfix string) error {
	const fn = "ProduceSlot"

	buffer := bufferSlotPool.Get()
	defer bufferSlotPool.Put(buffer)

	obj := pb.SolanaSlot{
		Time: timestamppb.Now(),
		Slot: slot,
	}

	n := obj.SizeVT()
	buffer.Reset(n)

	n, err := obj.MarshalToSizedBufferVT(buffer.Data)
	if err != nil {
		return fmt.Errorf("%s : %w", fn, err)
	}

	return c.d.ProduceOne(ctx, c.solanaSlotTopic+postfix, buffer.Data)
}

func (c *Client) ProduceSlots(ctx context.Context, slots []uint64, postfix string) error {
	const fn = "ProduceSlots"

	buffer := bufferSlotPool.Get()
	defer bufferSlotPool.Put(buffer)

	ts := timestamppb.Now()
	objs := [][]byte{}
	for _, slot := range slots {
		obj := pb.SolanaSlot{
			Time: ts,
			Slot: slot,
		}
		n := obj.SizeVT()
		buffer.Reset(n)

		n, err := obj.MarshalToSizedBufferVT(buffer.Data)
		if err != nil {
			return fmt.Errorf("%s : %w", fn, err)
		}
		objs = append(objs, buffer.Data)
	}

	return c.d.ProduceMany(ctx, c.solanaSlotTopic+postfix, objs)
}

func (c *Client) ProduceSolanaTransactions(ctx context.Context, txs []rpc.TransactionWithMeta) error {
	const fn = "ProduceSolanaTransactions"

	rawTxs := [][]byte{}
	for i := range txs {
		tx := solanaTransactionToPBTransaction(&txs[i])
		buffer := bufferTxPool.Get()
		defer bufferTxPool.Put(buffer)

		n := tx.SizeVT()
		buffer.Reset(n)

		_, err := tx.MarshalToSizedBufferVT(buffer.Data)
		if err != nil {
			return err
		}
		rawTxs = append(rawTxs, buffer.Data)
	}

	return c.d.ProduceMany(ctx, c.solanaTransactionTopic, rawTxs)
}

func (c *Client) ProduceSolanaParsedTransactions(ctx context.Context, txs []rpc.ParsedTransactionWithMeta) error {
	const fn = "ProduceSolanaParsedTransactions"

	rawTxs := [][]byte{}
	for i := range txs {
		tx := solanaParsedTransactionToPBParsedTransaction(&txs[i])
		buffer := bufferTxPool.Get()
		defer bufferTxPool.Put(buffer)

		n := tx.SizeVT()
		buffer.Reset(n)

		_, err := tx.MarshalToSizedBufferVT(buffer.Data)
		if err != nil {
			return err
		}
		rawTxs = append(rawTxs, buffer.Data)
	}

	return c.d.ProduceMany(ctx, c.solanaTransactionTopic, rawTxs)
}

func transactionToPBTransaction(tx *types.Transaction) (*pb.EthereumTransaction, error) {
	from, err := types.Sender(types.NewLondonSigner(tx.ChainId()), tx)
	if err != nil {
		return nil, err
	}

	return &pb.EthereumTransaction{
		Time:    timestamppb.New(tx.Time()),
		From:    from.String(),
		To:      tx.To().String(),
		Value:   tx.Value().Int64(),
		Input:   tx.Data(),
		TxHash:  tx.Hash().String(),
		ChainID: tx.ChainId().Int64(),
	}, nil
}

func solanaTransactionToPBTransaction(tx *rpc.TransactionWithMeta) *pb.SolanaFullTransaction {
	t := time.Time{}
	if tx.BlockTime != nil {
		t = tx.BlockTime.Time()
	}

	logMessages := []string{}
	innerInstructions := []*pb.SolanaInnerInstruction{}
	if tx.Meta != nil {
		logMessages = tx.Meta.LogMessages
		// ttx, err := tx.GetTransaction()
		// if err != nil {
		// 	return nil
		// }

		// if ttx.Signatures[0].String() == "euR2wJk3KZU7vrvfTWoXb8y2QYPemPnsudZu5UxBv4gB3c57g9U9pYu37G89SSvGKUYo1t6P1fDNEi2Cx1DM6UW" {
		// 	fmt.Println("asdf")
		// }

		innerInstructions = make([]*pb.SolanaInnerInstruction, 0, len(tx.Meta.InnerInstructions))

		for _, inner := range tx.Meta.InnerInstructions {
			innerInstruction := &pb.SolanaInnerInstruction{
				Index:        int64(inner.Index),
				Instructions: make([]*pb.SolanaInstruction, 0, len(inner.Instructions)),
			}
			for _, instr := range inner.Instructions {
				accs := make([]uint32, 0, len(instr.Accounts))
				for _, acc := range instr.Accounts {
					accs = append(accs, uint32(acc))
				}
				innerInstruction.Instructions = append(innerInstruction.Instructions, &pb.SolanaInstruction{
					ProgramIndex: int64(instr.ProgramIDIndex),
					Accounts:     accs,
					Data:         instr.Data,
				})
			}
			innerInstructions = append(innerInstructions, innerInstruction)
		}
	}

	return &pb.SolanaFullTransaction{
		Slot: tx.Slot,
		Time: timestamppb.New(t),
		Meta: &pb.SolanaTxMeta{
			LogMessages:       logMessages,
			InnerInstructions: innerInstructions,
		},
		RawTx: tx.Transaction.GetBinary(),
	}
}

func solanaParsedTransactionToPBParsedTransaction(tx *rpc.ParsedTransactionWithMeta) *pb.SolanaParsedFullTransaction {
	t := time.Time{}
	if tx.BlockTime != nil {
		t = tx.BlockTime.Time()
	}

	tx.Meta.PostBalances = nil
	tx.Meta.PostTokenBalances = nil
	tx.Meta.PreBalances = nil
	tx.Meta.PreTokenBalances = nil

	rawMeta, _ := json.Marshal(tx.Meta)

	rawTx, _ := json.Marshal(tx.Transaction)

	return &pb.SolanaParsedFullTransaction{
		Slot:    tx.Slot,
		Time:    timestamppb.New(t),
		RawMeta: rawMeta,
		RawTx:   rawTx,
	}
}
