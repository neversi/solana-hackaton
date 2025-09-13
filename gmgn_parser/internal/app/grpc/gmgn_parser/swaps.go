package gmgn_parser

import (
	"context"
	"fmt"
	"strconv"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"

	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseSwaps(ctx context.Context, req *pb.SwapsRequest) (*pb.SwapsResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := &worker_pool.SwapsParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.SwapsResponse, 1),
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
			out := convertToProtoSwapsResponse(res)
			s.logger.Info(ctx, "period check", "period", req.GetPeriod())
			out.Period = req.GetPeriod()

			return out, nil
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

func convertToProtoSwapsResponse(data *model.SwapsResponse) *pb.SwapsResponse {
	ranks := make([]*pb.SwapsRank, len(data.Data.Rank))
	for i, rank := range data.Data.Rank {
		ranks[i] = convertToProtoSwapsRank(rank)
	}
	return &pb.SwapsResponse{
		Code: data.Code,
		Msg:  data.Msg,
		Data: &pb.SwapsResponseData{
			Rank: ranks,
		},
	}
}

func convertToProtoSwapsRank(m model.SwapsRank) *pb.SwapsRank {
	return &pb.SwapsRank{
		Id:                     m.Id,
		Symbol:                 m.Symbol,
		Address:                m.Address,
		Liquidity:              m.Liquidity,
		MarketCap:              m.MarketCap,
		HolderCount:            m.HolderCount,
		LaunchpadStatus:        m.LaunchpadStatus,
		BurnRatio:              convertToFloat64(m.BurnRatio),
		BurnStatus:             m.BurnStatus,
		RenouncedMint:          m.RenouncedMint,
		RenouncedFreezeAccount: m.RenouncedFreezeAccount,
		Top_10HolderRate:       m.Top10HolderRate,
	}
}

func convertToFloat64(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch v := v.(type) {
	case int:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case float32:
		return float64(v)
	case float64:
		return v
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0
		}
		return f
	default:
		return 0
	}
}
