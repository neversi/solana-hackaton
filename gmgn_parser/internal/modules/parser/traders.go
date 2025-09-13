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

const fnTraders = "ParseTraders"

func ParseTraders(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager, wallet_address string) (*model.TradersResponse, error) {
	fnTraders := "gmgn_parser." + fnTraders

	apiResp, err := fetchAndParseJSONWithRetries[model.TradersResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnTraders, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get traders due to application error code %d: %s", fnTraders, apiResp.Code, apiResp.Message)
	}

	validateTraders(apiResp, logger, wallet_address)

	return apiResp, nil
}

func validateTraders(m *model.TradersResponse, logger scratchLogger.Logger, wallet_address string) {
	log := logger.GetSlogLogger().With("fn", fnTraders)

	if len(m.Data.List) == 0 || m.Data.List == nil {
		log.Warn("successful response but no trader data found, wallet_address: " + wallet_address)
		metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Data.Traders")

	} else {
		for _, trader := range m.Data.List {
			if trader.Address == "" {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.Address")
				log.Warn("missing Address for a trader")
			}
			if trader.AccountAddress == "" {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.AccountAddress")

				log.Warn("missing AccountAddress for a trader")
			}
			if trader.WalletTagV2 == "" {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.WalletTagV2")
				log.Warn("missing WalletTagV2 for a trader", "traderAddress", trader.Address)
			}
			if trader.NativeBalance == "" {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.NativeBalance")
				log.Warn("missing NativeBalance for a trader", "traderAddress", trader.Address)
			}
			if trader.Balance == 0.0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.Balance")
				log.Warn("missing Balance for a trader", "traderAddress", trader.Address)
			}

			if trader.Name == nil {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.Name")
				log.Warn("missing Name for a trader", "traderAddress", trader.Address)
			}
			if trader.NativeTransfer.Name == nil {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.NativeTransfer.Name")
				log.Warn("missing NativeTransfer.Name for a trader", "traderAddress", trader.Address)
			}
			if trader.NativeTransfer.FromAddress == "" {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.NativeTransfer.FromAddress")
				log.Warn("missing NativeTransfer.FromAddress for a trader", "traderAddress", trader.Address)
			}
			if trader.NativeTransfer.Timestamp == 0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.NativeTransfer.Timestamp")
				log.Warn("missing NativeTransfer.Timestamp for a trader", "traderAddress", trader.Address)
			}
			if trader.StartHoldingAt == 0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.StartHoldingAt")
				log.Warn("missing StartHoldingAt for a trader", "traderAddress", trader.Address)
			}
			if trader.LastActiveTimestamp == 0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.LastActiveTimestamp")
				log.Warn("missing LastActiveTimestamp for a trader", "traderAddress", trader.Address)
			}
			if trader.CreatedAt == 0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.CreatedAt")
				log.Warn("missing CreatedAt for a trader", "traderAddress", trader.Address)
			}

			if len(trader.Tags) == 0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.Tags")
				log.Warn("missing Tags for a trader", "traderAddress", trader.Address)
			}
			if len(trader.MakerTokenTags) == 0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.MakerTokenTags")
				log.Warn("missing MakerTokenTags for a trader", "traderAddress", trader.Address)
			}

			if trader.USDValue == 0.0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.USDValue")
				log.Warn("UsdValue is zero for a trader, potentially missing", "traderAddress", trader.Address)
			}

			if trader.SellAmountPercentage < 0.0 || trader.SellAmountPercentage > 1.0 {
				metrics.CollectorsInstance.MissingFieldInc(fnTraders, "Trader.SellAmountPercentage")
				log.Warn("unexpected SellAmountPercentage for a trader", "value", trader.SellAmountPercentage)
			}

		}
	}
}
