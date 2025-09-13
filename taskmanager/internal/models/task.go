package models

import (
	"fmt"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/types"
	cronpb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"

	"github.com/jackc/pgx/v5/pgtype"
)

type UUID pgtype.UUID

func (u UUID) String() string {
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		u.Bytes[0:4],
		u.Bytes[4:6],
		u.Bytes[6:8],
		u.Bytes[8:10],
		u.Bytes[10:16])
}

type Task struct {
	Id            UUID
	TaskPayload   map[string]any
	Status        types.TaskStatus
	Service       string
	Priority      types.Priority
	ResultPayload *map[string]any
	FailureReason *string
	UpdatedAt     time.Time
	CreatedAt     time.Time
}

type CronTask struct {
	Id         int
	TaskParams *CreateTaskParams
	Interval   time.Duration
	UpdatedAt  time.Time
	CreatedAt  time.Time
}

type CreateTaskParams struct {
	Request     *cronpb.CreateCronTaskRequest
	TaskPayload map[string]any
	Priority    types.Priority
	Interval    time.Duration
	Source      types.TaskSource
}

type TaskResult struct {
	ResultPayload map[string]any
	FailureReason *string
}

type UpdateTaskStatusRequest struct {
	TaskId     UUID
	TaskStatus types.TaskStatus
}

type UpdateTaskResultRequest struct {
	TaskId UUID
	Result TaskResult
}
