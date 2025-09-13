package service

import (
	"context"
	"errors"
	"fmt"

	pb "github.com/neversi/solana-hackaton/taskproducer/pkg/pb/taskproducer"
)

func (s *Server) Produce(ctx context.Context, req *pb.ProduceRequest) (*pb.ProduceResponse, error) {
	const fn = "grpc:Produce"
	log := s.logger.GetSlogLogger().With("fn", fn)
	if req.RespType == pb.RespType_RESP_TYPE_UNSPECIFIED {
		return nil, errors.New("response type unspecified")
	}
	if len(req.RawJson) == 0 {
		return nil, errors.New("empty raw json")
	}

	if err := s.producer.Produce(ctx, req.TaskId, req.RawJson, req.RespType); err != nil {
		log.Error("failed to produce message", "error", err)
		return nil, fmt.Errorf("failed to produce message: %w", err)
	}

	return &pb.ProduceResponse{
		Ok: true,
	}, nil
}
