package scheduler_test

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	scratchcron "gitlab.owlidar.com/owl/scratch/pkg/cron"
)

// Mock implementations
type mockStore struct {
	mu        sync.RWMutex
	cronTasks map[int]*models.CronTask
	nextID    int
}

func newMockStore() *mockStore {
	return &mockStore{
		cronTasks: make(map[int]*models.CronTask),
		nextID:    1,
	}
}

func (m *mockStore) CreateCronTask(ctx context.Context, params *models.CronTask) (*models.CronTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	params.Id = m.nextID
	params.CreatedAt = time.Now()
	params.UpdatedAt = time.Now()
	m.cronTasks[m.nextID] = params
	m.nextID++

	return params, nil
}

func (m *mockStore) GetCronTask(ctx context.Context, id int) (*models.CronTask, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	task, exists := m.cronTasks[id]
	if !exists {
		return nil, errors.New("cron task not found")
	}
	return task, nil
}

func (m *mockStore) UpdateCronTask(ctx context.Context, id int, newInterval time.Duration) (*models.CronTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.cronTasks[id]; !exists {
		return nil, errors.New("cron task not found")
	}

	newTask := m.cronTasks[id]
	newTask.Interval = newInterval
	newTask.UpdatedAt = time.Now()
	m.cronTasks[id] = newTask
	return newTask, nil
}

func (m *mockStore) DeleteCronTask(ctx context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.cronTasks[id]; !exists {
		return errors.New("cron task not found")
	}

	delete(m.cronTasks, id)
	return nil
}

type mockTaskManagerClient struct{}

func (m *mockTaskManagerClient) CreateTask(ctx context.Context, in *pb.TaskRequest) (*pb.TaskResponse, error) {
	return &pb.TaskResponse{TaskId: "test-task-id"}, nil
}

type mockCron struct {
	entries map[string]*scratchcron.Entry
}

func newMockCron() *mockCron {
	return &mockCron{
		entries: make(map[string]*scratchcron.Entry),
	}
}

func (m *mockCron) AddJobFunc(schedule time.Duration, cmd func(ctx context.Context) error) *scratchcron.Entry {
	// Create a mock entry for testing
	return &scratchcron.Entry{}
}

// func TestCronScheduler_UpdateCronTask(t *testing.T) {
// 	ctx := context.Background()
// 	logger := logger.InitLogger(ctx, "DEBUG")
// 	store := newMockStore()
// 	client := &mockTaskManagerClient{}
// 	cron := newMockCron()

// 	scheduler := scheduler.NewCronScheduler(logger, client, store, cron)

// 	// Create initial task
// 	params := &models.CreateTaskParams{
// 		Request: &cronpb.CreateCronTaskRequest{
// 			Service: "test-service",
// 		},
// 		TaskPayload: map[string]any{"test": "data"},
// 		Priority:    types.PriorityMedium,
// 		Interval:    time.Minute,
// 	}

// 	cronTask, err := scheduler.CreateCronTask(ctx, params)
// 	if err != nil {
// 		t.Fatalf("Failed to create cron task: %v", err)
// 	}

// 	// Update the task
// 	newInterval := time.Minute * 5
// 	err = scheduler.UpdateCronTask(ctx, uint64(cronTask.Id), newInterval)
// 	if err != nil {
// 		t.Fatalf("Failed to update cron task: %v", err)
// 	}

// 	// Verify the task was updated
// 	updatedTask, err := scheduler.GetCronTask(ctx, uint64(cronTask.Id))
// 	if err != nil {
// 		t.Fatalf("Failed to get updated cron task: %v", err)
// 	}

// 	if updatedTask.Interval != newInterval {
// 		t.Errorf("Expected interval %v, got %v", newInterval, updatedTask.Interval)
// 	}
// }

// func TestCronScheduler_DeleteCronTask(t *testing.T) {
// 	ctx := context.Background()
// 	logger := logger.InitLogger(ctx, "DEBUG")
// 	store := newMockStore()
// 	client := &mockTaskManagerClient{}
// 	cron := newMockCron()

// 	scheduler := scheduler.NewCronScheduler(logger, client, store, cron)

// 	// Create initial task
// 	params := &models.CreateTaskParams{
// 		Request: &cronpb.CreateCronTaskRequest{
// 			Service: "test-service",
// 		},
// 		TaskPayload: map[string]any{"test": "data"},
// 		Priority:    types.PriorityMedium,
// 		Interval:    time.Minute,
// 	}

// 	cronTask, err := scheduler.CreateCronTask(ctx, params)
// 	if err != nil {
// 		t.Fatalf("Failed to create cron task: %v", err)
// 	}

// 	// Delete the task
// 	err = scheduler.DeleteCronTask(ctx, uint64(cronTask.Id))
// 	if err != nil {
// 		t.Fatalf("Failed to delete cron task: %v", err)
// 	}

// 	// Verify the task was deleted
// 	_, err = scheduler.GetCronTask(ctx, uint64(cronTask.Id))
// 	if err == nil {
// 		t.Error("Expected error when getting deleted cron task, but got none")
// 	}
// }

// func TestCronScheduler_UpdateNonExistentTask(t *testing.T) {
// 	ctx := context.Background()
// 	logger := logger.InitLogger(ctx, "DEBUG")
// 	store := newMockStore()
// 	client := &mockTaskManagerClient{}
// 	cron := newMockCron()

// 	scheduler := scheduler.NewCronScheduler(logger, client, store, cron)

// 	// Try to update non-existent task
// 	err := scheduler.UpdateCronTask(ctx, 999, time.Minute*5)
// 	if err == nil {
// 		t.Error("Expected error when updating non-existent cron task, but got none")
// 	}
// }

// func TestCronScheduler_DeleteNonExistentTask(t *testing.T) {
// 	ctx := context.Background()
// 	logger := logger.InitLogger(ctx, "DEBUG")
// 	store := newMockStore()
// 	client := &mockTaskManagerClient{}
// 	cron := newMockCron()

// 	scheduler := scheduler.NewCronScheduler(logger, client, store, cron)

// 	// Try to delete non-existent task
// 	err := scheduler.DeleteCronTask(ctx, 999)
// 	if err == nil {
// 		t.Error("Expected error when deleting non-existent cron task, but got none")
// 	}
// }
