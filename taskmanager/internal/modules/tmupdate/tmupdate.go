package tmupdate

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Store interface {
	UpdateTaskStatus(ctx context.Context, request *pb.TaskServiceResponse) error
}

type TaskManagerService struct {
	logger scratchLogger.Logger
	cfg    *config.Config
	store  Store
}

func New(
	cfg *config.Config,
	log scratchLogger.Logger,
	store Store,
) *TaskManagerService {
	return &TaskManagerService{
		logger: log,
		cfg:    cfg,
		store:  store,
	}
}

func (t *TaskManagerService) UpdateTaskStatusHandle(ctx context.Context, request *pb.TaskServiceResponse) error {
	if err := t.store.UpdateTaskStatus(ctx, request); err != nil {
		t.logger.Error(ctx, "Failed to update task status", "error", err, "taskId", request.TaskId)
		return fmt.Errorf("failed to update task status: %w", err)
	}

	return nil
}
