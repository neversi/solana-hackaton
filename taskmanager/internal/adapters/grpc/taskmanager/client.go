// Package taskmanager - пакет с клиентом для сервиса taskmanager.
package taskmanager

import (
	"context"

	myGRPC "github.com/neversi/solana-hackaton/taskmanager/internal/adapters/grpc"
	"github.com/neversi/solana-hackaton/taskmanager/internal/config"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// ClientGRPC - структура gRPC клиента.
type ClientGRPC struct {
	logger scratchLogger.Logger
	conn   *grpc.ClientConn
	client pb.TaskManagerServiceClient
}

// NewGRPCClient создает новый клиент gRPC.
func NewGRPCClient(ctx context.Context, logger scratchLogger.Logger, cfg *config.Taskmanager) (*ClientGRPC, error) {
	const op = "grpc.billing.NewClientGRPC"

	conn, err := grpc.NewClient(
		cfg.GrpcAddress,
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
		grpc.WithUnaryInterceptor(myGRPC.UnaryLoggingInterceptor(logger)),
	)
	if err != nil {
		logger.Error(ctx, "failed to create gRPC client", "error", err, "op", op)

		return nil, err
	}

	client := pb.NewTaskManagerServiceClient(conn)

	return &ClientGRPC{
		logger: logger,
		conn:   conn,
		client: client,
	}, nil
}

func (c *ClientGRPC) createAuthContext(ctx context.Context) context.Context {
	md := metadata.New(map[string]string{})
	outgoingCtx := metadata.NewOutgoingContext(ctx, md)
	return outgoingCtx
}

// Close закрывает соединение gRPC.
func (c *ClientGRPC) Close() {
	if c.conn != nil {
		err := c.conn.Close()
		if err != nil {
			return
		}
	}
}
