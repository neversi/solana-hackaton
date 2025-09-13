package databus

import (
	"context"
	"fmt"

	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"
	"gitlab.owlidar.com/owl/scratch/pkg/wp"
	"google.golang.org/protobuf/proto"
)

type TaskRequestHandler interface {
	UpdateTaskStatusHandle(ctx context.Context, request *pb.TaskServiceResponse) error
}

func (c *Client) ConsumeTaskRequests(ctx context.Context, consumerGroupID string, handler TaskRequestHandler) error {

	ch, doneCh := wp.StartWorkerPool(
		ctx,
		c.logger,
		c.workerCount,
		func(ctx context.Context, msg databus.TopicMessage) error {
			var request pb.TaskServiceResponse
			if err := proto.Unmarshal(msg.Msg, &request); err != nil {
				return fmt.Errorf("unmarshal task request: %w", err)
			}

			return handler.UpdateTaskStatusHandle(ctx, &request)
		},
	)

	return c.d.Consume(ctx, consumerGroupID, c.taskStatusUpdateTopic, func(ctx context.Context, msg databus.TopicMessage) error {
		if ctx.Err() != nil {
			c.logger.Info(ctx, "context canceled, stopping consumer")
			close(ch)
			<-doneCh
			return ctx.Err()
		}

		ch <- msg
		return nil
	})
}
