package priceconverter

import (
	"context"

	pb "github.com/neversi/solana-hackaton/priceconverter/pkg/pb/priceconverter"
)

func (s *Server) GetUSDAmount(ctx context.Context, req *pb.GetUSDAmountRequest) (*pb.GetUSDAmountResponse, error) {
	blockchain := req.GetBlockchain()
	response := &pb.GetUSDAmountResponse{}

	switch blockchain {
	case pb.Blockchain_Ethereum:
		// resp, err := s.priceConverter.GetERCUSDAmount(ctx, uint8(req.GetDecimal()), req.GetAddress(), req.GetTokenAmount())
		// if err != nil {
		// 	return nil, err
		// }

		// response.UsdAmount = resp
	case pb.Blockchain_Solana:
		resp, err := s.priceConverter.GetSOLUSDAmount(req.GetAddress(), req.GetTokenAmount(), req.GetTimestamp())
		if err != nil {
			return nil, err
		}

		response.UsdAmount = resp
	}

	return response, nil
}
