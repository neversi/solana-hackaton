package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseWalletStats(ctx context.Context, req *pb.WalletStatsRequest) (*pb.WalletStatsResponse, error) {

	wp := worker_pool.GetWorkerPool()
	job := &worker_pool.WalletStatsParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.WalletStatsResponse, 1),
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
			ans := ConvertToProtoWalletStatsResponse(res)
			ans.Meta = req

			return ans, nil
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

func ConvertToProtoWalletStatsResponse(walletStats *model.WalletStatsResponse) *pb.WalletStatsResponse {
	return &pb.WalletStatsResponse{
		Code:    walletStats.Code,
		Reason:  walletStats.Reason,
		Message: walletStats.Message,
		Data:    convertToProtoWalletStatsData(&walletStats.Data),
	}
}

func convertToProtoWalletStatsData(data *model.WalletStatsData) *pb.WalletStatsData {
	return &pb.WalletStatsData{
		Buy:                 data.Buy,
		Buy_1D:              data.Buy1d,
		Buy_7D:              data.Buy7d,
		Buy_30D:             data.Buy30d,
		Sell:                data.Sell,
		Sell_1D:             data.Sell1d,
		Sell_7D:             data.Sell7d,
		Sell_30D:            data.Sell30d,
		Pnl:                 data.PNL,
		Pnl_1D:              data.PNL1d,
		Pnl_7D:              data.PNL7d,
		Pnl_30D:             data.PNL30d,
		AllPnl:              data.AllPNL,
		RealizedProfit:      data.RealizedProfit,
		RealizedProfit_1D:   data.RealizedProfit1d,
		RealizedProfit_7D:   data.RealizedProfit7d,
		RealizedProfit_30D:  data.RealizedProfit30d,
		UnrealizedProfit:    data.UnrealizedProfit,
		UnrealizedPnl:       data.UnrealizedPNL,
		TotalProfit:         data.TotalProfit,
		TotalProfitPnl:      data.TotalProfitPNL,
		Balance:             data.Balance,
		EthBalance:          data.ETHBalance,
		SolBalance:          data.SOLBalance,
		TrxBalance:          data.TRXBalance,
		BnbBalance:          data.BNBBalance,
		TotalValue:          data.TotalValue,
		Winrate:             data.Winrate,
		TokenSoldAvgProfit:  data.TokenSoldAvgProfit,
		HistoryBoughtCost:   data.HistoryBoughtCost,
		TokenAvgCost:        data.TokenAvgCost,
		TokenNum:            data.TokenNum,
		ProfitNum:           data.ProfitNum,
		PnlLtMinusDot5Num:   data.PNLLtMinusDot5Num,
		PnlMinusDot5_0XNum:  data.PNLMinusDot50xNum,
		PnlLt_2XNum:         data.PNLLt2xNum,
		Pnl_2X_5XNum:        data.PNL2x5xNum,
		PnlGt_5XNum:         data.PNLGt5xNum,
		GasCost:             data.GasCost,
		Bind:                data.Bind,
		Avatar:              data.Avatar,
		Name:                data.Name,
		Ens:                 data.ENS,
		Tags:                data.Tags,
		TagRank:             convertToProtoWalletStatsTagRank(&data.TagRank),
		TwitterName:         data.TwitterName,
		TwitterUsername:     data.TwitterUsername,
		TwitterBind:         data.TwitterBind,
		TwitterFansNum:      data.TwitterFansNum,
		FollowersCount:      data.FollowersCount,
		IsContract:          data.IsContract,
		LastActiveTimestamp: data.LastActiveTimestamp,
		Risk:                convertToProtoRisk(&data.Risk),
		AvgHoldingPeroid:    data.AvgHoldingPeriod,
		UpdatedAt:           data.UpdatedAt,
		RefreshRequestedAt:  getRefreshRequestedAt(data.RefreshRequestedAt),
		FollowCount:         data.FollowCount,
		RemarkCount:         data.RemarkCount,
		TotalVolume:         data.TotalVolume,
	}
}

func convertToProtoWalletStatsTagRank(tagRank *model.WalletStatsTagRank) *pb.WalletStatsTagRank {
	return &pb.WalletStatsTagRank{
		BluechipOwner: tagRank.BluechipOwner,
	}
}

func convertToProtoRisk(risk *model.Risk) *pb.Risk {
	return &pb.Risk{
		TokenActive:        risk.TokenActive,
		TokenHoneypot:      risk.TokenHoneypot,
		TokenHoneypotRatio: risk.TokenHoneypotRatio,
		NoBuyHold:          risk.NoBuyHold,
		NoBuyHoldRatio:     risk.NoBuyHoldRatio,
		SellPassBuy:        risk.SellPassBuy,
		SellPassBuyRatio:   risk.SellPassBuyRatio,
		FastTx:             risk.FastTx,
		FastTxRatio:        risk.FastTxRatio,
	}
}

func getRefreshRequestedAt(refreshRequestedAt *int64) int64 {
	if refreshRequestedAt == nil {
		return 0
	}
	return *refreshRequestedAt
}
