package contractstorage

import (
	"context"

	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetJupiterTokens(ctx context.Context, req *pb.GetJupiterTokensRequest) (*pb.GetJupiterTokensResponse, error) {
	s.logger.GetSlogLogger().Info("GetJupiterTokens request",
		"fetch_full_info", req.FetchFullInfo,
		"page", req.Page,
		"page_size", req.PageSize)

	// Вызываем метод для получения Jupiter токенов с пагинацией
	existingTokens, newTokens, totalPages, err := s.storageContract.FetchJupiterTokens(ctx, req.FetchFullInfo, req.Page, req.PageSize)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch Jupiter tokens: %v", err)
	}

	// Объединяем существующие и новые токены
	allTokens := make([]*pb.JupiterToken, 0, len(existingTokens)+len(newTokens))

	// Добавляем существующие токены
	for _, token := range existingTokens {
		pbToken := convertSOLContractToJupiterToken(token, false, req.FetchFullInfo)
		allTokens = append(allTokens, pbToken)
	}

	// Добавляем новые токены
	for _, token := range newTokens {
		pbToken := convertSOLContractToJupiterToken(token, true, req.FetchFullInfo)
		allTokens = append(allTokens, pbToken)
	}

	// Устанавливаем значения по умолчанию для ответа
	currentPage := req.Page
	if currentPage <= 0 {
		currentPage = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 1000
	}

	s.logger.GetSlogLogger().Info("GetJupiterTokens response",
		"total_tokens", len(allTokens),
		"new_tokens", len(newTokens),
		"existing_tokens", len(existingTokens),
		"current_page", currentPage,
		"total_pages", totalPages)

	return &pb.GetJupiterTokensResponse{
		Tokens:         allTokens,
		TotalCount:     uint32(len(allTokens)),
		NewTokensCount: uint32(len(newTokens)),
		CurrentPage:    currentPage,
		TotalPages:     totalPages,
		PageSize:       pageSize,
	}, nil
}

func convertSOLContractToJupiterToken(contract models.SOLContract, isNew bool, fullInfo bool) *pb.JupiterToken {
	token := &pb.JupiterToken{
		Address: contract.Address,
		IsNew:   isNew,
	}

	// Заполняем полную информацию только если запрошена
	if fullInfo {
		token.Name = contract.Name
		token.Symbol = contract.Symbol
		token.Decimals = uint32(contract.Decimals)
		token.ImageUrl = contract.ImageURL
	}

	return token
}
