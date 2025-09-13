package accountmanager

import (
	"context"

	"github.com/gagliardetto/solana-go"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/neversi/solana-hackaton/solanafilter/internal/modules/accountmanager"
	pb "github.com/neversi/solana-hackaton/solanafilter/pkg/pb/accountmanager"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedAccountManagerServer
	logger         scratchLogger.Logger
	accountManager *accountmanager.AccountManager
}

func NewServer(logger scratchLogger.Logger, accountManager *accountmanager.AccountManager) *Server {
	return &Server{
		logger:         logger,
		accountManager: accountManager,
	}
}

// Register gRPC service
func (s *Server) Register(_ context.Context, _ *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterAccountManagerServer(register, s)
	return nil
}

func (s *Server) GetMultipleAccountRaw(ctx context.Context, req *pb.GetAccountRequest) (*pb.GetAccountResponse, error) {
	accs := make([]solana.PublicKey, len(req.Accounts))
	for i := range req.Accounts {
		accs[i] = solana.PublicKeyFromBytes(req.Accounts[i])
	}

	data, err := s.accountManager.GetAccounts(ctx, accs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get accounts: %v", err)
	}

	resp := pb.GetAccountResponse{
		AccountsData: make(map[string][]byte, len(data)),
	}

	for acc, body := range data {
		resp.AccountsData[acc.String()] = body
	}

	return &resp, nil
}
