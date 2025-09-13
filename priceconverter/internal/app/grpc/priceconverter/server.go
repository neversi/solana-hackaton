package priceconverter

import (
	"context"

	"github.com/neversi/solana-hackaton/priceconverter/internal/models"

	"github.com/neversi/solana-hackaton/priceconverter/internal/config"
	pb "github.com/neversi/solana-hackaton/priceconverter/pkg/pb/priceconverter"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

// Register gRPC service
func (s *Server) Register(_ context.Context, _ *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterPriceConverterServer(register, s)
	return nil
}

// PriceConverter - ...
type PriceConverter interface {
	// GetERCTokenInfo(tokenAddress string) (*models.ERCTokenPriceResponse, error)
	// GetERCTokenAmount(tokenAddress, usdAmount string) (string, error)
	// GetERCUSDAmount(ctx context.Context, decimal uint8, tokenAddress, tokenAmount string) (string, error)

	GetSOLTokenInfo(tokenAddress string) (*models.SOLTokenPriceResponse, error)
	GetSOLTokenAmount(tokenAddress, usdAmount string, timestamp uint64) (string, error)
	GetSOLUSDAmount(tokenAddress, tokenAmount string, timestamp uint64) (string, error)
}

// Server gRPC service
type Server struct {
	pb.UnimplementedPriceConverterServer
	logger         scratchLogger.Logger
	config         *config.Config
	priceConverter PriceConverter
}

func NewServer(logger scratchLogger.Logger, config *config.Config, priceConverter PriceConverter) *Server {
	return &Server{
		logger:         logger,
		config:         config,
		priceConverter: priceConverter,
	}
}
