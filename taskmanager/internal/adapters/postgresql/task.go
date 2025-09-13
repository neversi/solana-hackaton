package postgresql

import (
	"context"
	"fmt"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// CreateTask создает новую запись о задании
func (s *Store) CreateTask(ctx context.Context, task *models.CreateTaskParams) (*models.Task, error) {
	const query = `
		INSERT INTO tasks (
			task_payload, service, priority
		) VALUES (
			$1, $2, $3
		) RETURNING id, task_payload, status, service, priority, updated_at, created_at`

	taskId := pgtype.UUID{}
	var newTask models.Task

	err := s.queryRow(ctx, query, s.Master,
		task.TaskPayload,
		task.Request.Service,
		task.Priority,
	).Scan(
		&taskId,
		&newTask.TaskPayload,
		&newTask.Status,
		&newTask.Service,
		&newTask.Priority,
		&newTask.UpdatedAt,
		&newTask.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateTask: %w", err)
	}

	newTask.Id = models.UUID(taskId)

	return &newTask, nil
}

// UpdateTaskStatus обновляет статус задания
func (s *Store) UpdateTaskStatus(ctx context.Context, req *pb.TaskServiceResponse) error {
	const query = `
		UPDATE tasks
		SET status = $1, failure_reason = $2, updated_at = $3
		WHERE id = $4`

	id, err := uuid.Parse(req.TaskId)
	if err != nil {
		return fmt.Errorf("UpdateTaskStatus: %w", err)

	}

	var pgUUID pgtype.UUID
	copy(pgUUID.Bytes[:], id[:])
	pgUUID.Valid = true

	result, err := s.exec(ctx, query, s.Master, req.Status.String(), req.FailureReason, time.Now(), pgUUID)
	if err != nil {
		return fmt.Errorf("UpdateTaskStatus: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrTaskNotFound
	}

	return nil
}

// UpdateTaskResult результат задания
func (s *Store) UpdateTaskResult(ctx context.Context, taskId models.UUID, taskResult *models.TaskResult) error {
	const query = `
		UPDATE tasks
		SET result_payload = $2, failure_reason = $3
		WHERE id = $1`

	result, err := s.exec(ctx, query, s.Master, pgtype.UUID(taskId), taskResult.ResultPayload, taskResult.FailureReason)
	if err != nil {
		return fmt.Errorf("UpdateTaskResult: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrTaskNotFound
	}

	return nil
}

// GetTask возвращает задание по id
func (s *Store) GetTaskById(ctx context.Context, id models.UUID) (*models.Task, error) {
	const query = `
		SELECT 
			id, task_payload, status, service, priority, failure_reason
		FROM 
			tasks
		WHERE 
			id = $1
		LIMIT 1`

	row := s.queryRow(ctx, query, s.Master, pgtype.UUID(id))

	var taskId pgtype.UUID
	task := &models.Task{}
	err := row.Scan(
		&taskId,
		&task.TaskPayload,
		&task.Status,
		&task.Service,
		&task.Priority,
		&task.FailureReason,
	)
	if err != nil {
		return nil, fmt.Errorf("GetTaskById: %w", err)
	}
	task.Id = models.UUID(taskId)

	return task, nil
}
