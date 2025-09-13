package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseDailyProfit(ctx context.Context, req *pb.DailyProfitRequest) (*pb.DailyProfitResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := &worker_pool.DailyProfitParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.DailyProfitResponse, 1),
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
			ans := ConvertToProtoDailyProfitResponse(res)
			ans.Meta = req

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

func ConvertToProtoDailyProfitResponse(dailyProfit *model.DailyProfitResponse) *pb.DailyProfitResponse {
	resp := &pb.DailyProfitResponse{
		Code:    dailyProfit.Code,
		Reason:  dailyProfit.Reason,
		Message: dailyProfit.Message,
		Data:    make([]*pb.DailyProfitData, len(dailyProfit.Data)),
	}

	for i, profit := range dailyProfit.Data {
		resp.Data[i] = convertToProtoDailyProfitData(profit)
	}

	return resp
}

func convertToProtoDailyProfitData(data model.DailyProfitData) *pb.DailyProfitData {
	return &pb.DailyProfitData{
		Timestamp: data.Timestamp,
		Profit:    data.Profit,
	}
}
