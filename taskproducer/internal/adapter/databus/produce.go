package databus

import (
	"context"
	"fmt"

	gmgnpb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
	pb "github.com/neversi/solana-hackaton/taskproducer/pkg/pb/taskproducer"
	"google.golang.org/protobuf/proto"
)

func (c *Client) Produce(ctx context.Context, taskId string, data []byte, tp pb.RespType) error {
	responseParsing := &gmgnpb.TaskParsingResponse{
		TaskId: taskId,
	}

	// SwapsResponse = 1
	// WalletsResponse = 2
	// TradersResponse = 3
	// CandlesResponse = 4
	// NewPairsResponse = 5
	// HoldersResponse = 6
	// WalletHoldingsResponse = 7
	// WalletStatsResponse = 8
	// DailyProfitResponse = 9
	// WalletActivityResponse = 10
	// HotWalletsResponse = 11
	switch tp {
	case pb.RespType_RESP_TYPE_UNSPECIFIED:
		return fmt.Errorf("response type unspecified")
	case pb.RespType_SwapsResponse:
		c.logger.Debug(ctx, "SwapsResponse")
		t := &gmgnpb.SwapsResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal SwapsResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_SwapsResponse{
			SwapsResponse: t,
		}
	case pb.RespType_WalletsResponse:
		c.logger.Debug(ctx, "WalletsResponse")
		t := &gmgnpb.WalletsResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal WalletsResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_WalletsResponse{
			WalletsResponse: t,
		}
	case pb.RespType_TradersResponse:
		c.logger.Debug(ctx, "TradersResponse")
		t := &gmgnpb.TradersResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal TradersResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_TradersResponse{
			TradersResponse: t,
		}
	case pb.RespType_CandlesResponse:
		c.logger.Debug(ctx, "CandlesResponse")
		t := &gmgnpb.CandlesResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal CandlesResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_CandlesResponse{
			CandlesResponse: t,
		}
	case pb.RespType_NewPairsResponse:
		c.logger.Debug(ctx, "NewPairsResponse")
		t := &gmgnpb.NewPairsResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal NewPairsResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_NewPairsResponse{
			NewPairsResponse: t,
		}
	case pb.RespType_HoldersResponse:
		c.logger.Debug(ctx, "HoldersResponse")
		t := &gmgnpb.HoldersResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal HoldersResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_HoldersResponse{
			HoldersResponse: t,
		}
	case pb.RespType_WalletHoldingsResponse:
		c.logger.Debug(ctx, "WalletHoldingsResponse")
		t := &gmgnpb.WalletHoldingsResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal WalletHoldingsResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_WalletHoldingsResponse{
			WalletHoldingsResponse: t,
		}
	case pb.RespType_WalletStatsResponse:
		c.logger.Debug(ctx, "WalletStatsResponse")
		t := &gmgnpb.WalletStatsResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal WalletStatsResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_WalletStatsResponse{
			WalletStatsResponse: t,
		}
	case pb.RespType_DailyProfitResponse:
		c.logger.Debug(ctx, "DailyProfitResponse")
		t := &gmgnpb.DailyProfitResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal DailyProfitResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_DailyProfitResponse{
			DailyProfitResponse: t,
		}
	case pb.RespType_WalletActivityResponse:
		c.logger.Debug(ctx, "WalletActivityResponse")
		t := &gmgnpb.WalletActivityResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal WalletActivityResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_WalletActivityResponse{
			WalletActivityResponse: t,
		}
	case pb.RespType_HotWalletsResponse:
		c.logger.Debug(ctx, "HotWalletsResponse")
		t := &gmgnpb.HotWalletsResponse{}
		if err := proto.Unmarshal(data, t); err != nil {
			return fmt.Errorf("failed to proto unmarshal HotWalletsResponse: %w", err)
		}
		responseParsing.TaskResponse = &gmgnpb.TaskParsingResponse_HotWalletsResponse{
			HotWalletsResponse: t,
		}
	default:
		return fmt.Errorf("unknown response type: %v", tp)
	}

	resultParsing, err := proto.Marshal(responseParsing)
	if err != nil {
		c.logger.Error(ctx, "databus client: failed to proto marshal TaskParsingResponse", "error", err)
		return fmt.Errorf("databus client: failed to proto marshal TaskParsingResponse: %w", err)
	}

	if err := c.d.ProduceOne(ctx, c.TaskResponseTopic, resultParsing); err != nil {
		c.logger.Error(ctx, "databus client: failed to produce message", "error", err)
		return fmt.Errorf("databus client: failed to produce message: %w", err)
	}

	c.logger.Debug(ctx, "message produced")
	return nil
}
