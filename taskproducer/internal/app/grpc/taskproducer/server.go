package service

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/neversi/solana-hackaton/taskproducer/internal/config"
	pb "github.com/neversi/solana-hackaton/taskproducer/pkg/pb/taskproducer"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc"
)

type Producer interface {
	Produce(ctx context.Context, taskId string, data []byte, tp pb.RespType) error
}

type Server struct {
	pb.UnimplementedTaskProducerServer
	producer Producer

	config *config.Config
	logger scratchLogger.Logger
}

func NewServer(logger scratchLogger.Logger, config *config.Config, producer Producer) *Server {
	return &Server{
		logger:   logger,
		config:   config,
		producer: producer,
	}
}

// Register gRPC service
func (s *Server) Register(_ context.Context, _ *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterTaskProducerServer(register, s)

	return nil
}
