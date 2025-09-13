package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseWalletHoldings(ctx context.Context, req *pb.WalletHoldingsRequest) (*pb.WalletHoldingsResponse, error) {

	holdingLAT, err := s.store.GetHoldingsLAT(ctx, req.WalletAddress)
	if err != nil {
		s.logger.Error(ctx, "failed to get cached LAT", "error", err, "wallet", req.WalletAddress)
		return nil, err
	}
	if holdingLAT == 0 {
		s.logger.Info(ctx, "no cached LAT found, fetching all pages", "wallet", req.WalletAddress)
	} else {
		s.logger.Info(ctx, "found cached LAT, checking for fresh data", "wallet", req.WalletAddress, "cached_lat", holdingLAT)
	}

	var newLAT int64

	// 1) Check if got records has holding lat / or there is no holding lat
	// 2) fetch page if 1 ok or it is the first try else if cursor is not empty

	allHoldings := make([]model.WalletHolding, 0)
	nextCursor := ""
	continueFetch := func(holdings []model.WalletHolding) ([]model.WalletHolding, bool) {
		if holdingLAT == 0 {
			return holdings, true
		}

		for i, holding := range holdings {
			if newLAT < holding.LastActiveTimestamp {
				newLAT = holding.LastActiveTimestamp
			}

			if holding.LastActiveTimestamp < holdingLAT {
				return holdings[:i], false
			}
		}
		return holdings, true
	}

	var lastResp *model.WalletHoldingsResponse

	for {
		nextReq := &pb.WalletHoldingsRequest{
			WalletAddress: req.WalletAddress,
			OrderBy:       req.OrderBy,
			Direction:     req.Direction,
			Next:          nextCursor,
		}

		lastResp, err = s.fetchSinglePage(ctx, nextReq)
		if err != nil {
			s.logger.Error(ctx, "error fetching next page", "error", err, "wallet", req.WalletAddress)

			return nil, err
		}

		holdings, ok := continueFetch(lastResp.Data.Holdings)
		allHoldings = append(allHoldings, holdings...)
		nextCursor = lastResp.Data.Next

		if !ok || nextCursor == "" {
			break
		}
	}

	if err := s.store.UpsertHoldingsLAT(ctx, req.WalletAddress, newLAT); err != nil {
		s.logger.Error(ctx, "failed to update LAT", "error", err, "wallet", req.WalletAddress, "new_lat", newLAT)
		return nil, err
	}
	s.logger.Info(ctx, "updated LAT", "wallet", req.WalletAddress, "new_lat", newLAT)

	finalResponse := &model.WalletHoldingsResponse{
		Code:    lastResp.Code,
		Reason:  lastResp.Reason,
		Message: lastResp.Message,
		Data: model.WalletHoldingsResponseData{
			Holdings: allHoldings,
			Next:     nextCursor, // This will be empty if we finished pagination
		},
	}

	ans := ConvertToProtoWalletHoldingsResponse(finalResponse)
	ans.Meta = &pb.WalletHoldingsRequest{
		WalletAddress: req.WalletAddress,
		OrderBy:       req.OrderBy,
		Direction:     req.Direction,
	}

	return ans, nil
}

// fetchSinglePage fetches a single page of wallet holdings
func (s *ParseServer) fetchSinglePage(ctx context.Context, req *pb.WalletHoldingsRequest) (*model.WalletHoldingsResponse, error) {
	wp := worker_pool.GetWorkerPool()
	job := &worker_pool.WalletHoldingsParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.WalletHoldingsResponse, 1),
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

func ConvertToProtoWalletHoldingsResponse(walletHoldings *model.WalletHoldingsResponse) *pb.WalletHoldingsResponse {
	resp := &pb.WalletHoldingsResponse{
		Code:    walletHoldings.Code,
		Reason:  walletHoldings.Reason,
		Message: walletHoldings.Message,
		Data: &pb.WalletHoldingsData{
			Holdings: make([]*pb.WalletHolding, len(walletHoldings.Data.Holdings)),
			Next:     walletHoldings.Data.Next,
		},
	}

	for i, holding := range walletHoldings.Data.Holdings {
		resp.Data.Holdings[i] = convertToProtoWalletHolding(holding)
	}

	return resp
}

func convertToProtoWalletHolding(w model.WalletHolding) *pb.WalletHolding {
	return &pb.WalletHolding{
		Token: &pb.TokenInfo{
			Address:        w.Token.Address,
			TokenAddress:   w.Token.TokenAddress,
			Symbol:         w.Token.Symbol,
			Name:           w.Token.Name,
			Decimals:       w.Token.Decimals,
			Logo:           w.Token.Logo,
			PriceChange_6H: w.Token.PriceChange6h,
			IsShowAlert:    w.Token.IsShowAlert,
			IsHoneypot:     w.Token.IsHoneypot,
		},
		Balance:             w.Balance,
		UsdValue:            w.UsdValue,
		RealizedProfit_30D:  w.RealizedProfit30d,
		RealizedProfit:      w.RealizedProfit,
		RealizedPnl:         w.RealizedPnl,
		RealizedPnl_30D:     w.RealizedPnl30d,
		UnrealizedProfit:    w.UnrealizedProfit,
		UnrealizedPnl:       w.UnrealizedPnl,
		TotalProfit:         w.TotalProfit,
		TotalProfitPnl:      w.TotalProfitPnl,
		AvgCost:             w.AvgCost,
		AvgSold:             w.AvgSold,
		Buy_30D:             w.Buy30d,
		Sell_30D:            w.Sell30d,
		Sells:               w.Sells,
		Price:               w.Price,
		Cost:                w.Cost,
		PositionPercent:     w.PositionPercent,
		LastActiveTimestamp: w.LastActiveTimestamp,
		HistorySoldIncome:   w.HistorySoldIncome,
		HistoryBoughtCost:   w.HistoryBoughtCost,
		StartHoldingAt:      w.StartHoldingAt,
		EndHoldingAt:        w.EndHoldingAt,
		Liquidity:           w.Liquidity,
		TotalSupply:         w.TotalSupply,
		WalletTokenTags:     w.WalletTokenTags,
		LastBlock:           w.LastBlock,
	}
}
