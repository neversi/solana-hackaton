package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseTokenMcap(ctx context.Context, req *pb.TokenMcapRequest) (*pb.TokenMcapResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := &worker_pool.TokenMcapParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.TokenMcapResponse, 1),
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
			ans := ConvertToProtoTokenMcapResponse(res)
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

func ConvertToProtoTokenMcapResponse(tokenMcap *model.TokenMcapResponse) *pb.TokenMcapResponse {
	resp := &pb.TokenMcapResponse{
		Code:         tokenMcap.Code,
		Reason:       tokenMcap.Reason,
		Message:      tokenMcap.Message,
		Data:         convertToProtoTokenMcapData(tokenMcap.Data),
		TokenAddress: tokenMcap.TokenAddress,
	}

	return resp
}

func convertToProtoTokenMcapData(data model.TokenMcapData) *pb.TokenMcapData {
	candles := make([]*pb.TokenMcapCandle, len(data.List))
	for i, candle := range data.List {
		candles[i] = &pb.TokenMcapCandle{
			Time:   candle.Time,
			Open:   candle.Open,
			Close:  candle.Close,
			High:   candle.High,
			Low:    candle.Low,
			Volume: candle.Volume,
			Source: candle.Source,
			Amount: candle.Amount,
		}
	}

	return &pb.TokenMcapData{
		List: candles,
	}
}
