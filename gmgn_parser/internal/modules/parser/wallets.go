package parser

import (
	"context"
	"fmt"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/metrics" // Added metrics import
	"github.com/playwright-community/playwright-go"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

const fnWallets = "ParseWallets"

func ParseWallets(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) (*model.WalletsResponse, error) {
	apiResp, err := fetchAndParseJSONWithRetries[model.WalletsResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("API returned error code %d: %s (URL: %s)", apiResp.Code, apiResp.Msg, url)
	}

	validateWallets(apiResp, logger)

	return apiResp, nil
}

func validateWallets(m *model.WalletsResponse, logger scratchLogger.Logger) {
	log := logger.GetSlogLogger().With("fn", fnWallets)

	if len(m.Data.Rank) == 0 || m.Data.Rank == nil {
		log.Warn("successful response but no trader data found")
		metrics.CollectorsInstance.MissingFieldInc(fnWallets, "Data.Wallet")
		return
	}

	for _, wallet := range m.Data.Rank {
		if wallet.WalletAddress == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnWallets, "wallet.WalletAddress")
			log.Warn("Wallet item has empty WalletAddress")
		}
		if wallet.Address == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnWallets, "wallet.Address")
			log.Warn("Wallet item has empty Address")
		}
		if wallet.RealizedProfit == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnWallets, "wallet.RealizedProfit")
			log.Warn("Wallet item has zero RealizedProfit")
		}
		if wallet.Buy == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnWallets, "wallet.Buy")
			log.Warn("Wallet item has zero Buy count")
		}
		if wallet.Sell == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnWallets, "wallet.Sell")
			log.Warn("Wallet item has zero Sell count")
		}
		if wallet.LastActive == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnWallets, "wallet.LastActive")
			log.Warn("Wallet item has zero LastActive timestamp")
		}
		// if wallet.RealizedProfit1d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.RealizedProfit1d").Inc()
		// 	log.Warn("Wallet item has zero RealizedProfit1d")
		// }
		// if wallet.RealizedProfit7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.RealizedProfit7d").Inc()
		// 	log.Warn("Wallet item has zero RealizedProfit7d")
		// }
		// if wallet.RealizedProfit30d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.RealizedProfit30d").Inc()
		// 	log.Warn("Wallet item has zero RealizedProfit30d")
		// }
		// if wallet.Pnl30d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Pnl30d").Inc()
		// 	log.Warn("Wallet item has zero Pnl30d")
		// }
		// if wallet.Pnl7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Pnl7d").Inc()
		// 	log.Warn("Wallet item has zero Pnl7d")
		// }
		// if wallet.Pnl1d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Pnl1d").Inc()
		// 	log.Warn("Wallet item has zero Pnl1d")
		// }
		// if wallet.Txs30d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Txs30d").Inc()
		// 	log.Warn("Wallet item has zero Txs30d")
		// }
		// if wallet.Buy30d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Buy30d").Inc()
		// 	log.Warn("Wallet item has zero Buy30d")
		// }
		// if wallet.Sell30d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Sell30d").Inc()
		// 	log.Warn("Wallet item has zero Sell30d")
		// }
		// if wallet.Balance == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Balance").Inc()
		// 	log.Warn("Wallet item has zero Balance")
		// }
		// if wallet.EthBalance == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.EthBalance").Inc()
		// 	log.Warn("Wallet item has zero EthBalance")
		// }
		// if wallet.SolBalance == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.SolBalance").Inc()
		// 	log.Warn("Wallet item has zero SolBalance")
		// }
		// if wallet.TrxBalance == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.TrxBalance").Inc()
		// 	log.Warn("Wallet item has zero TrxBalance")
		// }
		// if wallet.TwitterUsername == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.TwitterUsername").Inc()
		// 	log.Warn("Wallet item has empty TwitterUsername")
		// }
		// if wallet.Avatar == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.Avatar").Inc()
		// 	log.Warn("Wallet item has empty Avatar")
		// }
		// if wallet.Ens == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.Ens").Inc()
		// 	log.Warn("Wallet item has empty Ens")
		// }
		// if wallet.Tag == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.Tag").Inc()
		// 	log.Warn("Wallet item has empty Tag")
		// }
		// if wallet.Nickname == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.Nickname").Inc()
		// 	log.Warn("Wallet item has empty Nickname")
		// }
		// if wallet.TagRank == (model.TagRank{}) {
		// 	metrics.MissingField.WithLabelValues("wallet.TagRank").Inc()
		// 	log.Warn("Wallet item has empty TagRank")
		// }
		// if len(wallet.Tags) == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Tags").Inc()
		// 	log.Warn("Wallet item has no Tags")
		// }
		// if wallet.TwitterName == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.TwitterName").Inc()
		// 	log.Warn("Wallet item has empty TwitterName")
		// }
		// if wallet.FollowersCount == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.FollowersCount").Inc()
		// 	log.Warn("Wallet item has zero FollowersCount")
		// }
		// if wallet.IsBlueVerified == nil {
		// 	metrics.MissingField.WithLabelValues("wallet.IsBlueVerified").Inc()
		// 	log.Warn("Wallet item has nil IsBlueVerified")
		// }
		// if wallet.TwitterDescription == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.TwitterDescription").Inc()
		// 	log.Warn("Wallet item has empty TwitterDescription")
		// }
		// if wallet.Name == "" {
		// 	metrics.MissingField.WithLabelValues("wallet.Name").Inc()
		// 	log.Warn("Wallet item has empty Name")
		// }
		// if wallet.AvgHoldTime == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.AvgHoldTime").Inc()
		// 	log.Warn("Wallet item has zero AvgHoldTime")
		// }
		// if len(wallet.RecentBuyTokens) == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.RecentBuyTokens").Inc()
		// 	log.Warn("Wallet item has no RecentBuyTokens")
		// }
		// if wallet.Winrate7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Winrate7d").Inc()
		// 	log.Warn("Wallet item has zero Winrate7d")
		// }
		// if wallet.AvgCost7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.AvgCost7d").Inc()
		// 	log.Warn("Wallet item has zero AvgCost7d")
		// }
		// if wallet.PnlLtMinusDot5Num7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlLtMinusDot5Num7d").Inc()
		// 	log.Warn("Wallet item has zero PnlLtMinusDot5Num7d")
		// }
		// if wallet.PnlMinusDot5To0xNum7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlMinusDot5To0xNum7d").Inc()
		// 	log.Warn("Wallet item has zero PnlMinusDot5To0xNum7d")
		// }
		// if wallet.PnlLt2xNum7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlLt2xNum7d").Inc()
		// 	log.Warn("Wallet item has zero PnlLt2xNum7d")
		// }
		// if wallet.Pnl2xTo5xNum7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Pnl2xTo5xNum7d").Inc()
		// 	log.Warn("Wallet item has zero Pnl2xTo5xNum7d")
		// }
		// if wallet.PnlGt5xNum7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlGt5xNum7d").Inc()
		// 	log.Warn("Wallet item has zero PnlGt5xNum7d")
		// }
		// if wallet.PnlLtMinusDot5Num7dRatio == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlLtMinusDot5Num7dRatio").Inc()
		// 	log.Warn("Wallet item has zero PnlLtMinusDot5Num7dRatio")
		// }
		// if wallet.PnlMinusDot5To0xNum7dRatio == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlMinusDot5To0xNum7dRatio").Inc()
		// 	log.Warn("Wallet item has zero PnlMinusDot5To0xNum7dRatio")
		// }
		// if wallet.PnlLt2xNum7dRatio == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlLt2xNum7dRatio").Inc()
		// 	log.Warn("Wallet item has zero PnlLt2xNum7dRatio")
		// }
		// if wallet.Pnl2xTo5xNum7dRatio == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Pnl2xTo5xNum7dRatio").Inc()
		// 	log.Warn("Wallet item has zero Pnl2xTo5xNum7dRatio")
		// }
		// if wallet.PnlGt5xNum7dRatio == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.PnlGt5xNum7dRatio").Inc()
		// 	log.Warn("Wallet item has zero PnlGt5xNum7dRatio")
		// }
		// if len(wallet.DailyProfit7d) == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.DailyProfit7d").Inc()
		// 	log.Warn("Wallet item has no DailyProfit7d entries")
		// }
		// if wallet.Risk == (model.RiskStats{}) {
		// 	metrics.MissingField.WithLabelValues("wallet.Risk").Inc()
		// 	log.Warn("Wallet item has empty Risk structure")
		// }
		// if wallet.Txs == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.Txs").Inc()
		// 	log.Warn("Wallet item has zero Txs")
		// }
		// if wallet.TokenNum7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.TokenNum7d").Inc()
		// 	log.Warn("Wallet item has zero TokenNum7d")
		// }
		// if wallet.AvgHoldingPeriod7d == 0 {
		// 	metrics.MissingField.WithLabelValues("wallet.AvgHoldingPeriod7d").Inc()
		// 	log.Warn("Wallet item has zero AvgHoldingPeriod7d")
		// }
	}
}
