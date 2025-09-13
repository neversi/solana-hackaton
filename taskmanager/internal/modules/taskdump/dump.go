package taskdump

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/internal/types"
	"github.com/neversi/solana-hackaton/taskmanager/internal/utils"
	tmpb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"

	"gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Store interface {
	GetCronTasks(ctx context.Context, start, end int) ([]*models.CronTask, error)
	GetCronTasksCount(ctx context.Context) (int, error)
}

type TaskModule interface {
	RunCronTask(ctx context.Context, params *models.CronTask) error
}

type TaskManagerCronService struct {
	logger     logger.Logger
	conf       config.Cron
	store      Store
	taskModule TaskModule
}

func New(logger logger.Logger, conf config.Cron, store Store, taskModule TaskModule) *TaskManagerCronService {
	return &TaskManagerCronService{
		logger:     logger,
		conf:       conf,
		store:      store,
		taskModule: taskModule,
	}
}

func (t *TaskManagerCronService) DumpAllTasks(ctx context.Context) error {
	tasksCount, err := t.store.GetCronTasksCount(ctx)
	if err != nil {
		return fmt.Errorf("failed to dump all tasks: %w", err)
	}

	chunkCount := (tasksCount + t.conf.DumpChunkSize - 1) / t.conf.DumpChunkSize
	errCh := make(chan error, chunkCount)

	var wg sync.WaitGroup

	for i := 0; i < tasksCount; i += t.conf.DumpChunkSize {
		start := i + 1
		end := min(i+t.conf.DumpChunkSize, tasksCount)

		wg.Add(1)

		go func(start, end int) {
			defer wg.Done()

			tasks, err := t.store.GetCronTasks(ctx, start, end)
			if err != nil {
				errCh <- fmt.Errorf("failed to dump all tasks: %w", err)
				return
			}

			for _, task := range tasks {
				req, err := convertCronTaskToCreateTaskRequest(task)
				if err != nil {
					errCh <- fmt.Errorf("failed to dump all tasks: %w", err)
					return
				}

				task.TaskParams.Request = req
				if err = t.taskModule.RunCronTask(ctx, task); err != nil {
					errCh <- fmt.Errorf("failed to dump task: %w", err)
				}
			}
		}(start, end)
	}

	go func() {
		wg.Wait()
		close(errCh)
	}()

	for err := range errCh {
		return fmt.Errorf("failed to dump all tasks: %w", err)
	}

	return nil
}

// convertCronTaskToCreateTaskRequest ...
func convertCronTaskToCreateTaskRequest(task *models.CronTask) (*pb.CreateCronTaskRequest, error) {

	payload, err := utils.MapToProtoPayload(task.TaskParams.TaskPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task payload: %v", err)
	}

	sourcePb, err := convertSourceToPbSource(task.TaskParams.Source)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task source: %v", err)
	}

	response := &pb.CreateCronTaskRequest{
		Source:   sourcePb,
		Payload:  payload,
		Service:  task.TaskParams.Request.Service,
		Priority: 1,
		Interval: task.Interval.String(),
	}

	return response, nil
}

// convertSourceToPbSource ...
func convertSourceToPbSource(source types.TaskSource) (tmpb.Source, error) {
	switch source {
	case types.SOURCE_GMGN:
		return tmpb.Source_SOURCE_GMGN, nil
	case types.SOURCE_DEX_SCREENER:
		return tmpb.Source_SOURCE_DEX_SCREENER, nil
	}

	return tmpb.Source_SOURCE_DEX_SCREENER, errors.New("invalid source type")
}
