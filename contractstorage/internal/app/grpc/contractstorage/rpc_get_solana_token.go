package contractstorage

import (
	"context"

	"github.com/gagliardetto/solana-go"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetSolanaToken(ctx context.Context, req *pb.GetSolanaTokenRequest) (*pb.GetSolanaTokenResponse, error) {
	// Валидация запроса
	switch searchBy := req.GetSearchBy().(type) {
	case *pb.GetSolanaTokenRequest_Address:
		if searchBy.Address == "" {
			return nil, status.Error(codes.InvalidArgument, "address cannot be empty")
		}
		// Валидация Solana адреса
		_, err := solana.PublicKeyFromBase58(searchBy.Address)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid Solana address: %s", searchBy.Address)
		}

		// Поиск по адресу - получаем полную информацию (как раньше)
		token, fromCache, err := s.storageContract.GetSolanaToken(ctx, searchBy.Address)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to get token: %v", err)
		}

		s.logger.GetSlogLogger().Debug("GetSolanaToken response by address",
			"address", searchBy.Address,
			"name", token.Name,
			"symbol", token.Symbol,
			"decimals", token.Decimals,
			"image_url", token.ImageURL,
			"from_cache", fromCache)

		return &pb.GetSolanaTokenResponse{
			Address:   searchBy.Address,
			Name:      token.Name,
			Symbol:    token.Symbol,
			Decimals:  uint32(token.Decimals),
			FromCache: fromCache,
			ImageUrl:  token.ImageURL,
		}, nil

	case *pb.GetSolanaTokenRequest_Name:
		if searchBy.Name == "" {
			return nil, status.Error(codes.InvalidArgument, "name cannot be empty")
		}

		// Поиск по имени - только если уже сохранен в базе (не фетчим новые)
		contracts, err := s.storageContract.SearchSolanaTokens(ctx, "", searchBy.Name)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to search tokens by name: %v", err)
		}

		if len(contracts) == 0 {
			return nil, status.Errorf(codes.NotFound, "token with name '%s' not found in cache", searchBy.Name)
		}

		// Возвращаем первый найденный токен
		contract := contracts[0]

		s.logger.GetSlogLogger().Debug("GetSolanaToken response by name",
			"name", searchBy.Name,
			"found_tokens", len(contracts),
			"returned_address", contract.Address,
			"symbol", contract.Symbol)

		return &pb.GetSolanaTokenResponse{
			Address:   contract.Address,
			Name:      contract.Name,
			Symbol:    contract.Symbol,
			Decimals:  uint32(contract.Decimals),
			FromCache: true, // Всегда true так как ищем только в кеше
			ImageUrl:  contract.ImageURL,
		}, nil

	default:
		return nil, status.Error(codes.InvalidArgument, "either address or name must be provided")
	}
}
