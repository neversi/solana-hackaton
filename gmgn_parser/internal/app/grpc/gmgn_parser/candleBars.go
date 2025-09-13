package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseCandleBars(ctx context.Context, req *pb.CandlesRequest) (*pb.CandlesResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := &worker_pool.CandleBarsParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.CandleResponse, 1),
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
			ans := ConvertToProtoCandlesResponse(res)
			ans.Token = req.Token
			ans.Samplecount = req.Samplecount
			ans.Resolution = req.Resolution
			ans.Name = req.Name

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

func ConvertToProtoCandlesResponse(candles *model.CandleResponse) *pb.CandlesResponse {
	resp := &pb.CandlesResponse{
		Code: int32(candles.Code),
		Msg:  candles.Msg,
		Data: &pb.CandlesListResponse{},
	}

	if len(candles.Data) != 0 {
		resp.Data = &pb.CandlesListResponse{
			Candles: make([]*pb.Candle, len(candles.Data)),
		}
		for i, candle := range candles.Data {
			resp.Data.Candles[i] = convertToProtoCandle(candle)
		}
	}

	return resp
}

func convertToProtoCandle(c model.KlineData) *pb.Candle {
	return &pb.Candle{
		Timestamp: c.Time,
		Open:      c.Open,
		High:      c.High,
		Low:       c.Low,
		Close:     c.Close,
		Volume:    c.Volume,
	}
}
