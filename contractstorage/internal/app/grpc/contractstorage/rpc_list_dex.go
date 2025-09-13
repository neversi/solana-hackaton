package contractstorage

import (
	"context"

	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) ListDEX(ctx context.Context, req *pb.ListDEXRequest) (*pb.ListDEXResponse, error) {
	blockchainSymbol := blockchain.BlockchainSymbol(req.GetBlockchainSymbol())

	sreq := models.ListDexRequest{
		Network: blockchainSymbol.String(),
	}

	var dexes *models.Dexes
	var err error

	switch blockchainSymbol {
	case blockchain.BaseSymbol, blockchain.BinanceSymbol, blockchain.EthereumSymbol:
		dexes, err = s.storageContract.ListETHContracts(ctx, sreq)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to list eth contracts: %v", err)
		}
	case blockchain.SolanaSymbol:
		dexes, err = s.storageContract.ListSOLContracts(ctx, sreq)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to list sol contracts: %v", err)
		}
	default:
		return nil, status.Errorf(codes.InvalidArgument, "unsupported blockchain: %s", blockchainSymbol.String())
	}

	dexesInfo := make([]*pb.DEXInfo, len(dexes.Infos))
	for i := range dexesInfo {
		dexesInfo[i] = &pb.DEXInfo{
			Address: dexes.Infos[i].Address,
			Text:    dexes.Infos[i].Text,
			Name:    dexes.Infos[i].Name,
		}
	}

	return &pb.ListDEXResponse{
		Dexes: dexesInfo,
	}, nil
}
