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

const fnWalletHoldings = "ParseWalletHoldings"

func ParseWalletHoldings(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager, wallet_address string) (*model.WalletHoldingsResponse, error) {
	apiResp, err := fetchAndParseJSONWithRetries[model.WalletHoldingsResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnWalletHoldings, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get holders due to application error code %d: %s", fnWalletHoldings, apiResp.Code, apiResp.Message)
	}

	validateWalletHoldings(apiResp, logger, wallet_address)

	return apiResp, nil
}

func validateWalletHoldings(m *model.WalletHoldingsResponse, logger scratchLogger.Logger, wallet_address string) {
	log := logger.GetSlogLogger().With("fn", fnWalletHoldings)

	if len(m.Data.Holdings) == 0 || m.Data.Holdings == nil {
		log.Warn("successful response but no wallet holdings data found, wallet_address: " + wallet_address)
		metrics.CollectorsInstance.MissingFieldInc(fnWalletHoldings, "Data.Holdings")
		return
	}
	for _, v := range m.Data.Holdings {
		// TODO: validate all fields of new pairs response
		if v.Token.Address == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnWalletHoldings, "token.Address")
			log.Warn("missing Address for a token")
		}
	}
}
