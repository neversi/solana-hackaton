package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseWallets(ctx context.Context, req *pb.WalletsRequest) (*pb.WalletsResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := &worker_pool.WalletsParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.WalletsResponse, 1),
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

			return convertToProtoWalletsResponse(res), nil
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

func convertToProtoWalletsResponse(m *model.WalletsResponse) *pb.WalletsResponse {
	ranks := make([]*pb.WalletsRank, len(m.Data.Rank))
	for i, rank := range m.Data.Rank {
		ranks[i] = convertToProtoWalletRank(rank)
	}
	return &pb.WalletsResponse{
		Code: m.Code,
		Msg:  m.Msg,
		Data: &pb.WalletsResponseData{
			Rank: ranks,
		},
	}
}

func convertToProtoWalletRank(m model.WalletsRank) *pb.WalletsRank {
	return &pb.WalletsRank{
		Address:           m.Address,
		WalletAddress:     m.WalletAddress,
		Name:              m.Name,
		Pnl_7D:            float64(m.Pnl7d),
		RealizedProfit_7D: float64(m.RealizedProfit7d),
		Tag:               m.Tag,
		Buy:               m.Buy,
		Sell:              m.Sell,
	}
}
