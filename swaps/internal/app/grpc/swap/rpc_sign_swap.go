package swap

import (
	"context"

	"github.com/ethereum/go-ethereum/log"
	"github.com/neversi/solana-hackaton/common/middleware"

	pb "github.com/neversi/solana-hackaton/swaps/pkg/pb/swaps"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) SignSwap(ctx context.Context, req *pb.SignSwapRequest) (*pb.SignSwapResponse, error) {
	const fn = "SignSwap"

	effectiveUserID, err := middleware.AuthorizeAndGetEffectiveUserID(ctx, req.GetUserId(), true)
	if err != nil {
		log.Error("failed authenticate user", "error", err, "request_userID", req.GetUserId())
		return nil, status.Errorf(codes.Internal, "%s failed to valate user: %s", fn, err.Error())
	}

	req.UserId = effectiveUserID
	rps, err := s.swaps.SignSwap(ctx, req)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.SignSwapResponse{
		Signature:      rps.Signature,
		UsdValue:       rps.USDValue,
		ReceivedAmount: rps.ReceivedAmount,
	}, nil
}
