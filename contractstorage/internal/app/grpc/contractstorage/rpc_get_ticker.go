package contractstorage

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetTokenTicker(ctx context.Context, req *pb.GetTokenTickerRequest) (*pb.GetTokenTickerResponse, error) {
	blockchainSymbol := blockchain.BlockchainSymbol(req.GetBlockchainSymbol())

	if err := validateAddresses([]string{req.Address}, blockchainSymbol); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	tokenRequest := models.TokenRequest{
		Address:    req.GetAddress(),
		Blockchain: blockchainSymbol,
	}

	token, err := s.storageContract.GetToken(ctx, tokenRequest)
	if err != nil {
		return nil, status.Errorf(codes.Unknown, "could not fetch %s: %v", req.Address, err.Error())
	}

	return &pb.GetTokenTickerResponse{
		Symbol:  token.Symbol,
		Decimal: uint32(token.Decimals),
	}, nil
}

func (s *Server) GetDexName(ctx context.Context, req *pb.GetDEXNameRequest) (*pb.GetDEXNameResponse, error) {
	blockchainSymbol := blockchain.BlockchainSymbol(req.GetBlockchainSymbol())

	if err := validateAddresses([]string{req.Address}, blockchainSymbol); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	contractRequest := models.ContractRequest{
		Address: req.GetAddress(),
		Network: blockchainSymbol.String(),
		Type:    pb.FilterType_DEX.String(),
	}

	switch blockchainSymbol {
	case blockchain.EthereumSymbol, blockchain.BaseSymbol, blockchain.BinanceSymbol:
		contracts, err := s.storageContract.GetETHContracts(ctx, []models.ContractRequest{contractRequest})
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		if len(contracts) == 0 {
			return nil, status.Error(codes.NotFound, "dex not found")
		}

		return &pb.GetDEXNameResponse{
			Name: contracts[0].Name,
		}, nil
	case blockchain.SolanaSymbol:
		contracts, err := s.storageContract.GetSOLContracts(ctx, []models.ContractRequest{contractRequest})
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		if len(contracts) == 0 {
			return nil, status.Error(codes.NotFound, "dex not found")
		}

		return &pb.GetDEXNameResponse{
			Name: contracts[0].Name,
		}, nil
	}

	return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("unsuported blockhain type %s", req.BlockchainSymbol))
}

func validateAddresses(addrs []string, blockchainSymbol blockchain.BlockchainSymbol) error {
	for _, addr := range addrs {
		switch blockchainSymbol {
		case blockchain.SolanaSymbol:
			_, err := solana.PublicKeyFromBase58(addr)
			if err != nil {
				return status.Errorf(codes.InvalidArgument, "address %s is not valid", addr)
			}
		}
	}

	return nil
}
