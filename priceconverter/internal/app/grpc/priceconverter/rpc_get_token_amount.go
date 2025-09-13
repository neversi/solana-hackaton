package priceconverter

import (
	"context"
	"time"

	pb "github.com/neversi/solana-hackaton/priceconverter/pkg/pb/priceconverter"
)

func (s *Server) GetTokenAmount(_ context.Context, req *pb.GetTokenAmountRequest) (*pb.GetTokenAmountResponse, error) {
	blockchain := req.GetBlockchain()
	response := &pb.GetTokenAmountResponse{}

	switch blockchain {
	case pb.Blockchain_Ethereum:
		// // resp, err := s.priceConverter.GetERCTokenAmount(req.GetAddress(), req.GetUsdAmount())
		// // if err != nil {
		// // 	return nil, err
		// // }

		// response.TokenAmount = resp
	case pb.Blockchain_Solana:
		resp, err := s.priceConverter.GetSOLTokenAmount(req.GetAddress(), req.GetUsdAmount(), uint64(time.Now().Unix()))
		if err != nil {
			return nil, err
		}

		response.TokenAmount = resp
	}

	return response, nil
}
