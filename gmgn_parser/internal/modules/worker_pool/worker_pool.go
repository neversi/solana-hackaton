package worker_pool

import (
	"context"
	"log"
	"runtime/debug"
	"sync"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/parser"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/playwright-community/playwright-go"
)

type Proxymanager interface {
	GetProxy(context.Context) *model.Proxy
	ReleaseProxy(context.Context, *model.Proxy) error
	BanProxy(context.Context, *model.Proxy)
}

type WorkerPool struct {
	wg       *sync.WaitGroup
	JobQueue chan ParseJob
	once     sync.Once
	logger   scratchLogger.Logger
}

var defaultPool *WorkerPool

func InitWorkerPool(ctx context.Context, numWorkers int, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	if defaultPool != nil {
		return
	}
	defaultPool = newWorkerPoolInternal(ctx, numWorkers, browser, logger, pm)
}

func newWorkerPoolInternal(ctx context.Context, numWorkers int, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) *WorkerPool {
	pool := &WorkerPool{
		wg:       &sync.WaitGroup{},
		once:     sync.Once{},
		JobQueue: make(chan ParseJob, 100),
		logger:   logger,
	}

	for range numWorkers {
		pool.wg.Add(1)
		go func() {
			defer pool.wg.Done()
			for job := range pool.JobQueue {
				job.Process(ctx, browser, logger, pm)
			}
		}()
	}

	return pool
}

func GetWorkerPool() *WorkerPool {
	if defaultPool == nil {
		log.Fatal("WorkerPool is not initialized. Call InitWorkerPool first.")
	}
	return defaultPool
}

func Close() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC %s", string(debug.Stack()))
		}
	}()

	close(defaultPool.JobQueue)
	defaultPool.wg.Wait()
}

type ParseJob interface {
	Process(ctx context.Context, browserCtx playwright.Browser, logger scratchLogger.Logger, pm Proxymanager)
}

type SwapsParseJob struct {
	Ctx      context.Context
	Req      *pb.SwapsRequest
	Response chan *model.SwapsResponse
	Error    chan error
}

func (j *SwapsParseJob) Process(ctx context.Context, browserCtx playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertSwapsUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseSwaps(ctx, urlReq, browserCtx, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type WalletsParseJob struct {
	Ctx      context.Context
	Req      *pb.WalletsRequest
	Response chan *model.WalletsResponse
	Error    chan error
}

func (j *WalletsParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertWalletsUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseWallets(ctx, urlReq, browser, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type TradersParseJob struct {
	Ctx      context.Context
	Req      *pb.TradersRequest
	Response chan *model.TradersResponse
	Error    chan error
}

func (j *TradersParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertTradersURL(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseTraders(ctx, urlReq, browser, logger, pm, j.Req.WalletAddress)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type CandleBarsParseJob struct {
	Ctx      context.Context
	Req      *pb.CandlesRequest
	Response chan *model.CandleResponse
	Error    chan error
}

func (j *CandleBarsParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertCandleBarsURL(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseCandles(ctx, urlReq, browser, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type NewPairsParseJob struct {
	Ctx      context.Context
	Req      *pb.NewPairsRequest
	Response chan *model.NewPairsResponse
	Error    chan error
}

func (j *NewPairsParseJob) Process(ctx context.Context, browserCtx playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertNewPairsUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseNewPairs(ctx, urlReq, browserCtx, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type HolderParseJob struct {
	Ctx      context.Context
	Req      *pb.HoldersRequest
	Response chan *model.HoldersResponse
	Error    chan error
}

func (j *HolderParseJob) Process(ctx context.Context, browserCtx playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertHoldersUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseHolders(ctx, urlReq, browserCtx, logger, pm, j.Req.WalletAddress)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type WalletHoldingsParseJob struct {
	Ctx      context.Context
	Req      *pb.WalletHoldingsRequest
	Response chan *model.WalletHoldingsResponse
	Error    chan error
}

func (j *WalletHoldingsParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertWalletHoldingsURL(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseWalletHoldings(ctx, urlReq, browser, logger, pm, j.Req.WalletAddress)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type WalletStatsParseJob struct {
	Ctx      context.Context
	Req      *pb.WalletStatsRequest
	Response chan *model.WalletStatsResponse
	Error    chan error
}

func (j *WalletStatsParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertWalletStatsURL(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseWalletStats(ctx, urlReq, browser, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type DailyProfitParseJob struct {
	Ctx      context.Context
	Req      *pb.DailyProfitRequest
	Response chan *model.DailyProfitResponse
	Error    chan error
}

func (j *DailyProfitParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertDailyProfitUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseDailyProfit(ctx, urlReq, browser, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}
	apiResponse.Meta = model.DailyProfitRequest{
		WalletAddress: j.Req.WalletAddress,
		Period:        j.Req.Period,
	}

	j.Response <- apiResponse
}

type WalletActivityParseJob struct {
	Ctx      context.Context
	Req      *pb.WalletActivityRequest
	Response chan *model.WalletActivityResponse
	Error    chan error
}

func (j *WalletActivityParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertWalletActivityUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseWalletActivity(ctx, urlReq, browser, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type TokenStatParseJob struct {
	Ctx      context.Context
	Req      *pb.TokenStatsRequest
	Response chan *model.TokenStatsResponse
	Error    chan error
}

func (j *TokenStatParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertTokenStatUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseTokenStat(ctx, urlReq, browser, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}

type TokenMcapParseJob struct {
	Ctx      context.Context
	Req      *pb.TokenMcapRequest
	Response chan *model.TokenMcapResponse
	Error    chan error
}

func (j *TokenMcapParseJob) Process(ctx context.Context, browser playwright.Browser, logger scratchLogger.Logger, pm Proxymanager) {
	defer close(j.Response)
	defer close(j.Error)

	urlReq, err := convertTokenMcapUrl(j.Req)
	if err != nil {
		j.Error <- err
		return
	}

	apiResponse, err := parser.ParseTokenMcap(ctx, urlReq, browser, logger, pm)
	if err != nil {
		j.Error <- err
		return
	}

	j.Response <- apiResponse
}
