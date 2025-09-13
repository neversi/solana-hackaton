package gmgn_parser

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/adapters/db/postgresql"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/browser"

	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc"
)

type ParseServer struct {
	pb.UnimplementedParsingServiceServer
	logger  scratchLogger.Logger
	browser *browser.Browser
	store   *postgresql.Store
}

func NewServer(logger scratchLogger.Logger, browser *browser.Browser, store *postgresql.Store) *ParseServer {
	return &ParseServer{
		logger:  logger,
		browser: browser,
		store:   store,
	}
}

func (s *ParseServer) Register(_ context.Context, _ *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterParsingServiceServer(register, s)
	return nil
}
