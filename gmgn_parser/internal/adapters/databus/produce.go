package databus

import (
	"context"
	"fmt"

	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
	taskmanagerpb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	"google.golang.org/protobuf/proto"
)

func (c *Client) ProduceTaskResult(ctx context.Context, taskId string, responce any, resultTopic string) error {
	var responseParsing *pb.TaskParsingResponse

	switch r := responce.(type) {
	case nil:
		c.logger.Warn(ctx, "producing nil task parsing response", "op", "ProduceTaskResult")
		responseParsing = &pb.TaskParsingResponse{
			TaskId:       taskId,
			TaskResponse: nil,
		}
	case *pb.SwapsResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.WalletsResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.TradersResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.WalletStatsResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.WalletHoldingsResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.CandlesResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.NewPairsResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.HoldersResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.DailyProfitResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.WalletActivityResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.HotWalletsResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.TokenStatsResponse:
		responseParsing = convertToPb(r, taskId)
	case *pb.TokenMcapResponse:
		responseParsing = convertToPb(r, taskId)
	default:
		responseParsing = &pb.TaskParsingResponse{
			TaskId:       taskId,
			TaskResponse: nil,
		}
	}
	resultParsing, err := proto.Marshal(responseParsing)
	if err != nil {
		c.logger.Error(ctx, "failed to proto marshal task result", "task_id", taskId, "error", err)
		return fmt.Errorf("failed to proto marshal response: %w", err)
	}

	err = c.d.ProduceOne(ctx, resultTopic, resultParsing)
	if err != nil {
		c.logger.Error(ctx, "failed to produce task result", "task_id", taskId, "error", err)
		return fmt.Errorf("failed to produce task result: %w", err)
	}

	return nil
}

func (c *Client) ProduceTaskStatus(ctx context.Context, taskId string, taskStatus taskmanagerpb.TaskStatus, message string) error {
	responseStatus := convertToPbStatusResponse(taskId, taskStatus, message)

	resultStatus, err := proto.Marshal(responseStatus)
	if err != nil {
		c.logger.Error(ctx, "failed to proto marshal task status", "task_id", taskId, "error", err)
		return fmt.Errorf("failed to proto marshal task status: %w", err)
	}

	err = c.d.ProduceOne(ctx, c.taskStatusTopic, resultStatus)
	if err != nil {
		c.logger.Error(ctx, "failed to produce task status", "task_id", taskId, "error", err)
		return fmt.Errorf("failed to produce task status: %w", err)
	}

	return nil
}

func convertToPb[T any](m T, taskId string) *pb.TaskParsingResponse {
	result := pb.TaskParsingResponse{}
	switch t := any(m).(type) {
	case *pb.SwapsResponse:
		result.TaskResponse = &pb.TaskParsingResponse_SwapsResponse{
			SwapsResponse: t,
		}
	case *pb.WalletsResponse:
		result.TaskResponse = &pb.TaskParsingResponse_WalletsResponse{
			WalletsResponse: t,
		}
	case *pb.TradersResponse:
		result.TaskResponse = &pb.TaskParsingResponse_TradersResponse{
			TradersResponse: t,
		}
	case *pb.WalletStatsResponse:
		result.TaskResponse = &pb.TaskParsingResponse_WalletStatsResponse{
			WalletStatsResponse: t,
		}

	case *pb.WalletHoldingsResponse:
		result.TaskResponse = &pb.TaskParsingResponse_WalletHoldingsResponse{
			WalletHoldingsResponse: t,
		}

	case *pb.CandlesResponse:
		result.TaskResponse = &pb.TaskParsingResponse_CandlesResponse{
			CandlesResponse: t,
		}
	case *pb.NewPairsResponse:
		result.TaskResponse = &pb.TaskParsingResponse_NewPairsResponse{
			NewPairsResponse: t,
		}
	case *pb.HoldersResponse:
		result.TaskResponse = &pb.TaskParsingResponse_HoldersResponse{
			HoldersResponse: t,
		}

	case *pb.DailyProfitResponse:
		result.TaskResponse = &pb.TaskParsingResponse_DailyProfitResponse{
			DailyProfitResponse: t,
		}
	case *pb.WalletActivityResponse:
		result.TaskResponse = &pb.TaskParsingResponse_WalletActivityResponse{
			WalletActivityResponse: t,
		}

	case *pb.HotWalletsResponse:
		result.TaskResponse = &pb.TaskParsingResponse_HotWalletsResponse{
			HotWalletsResponse: t,
		}
	case *pb.TokenStatsResponse:
		result.TaskResponse = &pb.TaskParsingResponse_TokenStatsResponse{
			TokenStatsResponse: t,
		}
	case *pb.TokenMcapResponse:
		result.TaskResponse = &pb.TaskParsingResponse_TokenMcapResponse{
			TokenMcapResponse: t,
		}
	}

	result.TaskId = taskId
	return &result
}

func convertToPbStatusResponse(taskId string, taskStatus taskmanagerpb.TaskStatus, message string) *taskmanagerpb.TaskServiceResponse {
	result := &taskmanagerpb.TaskServiceResponse{
		TaskId:        taskId,
		Status:        taskStatus,
		FailureReason: message,
	}

	return result
}
