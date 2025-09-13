package databus

import (
	"context"

	dataPb "github.com/neversi/solana-hackaton/dexscreener/pkg/pb/dex"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	"google.golang.org/protobuf/proto"
)

func (c *Client) ProduceTaskResult(ctx context.Context, result *dataPb.TaskManagerResponse) error {
	raw, err := proto.Marshal(result)
	if err != nil {
		return err
	}
	return c.d.ProduceOne(ctx, c.taskResultTopic, raw)
}

func (c *Client) ProduceTaskStatus(ctx context.Context, result *pb.TaskServiceResponse) error {
	raw, err := proto.Marshal(result)
	if err != nil {
		return err
	}
	return c.d.ProduceOne(ctx, c.taskStatusUpdateTopic, raw)
}
