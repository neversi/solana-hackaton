package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseWalletActivity(ctx context.Context, req *pb.WalletActivityRequest) (*pb.WalletActivityResponse, error) {

	// Get activity last active timestamp from database
	activityLAT, err := s.store.GetActivityLAT(ctx, req.WalletAddress)
	if err != nil {
		s.logger.Error(ctx, "failed to get activity LAT", "error", err, "wallet", req.WalletAddress)
		return nil, err
	}

	if activityLAT == 0 {
		s.logger.Info(ctx, "no cached LAT found, fetching all pages", "wallet", req.WalletAddress)
	} else {
		s.logger.Info(ctx, "found cached LAT, checking for fresh data", "wallet", req.WalletAddress, "cached_lat", activityLAT)
	}

	var newLAT int64

	allActivities := make([]model.ActivityItem, 0)
	nextCursor := ""
	continueFetch := func(items []model.ActivityItem) ([]model.ActivityItem, bool) {
		if activityLAT == 0 {
			return items, true
		}

		for i, item := range items {
			if newLAT < item.Timestamp {
				newLAT = item.Timestamp
			}

			if item.Timestamp < activityLAT {
				return items[:i], false
			}
		}
		return items, true
	}

	var lastResp *model.WalletActivityResponse

	for {
		nextReq := &pb.WalletActivityRequest{
			WalletAddress: req.WalletAddress,
			Next:          nextCursor,
		}

		lastResp, err = s.fetchSingleActivityPage(ctx, nextReq)
		if err != nil {
			s.logger.Error(ctx, "error fetching next activity page", "error", err, "wallet", req.WalletAddress)

			return nil, err
		}

		items, ok := continueFetch(lastResp.Data.Activities)
		allActivities = append(allActivities, items...)
		nextCursor = lastResp.Data.Next

		if !ok || nextCursor == "" {
			break
		}
	}

	// Update LAT with the newest timestamp found
	if err := s.store.UpsertActivityLAT(ctx, req.WalletAddress, newLAT); err != nil {
		s.logger.Error(ctx, "failed to update activity LAT", "error", err, "wallet", req.WalletAddress, "new_lat", newLAT)
		return nil, err
	}
	s.logger.Info(ctx, "updated activity LAT", "wallet", req.WalletAddress, "new_lat", newLAT)

	// Build the final response
	finalResponse := &model.WalletActivityResponse{
		Code:    lastResp.Code,
		Reason:  lastResp.Reason,
		Message: lastResp.Message,
		Data: model.WalletActivityData{
			Activities: allActivities,
			Next:       nextCursor, // This will be empty if we finished pagination
		},
	}

	ans := ConvertToProtoWalletActivityResponse(finalResponse)
	ans.Meta = &pb.WalletActivityRequest{
		WalletAddress: req.WalletAddress,
	}

	return ans, nil
}

func ConvertToProtoWalletActivityResponse(walletActivity *model.WalletActivityResponse) *pb.WalletActivityResponse {
	resp := &pb.WalletActivityResponse{
		Code:    walletActivity.Code,
		Reason:  walletActivity.Reason,
		Message: walletActivity.Message,
		Data:    convertToProtoWalletActivityData(&walletActivity.Data),
	}

	return resp
}

func convertToProtoWalletActivityData(data *model.WalletActivityData) *pb.WalletActivityData {
	return &pb.WalletActivityData{
		Activities: convertToProtoActivityItems(data.Activities),
		Next:       data.Next,
	}
}

func convertToProtoActivityItems(activities []model.ActivityItem) []*pb.ActivityItem {
	items := make([]*pb.ActivityItem, len(activities))
	for i, activity := range activities {
		items[i] = convertToProtoActivityItem(activity)
	}
	return items
}

func convertToProtoActivityItem(activity model.ActivityItem) *pb.ActivityItem {
	return &pb.ActivityItem{
		Wallet:        activity.Wallet,
		Chain:         activity.Chain,
		TxHash:        activity.TxHash,
		Timestamp:     activity.Timestamp,
		EventType:     activity.EventType,
		Token:         convertToProtoWalletActivityTokenInfo(activity.Token),
		TokenAmount:   activity.TokenAmount,
		QuoteAmount:   activity.QuoteAmount,
		CostUsd:       activity.CostUSD,
		BuyCostUsd:    activity.BuyCostUSD,
		PriceUsd:      activity.PriceUSD,
		Price:         activity.Price,
		IsOpenOrClose: activity.IsOpenOrClose,
		QuoteToken:    convertToProtoQuoteToken(activity.QuoteToken),
		QuoteAddress:  activity.QuoteAddress,
		FromAddress:   activity.FromAddress,
		ToAddress:     activity.ToAddress,
		GasNative:     activity.GasNative,
		GasUsd:        activity.GasUSD,
	}
}

func convertToProtoWalletActivityTokenInfo(token model.ActivityTokenInfo) *pb.WalletActivityTokenInfo {
	return &pb.WalletActivityTokenInfo{
		Address:     token.Address,
		Symbol:      token.Symbol,
		Logo:        token.Logo,
		TotalSupply: token.TotalSupply,
	}
}

func convertToProtoQuoteToken(token model.QuoteToken) *pb.QuoteToken {
	return &pb.QuoteToken{
		TokenAddress: token.TokenAddress,
		Name:         token.Name,
		Symbol:       token.Symbol,
		Decimals:     token.Decimals,
		Logo:         token.Logo,
	}
}

// fetchSingleActivityPage fetches a single page of wallet activity
func (s *ParseServer) fetchSingleActivityPage(ctx context.Context, req *pb.WalletActivityRequest) (*model.WalletActivityResponse, error) {
	wp := worker_pool.GetWorkerPool()
	job := &worker_pool.WalletActivityParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.WalletActivityResponse, 1),
		Error:    make(chan error, 1),
	}

	select {
	case wp.JobQueue <- job:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	select {
	case res, ok := <-job.Response:
		if ok {
			return res, nil
		}
	case err, ok := <-job.Error:
		if ok {
			return nil, err
		}
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return nil, fmt.Errorf("unexpected error: no return from select")
}
