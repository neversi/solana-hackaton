package databus

import (
	"context"
	"errors"
	"fmt"

	"time"

	"github.com/neversi/solana-hackaton/gmgn_parser/internal/app/grpc/gmgn_parser"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/config"
	"github.com/neversi/solana-hackaton/gmgn_parser/internal/model"
	"github.com/neversi/solana-hackaton/gmgn_parser/metrics"
	"github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Handler struct {
	Server *gmgn_parser.ParseServer
	Client *Client
	Logger scratchLogger.Logger
	config *Config
}

type Config struct {
	WalletStatsEnabled    bool
	WalletActivityEnabled bool
	WalletHoldingsEnabled bool
	PairsEnabled          bool
	TradersEnabled        bool
	SwapsEnabled          bool
	WalletsEnabled        bool
	CandlesEnabled        bool
	HoldersEnabled        bool
	DailyProfitsEnabled   bool
	HotWalletEnabled      bool
	TokenStatsEnabled     bool
	TokenMcapEnabled      bool
}

func NewHandler(
	server *gmgn_parser.ParseServer,
	client *Client,
	logger scratchLogger.Logger,
	config *config.Config,
) *Handler {
	cfg := Config{
		WalletActivityEnabled: config.GmgnParser.WalletActivityEnabled,
		WalletStatsEnabled:    config.GmgnParser.WalletStatsEnabled,
		WalletHoldingsEnabled: config.GmgnParser.WalletHoldingsEnabled,
		PairsEnabled:          config.GmgnParser.PairsEnabled,
		TradersEnabled:        config.GmgnParser.TradersEnabled,
		SwapsEnabled:          config.GmgnParser.SwapsEnabled,
		WalletsEnabled:        config.GmgnParser.WalletsEnabled,
		CandlesEnabled:        config.GmgnParser.CandlesEnabled,
		HoldersEnabled:        config.GmgnParser.HoldersEnabled,
		DailyProfitsEnabled:   config.GmgnParser.DailyProfitsEnabled,
		HotWalletEnabled:      config.GmgnParser.HotWalletEnabled,
		TokenStatsEnabled:     config.GmgnParser.TokenStatsEnabled,
		TokenMcapEnabled:      config.GmgnParser.TokenMcapEnabled,
	}

	return &Handler{
		Server: server,
		Client: client,
		Logger: logger,
		config: &cfg,
	}
}

