package orders

import (
	"context"

	pb "github.com/neversi/solana-hackaton/order/pkg/pb/order"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) Buy(ctx context.Context, req *pb.BuyRequest) (*pb.BuyResponse, error) {
	const fn = "Buy"

	price, err := s.orders.Buy(ctx, req.TraderAccount, req.TokenAddress, req.Amount, req.Decimals)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.BuyResponse{
		PriceUsd: price,
	}, nil
}

func (s *Server) Sell(ctx context.Context, req *pb.SellRequest) (*pb.SellResponse, error) {
	const fn = "Sell"

	price, err := s.orders.Sell(ctx, req.TraderAccount, req.TokenAddress, req.Amount, req.Decimals)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.SellResponse{
		PriceUsd: price,
	}, nil
}
