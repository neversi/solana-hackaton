package parser

import (
	"context"
	"strconv"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/metrics"
	"github.com/playwright-community/playwright-go"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const fnWalletStats = "ParseWalletStats"

func ParseWalletStats(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) (*model.WalletStatsResponse, error) {
	apiResp, err := fetchAndParseJSONWithRetries[model.WalletStatsResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnWalletStats, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get wallet stats due to application error code %d: %s", fnWalletStats, apiResp.Code, apiResp.Message)
	}

	validateWalletStats(apiResp, logger)

	return apiResp, nil
}

func validateWalletStats(m *model.WalletStatsResponse, logger scratchLogger.Logger) {
	log := logger.GetSlogLogger().With("fn", fnWalletStats)

	// Validate response structure
	if m == nil {
		log.Warn("wallet stats response is nil")
		return
	}

	data := &m.Data

	// Validate buy/sell counts are non-negative
	if data.Buy < 0 || data.Sell < 0 {
		log.Warn("negative buy/sell counts detected", "buy", data.Buy, "sell", data.Sell)
	}

	// Validate period-specific counts don't exceed total counts
	if data.Buy1d > data.Buy || data.Buy7d > data.Buy || data.Buy30d > data.Buy {
		log.Warn("period buy counts exceed total buy count",
			"buy_total", data.Buy, "buy_1d", data.Buy1d, "buy_7d", data.Buy7d, "buy_30d", data.Buy30d)
	}

	if data.Sell1d > data.Sell || data.Sell7d > data.Sell || data.Sell30d > data.Sell {
		log.Warn("period sell counts exceed total sell count",
			"sell_total", data.Sell, "sell_1d", data.Sell1d, "sell_7d", data.Sell7d, "sell_30d", data.Sell30d)
	}

	// Validate winrate is between 0 and 1
	if data.Winrate < 0 || data.Winrate > 1 {
		log.Warn("invalid winrate value", "winrate", data.Winrate)
	}

	// Validate token counts are non-negative
	if data.TokenNum < 0 || data.ProfitNum < 0 {
		log.Warn("negative token counts detected", "token_num", data.TokenNum, "profit_num", data.ProfitNum)
	}

	// Validate profit_num doesn't exceed token_num
	if data.ProfitNum > data.TokenNum {
		log.Warn("profit_num exceeds token_num", "profit_num", data.ProfitNum, "token_num", data.TokenNum)
	}

	// Validate PnL distribution counts sum makes sense
	totalPnlCounts := data.PNLLtMinusDot5Num + data.PNLMinusDot50xNum + data.PNLLt2xNum + data.PNL2x5xNum + data.PNLGt5xNum
	if totalPnlCounts > data.TokenNum {
		log.Warn("PnL distribution counts exceed token_num",
			"total_pnl_counts", totalPnlCounts, "token_num", data.TokenNum)
	}

	// Validate timestamps are reasonable (not in the far future)
	currentTime := int64(1750500000) // approximate current timestamp
	if data.LastActiveTimestamp > currentTime+86400 || data.UpdatedAt > currentTime+86400 {
		log.Warn("timestamp appears to be in the future",
			"last_active", data.LastActiveTimestamp, "updated_at", data.UpdatedAt)
	}

	// Validate total_value is non-negative
	if data.TotalValue < 0 {
		log.Warn("negative total_value detected", "total_value", data.TotalValue)
	}

	// Validate gas_cost is non-negative
	if data.GasCost < 0 {
		log.Warn("negative gas_cost detected", "gas_cost", data.GasCost)
	}

	// Validate risk ratios are between 0 and 1
	risk := &data.Risk
	if risk.TokenHoneypotRatio < 0 || risk.TokenHoneypotRatio > 1 {
		log.Warn("invalid token_honeypot_ratio", "ratio", risk.TokenHoneypotRatio)
	}
	if risk.NoBuyHoldRatio < 0 || risk.NoBuyHoldRatio > 1 {
		log.Warn("invalid no_buy_hold_ratio", "ratio", risk.NoBuyHoldRatio)
	}
	if risk.SellPassBuyRatio < 0 || risk.SellPassBuyRatio > 1 {
		log.Warn("invalid sell_pass_buy_ratio", "ratio", risk.SellPassBuyRatio)
	}
	if risk.FastTxRatio < 0 || risk.FastTxRatio > 1 {
		log.Warn("invalid fast_tx_ratio", "ratio", risk.FastTxRatio)
	}

	// Validate follower counts are non-negative
	if data.FollowersCount < 0 || data.FollowCount < 0 || data.RemarkCount < 0 {
		log.Warn("negative follower/follow/remark counts detected",
			"followers", data.FollowersCount, "following", data.FollowCount, "remarks", data.RemarkCount)
	}

	log.Debug("wallet stats validation completed")
}
