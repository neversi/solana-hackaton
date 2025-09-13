package orders

import (
	"context"

	"github.com/neversi/solana-hackaton/order/internal/models"
	"github.com/neversi/solana-hackaton/order/internal/modules/pnl"
	pb "github.com/neversi/solana-hackaton/order/pkg/pb/order"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Register gRPC service
func (s *Server) Register(ctx context.Context, mux *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterOrderServiceServer(register, s)

	dialOptions := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	if err := pb.RegisterOrderServiceHandlerFromEndpoint(ctx, mux, s.serverEndpoint, dialOptions); err != nil {
		return err
	}

	return nil
}

// Orders ...
type Orders interface {
	Buy(ctx context.Context, traderAddress, tokenAddress string, buyAmount int64, decimals int64) (float64, error)
	Sell(ctx context.Context, traderAddress, tokenAddress string, sellAmount int64, decimals int64) (float64, error)
	GetOrders(ctx context.Context, trader string) ([]models.Order, error)
}

// Server gRPC service
type Server struct {
	pb.UnimplementedOrderServiceServer
	logger         scratchLogger.Logger
	serverEndpoint string
	orders         Orders
	pnlPricer      *pnl.Service
}

// NewServer ...
func NewServer(
	logger scratchLogger.Logger,
	serverEndpoint string,
	orders Orders,
) *Server {
	return &Server{
		logger:         logger,
		serverEndpoint: serverEndpoint,
		orders:         orders,
	}
}
