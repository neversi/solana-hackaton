package priceconverter

import (
	"context"

	"github.com/neversi/solana-hackaton/priceconverter/internal/utils"
	pb "github.com/neversi/solana-hackaton/priceconverter/pkg/pb/priceconverter"
)

func (s *Server) GetTokenPrice(_ context.Context, req *pb.GetTokenPriceRequest) (*pb.GetTokenPriceResponse, error) {
	blockchain := req.GetBlockchain()
	response := &pb.GetTokenPriceResponse{
		TokenAddress: req.GetAddress(),
	}

	switch blockchain {
	case pb.Blockchain_Ethereum:
		// resp, err := s.priceConverter.GetERCTokenInfo(req.GetAddress())
		// if err != nil {
		// 	return nil, err
		// }

		// response.Name = resp.TokenName
		// response.Symbol = resp.TokenSymbol
		// response.ExchangeName = resp.ExchangeName
		// response.UsdPrice = resp.UsdPriceFormatted
	case pb.Blockchain_Solana:
		resp, err := s.priceConverter.GetSOLTokenInfo(req.GetAddress())
		if err != nil {
			return nil, err
		}

		response.Name = resp.Name
		response.Symbol = resp.Symbol
		response.ExchangeName = resp.ExchangeName
		response.UsdPrice = utils.Float64ToString(resp.UsdPrice)
	}

	return response, nil
}
