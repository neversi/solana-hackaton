package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseHolders(ctx context.Context, req *gmgn_parser.HoldersRequest) (*gmgn_parser.HoldersResponse, error) {
	wp := worker_pool.GetWorkerPool()
	job := worker_pool.HolderParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.HoldersResponse, 1),
		Error:    make(chan error, 1),
	}

	select {
	case wp.JobQueue <- &job:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res, ok := <-job.Response:
		if ok {

			return convertToProtoHoldersResponse(res), nil
		}
	case err, ok := <-job.Error:
		if ok {

			return nil, err
		}
	}

	return nil, fmt.Errorf("unexpected error: no return from select")
}

func convertToProtoHoldersResponse(data *model.HoldersResponse) *gmgn_parser.HoldersResponse {
	holders := make([]*gmgn_parser.HoldersResponseDataContent, len(data.Data.List))
	for i, holder := range data.Data.List {
		holders[i] = convertToProtoHoldersContent(holder)
	}

	return &gmgn_parser.HoldersResponse{
		Code: data.Code,
		Msg:  data.Msg,
		Data: &gmgn_parser.HoldersResponseData{
			Content: holders,
		},
	}
}

func convertToProtoHoldersContent(p model.HoldersResponseData) *gmgn_parser.HoldersResponseDataContent {
	return &gmgn_parser.HoldersResponseDataContent{
		Address:              p.Address,
		AccountAddress:       p.AccountAddress,
		AddrType:             p.AddrType,
		AmountCur:            p.AmountCur,
		UsdValue:             p.UsdValue,
		CostCur:              p.CostCur,
		SellAmountCur:        p.SellAmountCur,
		SellAmountPercentage: p.SellAmountPercentage,
		SellVolumeCur:        p.SellVolumeCur,
		BuyVolumeCur:         p.BuyVolumeCur,
		BuyAmountCur:         p.BuyAmountCur,
		NetflowUsd:           p.NetflowUsd,
		NetflowAmount:        p.NetflowAmount,
		BuyTxCountCur:        p.BuyTxCountCur,
		SellTxCountCur:       p.SellTxCountCur,
		WalletTagV2:          p.WalletTagV2,
		ActiveBetween:        p.ActiveBetween,
	}
}
