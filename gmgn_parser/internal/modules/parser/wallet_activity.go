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

const fnWalletActivity = "ParseWalletActivity"

func ParseWalletActivity(ctx context.Context, url string, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) (*model.WalletActivityResponse, error) {
	fnTraders := "gmgn_parser." + fnTraders

	apiResp, err := fetchAndParseJSONWithRetries[model.WalletActivityResponse](ctx, logger, url, browser, pm)
	if err != nil {
		return nil, err
	}
	if apiResp.Code != 0 {
		metrics.CollectorsInstance.CodeErrorInc(fnTraders, strconv.Itoa(int(apiResp.Code)))
		return apiResp, status.Errorf(codes.Internal, "%s failed to get wallet activity, application error code %d: %s", fnTraders, apiResp.Code, apiResp.Message)
	}

	return apiResp, nil
}
