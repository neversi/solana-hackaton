package taskmanager

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/internal/utils"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Store interface {
	CreateTask(ctx context.Context, task *models.CreateTaskParams) (*models.Task, error)
	GetTaskById(ctx context.Context, taskId models.UUID) (*models.Task, error)
}

type Producer interface {
	ProduceTaskResult(ctx context.Context, result *pb.TaskResponse) error
}

type TaskManagerService struct {
	logger   scratchLogger.Logger
	cfg      *config.Config
	store    Store
	producer Producer
}

func New(
	_ context.Context,
	cfg *config.Config,
	log scratchLogger.Logger,
	store Store,
	producer Producer,
) *TaskManagerService {
	return &TaskManagerService{
		logger:   log,
		cfg:      cfg,
		store:    store,
		producer: producer,
	}
}

func (t *TaskManagerService) CreateTask(ctx context.Context, req *models.CreateTaskParams) (*models.Task, error) {
	newTask, err := t.store.CreateTask(ctx, req)
	if err != nil {
		t.logger.Error(ctx, "Failed to create task", "error", err)
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	pbTask, err := utils.ConvertToPbTask(newTask)
	if err != nil {
		t.logger.Error(ctx, "Failed to convert task to protobuf", "error", err)
		return nil, fmt.Errorf("failed to convert task to protobuf: %w", err)
	}

	if err = t.producer.ProduceTaskResult(ctx, pbTask); err != nil {
		t.logger.Error(ctx, "Failed to send task created event", "error", err)
		return nil, fmt.Errorf("failed to send task created event: %w", err)
	}

	return newTask, nil
}

func (t *TaskManagerService) GetTaskById(ctx context.Context, taskId models.UUID) (*models.Task, error) {
	task, err := t.store.GetTaskById(ctx, taskId)
	if err != nil {
		t.logger.Error(ctx, "Failed to get task by ID", "error", err, "taskId", taskId)
		return nil, fmt.Errorf("failed to get task by ID: %w", err)
	}
	return task, nil
}
