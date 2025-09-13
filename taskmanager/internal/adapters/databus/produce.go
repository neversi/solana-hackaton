package databus

import (
	"context"

	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	"google.golang.org/protobuf/proto"
)

func (c *Client) ProduceTaskResult(ctx context.Context, result *pb.TaskResponse) error {
	raw, err := proto.Marshal(result)
	if err != nil {
		return err
	}
	return c.d.ProduceOne(ctx, c.taskRequestTopic, raw)
}
