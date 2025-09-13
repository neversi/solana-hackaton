package tmcron

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/internal/types"
	"github.com/neversi/solana-hackaton/taskmanager/internal/utils"
	tmPb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/tmcron"

	"github.com/aptible/supercronic/cronexpr"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateCronTask implements the CreateCronTask RPC method
func (s *Server) CreateCronTask(ctx context.Context, req *pb.CreateCronTaskRequest) (*pb.CreateCronTaskResponse, error) {
	s.logger.Debug(ctx, "CreateCronTask request received", "service", req.Service)

	if req.Service == "" {
		return nil, status.Error(codes.InvalidArgument, "service cannot be empty")
	}

	expression, err := cronexpr.Parse(req.Interval)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid cron expression: %v", err)
	}

	if req.Payload == nil {
		return nil, status.Error(codes.InvalidArgument, "task payload cannot be empty")
	}

	source, err := convertPbSourceToSource(req.Source)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid task source format: %v", err)
	}

	s.logger.Info(ctx, "request payload", req.Payload.GetGmgnInfo())

	jsonReq, err := utils.ProtoToJson(req.Payload)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to marshal payload: %v", err)
	}
	s.logger.Info(ctx, "request payload json", jsonReq)
	_ = jsonReq

	var taskPayload map[string]any = map[string]any{}
	if err := json.Unmarshal([]byte(jsonReq), &taskPayload); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmarshal payload: %v", err)
	}
	next := expression.Next(time.Now())
	afterNext := expression.Next(next)

	params := &models.CreateTaskParams{
		Request:     req,
		Priority:    utils.ConvertPriorityToType(int32(req.Priority)),
		TaskPayload: taskPayload,
		Interval:    afterNext.Sub(next),
		Source:      source,
	}
	s.logger.Info(ctx, "eventual request", params)

	cronTask, err := s.cronTaskManager.CreateCronTask(ctx, params)
	if err != nil {
		s.logger.Error(ctx, "Failed to create cron task", "error", err)
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to create cron task: %v", err))
	}

	return &pb.CreateCronTaskResponse{
		CronTaskId: uint64(cronTask.Id),
	}, nil
}

// convertPbSourceToSource ...
func convertPbSourceToSource(source tmPb.Source) (types.TaskSource, error) {
	switch source {
	case tmPb.Source_SOURCE_GMGN:
		return types.SOURCE_GMGN, nil
	case tmPb.Source_SOURCE_DEX_SCREENER:
		return types.SOURCE_DEX_SCREENER, nil
	}

	return types.SOURCE_GMGN, errors.New("unknown source")
}
