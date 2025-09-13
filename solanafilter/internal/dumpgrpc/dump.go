package dumpgrpc

import (
	"context"
	"fmt"

	pb "github.com/neversi/solana-hackaton/userfilter/pkg/pb/dump"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc/credentials/insecure"

	"google.golang.org/grpc"
)

// DumpLoader ...
type DumpLoader interface {
	LoadFilter(rsp *pb.SolanaDumpResponse) error
	LoadFilterRule(rsp *pb.RuleDumpResponse, filterType string) error
}

// Client ...
type Client struct {
	conn       *grpc.ClientConn
	dumpClient pb.DumpClient
	dumpLoader DumpLoader
	logger     scratchLogger.Logger
}

// NewClient ...
func NewClient(ctx context.Context, logger scratchLogger.Logger, connString string, dumpLoader DumpLoader) (*Client, error) {
	conn, err := grpc.NewClient(connString, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("[NewClient] %w", err)
	}

	return &Client{
		conn:       conn,
		dumpClient: pb.NewDumpClient(conn),
		dumpLoader: dumpLoader,
		logger:     logger,
	}, nil
}

// Close ...
func (c *Client) Close() error {
	return c.conn.Close()
}
