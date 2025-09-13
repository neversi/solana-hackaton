package parser

import (
	"context"
	"strconv"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/metrics"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/playwright-community/playwright-go"
)

const fnSwaps = "ParseSwaps"

func ParseSwaps(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) (*model.SwapsResponse, error) {
	apiResp, err := fetchAndParseJSONWithRetries[model.SwapsResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnSwaps, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get traders due to application error code %d: %s", fnSwaps, apiResp.Code, apiResp.Msg)
	}

	validateSwaps(apiResp, logger)

	return apiResp, nil
}

func validateSwaps(m *model.SwapsResponse, logger scratchLogger.Logger) {
	log := logger.GetSlogLogger().With("fn", fnSwaps)

	if len(m.Data.Rank) == 0 || m.Data.Rank == nil {
		log.Warn("successful response but no trader data found")
		metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "Data.Swaps")
		return
	}
	for _, swap := range m.Data.Rank {
		if swap.Symbol == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.Symbol")
			log.Warn("missing Symbol for a swap")
		}

		if swap.Address == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.Address")
			log.Warn("Swap item has empty Address")

		}

		if swap.Liquidity == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.Liquidity")
			log.Warn("Swap item has zero Liquidity")
		}

		if swap.MarketCap == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.MarketCap")
			log.Warn("Swap item has zero MarketCap")
		}

		if swap.HolderCount == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.HolderCount")
			log.Warn("Swap item has zero HolderCount")
		}

		if swap.LaunchpadStatus == 0 { // can be 0 legitimately
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.LaunchpadStatus")
			log.Warn("Swap item has zero LaunchpadStatus")
		}

		if swap.BurnRatio == nil { // interface{}
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.BurnRatioNil")
			log.Warn("Swap item has nil BurnRatio")
		}

		if swap.BurnStatus == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.BurnStatus")
			log.Warn("Swap item has empty BurnStatus")
		}
		if swap.RenouncedMint == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.RenouncedMint")
			log.Warn("Swap item has zero RenouncedMint")
		}
		if swap.RenouncedFreezeAccount == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.RenouncedFreezeAccount")
			log.Warn("Swap item has zero RenouncedFreezeAccount")
		}
		if swap.Top10HolderRate == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.Top10HolderRate")
			log.Warn("Swap item has zero Top10HolderRate")
		}
		if swap.Id == 0 {
			metrics.CollectorsInstance.MissingFieldInc(fnSwaps, "swap.Id")
			log.Warn("Swap item has zero Id")
		}

		// if swap.Chain == "" {
		// 	metrics.MissingField.WithLabelValues("swap.Chain").Inc()
		// 	log.Warn("Swap item has empty Chain")
		// }
		// if swap.Logo == "" {
		// 	metrics.MissingField.WithLabelValues("swap.Logo").Inc()
		// 	log.Warn("Swap item has empty Logo")
		// }
		// if swap.Price == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.Price").Inc()
		// 	log.Warn("Swap item has zero Price")
		// }
		// // PriceChangePercent can be 0
		// // if swap.PriceChangePercent == 0 {
		// // metrics.MissingField.WithLabelValues("swap.PriceChangePercent").Inc()
		// // 	log.Warn("Swap item has zero PriceChangePercent")
		// // }
		// if swap.Swaps == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.Swaps").Inc()
		// 	log.Warn("Swap item has zero Swaps")
		// }
		// if swap.Volume == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.Volume").Inc()
		// 	log.Warn("Swap item has zero Volume")
		// }
		// // HotLevel might be 0 legitimately.
		// // if swap.HotLevel == 0 {
		// // metrics.MissingField.WithLabelValues("swap.HotLevel").Inc()
		// // 	log.Warn("Swap item has zero HotLevel")
		// // }

		// if swap.PoolCreationTimestamp == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.PoolCreationTimestamp").Inc()
		// 	log.Warn("Swap item has zero PoolCreationTimestamp")
		// }
		// PoolType might be 0 legitimately.
		// if swap.PoolType == 0 {
		// metrics.MissingField.WithLabelValues("swap.PoolType").Inc()
		// 	log.Warn("Swap item has zero PoolType")
		// }

		// if swap.PoolTypeStr == "" {
		// 	metrics.MissingField.WithLabelValues("swap.PoolTypeStr").Inc()
		// 	log.Warn("Swap item has empty PoolTypeStr")
		// }
		// if swap.TwitterUsername == "" {
		// 	metrics.MissingField.WithLabelValues("swap.TwitterUsername").Inc()
		// 	log.Warn("Swap item has empty TwitterUsername")
		// }
		// if swap.Website == "" {
		// 	metrics.MissingField.WithLabelValues("swap.Website").Inc()
		// 	log.Warn("Swap item has empty Website")
		// }
		// if swap.Telegram == "" {
		// 	metrics.MissingField.WithLabelValues("swap.Telegram").Inc()
		// 	log.Warn("Swap item has empty Telegram")
		// }
		// if swap.TotalSupply == nil { // interface{}
		// 	metrics.MissingField.WithLabelValues("swap.TotalSupply").Inc()
		// 	log.Warn("Swap item has nil TotalSupply")
		// }
		// if swap.OpenTimestamp == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.OpenTimestamp").Inc()
		// 	log.Warn("Swap item has zero OpenTimestamp")
		// }
		// // PriceChangePercent1m, 5m, 1h can be 0
		// if swap.Buys == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.Buys").Inc()
		// 	log.Warn("Swap item has zero Buys")
		// }
		// if swap.Sells == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.Sells").Inc()
		// 	log.Warn("Swap item has zero Sells")
		// }
		// if swap.InitialLiquidity == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.InitialLiquidity").Inc()
		// 	log.Warn("Swap item has zero InitialLiquidity")
		// }
		// // IsShowAlert is a bool, no check for "missing" unless false is unexpected
		// if swap.Launchpad == "" {
		// 	metrics.MissingField.WithLabelValues("swap.Launchpad").Inc()
		// 	log.Warn("Swap item has empty Launchpad")
		// }
		// if swap.DevTokenBurnAmount == nil { // interface{}
		// 	metrics.MissingField.WithLabelValues("swap.DevTokenBurnAmount").Inc()
		// 	log.Warn("Swap item has nil DevTokenBurnAmount")
		// }
		// if swap.DevTokenBurnRatio == nil { // *float64
		// 	metrics.MissingField.WithLabelValues("swap.DevTokenBurnRatioNil").Inc()
		// 	log.Warn("Swap item has nil DevTokenBurnRatio")
		// } else if *swap.DevTokenBurnRatio == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.DevTokenBurnRatioZero").Inc()
		// 	log.Warn("Swap item has zero DevTokenBurnRatio")
		// }
		// // DexscrAd might be 0 legitimately.
		// // DexscrUpdateLink might be 0 legitimately.
		// // CTOFlag might be 0 legitimately.
		// // TwitterChangeFlag might be 0 legitimately.
		// // TwitterRenameCount might be 0 legitimately.
		// if swap.CreatorTokenStatus == "" {
		// 	metrics.MissingField.WithLabelValues("swap.CreatorTokenStatus").Inc()
		// 	log.Warn("Swap item has empty CreatorTokenStatus")
		// }
		// // CreatorClose is a bool
		// if swap.Creator == "" {
		// 	metrics.MissingField.WithLabelValues("swap.Creator").Inc()
		// 	log.Warn("Swap item has empty Creator")
		// }
		// if swap.RatTraderAmountRate == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.RatTraderAmountRate").Inc()
		// 	log.Warn("Swap item has zero RatTraderAmountRate")
		// }
		// if swap.CreatorCreatedInnerCount == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.CreatorCreatedInnerCount").Inc()
		// 	log.Warn("Swap item has zero CreatorCreatedInnerCount")
		// }
		// if swap.CreatorCreatedOpenCount == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.CreatorCreatedOpenCount").Inc()
		// 	log.Warn("Swap item has zero CreatorCreatedOpenCount")
		// }
		// if swap.CreatorCreatedOpenRatio == nil { // interface{}
		// 	metrics.MissingField.WithLabelValues("swap.CreatorCreatedOpenRatio").Inc()
		// 	log.Warn("Swap item has nil CreatorCreatedOpenRatio")
		// }
		// if swap.BluechipOwnerPercentage == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.BluechipOwnerPercentage").Inc()
		// 	log.Warn("Swap item has zero BluechipOwnerPercentage")
		// }
		// if swap.RugRatio == 0 { // Assuming 0 is not a valid rug ratio, or means "not rugged"
		// 	metrics.MissingField.WithLabelValues("swap.RugRatio").Inc()
		// 	log.Warn("Swap item has zero RugRatio")
		// }
		// if swap.SniperCount == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.SniperCount").Inc()
		// 	log.Warn("Swap item has zero SniperCount")
		// }
		// if swap.SmartDegenCount == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.SmartDegenCount").Inc()
		// 	log.Warn("Swap item has zero SmartDegenCount")
		// }
		// if swap.RenownedCount == 0 {
		// 	metrics.MissingField.WithLabelValues("swap.RenownedCount").Inc()
		// 	log.Warn("Swap item has zero RenownedCount")
		// }
	}
}
