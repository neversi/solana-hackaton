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

const fnHolders = "ParseHolders"

func ParseHolders(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager, wallet_address string) (*model.HoldersResponse, error) {
	apiResp, err := fetchAndParseJSONWithRetries[model.HoldersResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnNewPairs, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get holders due to application error code %d: %s", fnSwaps, apiResp.Code, apiResp.Msg)
	}

	validateHolders(apiResp, logger, wallet_address)

	return apiResp, nil
}

func validateHolders(m *model.HoldersResponse, logger scratchLogger.Logger, wallet_address string) {
	log := logger.GetSlogLogger().With("fn", fnHolders)

	if len(m.Data.List) == 0 || m.Data.List == nil {
		log.Warn("successful response but no trader data found, wallet_address: " + wallet_address)
		metrics.CollectorsInstance.MissingFieldInc(fnHolders, "Data.TokenHolders")
		return
	}
	for _, v := range m.Data.List {
		// TODO: validate all fields of new pairs response
		if v.Address == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnHolders, "pair.Address")
			log.Warn("missing Symbol for a pair")
		}
	}
}
