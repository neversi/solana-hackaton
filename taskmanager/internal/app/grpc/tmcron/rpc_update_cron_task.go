package tmcron

import (
	"context"
	"fmt"
	"time"

	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/aptible/supercronic/cronexpr"
)

// UpdateCronTask implements the UpdateCronTask RPC method
func (s *Server) UpdateCronTask(ctx context.Context, req *pb.UpdateCronTaskRequest) (*pb.UpdateCronTaskResponse, error) {
	s.logger.Debug(ctx, "UpdateCronTask request received", "cron_task_id", req.CronTaskId)

	if req.CronTaskId == 0 {
		return nil, status.Error(codes.InvalidArgument, "cron_task_id cannot be 0")
	}

	expression, err := cronexpr.Parse(req.NewInterval)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid cron expression: %v", err)
	}

	next := expression.Next(time.Now())
	afterNext := expression.Next(next)

	if err = s.cronTaskManager.UpdateCronTask(ctx, req.CronTaskId, afterNext.Sub(next)); err != nil {
		s.logger.Error(ctx, "Failed to update cron task", "error", err)
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to update cron task: %v", err))
	}

	return &pb.UpdateCronTaskResponse{}, nil
}
