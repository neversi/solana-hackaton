package databus

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
	taskmanagerpb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	scratchDatabus "gitlab.owlidar.com/owl/scratch/pkg/databus" // Aliased import
	"gitlab.owlidar.com/owl/scratch/pkg/wp"
)

type TaskRequestHandler interface {
	Handle(ctx context.Context, request *model.Task, destTopic string) error
}

func (c *Client) ConsumeTaskRequests(ctx context.Context, consumerGroupID string, handler TaskRequestHandler) error {
	ch, doneCh := wp.StartWorkerPool(
		ctx,
		c.logger,
		c.workerCount,
		func(ctx context.Context, msg scratchDatabus.TopicMessage) error {
			var request taskmanagerpb.TaskResponse
			if err := proto.Unmarshal(msg.Msg, &request); err != nil {
				c.logger.Error(ctx, "failed to unmarshal task request", "error", err, "msg", msg)
				return fmt.Errorf("unmarshal task request: %w", err)
			}

			payload := request.GetPayload()

			if payload != nil && payload.GetGmgnInfo() != nil {
				var parsingPayload pb.TaskPayload
				if err := protojson.Unmarshal(payload.GetGmgnInfo().Data, &parsingPayload); err != nil {
					c.logger.Error(ctx, "failed to unmarshal task request", "error", err)
					return fmt.Errorf("unmarshal task request: %w", err)
				}

				parsingRequest := model.Task{
					ID:      request.TaskId,
					Payload: &parsingPayload,
				}
				return handler.Handle(ctx, &parsingRequest, payload.GetGmgnInfo().DestTopic)
			}

			return nil
		},
	)

	return c.d.Consume(ctx, consumerGroupID, c.taskRequestTopic, func(ctx context.Context, msg scratchDatabus.TopicMessage) error {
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
