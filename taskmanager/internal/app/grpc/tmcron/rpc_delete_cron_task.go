package tmcron

import (
	"context"
	"fmt"

	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// DeleteCronTask implements the DeleteCronTask RPC method
func (s *Server) DeleteCronTask(ctx context.Context, req *pb.DeleteCronTaskRequest) (*pb.DeleteCronTaskResponse, error) {
	s.logger.Debug(ctx, "DeleteCronTask request received", "cron_task_id", req.CronTaskId)

	if req.CronTaskId == 0 {
		return nil, status.Error(codes.InvalidArgument, "cron_task_id cannot be 0")
	}

	err := s.cronTaskManager.DeleteCronTask(ctx, req.CronTaskId)
	if err != nil {
		s.logger.Error(ctx, "Failed to delete cron task", "error", err)
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to delete cron task: %v", err))
	}

	return &pb.DeleteCronTaskResponse{
		Success: true,
	}, nil
}
