package databus

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/ethereumfilter/pkg/format"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	pbr "github.com/neversi/solana-hackaton/solanafilter/pkg/pb/pools"
	pb "github.com/neversi/solana-hackaton/solanafilter/pkg/pb/solanafilter"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TODO add dead messages
func (c *Client) ProduceSolanaResults(ctx context.Context, txs []any) error {
	const fn = "ProduceSolanaResult"
	buffs := make([][]byte, 0, len(txs))

	for i := range txs {
		if txs[i] == nil {
			continue
		}
		buffer := bufferTransferPool.Get()
		defer bufferTransferPool.Put(buffer)

		switch tx := txs[i].(type) {
		case model.Transfer:
			pbTx := transferToPbTransfer(&tx)
			n := pbTx.SizeVT()
			buffer.Reset(n)

			_, err := pbTx.MarshalToSizedBufferVT(buffer.Data)
			if err != nil {
				return fmt.Errorf("%s:Transfer : %w", fn, err)
			}
		case model.Swaps:
			pbTx := swapsToPbSwaps(&tx)
			n := pbTx.SizeVT()
			buffer.Reset(n)

			_, err := pbTx.MarshalToSizedBufferVT(buffer.Data)
			if err != nil {
				return fmt.Errorf("%s:Swap : %w", fn, err)
			}

			for _, swap := range tx.Swaps {
				action := swapToAction(&swap)
				actionData, err := action.MarshalVT()
				if err != nil {
					return fmt.Errorf("%s:SwapAction: %w", fn, err)
				}
				if err := c.d.ProduceOne(ctx, c.solanaSwapTopic, actionData); err != nil {
					return fmt.Errorf("%s:SwapAction: %w", fn, err)
				}
			}

		case model.TokenTransfers:
			pbTx := tokenTransferToPbTokenTransfer(&tx)
			n := pbTx.SizeVT()
			buffer.Reset(n)

			_, err := pbTx.MarshalToSizedBufferVT(buffer.Data)
			if err != nil {
				return fmt.Errorf("%s:TokenTransfer: %w", fn, err)
			}
		case *model.PoolInfo:
			pbTx := poolInfoToPb(tx)

			n := pbTx.SizeVT()
			buffer.Reset(n)

			if pbTx.Price[0] == '-' {
				c.logger.Warn(ctx, "invalid price rate", "tx", tx.Tx, "pool", tx.Pool.String(), "price", pbTx.Price, "slot", pbTx.LastUpdatedSlot)
			}

			_, err := pbTx.MarshalToSizedBufferVT(buffer.Data)
			if err != nil {
				return fmt.Errorf("%s:PoolInfo: %w", fn, err)
			}
		}

		buffs = append(buffs, buffer.Data)
	}

	return c.d.ProduceMany(ctx, c.solanaResultTopic, buffs)
}

func transferToPbTransfer(tx *model.Transfer) *pb.SolanaTransfer {
	filters := make([]*pb.SolanaTransferFilters, len(tx.Filters))
	for i := range filters {
		filters[i] = &pb.SolanaTransferFilters{
			FilterType: string(tx.Filters[i].FilterType),
			FilterId:   int64(tx.Filters[i].FilterID),
			FilterName: tx.Filters[i].FilterName,
		}
	}
	return &pb.SolanaTransfer{
		UserID:    int64(tx.UserID),
		Filters:   filters,
		Amount:    format.TokenAmount(tx.Amount, tx.Decimals),
		AmountUSD: tx.AmountUSD,
		From:      tx.From,
		To:        tx.To,
		TxHash:    tx.TxHash,
	}
}

func tokenTransferToPbTokenTransfer(tx *model.TokenTransfers) *pb.SolanaTokenTransfers {
	filters := make([]*pb.SolanaTokenFilters, len(tx.Filters))
	for i := range filters {
		filters[i] = &pb.SolanaTokenFilters{
			FilterType: string(tx.Filters[i].FilterType),
			FilterId:   int64(tx.Filters[i].FilterID),
			FilterName: tx.Filters[i].FilterName,
		}
	}

	transfers := []*pb.SolanaTokenTransfer{}
	for _, tr := range tx.Transfers {
		pbTr := &pb.SolanaTokenTransfer{
			To:        tr.To,
			From:      tr.From,
			Amount:    format.TokenAmount(tr.Amount, tr.Decimals),
			AmountUSD: tr.AmountUSD,
			Symbol:    tr.Symbol,
			Token:     tr.Mint,
		}
		transfers = append(transfers, pbTr)
	}

	return &pb.SolanaTokenTransfers{
		Filters:   filters,
		UserID:    int64(tx.UserID),
		Transfers: transfers,
		TxHash:    tx.TxHash,
	}
}

