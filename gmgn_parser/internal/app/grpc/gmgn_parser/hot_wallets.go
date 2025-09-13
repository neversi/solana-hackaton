package gmgn_parser

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/modules/worker_pool"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const period = "7d"
const totalNumberOfHotWallets = 20

func (s *ParseServer) GetHotWalletsInfo(ctx context.Context, req *pb.HotWalletsRequest) (*pb.HotWalletsResponse, error) {
	wp := worker_pool.GetWorkerPool()

	rankReq := &pb.WalletsRequest{
		Period: period,
		// TODO: почему не проверили что не работает?
		// Tag:       []string{"pump_smart", "smart_degen", "renowned", "fresh_wallet"},
		Orderby:   "pnl_7d",
		Direction: "desc",
	}
	job := worker_pool.WalletsParseJob{
		Ctx:      ctx,
		Req:      rankReq,
		Response: make(chan *model.WalletsResponse, 1),
		Error:    make(chan error, 1),
	}

	HotWalletsResponse := &pb.HotWalletsResponse{
		Data: make([]*pb.HotWalletsData, 0, totalNumberOfHotWallets),
	}

	select {
	case wp.JobQueue <- &job:
	case <-ctx.Done():
		HotWalletsResponse.Code = 1
		HotWalletsResponse.Message = "Request context cancelled during job submission"
		return HotWalletsResponse, nil
	}

	select {
	case <-ctx.Done():
		HotWalletsResponse.Code = 1
		HotWalletsResponse.Message = "Request context cancelled"
		return HotWalletsResponse, nil
	case res, ok := <-job.Response:
		if ok {
			resp := convertToProtoWalletsResponse(res)
			for index, wallet := range resp.Data.Rank {
				if index < totalNumberOfHotWallets {
					HotWalletsResponse.Data = append(HotWalletsResponse.Data, &pb.HotWalletsData{
						WalletAddress:  wallet.WalletAddress,
						WalletName:     wallet.Name,
						Pnl:            wallet.Pnl_7D,
						RealizedProfit: wallet.RealizedProfit_7D,
					})
				}
			}
		}
	case err, ok := <-job.Error:
		if ok {
			return nil, err
		}
	}

	// Check if we have any wallets to process
	if len(HotWalletsResponse.Data) == 0 {
		HotWalletsResponse.Code = 0
		HotWalletsResponse.Message = "Success - no wallets found"
		return HotWalletsResponse, nil
	}

	// Process wallet holdings and stats for each wallet concurrently
	var wg sync.WaitGroup
	numWallets := len(HotWalletsResponse.Data)

	// Use channels to collect results
	holdingsResults := make(chan struct {
		index        int
		tokensCount  int32
		totalBalance float64
		err          error
	}, numWallets)

	statsResults := make(chan struct {
		index      int
		totalSwaps int32
		err        error
	}, numWallets)

	dailyProfitResults := make(chan struct {
		index           int
		dailyProfitData []*pb.DailyProfitData
		err             error
	}, numWallets)

	for i, wallet := range HotWalletsResponse.Data {
		if i > 0 && i%5 == 0 {
			time.Sleep(50 * time.Millisecond)
		}

		wg.Add(1)
		go func(index int, walletData *pb.HotWalletsData) {
			defer wg.Done()

			walletHoldingsReq := &pb.WalletHoldingsRequest{
				WalletAddress: walletData.WalletAddress,
			}
			jobHoldings := &worker_pool.WalletHoldingsParseJob{
				Ctx:      ctx,
				Req:      walletHoldingsReq,
				Response: make(chan *model.WalletHoldingsResponse, 1),
				Error:    make(chan error, 1),
			}

			submitted := false
			for retries := 0; retries < 3 && !submitted; retries++ {
				select {
				case wp.JobQueue <- jobHoldings:
					submitted = true
				case <-ctx.Done():
					holdingsResults <- struct {
						index        int
						tokensCount  int32
						totalBalance float64
						err          error
					}{index, 0, 0, ctx.Err()}
					return
				default:
					if retries < 2 {
						select {
						case <-time.After(time.Duration(retries+1) * 100 * time.Millisecond):
							continue
						case <-ctx.Done():
							holdingsResults <- struct {
								index        int
								tokensCount  int32
								totalBalance float64
								err          error
							}{index, 0, 0, ctx.Err()}
							return
						}
					}
				}
			}

			if !submitted {
				holdingsResults <- struct {
					index        int
					tokensCount  int32
					totalBalance float64
					err          error
				}{index, 0, 0, fmt.Errorf("worker pool queue full after retries")}
				return
			}

			// Wait for the holdings response
			select {
			case holdingsRes, ok := <-jobHoldings.Response:
				if ok && holdingsRes != nil && holdingsRes.Data.Holdings != nil {
					tokensCount := int32(len(holdingsRes.Data.Holdings))
					var totalBalance float64

					for _, holding := range holdingsRes.Data.Holdings {
						if holding.UsdValue != "" {
							if usd, err := strconv.ParseFloat(holding.UsdValue, 64); err == nil {
								totalBalance += usd
							}
						}
					}

					holdingsResults <- struct {
						index        int
						tokensCount  int32
						totalBalance float64
						err          error
					}{index, tokensCount, totalBalance, nil}
				} else {
					holdingsResults <- struct {
						index        int
						tokensCount  int32
						totalBalance float64
						err          error
					}{index, 0, 0, nil}
				}
			case err, ok := <-jobHoldings.Error:
				if ok {
					holdingsResults <- struct {
						index        int
						tokensCount  int32
						totalBalance float64
						err          error
					}{index, 0, 0, err}
				}
			case <-ctx.Done():
				holdingsResults <- struct {
					index        int
					tokensCount  int32
					totalBalance float64
					err          error
				}{index, 0, 0, ctx.Err()}
			}
		}(i, wallet)
	}

	for i, wallet := range HotWalletsResponse.Data {

		if i > 0 && i%5 == 0 {
			time.Sleep(50 * time.Millisecond)
		}

		wg.Add(1)
		go func(index int, walletData *pb.HotWalletsData) {
			defer wg.Done()

			walletStatsReq := &pb.WalletStatsRequest{
				WalletAddress: walletData.WalletAddress,
				Period:        period,
			}

			jobStats := &worker_pool.WalletStatsParseJob{
				Ctx:      ctx,
				Req:      walletStatsReq,
				Response: make(chan *model.WalletStatsResponse, 1),
				Error:    make(chan error, 1),
			}

			submitted := false
			for retries := 0; retries < 3 && !submitted; retries++ {
				select {
				case wp.JobQueue <- jobStats:
					submitted = true
				case <-ctx.Done():
					statsResults <- struct {
						index      int
						totalSwaps int32
						err        error
					}{index, 0, ctx.Err()}
					return
				default:
					if retries < 2 {
						select {
						case <-time.After(time.Duration(retries+1) * 100 * time.Millisecond):
							continue
						case <-ctx.Done():
							statsResults <- struct {
								index      int
								totalSwaps int32
								err        error
							}{index, 0, ctx.Err()}
							return
						}
					}
				}
			}

			if !submitted {
				statsResults <- struct {
					index      int
					totalSwaps int32
					err        error
				}{index, 0, fmt.Errorf("worker pool queue full after retries")}
				return
			}

			select {
			case statsRes, ok := <-jobStats.Response:
				if ok && statsRes != nil {
					totalSwaps := statsRes.Data.Buy7d + statsRes.Data.Sell7d
					statsResults <- struct {
						index      int
						totalSwaps int32
						err        error
					}{index, int32(totalSwaps), nil}
				} else {
					statsResults <- struct {
						index      int
						totalSwaps int32
						err        error
					}{index, 0, nil}
				}
			case err, ok := <-jobStats.Error:
				if ok {
					statsResults <- struct {
						index      int
						totalSwaps int32
						err        error
					}{index, 0, err}
				}
			case <-ctx.Done():
				statsResults <- struct {
					index      int
					totalSwaps int32
					err        error
				}{index, 0, ctx.Err()}
			}
		}(i, wallet)
	}

	for i, wallet := range HotWalletsResponse.Data {
		if i > 0 && i%5 == 0 {
			time.Sleep(50 * time.Millisecond)
		}

		wg.Add(1)
		go func(index int, walletData *pb.HotWalletsData) {
			defer wg.Done()

			dailyProfitReq := &pb.DailyProfitRequest{
				WalletAddress: walletData.WalletAddress,
				Period:        period,
			}

			jobDailyProfit := &worker_pool.DailyProfitParseJob{
				Ctx:      ctx,
				Req:      dailyProfitReq,
				Response: make(chan *model.DailyProfitResponse, 1),
				Error:    make(chan error, 1),
			}

			submitted := false
			for retries := 0; retries < 3 && !submitted; retries++ {
				select {
				case wp.JobQueue <- jobDailyProfit:
					submitted = true
				case <-ctx.Done():
					dailyProfitResults <- struct {
						index           int
						dailyProfitData []*pb.DailyProfitData
						err             error
					}{index, nil, ctx.Err()}
					return
				default:
					if retries < 2 {
						select {
						case <-time.After(time.Duration(retries+1) * 100 * time.Millisecond):
							continue
						case <-ctx.Done():
							dailyProfitResults <- struct {
								index           int
								dailyProfitData []*pb.DailyProfitData
								err             error
							}{index, nil, ctx.Err()}
							return
						}
					}
				}
			}

			if !submitted {
				dailyProfitResults <- struct {
					index           int
					dailyProfitData []*pb.DailyProfitData
					err             error
				}{index, nil, fmt.Errorf("worker pool queue full after retries")}
				return
			}

			select {
			case dailyProfitRes, ok := <-jobDailyProfit.Response:
				if ok && dailyProfitRes != nil && len(dailyProfitRes.Data) > 0 {

					var dailyProfitDataSlice []*pb.DailyProfitData
					for _, data := range dailyProfitRes.Data {
						dailyProfitDataSlice = append(dailyProfitDataSlice, &pb.DailyProfitData{
							Timestamp: data.Timestamp,
							Profit:    data.Profit,
						})
					}
					dailyProfitResults <- struct {
						index           int
						dailyProfitData []*pb.DailyProfitData
						err             error
					}{index, dailyProfitDataSlice, nil}
				} else {
					dailyProfitResults <- struct {
						index           int
						dailyProfitData []*pb.DailyProfitData
						err             error
					}{index, nil, nil}
				}
			case err, ok := <-jobDailyProfit.Error:
				if ok {
					dailyProfitResults <- struct {
						index           int
						dailyProfitData []*pb.DailyProfitData
						err             error
					}{index, nil, err}
				}
			case <-ctx.Done():
				dailyProfitResults <- struct {
					index           int
					dailyProfitData []*pb.DailyProfitData
					err             error
				}{index, nil, ctx.Err()}
			}
		}(i, wallet)
	}

	// Close channels when all goroutines complete
	go func() {
		wg.Wait()
		close(holdingsResults)
		close(statsResults)
		close(dailyProfitResults)
	}()

	// Collect holdings results
	var errors []string
	holdingsCount := 0
	for result := range holdingsResults {
		if result.err != nil {
			errors = append(errors, fmt.Sprintf("holdings error for wallet %d: %v", result.index, result.err))
		} else {
			HotWalletsResponse.Data[result.index].HoldTokensCount = result.tokensCount
			HotWalletsResponse.Data[result.index].HoldTokensSum = result.totalBalance
		}
		holdingsCount++
		if holdingsCount == numWallets {
			break
		}
	}

	// Collect stats results
	statsCount := 0
	for result := range statsResults {
		if result.err != nil {
			errors = append(errors, fmt.Sprintf("stats error for wallet %d: %v", result.index, result.err))
		} else {
			HotWalletsResponse.Data[result.index].TotalSwap = result.totalSwaps
		}
		statsCount++
		if statsCount == numWallets {
			break
		}
	}

	// Collect daily profit results
	dailyProfitCount := 0
	for result := range dailyProfitResults {
		if result.err != nil {
			errors = append(errors, fmt.Sprintf("daily profit error for wallet %d: %v", result.index, result.err))
		} else {
			HotWalletsResponse.Data[result.index].Data = result.dailyProfitData
		}
		dailyProfitCount++
		if dailyProfitCount == numWallets {
			break
		}
	}

	// Set response based on error status
	if len(errors) > 0 {
		HotWalletsResponse.Code = 1
		HotWalletsResponse.Message = fmt.Sprintf("Errors occurred during processing: %v", errors)

	} else {
		HotWalletsResponse.Code = 0
		HotWalletsResponse.Message = "Success"

	}
	return HotWalletsResponse, nil
}
