package solanaswap

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"sync"

	"github.com/neversi/solana-hackaton/swaps/internal/config"
	"github.com/neversi/solana-hackaton/swaps/internal/models"
	pb "github.com/neversi/solana-hackaton/swaps/pkg/pb/swaps"
	"github.com/neversi/solana-hackaton/userfilter/pkg/cryptous"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/gagliardetto/solana-go"
)

// Jupiter ...
type Jupiter interface {
	GetQuote(ctx context.Context, quote *models.QuoteParams) (*models.QuoteResponse, error)
	SwapRequest(ctx context.Context, request *models.SwapRequest) (*models.SwapResponse, error)
}

// Signer ...
type Signer interface {
	SignJupiterTransaction(ctx context.Context, swapInfo, key string) (*solana.Signature, error)
}

// Storage ...
type Storage interface {
	GetSolanaPrivateKey(ctx context.Context, uid uint64) (*models.Keys, error)
	GetSolanaPrivateKeyByPublic(ctx context.Context, publicKey string) (*models.Keys, error)
}

// Swap ...
type Swap struct {
	logger                scratchLogger.Logger
	jupiter               Jupiter
	signer                Signer
	storage               Storage
	secretKey             []byte
	platformFeePercentage string
	feeAccount            string

	mu       *sync.RWMutex
	privates map[uint64]*models.Keys
}

// NewSwap ...
func NewSwap(
	logger scratchLogger.Logger,
	cfg *config.Config,
	jupiter Jupiter,
	signer Signer,
	storage Storage,
) *Swap {
	return &Swap{
		logger:                logger,
		jupiter:               jupiter,
		signer:                signer,
		storage:               storage,
		secretKey:             []byte(cfg.Secret.Key),
		platformFeePercentage: cfg.Fee.FeePercent,
		feeAccount:            cfg.Fee.FeeAccount,
		mu:                    new(sync.RWMutex),
		privates:              make(map[uint64]*models.Keys),
	}
}

// SignSwap ...
func (s *Swap) SignSwap(ctx context.Context, req *pb.SignSwapRequest) (models.SwapResult, error) {
	params, err := fromRequestToQuoteParams(req, s.platformFeePercentage)
	if err != nil {
		return models.SwapResult{}, err
	}

	quoteRsp, err := s.jupiter.GetQuote(ctx, params)
	if err != nil {
		return models.SwapResult{}, err
	}

	key, err := s.getSolanaPrivateKey(ctx, uint64(req.UserId), req.OwnerAddress)
	if err != nil {
		return models.SwapResult{}, err
	}

	swapRsp, err := s.jupiter.SwapRequest(ctx, fromRequestToSwapRequest(quoteRsp, key, s.feeAccount))
	if err != nil {
		return models.SwapResult{}, err
	}

	signature, err := s.signer.SignJupiterTransaction(ctx, swapRsp.SwapTransaction, key.Private)
	if err != nil {
		return models.SwapResult{}, err
	}

	usdValue, _ := strconv.ParseFloat(quoteRsp.SwapUsdValue, 64)
	outAmount, _ := strconv.ParseInt(quoteRsp.OutAmount, 10, 64)

	return models.SwapResult{
		Signature:      signature.String(),
		USDValue:       usdValue,
		ReceivedAmount: outAmount,
	}, nil
}

// getSolanaPrivateKey ...
func (s *Swap) getSolanaPrivateKey(ctx context.Context, uid uint64, publicKey string) (*models.Keys, error) {
	var err error
	var key *models.Keys
	// s.mu.RLock()
	// key, ok := s.privates[uid]
	// s.mu.RUnlock()
	// if ok {
	// 	return key, nil
	// }

	if publicKey != "" {
		key, err = s.storage.GetSolanaPrivateKeyByPublic(ctx, publicKey)
		if err != nil {
			return nil, err
		}
	} else {
		key, err = s.storage.GetSolanaPrivateKey(ctx, uid)
		if err != nil {
			return nil, err
		}
	}

	privateKey, err := cryptous.Decrypt(s.secretKey, key.Private)
	if err != nil {
		return nil, err
	}

	key.Private = privateKey
	s.mu.Lock()
	s.privates[uid] = key
	s.mu.Unlock()

	return key, nil
}

// fromRequestToQuoteParams ...
func fromRequestToQuoteParams(req *pb.SignSwapRequest, platformFeePercentage string) (*models.QuoteParams, error) {
	amount, err := toDecimalCoins(req.Amount, int(req.InputCoin.Decimal))
	if err != nil {
		return nil, err
	}

	slippageBps, err := toBps(req.SlippagePercentage)
	if err != nil {
		return nil, err
	}

	platformFeeBps, err := toBps(platformFeePercentage)
	if err != nil {
		return nil, err
	}

	return &models.QuoteParams{
		InputMint:      req.InputCoin.Address,
		OutputMint:     req.OutputCoin.Address,
		Amount:         amount,
		AutoSlippage:   req.AutoSlippage,
		SlippageBps:    slippageBps,
		PlatformFeeBps: platformFeeBps,
	}, nil
}

// toDecimalCoins ...
func toDecimalCoins(amountStr string, decimal int) (string, error) {
	amount, ok := new(big.Float).SetString(amountStr)
	if !ok {
		return "", fmt.Errorf("invalid amount %s", amountStr)
	}

	multiplier := new(big.Float).SetFloat64(math.Pow10(decimal))
	lamports := new(big.Float).Mul(amount, multiplier)

	return lamports.Text('f', 0), nil
}

// toBps ...
func toBps(amountStr string) (uint64, error) {
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount: %s", amountStr)
	}

	// 1% × 10000 = 100 bps
	bps := amount * 10000

	return uint64(bps), nil
}

// fromRequestToSwapRequest ...
func fromRequestToSwapRequest(quoteResponse *models.QuoteResponse, keys *models.Keys, feeAccount string) *models.SwapRequest {
	swapReq := models.NewSwapRequest(quoteResponse)
	swapReq.UserPublicKey = keys.Public
	swapReq.FeeAccount = feeAccount

	return swapReq
}
