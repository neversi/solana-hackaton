package orders

import (
	"context"

	pb "github.com/neversi/solana-hackaton/order/pkg/pb/order"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetOrders(ctx context.Context, req *pb.GetOrdersRequest) (*pb.GetOrdersResponse, error) {
	const fn = "GetOrders"

	orders, err := s.orders.GetOrders(ctx, req.TraderAccount)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	orderStats := s.pnlPricer.GetOrdersPnL(req.TraderAccount)

	rsp := &pb.GetOrdersResponse{}
	for _, order := range orders {
		rsp.Orders = append(rsp.Orders, &pb.Order{
			Id:            int64(order.ID),
			TraderAccount: order.TraderAccount,
			TokenAddress:  order.TokenAddress,
			Status:        string(order.Status),

			BuyAmount:       order.BuyAmount,
			BuyAmountInUsd:  order.BuyAmountInUSD,
			SellAmount:      order.SellAmount,
			SellAmountInUsd: order.SellAmountInUSD,
			Timestamp:       order.CreatedAt.Unix(),
		})

		if order, ok := orderStats[order.ID]; ok {
			rsp.Orders[len(rsp.Orders)-1].PnL = order.PnL
			rsp.Orders[len(rsp.Orders)-1].PnLInUSD = order.PnLInUSD
		}

	}

	return rsp, nil
}