func swapsToPbSwaps(tx *model.Swaps) *pb.SolanaSwaps {
	filters := make([]*pb.SolanaSwapFilters, len(tx.Filters))
	for i := range filters {
		filters[i] = &pb.SolanaSwapFilters{
			FilterType: string(tx.Filters[i].FilterType),
			FilterId:   int64(tx.Filters[i].FilterID),
			FilterName: tx.Filters[i].FilterName,
		}
	}

	swaps := []*pb.SolanaSwap{}
	for _, swap := range tx.Swaps {
		pbSwap := &pb.SolanaSwap{
			DexAddress:  swap.DexAddress,
			UserAddress: swap.UserAddress,

			TokenIn:  swap.TokenIn,
			TokenOut: swap.TokenOut,

			SymbolIn:  swap.SymbolIn,
			SymbolOut: swap.SymbolOut,

			AmountIn:  format.TokenAmount(swap.AmountIn, swap.DecimalsIn),
			AmountOut: format.TokenAmount(swap.AmountOut, swap.DecimalsOut),

			AmountInUSD:  swap.AmountInUSD,
			AmountOutUSD: swap.AmountOutUSD,
		}
		swaps = append(swaps, pbSwap)
	}
	transfers := []*pb.SolanaTokenTransfer{}
	for _, tr := range tx.Transfers {
		pbTr := &pb.SolanaTokenTransfer{
			To:     tr.To,
			From:   tr.From,
			Amount: format.TokenAmount(tr.Amount, tr.Decimals),
			Symbol: tr.Symbol,
			Token:  tr.Mint,
		}
		transfers = append(transfers, pbTr)
	}

	return &pb.SolanaSwaps{
		Swaps:     swaps,
		Transfers: transfers,
		Filters:   filters,
		TxHash:    tx.TxHash,
		UserID:    int64(tx.UserID),
	}
}

func poolInfoToPb(tx *model.PoolInfo) *pbr.PoolInfo {
	return &pbr.PoolInfo{
		DexAddress:      tx.Pool.String(),
		Token0:          tx.Token0Mint.String(),
		Token1:          tx.Token1Mint.String(),
		Price:           tx.Price.String(),
		LastUpdated:     tx.LastUpdated,
		LastUpdatedSlot: tx.LastUpdatedSlot,
	}
}

func pbToPoolInfo(tx *pbr.PoolInfo) *model.PoolInfo {
	sp, _ := new(big.Float).SetString(tx.Price)
	return &model.PoolInfo{
		Pool:            solana.MustPublicKeyFromBase58(tx.Token0),
		Token0Mint:      solana.MustPublicKeyFromBase58(tx.Token0),
		Token1Mint:      solana.MustPublicKeyFromBase58(tx.Token1),
		Price:           sp,
		LastUpdated:     tx.LastUpdated,
		LastUpdatedSlot: tx.LastUpdatedSlot,
	}
}

func swapToAction(swap *model.Swap) *pb.SwapAction {
	amountIn, _ := strconv.ParseUint(format.TokenAmount(swap.AmountIn, swap.DecimalsIn), 10, 64)
	amountOut, _ := strconv.ParseUint(format.TokenAmount(swap.AmountOut, swap.DecimalsOut), 10, 64)

	return &pb.SwapAction{
		WalletAddress: swap.UserAddress,
		TokenIn:       swap.TokenIn,
		AmountIn:      amountIn,
		TokenOut:      swap.TokenOut,
		AmountOut:     amountOut,
		PriceInUnits:  0,
		PriceInNanos:  0,
		Time:          timestamppb.New(time.Now()),
	}
}
