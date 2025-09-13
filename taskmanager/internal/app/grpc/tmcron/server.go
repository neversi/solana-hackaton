package tmcron

import (
	"context"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"
)

type CronTaskManager interface {
	CreateCronTask(ctx context.Context, params *models.CreateTaskParams) (*models.CronTask, error)
	GetCronTask(ctx context.Context, cronTaskID uint64) (*models.CronTask, error)
	UpdateCronTask(ctx context.Context, cronTaskID uint64, newInterval time.Duration) error
	DeleteCronTask(ctx context.Context, cronTaskID uint64) error
}

type Server struct {
	pb.UnimplementedCronTaskServiceServer
	logger          scratchLogger.Logger
	cronTaskManager CronTaskManager
}

func NewServer(
	logger scratchLogger.Logger,
	cronTaskManager CronTaskManager,
) *Server {
	return &Server{
		logger:          logger,
		cronTaskManager: cronTaskManager,
	}
}

func (s *Server) Register(ctx context.Context, mux *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterCronTaskServiceServer(register, s)
	return nil
}
