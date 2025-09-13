package taskdump_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/internal/modules/taskdump"
	"github.com/neversi/solana-hackaton/taskmanager/internal/types"
	"github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"
	"gitlab.owlidar.com/owl/scratch/pkg/cron"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
)

const (
	tenthSecond = time.Second / 10
)

func TestDumpAllTasks(t *testing.T) {
	ctx := context.Background()

	l := logger.InitLogger(context.Background(), "DEBUG")
	c := cron.New(func(err any) { t.Log(err) })

	const sampleTasksCount = 10
	sampleTasks := make([]*models.CronTask, 0, sampleTasksCount)
	for i := range sampleTasksCount {
		sampleTasks = append(sampleTasks, getTestTask(i))
	}
	store := mockStore{tasks: sampleTasks}

	taskComplete := make([]bool, sampleTasksCount)
	wg := &sync.WaitGroup{}
	wg.Add(sampleTasksCount)
	tmModule := mockTmModule{tasksComplete: taskComplete, wg: wg}

	dumpModule := taskdump.New(l, config.Cron{DumpChunkSize: 2}, &store, &tmModule)
	err := dumpModule.DumpAllTasks(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	c.Start(ctx)
	defer c.Stop()

	select {
	case <-time.After(tenthSecond):
		t.Fatal("expected all tasks dumped and run")
	case <-wait(wg):
	}

}

type mockStore struct {
	tasks []*models.CronTask
}

func (m *mockStore) GetCronTasksCount(ctx context.Context) (int, error) {
	return len(m.tasks), nil
}

func (m *mockStore) GetCronTasks(ctx context.Context, start, end int) ([]*models.CronTask, error) {
	return m.tasks[start-1 : end], nil
}

func getTestTask(id int) *models.CronTask {
	return &models.CronTask{
		Id: id,
		TaskParams: &models.CreateTaskParams{
			TaskPayload: map[string]any{
				"test": fmt.Sprintf("test_%d", id),
				"id":   id,
			},
			Request:  &tmcron.CreateCronTaskRequest{Service: fmt.Sprintf("test_service_%d", id)},
			Priority: types.PriorityMedium,
		},
		Interval:  tenthSecond / 10,
		UpdatedAt: time.Now(),
		CreatedAt: time.Now(),
	}
}

type mockTmModule struct {
	tasksComplete []bool
	wg            *sync.WaitGroup
}

func (m *mockTmModule) CreateCronTask(ctx context.Context, task *models.CreateTaskParams) (*models.CronTask, error) {
	id := task.TaskPayload["id"].(int)
	if m.tasksComplete[id] {
		return nil, nil
	}
	m.tasksComplete[id] = true
	m.wg.Done()
	return nil, nil
}

func (m *mockTmModule) RunCronTask(ctx context.Context, task *models.CronTask) error {
	return nil
}

func wait(wg *sync.WaitGroup) chan bool {
	ch := make(chan bool)
	go func() {
		wg.Wait()
		ch <- true
	}()
	return ch
}
