package contractstorage

import (
	"context"

	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) ListSolanaTokens(ctx context.Context, req *pb.ListSolanaTokensRequest) (*pb.ListSolanaTokensResponse, error) {
	contracts, totalCount, totalPages, err := s.storageContract.ListSolanaTokensPaginated(ctx, req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list tokens: %v", err)
	}

	items := make([]*pb.SolanaTokenView, 0, len(contracts))
	for _, c := range contracts {
		items = append(items, &pb.SolanaTokenView{
			Address:  c.Address,
			Name:     c.Name,
			Symbol:   c.Symbol,
			Decimals: uint32(c.Decimals),
			ImageUrl: c.ImageURL,
		})
	}

	// Отражаем фактически применённые значения
	page := req.GetPage()
	if page <= 0 {
		page = 1
	}
	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 100
	} else if pageSize > 1000 {
		pageSize = 1000
	}

	return &pb.ListSolanaTokensResponse{
		Tokens:      items,
		TotalCount:  totalCount,
		CurrentPage: page,
		TotalPages:  totalPages,
		PageSize:    pageSize,
	}, nil
}
