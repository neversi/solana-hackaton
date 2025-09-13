package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseTraders(ctx context.Context, req *pb.TradersRequest) (*pb.TradersResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := &worker_pool.TradersParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.TradersResponse, 1),
		Error:    make(chan error, 1),
	}

	select {
	case wp.JobQueue <- job:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	select {
	case res, ok := <-job.Response:
		if ok {

			return ConvertToProtoTradersResponse(res), nil
		}
	case err, ok := <-job.Error:
		if ok {

			return nil, err
		}
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return nil, fmt.Errorf("unexpected error: no return from select")
}

func ConvertToProtoTradersResponse(traders *model.TradersResponse) *pb.TradersResponse {
	resp := &pb.TradersResponse{
		Code: int32(traders.Code),
		Msg:  traders.Message,
		Data: &pb.TradersListResponse{},
	}

	if len(traders.Data.List) != 0 {
		resp.Data = &pb.TradersListResponse{
			Traders: make([]*pb.Traders, len(traders.Data.List)),
		}
		for i, trader := range traders.Data.List {
			resp.Data.Traders[i] = convertToProtoTrader(trader)
		}
	}

	return resp
}

func convertToProtoTrader(t model.Trader) *pb.Traders {
	resp := &pb.Traders{
		Address:              t.Address,
		AccountAddress:       t.AccountAddress,
		AddrType:             int32(t.AddrType),
		AmountCur:            t.AmountCur,
		UsdValue:             t.USDValue,
		CostCur:              t.CostCur,
		SellAmountCur:        t.SellAmountCur,
		SellAmountPercentage: t.SellAmountPercentage,
		SellVolumeCur:        t.SellVolumeCur,
		BuyVolumeCur:         t.BuyVolumeCur,
		BuyAmountCur:         t.BuyAmountCur,
		NetflowUsd:           t.NetflowUSD,
		NetflowAmount:        t.NetflowAmount,
		BuyTxCountCur:        int32(t.BuyTxCountCur),
		SellTxCountCur:       int32(t.SellTxCountCur),
		WalletTagV2:          t.WalletTagV2,
		NativeBalance:        t.NativeBalance,
		Balance:              t.Balance,
		Profit:               t.Profit,
		RealizedProfit:       t.RealizedProfit,
		ProfitChange:         t.ProfitChange,
		AmountPercentage:     t.AmountPercentage,
		UnrealizedProfit:     t.UnrealizedProfit,
		AvgCost:              t.AvgCost,
		AvgSold:              t.AvgSold,
		AccuAmount:           t.AccuAmount,
		AccuCost:             t.AccuCost,
		Cost:                 t.Cost,
		TotalCost:            t.TotalCost,
		IsNew:                t.IsNew,
		IsSuspicious:         t.IsSuspicious,
		StartHoldingAt:       t.StartHoldingAt,
		EndHoldingAt:         t.EndHoldingAt,
		LastActiveTimestamp:  t.LastActiveTimestamp,
		TransferIn:           t.TransferIn,
		Tags:                 t.Tags,
		MakerTokenTags:       t.MakerTokenTags,
		CreatedAt:            t.CreatedAt,
	}

	if t.UnrealizedPNL != nil {
		resp.UnrealizedPnl = *t.UnrealizedPNL
	}

	resp.NativeTransfer = &pb.NativeTransferMessage{
		FromAddress: t.NativeTransfer.FromAddress,
		Timestamp:   t.NativeTransfer.Timestamp,
	}
	if t.NativeTransfer.Name != nil {
		resp.NativeTransfer.Name = *t.NativeTransfer.Name
	}

	if t.Name != nil {
		resp.Name = *t.Name
	}
	if t.Avatar != nil {
		resp.Avatar = *t.Avatar
	}
	if t.TwitterUsername != nil {
		resp.TwitterUsername = *t.TwitterUsername
	}
	if t.TwitterName != nil {
		resp.TwitterName = *t.TwitterName
	}

	return resp
}
