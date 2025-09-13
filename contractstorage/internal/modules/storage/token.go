package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/neversi/solana-hackaton/common/validation"
	"github.com/redis/go-redis/v9"

	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	"github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
)

// TODO add devnet/testnet - now only mainnet
func (s *Storage) GetToken(ctx context.Context, token models.TokenRequest) (*models.Token, error) {
	contract := models.ContractRequest{
		Address: token.Address,
		Network: token.Blockchain.String(),
		Type:    contractstorage.FilterType_Coin.String(),
	}
	switch token.Blockchain {
	case blockchain.SolanaSymbol:
		tokens, err := s.store.GetSOLContracts(ctx, []models.ContractRequest{contract})
		if err != nil {
			return nil, err
		}

		if len(tokens) == 1 {
			res := models.Token{
				Name:     tokens[0].Name,
				Symbol:   tokens[0].Symbol,
				Decimals: tokens[0].Decimals,
				ImageURL: tokens[0].ImageURL,
			}
			return &res, nil
		}

		token, err := s.contractManager.FetchSOLToken(ctx, token.Address)
		if err != nil {
			return nil, err
		}

		return token, nil
	case blockchain.BaseSymbol, blockchain.EthereumSymbol, blockchain.BinanceSymbol:
		address := validation.ChecksumAddress(token.Address)
		req := models.TokenRequest{
			Address:    address,
			Blockchain: token.Blockchain,
		}
		info, err := s.store.GetAddressEthInfo(ctx, req)
		if err != nil {
			if errors.Is(err, redis.Nil) {
				name, decimal, err := s.contractManager.GetEthTokenInfo(ctx, req.Blockchain, address)
				if err != nil {
					return nil, err
				}

				info = &models.Token{
					Symbol:   name,
					Decimals: decimal,
				}

				err = s.store.SaveEthTokenInfo(ctx, req, info)
				if err != nil {
					return nil, err
				}

				return info, nil
			}
			return nil, err
		}

		return info, nil
	}

	return nil, fmt.Errorf("unsupported blockchain: %s", token.Blockchain)
}
