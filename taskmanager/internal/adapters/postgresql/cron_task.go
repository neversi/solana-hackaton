package postgresql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// CreateCronTask создает новую запись крон
func (s *Store) CreateCronTask(ctx context.Context, params *models.CronTask) (*models.CronTask, error) {
	const query = `
		INSERT INTO cron_tasks (
			task_payload, service, priority, interval, source
		) VALUES (
			$1, $2, $3, $4, $5
		) RETURNING id, updated_at, created_at`

	row := s.queryRow(ctx, query, s.Master,
		params.TaskParams.TaskPayload,
		params.TaskParams.Request.Service,
		params.TaskParams.Priority,
		pgtype.Interval{
			Microseconds: params.Interval.Microseconds(),
			Valid:        true,
		},
		params.TaskParams.Source,
	)

	if err := row.Scan(
		&params.Id,
		&params.UpdatedAt,
		&params.CreatedAt,
	); err != nil {
		return nil, err
	}

	return params, nil
}

// GetCronTask возвращает крон задачу по id
func (s *Store) GetCronTask(ctx context.Context, id int) (*models.CronTask, error) {
	const query = `
		SELECT 
		    id, task_payload, service, priority, interval, source, updated_at, created_at
		FROM 
		    cron_tasks
		WHERE 
		    id = $1
		LIMIT 1`

	row := s.queryRow(ctx, query, s.Master, id)

	cronTask, err := scanCronTaskRow(row)
	if err != nil {
		return nil, fmt.Errorf("GetCronTask: %w", err)
	}

	return cronTask, nil
}

func (s *Store) GetCronTasks(ctx context.Context, start, end int) ([]*models.CronTask, error) {
	const query = `
		SELECT 
		    id, task_payload, service, priority, interval, source, updated_at, created_at
		FROM 
		    cron_tasks
		WHERE 
		    id BETWEEN $1 AND $2`

	rows, err := s.query(ctx, query, s.Master, start, end)
	if err != nil {
		return nil, fmt.Errorf("GetCronTasks: %w", err)
	}
	defer rows.Close()

	var tasks []*models.CronTask

	for rows.Next() {
		cronTask, err := scanCronTaskRow(rows)
		if err != nil {
			return nil, fmt.Errorf("GetCronTasks scan: %w", err)
		}
		tasks = append(tasks, cronTask)
	}

	return tasks, nil
}

// UpdateCronTask обновляет существующую крон задачу
func (s *Store) UpdateCronTask(ctx context.Context, id int, newInterval time.Duration) error {
	const query = `
		UPDATE cron_tasks
		SET
		    interval = $1,
		    updated_at = NOW()
		WHERE id = $2`

	cmd, err := s.exec(ctx, query, s.Master,
		pgtype.Interval{
			Microseconds: newInterval.Microseconds(),
			Valid:        true,
		},
		id,
	)

	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("cron task not found: %d", id)
	}

	if err != nil {
		return fmt.Errorf("UpdateCronTask: %w", err)
	}

	return nil
}

// DeleteCronTask удаляет крон задачу по id
func (s *Store) DeleteCronTask(ctx context.Context, id int) error {
	const query = `
		DELETE FROM
		    cron_tasks
		WHERE 
		    id = $1`

	result, err := s.exec(ctx, query, s.Master, id)
	if err != nil {
		return fmt.Errorf("DeleteCronTask: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("cron task not found: %d", id)
	}

	return nil
}

func (s *Store) GetCronTasksCount(ctx context.Context) (int, error) {
	var count int
	err := s.queryRow(ctx, "SELECT id FROM cron_tasks ORDER BY id DESC LIMIT 1", s.Master).Scan(&count)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}

		return 0, fmt.Errorf("GetCronTasksCount: %w", err)
	}
	return count, nil
}

func scanCronTaskRow(row pgx.Row) (*models.CronTask, error) {
	cronTask := models.CronTask{
		TaskParams: &models.CreateTaskParams{
			Request: &tmcron.CreateCronTaskRequest{},
		},
	}
	var interval pgtype.Interval

	err := row.Scan(
		&cronTask.Id,
		&cronTask.TaskParams.TaskPayload,
		&cronTask.TaskParams.Request.Service,
		&cronTask.TaskParams.Priority,
		&interval,
		&cronTask.TaskParams.Source,
		&cronTask.UpdatedAt,
		&cronTask.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	cronTask.Interval = time.Duration(interval.Microseconds) * time.Microsecond

	return &cronTask, nil
}
