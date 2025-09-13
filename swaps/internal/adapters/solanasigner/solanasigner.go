package solanasigner

import (
	"context"

	"github.com/neversi/solana-hackaton/swaps/internal/config"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type Signer struct {
	logger       scratchLogger.Logger
	solanaClient *rpc.Client
}

func NewSigner(logger scratchLogger.Logger, cfg config.Solana) *Signer {
	cli := rpc.New(cfg.RpcURL)

	return &Signer{
		logger:       logger,
		solanaClient: cli,
	}
}

func (s *Signer) SignJupiterTransaction(ctx context.Context, swapInfo, key string) (*solana.Signature, error) {
	var tx solana.Transaction
	if err := tx.UnmarshalBase64(swapInfo); err != nil {
		s.logger.Error(ctx, "error unmarshalling transaction info", "err", err)
		return nil, err
	}

	privateKey, err := solana.PrivateKeyFromBase58(key)
	if err != nil {
		s.logger.Error(ctx, "error parsing private key", "err", err)
		return nil, err
	}

	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(privateKey.PublicKey()) {
			return &privateKey
		}

		return nil
	})
	if err != nil {
		s.logger.Error(ctx, "error signing transaction", "err", err)
		return nil, err
	}

	signature, err := s.solanaClient.SendTransaction(ctx, &tx)
	if err != nil {
		s.logger.Error(ctx, "error sending transaction", "err", err)
		return nil, err
	}

	return &signature, nil
}
