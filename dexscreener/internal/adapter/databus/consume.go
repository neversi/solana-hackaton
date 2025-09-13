package databus

import (
	"context"

	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	"gitlab.owlidar.com/owl/scratch/pkg/databus"
	"gitlab.owlidar.com/owl/scratch/pkg/wp"
	"google.golang.org/protobuf/proto"
)

type TaskRequestHandler interface {
	GetTokenPairInfo(ctx context.Context, taskId string, info *pb.DexScreenerInfo) error
}

func (c *Client) ConsumeTaskRequests(ctx context.Context, consumerGroupID string, handler TaskRequestHandler) error {
	ch, doneCh := wp.StartWorkerPool(
		ctx,
		c.logger,
		c.workerCount,
		func(ctx context.Context, msg databus.TopicMessage) error {
			var request pb.TaskResponse
			if err := proto.Unmarshal(msg.Msg, &request); err != nil {
				c.logger.Error(ctx, "unmarshal task request", "error", err)
				return nil
			}

			switch request.Payload.GetTaskPayload().(type) {
			case *pb.TaskPayload_DexscreenerInfo:
				if err := handler.GetTokenPairInfo(ctx, request.TaskId, request.Payload.GetDexscreenerInfo()); err != nil {
					c.logger.Error(ctx, "Failed to GetTokenPairInfo", "error", err)
					return nil
				}
				return nil
			default:
				c.logger.Info(ctx, "not a dex task")
				return nil
			}
		},
	)

	return c.d.Consume(ctx, consumerGroupID, c.taskRequestTopic, func(ctx context.Context, msg databus.TopicMessage) error {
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