func (h *Handler) Handle(ctx context.Context, request *model.Task, topic string) error {
	if request == nil {
		h.Logger.Error(ctx, "received nil task request")
		return fmt.Errorf("received nil task request")
	}

	// topic := request.Service
	taskId := request.ID
	if taskId == "" {
		h.Logger.Error(ctx, "received task request with empty task_id", "source", "gmgn", "blockchain", "sol")
		return fmt.Errorf("task_id is empty")
	}

	payload := request.Payload

	if payload == nil {
		h.Logger.Error(ctx, "task request payload is nil", "task_id", taskId)
		h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, "request payload is nil")
		return nil
	}

	h.Logger.Info(ctx, "processing task request", "task_id", taskId, "source", "gmgn")
	h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_IN_PROGRESS, "processing started")

	parsingStart := time.Now()
	tradersReq := payload.GetTradersRequest()

	if tradersReq != nil {
		if h.config.TradersEnabled {
			h.Logger.Info(ctx, "handling TradersRequest", "task_id", taskId)
			tradersResp, err := h.Server.ParseTraders(ctx, tradersReq)

			if err != nil {
				h.Logger.Error(ctx, "failed to parse traders request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse traders: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseTraders", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, tradersResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed traders request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseTraders", time.Since(parsingStart).Seconds())
		}
		return nil
	}
	swapReq := payload.GetSwapsRequest()
	if swapReq != nil {
		if h.config.SwapsEnabled {
			h.Logger.Info(ctx, "handling SwapsRequest", "task_id", taskId)
			swapsResp, err := h.Server.ParseSwaps(ctx, swapReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse swaps request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse swaps: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseSwaps", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, swapsResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed swaps request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseSwaps", time.Since(parsingStart).Seconds())
		}
		return nil
	}

	walletsReq := payload.GetWalletsRequest()
	if walletsReq != nil {
		if h.config.WalletsEnabled {
			h.Logger.Info(ctx, "handling WalletsRequest", "task_id", taskId)
			walletsResp, err := h.Server.ParseWallets(ctx, walletsReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse wallets request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse wallets: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseWallets", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, walletsResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed wallets request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseWallets", time.Since(parsingStart).Seconds())
		}
		return nil
	}
	CandlesRequest := payload.GetCandlesRequest()
	if CandlesRequest != nil {
		if h.config.CandlesEnabled {
			h.Logger.Info(ctx, "handling CandlesRequest", "task_id", taskId)
			candlesResp, err := h.Server.ParseCandleBars(ctx, CandlesRequest)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse wallets request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse candle bars: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseCandleBars", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, candlesResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed candle bars request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseCandleBars", time.Since(parsingStart).Seconds())
		}
		return nil
	}

	newPairsReq := payload.GetNewPairsRequest()
	if newPairsReq != nil {
		if h.config.PairsEnabled {
			h.Logger.Info(ctx, "handling NewPairsRequest", "task_id", taskId)
			newPairsResp, err := h.Server.ParseNewPairs(ctx, newPairsReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse new pairs request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse new pairs: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseNewPairs", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, newPairsResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed new pairs request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseNewPairs", time.Since(parsingStart).Seconds())
		}
		return nil
	}

	holdersReq := payload.GetHoldersRequest()
	if holdersReq != nil {
		if h.config.HoldersEnabled {
			h.Logger.Info(ctx, "handling HoldersRequest", "task_id", taskId)
			holdersResp, err := h.Server.ParseHolders(ctx, holdersReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse holders request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse holders: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseHolders", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, holdersResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed holders request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseHolders", time.Since(parsingStart).Seconds())
		}
		return nil
	}

	walletHoldings := payload.GetWalletHoldingsRequest()
	if walletHoldings != nil {
		if h.config.WalletHoldingsEnabled {
			h.Logger.Info(ctx, "handling WalletHoldingsRequest", "task_id", taskId)
			walletHoldingsResp, err := h.Server.ParseWalletHoldings(ctx, walletHoldings)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse wallet holdings request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse wallet holdings: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseWalletHoldings", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, walletHoldingsResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed wallet holdings request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseWalletHoldings", time.Since(parsingStart).Seconds())
		}
		return nil
	}
	walletStatsReq := payload.GetWalletStatsRequest()
	if walletStatsReq != nil {
		if h.config.WalletStatsEnabled {
			h.Logger.Info(ctx, "handling WalletStatsReq", "task_id", taskId)
			walletStatsResp, err := h.Server.ParseWalletStats(ctx, walletStatsReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse wallet stats request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse wallet stats: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseWalletStats", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, walletStatsResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed wallet stats request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseWalletStats", time.Since(parsingStart).Seconds())
		}
		return nil
	}
	dailyProfitReq := payload.GetDailyProfitRequest()
	if dailyProfitReq != nil {
		if h.config.DailyProfitsEnabled {
			h.Logger.Info(ctx, "handling DailyProfitReq", "task_id", taskId)
			dailyProfitResp, err := h.Server.ParseDailyProfit(ctx, dailyProfitReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse daily profit request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse daily profit: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseDailyProfit", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, dailyProfitResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed daily profit request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseDailyProfit", time.Since(parsingStart).Seconds())
		}
		return nil
	}
	walletActivityReq := payload.GetWalletActivityRequest()
	if walletActivityReq != nil {
		if h.config.WalletActivityEnabled {
			h.Logger.Info(ctx, "handling WalletActivityReq", "task_id", taskId)
			walletActivityResp, err := h.Server.ParseWalletActivity(ctx, walletActivityReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse wallet activity request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse wallet activity: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseWalletActivity", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, walletActivityResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed wallet activity request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseWalletActivity", time.Since(parsingStart).Seconds())
		}
		return nil
	}
	hotWalletsReq := payload.GetHotWalletsRequest()
	if hotWalletsReq != nil {
		if h.config.HotWalletEnabled {
			h.Logger.Info(ctx, "handling HotWalletsReq", "task_id", taskId)
			hotWalletResp, err := h.Server.GetHotWalletsInfo(ctx, hotWalletsReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse hot wallets request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse hot wallets: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseHotWallets", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, hotWalletResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed hot wallets request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseHotWallets", time.Since(parsingStart).Seconds())
		}
		return nil
	}

	tokenStatsReq := payload.GetTokenStatsRequest()
	if tokenStatsReq != nil {
		if h.config.TokenStatsEnabled {
			h.Logger.Info(ctx, "handling TokenStatsRequest", "task_id", taskId)
			tokenStatsResp, err := h.Server.ParseTokenStats(ctx, tokenStatsReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse token stats request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse token stats: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseTokenStats", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, tokenStatsResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed token stats request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseTokenStats", time.Since(parsingStart).Seconds())
		}
		return nil
	}
	tokenMcapReq := payload.GetTokenMcapRequest()
	if tokenMcapReq != nil {
		if h.config.TokenMcapEnabled {
			h.Logger.Info(ctx, "handling TokenMcapRequest", "task_id", taskId)
			tokenMcapResp, err := h.Server.ParseTokenMcap(ctx, tokenMcapReq)
			if err != nil {
				h.Logger.Error(ctx, "failed to parse token mcap request", "task_id", taskId, "error", err)
				h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, fmt.Sprintf("failed to parse token mcap: %v", err))
				metrics.CollectorsInstance.ProcessingDurationObserve("-1", "ParseTokenMcap", time.Since(parsingStart).Seconds())
				return err
			}

			h.Client.ProduceTaskResult(ctx, taskId, tokenMcapResp, topic)
			h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_COMPLETED, "successfully processed token mcap request")
			metrics.CollectorsInstance.ProcessingDurationObserve("0", "ParseTokenMcap", time.Since(parsingStart).Seconds())
		}
		return nil
	}

	errMsg := fmt.Sprintf("unknown task request payload type: %T", payload.GetTaskPayload())
	h.Logger.Error(ctx, errMsg, "task_id", taskId)
	h.Client.ProduceTaskStatus(ctx, taskId, taskmanager.TaskStatus_FAILED, errMsg)
	return errors.New(errMsg)
}
