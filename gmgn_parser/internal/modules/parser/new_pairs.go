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

const fnNewPairs = "ParseNewPairs"

func ParseNewPairs(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) (*model.NewPairsResponse, error) {
	apiResp, err := fetchAndParseJSONWithRetries[model.NewPairsResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnNewPairs, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get new pairs due to application error code %d: %s", fnSwaps, apiResp.Code, apiResp.Msg)
	}

	validateNewPars(apiResp, logger)

	return apiResp, nil
}

func validateNewPars(m *model.NewPairsResponse, logger scratchLogger.Logger) {
	log := logger.GetSlogLogger().With("fn", fnNewPairs)

	if len(m.Data.Pairs) == 0 || m.Data.Pairs == nil {
		log.Warn("successful response but no trader data found")
		metrics.CollectorsInstance.MissingFieldInc(fnNewPairs, "Data.NewPairs")
		return
	}
	for _, pair := range m.Data.Pairs {
		// TODO: validate all fields of new pairs response
		if pair.BotDegenCount == "" {
			metrics.CollectorsInstance.MissingFieldInc(fnNewPairs, "pair.BotDegenCount")
			log.Warn("missing Symbol for a pair")
		}
	}
}
