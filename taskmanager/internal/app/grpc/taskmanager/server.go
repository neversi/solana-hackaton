package taskmanager

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
)

type TaskManager interface {
	CreateTask(ctx context.Context, req *models.CreateTaskParams) (*models.Task, error)
	GetTaskById(ctx context.Context, taskId models.UUID) (*models.Task, error)
}

type Server struct {
	pb.UnimplementedTaskManagerServiceServer
	logger      scratchLogger.Logger
	taskManager TaskManager
}

func NewServer(
	logger scratchLogger.Logger,
	taskManager TaskManager,
) *Server {
	return &Server{
		logger:      logger,
		taskManager: taskManager,
	}
}

func (s *Server) Register(ctx context.Context, mux *runtime.ServeMux, register grpc.ServiceRegistrar) error {
	pb.RegisterTaskManagerServiceServer(register, s)
	return nil
}
