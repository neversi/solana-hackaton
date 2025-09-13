package swap

import (
	"context"

	"github.com/neversi/solana-hackaton/swaps/internal/models"
	pb "github.com/neversi/solana-hackaton/swaps/pkg/pb/swaps"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Register gRPC service
func (s *Server) Register(ctx context.Context, mux *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterSwapsServer(register, s)

	dialOptions := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	if err := pb.RegisterSwapsHandlerFromEndpoint(ctx, mux, s.serverEndpoint, dialOptions); err != nil {
		return err
	}

	return nil
}

// Swaps ...
type Swaps interface {
	SignSwap(ctx context.Context, req *pb.SignSwapRequest) (models.SwapResult, error)
}

// Server gRPC service
type Server struct {
	pb.UnimplementedSwapsServer
	logger         scratchLogger.Logger
	serverEndpoint string
	swaps          Swaps
}

// NewServer ...
func NewServer(
	logger scratchLogger.Logger,
	serverEndpoint string,
	swaps Swaps,
) *Server {
	return &Server{
		logger:         logger,
		serverEndpoint: serverEndpoint,
		swaps:          swaps,
	}
}
