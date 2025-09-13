package tmcron

import (
	"context"
	"fmt"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/internal/utils"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetCronTask implements the GetCronTask RPC method
func (s *Server) GetCronTask(ctx context.Context, req *pb.GetCronTaskRequest) (*pb.CronTaskResponse, error) {
	s.logger.Debug(ctx, "GetCronTask request received", "cron_task_id", req.CronTaskId)

	if req.CronTaskId == 0 {
		return nil, status.Error(codes.InvalidArgument, "cron_task_id cannot be 0")
	}

	cronTask, err := s.cronTaskManager.GetCronTask(ctx, req.CronTaskId)
	if err != nil {
		s.logger.Error(ctx, "Failed to get cron task", "error", err)
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to get cron task: %v", err))
	}

	if cronTask == nil {
		return nil, status.Error(codes.NotFound, "cron task not found")
	}

	return convertCronTaskToResponse(cronTask)
}

// convertCronTaskToResponse converts a CronTask model to a CronTaskResponse protobuf message
func convertCronTaskToResponse(task *models.CronTask) (*pb.CronTaskResponse, error) {

	payload, err := utils.MapToProtoPayload(task.TaskParams.TaskPayload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to marshal task payload: %v", err)
	}

	response := &pb.CronTaskResponse{
		CronTaskId:  uint64(task.Id),
		Service:     task.TaskParams.Request.Service,
		Priority:    string(task.TaskParams.Priority),
		TaskPayload: payload,
		Interval:    task.Interval.String(),
		CreatedAt:   task.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   task.UpdatedAt.Format(time.RFC3339),
	}

	return response, nil
}
