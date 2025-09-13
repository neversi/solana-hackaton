package gmgn_parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

func (s *ParseServer) ParseNewPairs(ctx context.Context, req *gmgn_parser.NewPairsRequest) (*gmgn_parser.NewPairsResponse, error) {
	wp := worker_pool.GetWorkerPool()

	job := worker_pool.NewPairsParseJob{
		Ctx:      ctx,
		Req:      req,
		Response: make(chan *model.NewPairsResponse, 1),
		Error:    make(chan error, 1),
	}

	select {
	case wp.JobQueue <- &job:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res, ok := <-job.Response:
		if ok {

			return convertToProtoNewPairsResponse(res), nil
		}
	case err, ok := <-job.Error:
		if ok {

			return nil, err
		}
	}

	return nil, fmt.Errorf("unexpected error: no return from select")
}

func convertToProtoNewPairsResponse(data *model.NewPairsResponse) *gmgn_parser.NewPairsResponse {
	newPairs := make([]*gmgn_parser.Pair, len(data.Data.Pairs))
	for i, pair := range data.Data.Pairs {
		newPairs[i] = convertToProtoPair(pair)
	}

	return &gmgn_parser.NewPairsResponse{
		Code: data.Code,
		Msg:  data.Msg,
		Data: &gmgn_parser.NewPairsResponseData{
			Pairs: newPairs,
		},
	}
}

func convertToProtoPair(p model.Pair) *gmgn_parser.Pair {
	return &gmgn_parser.Pair{
		Id:                  p.ID,
		Address:             p.Address,
		BaseAddress:         p.BaseAddress,
		QuoteAddress:        p.QuoteAddress,
		QuoteReserve:        convertToString(p.QuoteReserve),
		InitialLiquidity:    convertToString(p.InitialLiquidity),
		InitialQuoteReserve: convertToString(p.InitialQuoteReserve),
		PoolType:            p.PoolType,
		PoolTypeStr:         p.PoolTypeStr,
		QuoteSymbol:         p.QuoteSymbol,
		BaseTokenInfo:       convertToProtoPairsBaseTokenInfo(p.BaseTokenInfo),
		OpenTimestamp:       p.OpenTimestamp,
		BotDegenCount:       convertToString(p.BotDegenCount),
	}
}

func convertToProtoPairsBaseTokenInfo(p model.BaseTokenInfo) *gmgn_parser.BaseTokenInfo {
	return &gmgn_parser.BaseTokenInfo{
		Symbol:                   p.Symbol,
		Name:                     p.Name,
		Logo:                     p.Logo,
		TotalSupply:              p.TotalSupply,
		Price:                    convertToString(p.Price),
		HolderCount:              p.HolderCount,
		PriceChangePercent1H:     convertToString(p.PriceChangePercent1h),
		PriceChangePercent5M:     convertToString(p.PriceChangePercent5m),
		PriceChangePercent1M:     convertToString(p.PriceChangePercent1m),
		BurnRatio:                convertToString(p.BurnRatio),
		BurnStatus:               convertToString(p.BurnStatus),
		IsShowAlert:              p.IsShowAlert,
		HotLevel:                 p.HotLevel,
		Liquidity:                convertToString(p.Liquidity),
		Top_10HolderRate:         convertToFloat64(p.Top10HolderRate),
		RenouncedMint:            p.RenouncedMint,
		RenouncedFreezeAccount:   p.RenouncedFreezeAccount,
		DevTokenBurnAmount:       convertToString(p.DevTokenBurnAmount),
		DevTokenBurnRatio:        convertToFloat64(p.DevTokenBurnRatio),
		TwitterRenameCount:       p.TwitterRenameCount,
		RugRatio:                 convertToFloat64Ptr(p.RugRatio),
		SniperCount:              int32(p.SniperCount),
		SmartDegenCount:          int32(p.SmartDegenCount),
		RenownedCount:            int32(p.RenownedCount),
		MarketCap:                convertToString(p.MarketCap),
		IsWashTrading:            p.IsWashTrading,
		Creator:                  p.Creator,
		CreatorCreatedInnerCount: p.CreatorCreatedInnerCount,
		CreatorCreatedOpenCount:  p.CreatorCreatedOpenCount,
		CreatorCreatedOpenRatio:  convertToString(p.CreatorCreatedOpenRatio),
		CreatorBalanceRate:       convertToFloat64(p.CreatorBalanceRate),
		CreatorTokenStatus:       p.CreatorTokenStatus,
		RatTraderAmountRate:      convertToFloat64(p.RatTraderAmountRate),
		BundlerTraderAmountRate:  convertToFloat64(p.BundlerTraderAmountRate),
		BluechipOwnerPercentage:  convertToFloat64(p.BluechipOwnerPercentage),
		Volume:                   convertToString(p.Volume),
		Swaps:                    p.Swaps,
		Buys:                     p.Buys,
		Sells:                    p.Sells,
		BuyTax:                   convertToFloat64Ptr(p.BuyTax),
		SellTax:                  convertToFloat64Ptr(p.SellTax),
		IsHoneypot:               p.IsHoneypot,
		Renounced:                p.Renounced,
		DexscrAd:                 p.DexscrAd,
		DexscrUpdateLink:         p.DexscrUpdateLink,
		CtoFlag:                  p.CtoFlag,
		TwitterChangeFlag:        p.TwitterChangeFlag,
		Address:                  p.Address,
	}
}

func convertToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch v := v.(type) {
	case int, int32, int64, float32, float64:
		return fmt.Sprintf("%v", v)
	case string:
		return v
	default:
		return ""
	}
}

func convertToFloat64Ptr(v interface{}) *float64 {
	if v == nil {
		return nil
	}
	result := convertToFloat64(v)
	return &result
}
