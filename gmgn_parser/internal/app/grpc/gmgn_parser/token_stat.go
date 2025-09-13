package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseTokenStats(ctx context.Context, req *pb.TokenStatsRequest) (*pb.TokenStatsResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := &worker_pool.TokenStatParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.TokenStatsResponse, 1),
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
			ans := ConvertToProtoTokenStatsResponse(res)
			ans.TokenAddress = req.TokenAddress

			return ans, nil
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

func ConvertToProtoTokenStatsResponse(tokenStats *model.TokenStatsResponse) *pb.TokenStatsResponse {
	resp := &pb.TokenStatsResponse{
		Code:    tokenStats.Code,
		Reason:  tokenStats.Reason,
		Message: tokenStats.Message,
		Data:    convertToProtoTokenStatsData(tokenStats.Data),
	}

	return resp
}

func convertToProtoTokenStatsData(data model.TokenStatsData) *pb.TokenStatsData {
	return &pb.TokenStatsData{
		HolderCount:                   data.HolderCount,
		BluechipOwnerCount:            data.BluechipOwnerCount,
		BluechipOwnerPercentage:       data.BluechipOwnerPercentage,
		SignalCount:                   data.SignalCount,
		DegenCallCount:                data.DegenCallCount,
		TopRatTraderPercentage:        data.TopRatTraderPercentage,
		TopBundlerTraderPercentage:    data.TopBundlerTraderPercentage,
		TopEntrapmentTraderPercentage: data.TopEntrapmentTraderPercentage,
		TopBotDegenPercentage:         data.TopBotDegenPercentage,
		CreatorCreatedCount:           data.CreatorCreatedCount,
	}
}
