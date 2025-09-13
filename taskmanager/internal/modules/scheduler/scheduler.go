package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	cronpb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"
	scratchcron "gitlab.owlidar.com/owl/scratch/pkg/cron"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

// Store ...
type Store interface {
	CreateCronTask(ctx context.Context, params *models.CronTask) (*models.CronTask, error)
	GetCronTask(ctx context.Context, id int) (*models.CronTask, error)
	UpdateCronTask(ctx context.Context, id int, newInterval time.Duration) error
	DeleteCronTask(ctx context.Context, id int) error
}

// TaskManagerClient ...
type TaskManagerClient interface {
	CreateTask(ctx context.Context, in *pb.TaskRequest) (*pb.TaskResponse, error)
}

// Cron ...
type Cron interface {
	AddJobFunc(schedule time.Duration, cmd func(ctx context.Context) error) *scratchcron.Entry
}

// CronScheduler ...
type CronScheduler struct {
	logger scratchLogger.Logger
	store  Store
	client TaskManagerClient
	cron   Cron

	mu    sync.Mutex
	tasks map[int]*scratchcron.Entry
}

// NewCronScheduler ...
func NewCronScheduler(
	logger scratchLogger.Logger,
	client TaskManagerClient,
	store Store,
	cron Cron,
) *CronScheduler {
	return &CronScheduler{
		logger: logger,
		client: client,
		store:  store,
		cron:   cron,
		tasks:  make(map[int]*scratchcron.Entry),
	}
}

// RunCronTask ....
func (cs *CronScheduler) RunCronTask(ctx context.Context, task *models.CronTask) error {
	entry := cs.cron.AddJobFunc(task.Interval, func(ctx context.Context) error {
		cs.requestTm(ctx, task.TaskParams.Request)
		return nil
	})

	cs.mu.Lock()
	cs.tasks[task.Id] = entry
	cs.mu.Unlock()

	return nil
}

// CreateCronTask ....
func (cs *CronScheduler) CreateCronTask(ctx context.Context, params *models.CreateTaskParams) (*models.CronTask, error) {
	if params.Request.RunOnceNow {
		cs.requestTm(ctx, params.Request)
	}

	entry := cs.cron.AddJobFunc(params.Interval, func(ctx context.Context) error {
		cs.requestTm(ctx, params.Request)
		return nil
	})

	cronTask := &models.CronTask{
		TaskParams: params,
		Interval:   params.Interval,
	}

	cronTask, err := cs.store.CreateCronTask(ctx, cronTask)
	if err != nil {
		return nil, err
	}

	cs.mu.Lock()
	cs.tasks[cronTask.Id] = entry
	cs.mu.Unlock()

	return cronTask, nil
}

// GetCronTask ....
func (cs *CronScheduler) GetCronTask(ctx context.Context, cronTaskID uint64) (*models.CronTask, error) {
	return cs.store.GetCronTask(ctx, int(cronTaskID))
}

// UpdateCronTask ....
func (cs *CronScheduler) UpdateCronTask(ctx context.Context, cronTaskID uint64, newInterval time.Duration) error {
	if err := cs.store.UpdateCronTask(ctx, int(cronTaskID), newInterval); err != nil {
		return fmt.Errorf("failed to update cron task in store: %w", err)
	}

	cs.mu.Lock()
	if entry, exists := cs.tasks[int(cronTaskID)]; exists {
		entry.SetSchedule(newInterval)
	}
	cs.mu.Unlock()

	cs.logger.Info(ctx, "cron task updated successfully",
		"cron_task_id", cronTaskID,
		"new_interval", newInterval.String())

	return nil
}

// DeleteCronTask ...
func (cs *CronScheduler) DeleteCronTask(ctx context.Context, cronTaskID uint64) error {
	cs.mu.Lock()
	if entry, exists := cs.tasks[int(cronTaskID)]; exists {
		entry.Stop()
		delete(cs.tasks, int(cronTaskID))
		cs.logger.Info(ctx, "stopped running cron job", "cron_task_id", cronTaskID)
	}
	cs.mu.Unlock()

	if err := cs.store.DeleteCronTask(ctx, int(cronTaskID)); err != nil {
		return fmt.Errorf("failed to delete cron task from store: %w", err)
	}

	cs.logger.Info(ctx, "cron task deleted successfully", "cron_task_id", cronTaskID)

	return nil
}

// requestTm ...
func (cs *CronScheduler) requestTm(ctx context.Context, cronRequest *cronpb.CreateCronTaskRequest) {
	rsp, err := cs.client.CreateTask(ctx, convertCronRequestToTmRequest(cronRequest))
	if err != nil {
		cs.logger.Error(ctx, "failed to request tm", err.Error())
		return
	}

	cs.logger.Info(ctx, "got tm request, task id", rsp.TaskId)
}

// convertCronRequestToTmRequest ...
func convertCronRequestToTmRequest(cronRequest *cronpb.CreateCronTaskRequest) *pb.TaskRequest {
	return &pb.TaskRequest{
		Source:  cronRequest.Source,
		Payload: cronRequest.Payload,
		Service: cronRequest.Service,
	}
}
