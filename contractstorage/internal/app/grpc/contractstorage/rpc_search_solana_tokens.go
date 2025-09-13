package contractstorage

import (
	"context"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) SearchSolanaTokens(ctx context.Context, req *pb.SearchSolanaTokensRequest) (*pb.SearchSolanaTokensResponse, error) {
	// Валидация запроса
	switch searchBy := req.GetSearchBy().(type) {
	case *pb.SearchSolanaTokensRequest_Address:
		if searchBy.Address == "" {
			return nil, status.Error(codes.InvalidArgument, "address cannot be empty")
		}
		// Валидация Solana адреса
		_, err := solana.PublicKeyFromBase58(searchBy.Address)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid Solana address: %s", searchBy.Address)
		}

		// Поиск по адресу
		contracts, err := s.storageContract.SearchSolanaTokens(ctx, searchBy.Address, "")
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to search tokens by address: %v", err)
		}

		return buildSearchResponse(contracts), nil

	case *pb.SearchSolanaTokensRequest_Name:
		if searchBy.Name == "" {
			return nil, status.Error(codes.InvalidArgument, "name cannot be empty")
		}

		// Поиск по имени
		contracts, err := s.storageContract.SearchSolanaTokens(ctx, "", searchBy.Name)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to search tokens by name: %v", err)
		}

		return buildSearchResponse(contracts), nil

	default:
		return nil, status.Error(codes.InvalidArgument, "either address or name must be provided")
	}
}

func buildSearchResponse(contracts []models.SOLContract) *pb.SearchSolanaTokensResponse {
	tokens := make([]*pb.SolanaToken, len(contracts))
	for i, contract := range contracts {
		tokens[i] = &pb.SolanaToken{
			Address:   contract.Address,
			Name:      contract.Name,
			Symbol:    contract.Symbol,
			Decimals:  uint32(contract.Decimals),
			ImageUrl:  contract.ImageURL,
			FromCache: true, // Всегда true так как ищем в кеше
		}
	}

	return &pb.SearchSolanaTokensResponse{
		Tokens:     tokens,
		TotalCount: uint32(len(tokens)),
	}
}
