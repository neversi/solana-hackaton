// Package billing - пакет с клиентом для сервиса billing.
package swap

import (
	"context"

	myGRPC "github.com/neversi/solana-hackaton/order/internal/adapters/grpc"
	"github.com/neversi/solana-hackaton/order/internal/config"
	pb "github.com/neversi/solana-hackaton/swaps/pkg/pb/swaps"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// ClientGRPC - gRPC client structure.
type ClientGRPC struct {
	logger    scratchLogger.Logger
	conn      *grpc.ClientConn
	client    pb.SwapsClient
	botAPIKey string
	baseToken string
}

// NewGRPCClient creates new gRPC client.
func NewGRPCClient(ctx context.Context, logger scratchLogger.Logger, cfg *config.SwapClient, botAPIKey string) (*ClientGRPC, error) {
	const op = "grpc.swap.NewClientGRPC"

	conn, err := grpc.NewClient(
		cfg.Address,
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
		grpc.WithUnaryInterceptor(myGRPC.UnaryLoggingInterceptor(logger)),
	)
	if err != nil {
		logger.Error(ctx, "failed to create gRPC client", "error", err, "op", op)

		return nil, err
	}

	client := pb.NewSwapsClient(conn)

	return &ClientGRPC{
		logger:    logger,
		conn:      conn,
		client:    client,
		botAPIKey: botAPIKey,
		baseToken: cfg.BaseToken,
	}, nil
}

// createAuthContext wraps context with authentification metadata
func (c *ClientGRPC) createAuthContext(ctx context.Context) context.Context {
	md := metadata.New(map[string]string{"x-internal-api-key": c.botAPIKey})
	outgoingCtx := metadata.NewOutgoingContext(ctx, md)
	return outgoingCtx
}

// Close closes gRPC connection.
func (c *ClientGRPC) Close() {
	if c.conn != nil {
		err := c.conn.Close()
		if err != nil {
			return
		}
	}
}
