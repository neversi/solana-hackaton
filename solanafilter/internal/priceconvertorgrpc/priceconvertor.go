package priceconvertorgrpc

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/common/types"
	pb "github.com/neversi/solana-hackaton/priceconverter/pkg/pb/priceconverter"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"google.golang.org/genproto/googleapis/type/money"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MockPriceConverter struct {
}

func (mp *MockPriceConverter) GetUSDAmount(ctx context.Context, address, amount string, timestamp uint64) (*money.Money, error) {
	return &money.Money{
		CurrencyCode: "USD",
		Units:        1,
	}, nil
}

// Client ...
type Client struct {
	conn            *grpc.ClientConn
	convertorClient pb.PriceConverterClient
	logger          scratchLogger.Logger
}

// NewClient ...
func NewClient(logger scratchLogger.Logger, connString string) (*Client, error) {
	conn, err := grpc.NewClient(connString, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("grpc connection error: %w", err)
	}

	return &Client{
		conn:            conn,
		convertorClient: pb.NewPriceConverterClient(conn),
		logger:          logger,
	}, nil
}

// Close ...
func (c *Client) Close() error {
	return c.conn.Close()
}

// GetUSDAmount ...
func (c *Client) GetUSDAmount(ctx context.Context, address, amount string, timestamp uint64) (*money.Money, error) {
	req := &pb.GetUSDAmountRequest{
		Address:     address,
		Blockchain:  pb.Blockchain_Solana,
		TokenAmount: amount,
		Timestamp:   timestamp,
	}

	rsp, err := c.convertorClient.GetUSDAmount(ctx, req)
	if err != nil {
		return nil, err
	}

	return types.USD.ParseMoney(rsp.UsdAmount)
}
