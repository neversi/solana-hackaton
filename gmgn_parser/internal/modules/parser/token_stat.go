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

const fnTokenStat = "ParseTokenStat"

func ParseTokenStat(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) (*model.TokenStatsResponse, error) {
	fnTokenStat := "gmgn_parser." + fnTokenStat

	apiResp, err := fetchAndParseJSONWithRetries[model.TokenStatsResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnTokenStat, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get token stats, application error code %d: %s", fnTokenStat, apiResp.Code, apiResp.Message)
	}

	return apiResp, nil
}
