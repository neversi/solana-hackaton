package taskmanager

import (
	"context"
	"fmt"

	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
)

// CreateTask - endpoint method.
func (c *ClientGRPC) CreateTask(ctx context.Context, req *pb.TaskRequest) (*pb.TaskResponse, error) {
	const op = "grpc.taskmanager.CreateTask"

	if err := validateCreateTaskReq(req); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	resp, err := c.client.CreateTask(c.createAuthContext(ctx), req)
	if err != nil {
		c.logger.Error(ctx, "failed to send CreateTask request", "err", err, "op", op)

		return nil, err
	}

	return resp, nil
}

func validateCreateTaskReq(req *pb.TaskRequest) error {
	return nil
}
