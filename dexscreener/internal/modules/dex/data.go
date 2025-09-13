package dex

import (
	"context"
	"errors"
	"fmt"

	"github.com/neversi/solana-hackaton/dexscreener/internal/models"
	dataPb "github.com/neversi/solana-hackaton/dexscreener/pkg/pb/dex"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type DexScreenerAdapter interface {
	FetchTokenPair(chainId, tokenAddress string) ([]models.DexScreenerResponse, error)
}

type Producer interface {
	ProduceTaskStatus(ctx context.Context, result *pb.TaskServiceResponse) error
	ProduceTaskResult(ctx context.Context, result *dataPb.TaskManagerResponse) error
}

type Service struct {
	dexAdapter DexScreenerAdapter
	producer   Producer
	logger     scratchLogger.Logger
}

type chainId = string

const (
	SOL = "SOLANA"
	ETH = "ETHEREUM"
)

func NewService(logger scratchLogger.Logger, producer Producer, adapter DexScreenerAdapter) *Service {
	return &Service{
		logger:     logger,
		producer:   producer,
		dexAdapter: adapter,
	}
}

func (s *Service) GetTokenPairInfo(ctx context.Context, taskId string, info *pb.DexScreenerInfo) error {
	taskChainId, err := chainIdToString(info.GetChainId())
	if err != nil {
		s.logger.Error(ctx, "Failed to GetTokenPairInfo", "error", err, "taskId", taskId, "chainId", taskChainId, "tokenAddress", info.GetTokenAddress())
		return fmt.Errorf("Failed to GetTokenPairInfo: %w (taskId=%s, chainId=%s, tokenAddress=%s)", err, taskId, taskChainId, info.GetTokenAddress())
	}
	resps, err := s.dexAdapter.FetchTokenPair(taskChainId, info.GetTokenAddress())
	if err != nil {
		s.logger.Error(ctx, "Failed to GetTokenPairInfo", "error", err)

		if err := s.producer.ProduceTaskStatus(ctx, &pb.TaskServiceResponse{
			TaskId:        taskId,
			Status:        pb.TaskStatus_FAILED,
			FailureReason: fmt.Sprintf("Failed to GetTokenPairInfo: %s", err.Error()),
		}); err != nil {
			s.logger.Error(ctx, "Failed to ProductTaskStatus", "error", err)
			return fmt.Errorf("Failed to ProductTaskStatus: %w", err)
		}

		return fmt.Errorf("Failed to GetTokenPairInfo: %w", err)
	}

	if err := s.producer.ProduceTaskResult(ctx, &dataPb.TaskManagerResponse{
		TaskManagerResponse: &dataPb.TaskManagerResponse_Datainfo{
			Datainfo: &dataPb.DataInfo{
				DexResponse: dexRespToPbResp(resps),
			},
		},
	}); err != nil {
		return err
	}

	if err = s.producer.ProduceTaskStatus(ctx, &pb.TaskServiceResponse{
		TaskId: taskId,
		Status: pb.TaskStatus_COMPLETED,
	}); err != nil {
		s.logger.Error(ctx, "Failed to ProductTaskStatus", "error", err)
		return fmt.Errorf("Failed to ProductTaskStatus: %w", err)
	}

	return nil
}

func dexRespToPbResp(resps []models.DexScreenerResponse) []*dataPb.DexScreenerResponse {
	dexResps := make([]*dataPb.DexScreenerResponse, 0, len(resps))

	for _, resp := range resps {
		dexResps = append(dexResps, &dataPb.DexScreenerResponse{
			ChainId:     resp.ChainId,
			DexId:       resp.DexId,
			Url:         resp.URL,
			PairAddress: resp.PairAddress,
			BaseToken: &dataPb.Token{
				Address: resp.BaseToken.Address,
				Name:    resp.BaseToken.Name,
				Symbol:  resp.BaseToken.Symbol,
			},
			QuoteToken: &dataPb.Token{
				Address: resp.QuoteToken.Address,
				Name:    resp.QuoteToken.Name,
				Symbol:  resp.QuoteToken.Symbol,
			},
			PriceNative: resp.PriceNative,
			PriceUsd:    resp.PriceUsd,
			Txns:        dexTxnsToPb(resp.Txns),
			Volume: &dataPb.Volume{
				M5:  resp.Volume.M5,
				H24: resp.Volume.H24,
				H6:  resp.Volume.H6,
				H1:  resp.Volume.H1,
			},
			PriceChange: &dataPb.PriceChange{
				M5:  resp.PriceChange.M5,
				H24: resp.PriceChange.H24,
				H6:  resp.PriceChange.H6,
				H1:  resp.PriceChange.H1,
			},
			Liquidity: &dataPb.Liquidity{
				Usd:   resp.Liquidity.Usd,
				Base:  resp.Liquidity.Base,
				Quote: resp.Liquidity.Quote,
			},
			Fdv:           resp.FDV,
			MarketCap:     resp.MarketCap,
			PairCreatedAt: resp.PairCreatedAt,
			Info: &dataPb.Info{
				ImageUrl:  resp.Info.ImageUrl,
				Header:    resp.Info.Header,
				OpenGraph: resp.Info.OpenGraph,
				Websites:  dexWebsitesToPb(resp.Info.Websites),
				Socials:   dexSocialsToPb(resp.Info.Socials),
			},
			BoostsActive: resp.BoostsActive,
		})
	}
	return dexResps
}

func dexTxnsToPb(txns map[string]models.Txns) map[string]*dataPb.Txns {
	pbTxns := make(map[string]*dataPb.Txns, len(txns))
	for k, v := range txns {
		pbTxns[k] = &dataPb.Txns{
			Buys:  v.Buys,
			Sells: v.Sells,
		}
	}
	return pbTxns
}

func dexWebsitesToPb(websites []models.Website) []*dataPb.Website {
	pbWebsites := make([]*dataPb.Website, 0, len(websites))
	for _, website := range websites {
		pbWebsites = append(pbWebsites, &dataPb.Website{
			Label: website.Label,
			Url:   website.URL,
		})
	}
	return pbWebsites
}

func dexSocialsToPb(socials []models.Social) []*dataPb.Social {
	pbSocials := make([]*dataPb.Social, 0, len(socials))
	for _, social := range socials {
		pbSocials = append(pbSocials, &dataPb.Social{
			Type: social.Type,
			Url:  social.URL,
		})
	}
	return pbSocials
}

func chainIdToString(chainId pb.ChainID) (chainId, error) {
	switch chainId {
	case pb.ChainID_SOL:
		return SOL, nil
	case pb.ChainID_ETH:
		return ETH, nil
	default:
		return "", errors.New("unknown blockhain id")
	}
}
