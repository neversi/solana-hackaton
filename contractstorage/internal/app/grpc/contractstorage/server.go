package contractstorage

import (
	"context"

	"google.golang.org/grpc/credentials/insecure"

	"github.com/neversi/solana-hackaton/contractstorage/internal/config"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

// Register gRPC service
func (s *Server) Register(ctx context.Context, mux *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterContractStorageServer(register, s)

	dialOptions := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := pb.RegisterContractStorageHandlerFromEndpoint(ctx, mux, s.serverEndpoint, dialOptions); err != nil {
		return err
	}

	return nil
}

// StorageContract - ...
type StorageContract interface {
	SaveAndGetEthContractsByAddresses(ctx context.Context, addresses []models.ContractRequest) ([]models.ETHContract, []models.ETHContract, error)
	SaveSOLContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.SOLContract, []models.SOLContract, error)

	GetETHContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.ETHContract, error)
	GetSOLContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.SOLContract, error)

	GetToken(ctx context.Context, token models.TokenRequest) (*models.Token, error)
	GetSolanaToken(ctx context.Context, address string) (*models.Token, bool, error)

	// Новые методы для поиска и Jupiter API
	SearchSolanaTokens(ctx context.Context, address, name string) ([]models.SOLContract, error)
	FetchJupiterTokens(ctx context.Context, fetchFullInfo bool, page, pageSize int32) ([]models.SOLContract, []models.SOLContract, int32, error)

	// Новая пагинация по имени из кеша
	ListSolanaTokensPaginated(ctx context.Context, page, pageSize int32) ([]models.SOLContract, uint32, int32, error)

	ListETHContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error)
	ListSOLContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error)
}

// Server gRPC service
type Server struct {
	pb.UnimplementedContractStorageServer
	logger          scratchLogger.Logger
	config          *config.Config
	storageContract StorageContract
	serverEndpoint  string
}

func NewServer(
	logger scratchLogger.Logger,
	config *config.Config,
	storageContract StorageContract,
	serverEndpoint string,
) *Server {
	return &Server{
		logger:          logger,
		config:          config,
		storageContract: storageContract,
		serverEndpoint:  serverEndpoint,
	}
}
