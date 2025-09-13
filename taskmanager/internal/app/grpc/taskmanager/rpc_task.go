package taskmanager

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/internal/types"
	"github.com/neversi/solana-hackaton/taskmanager/internal/utils"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	cronpb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateTask implements the CreateTask RPC method
func (s *Server) CreateTask(ctx context.Context, req *pb.TaskRequest) (*pb.TaskResponse, error) {
	s.logger.Debug(ctx, "CreateTask request received", "service", req.Service)

	if req.Service == "" {
		return nil, status.Error(codes.InvalidArgument, "service is required")
	}

	jsonReq, err := utils.ProtoToJson(req.Payload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to marshal payload: %v", err)
	}

	s.logger.Info(ctx, "initial request", string(jsonReq))

	var taskPayload = map[string]any{}
	err = json.Unmarshal([]byte(jsonReq), &taskPayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmarshal payload: %v", err)
	}

	params := &models.CreateTaskParams{
		TaskPayload: taskPayload,
		Request:     &cronpb.CreateCronTaskRequest{Service: req.Service},
		Priority:    types.PriorityMedium,
	}

	s.logger.Info(ctx, "eventual request", params)

	task, err := s.taskManager.CreateTask(ctx, params)
	if err != nil {
		s.logger.Error(ctx, "Failed to create task", "error", err)
		return nil, status.Errorf(codes.Internal, "failed to create task: %v", err)
	}

	payload, err := utils.MapToProtoPayload(task.TaskPayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmarshal task payload: %v", err)
	}

	s.logger.Info(ctx, "Task created successfully", "task_id", task.Id)
	return &pb.TaskResponse{
		TaskId:  task.Id.String(),
		Payload: payload,
	}, nil
}

func (s *Server) GetTaskStatus(ctx context.Context, req *pb.GetTaskStatusRequest) (*pb.GetTaskStatusResponse, error) {
	s.logger.Debug(ctx, "GetTaskStatus request received", "task_id", req.TaskId)

	var taskId pgtype.UUID
	err := taskId.Scan(req.TaskId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "task not found: %s", req.TaskId)
	}

	task, err := s.taskManager.GetTaskById(ctx, models.UUID(taskId))
	if err != nil || task == nil {
		return nil, status.Errorf(codes.NotFound, "task not found: %s", req.TaskId)
	}

	s.logger.Debug(ctx, "Task status retrieved successfully", "task_id", req.TaskId, "status", task.Status)

	payload, err := utils.MapToProtoPayload(task.TaskPayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmarshal task payload: %v", err)
	}

	return &pb.GetTaskStatusResponse{
		TaskId:        req.TaskId,
		Status:        utils.ConvertStatusToPB(task.Status),
		Payload:       payload,
		FailureReason: *task.FailureReason,
	}, nil
}
