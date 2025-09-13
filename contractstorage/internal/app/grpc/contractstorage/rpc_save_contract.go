package contractstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"

	"github.com/gagliardetto/solana-go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SaveAndGetContractByAddress получает контракты по адресам
func (s *Server) SaveAndGetContractByAddress(ctx context.Context, req *pb.SaveContractByAddressRequest) (*pb.SaveContractByAddressResponse, error) {
	const fn = "GetContractByAddress"

	blockchainSymbol := blockchain.BlockchainSymbol(req.GetBlockchainSymbol())

	if err := validateGetContractByAddressReq(req, blockchainSymbol, s.config.ContractStorage.MaxAddressesPerRequest); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	reqAddresses := make([]models.ContractRequest, len(req.Address))
	for i := range req.Address {
		reqAddresses[i] = models.ContractRequest{
			Address: req.Address[i].Address,
			Network: string(blockchainSymbol),
			Type:    req.Address[i].Type.String(),
			Name:    req.Address[i].Name,
			Text:    req.Address[i].Text,
		}
	}

	switch blockchainSymbol {
	case blockchain.EthereumSymbol, blockchain.BaseSymbol, blockchain.BinanceSymbol:
		existed, newContracts, err := s.storageContract.SaveAndGetEthContractsByAddresses(ctx, reqAddresses)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		existedRspPb, err := convertETHToFilterPb(existed)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		newRspPb, err := convertETHToFilterPb(newContracts)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		return &pb.SaveContractByAddressResponse{
			Existed: existedRspPb,
			New:     newRspPb,
		}, nil
	case blockchain.SolanaSymbol:
		existed, newContracts, err := s.storageContract.SaveSOLContracts(ctx, reqAddresses)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		existedRspPb, err := convertSOLToFilterPb(existed)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		newRspPb, err := convertSOLToFilterPb(newContracts)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		return &pb.SaveContractByAddressResponse{
			Existed: existedRspPb,
			New:     newRspPb,
		}, nil
	}

	return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("unsuported blockhain type %s", req.BlockchainSymbol))
}

// SaveAndGetContractByAddress получает контракты по адресам
func (s *Server) GetContractABI(ctx context.Context, req *pb.GetContractABIRequest) (*pb.GetContractABIResponse, error) {
	const fn = "GetETHContractABI"

	blockchainSymbol := blockchain.BlockchainSymbol(req.GetBlockchainSymbol())

	switch blockchainSymbol {
	case blockchain.EthereumSymbol, blockchain.BaseSymbol, blockchain.BinanceSymbol:
		contracts, err := s.storageContract.GetETHContracts(ctx, []models.ContractRequest{
			models.ContractRequest{
				Address: req.BlockchainAddress,
				Network: blockchainSymbol.String(),
				Type:    pb.FilterType_DEX.String(),
			},
		})
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		if len(contracts) == 0 {
			return nil, status.Error(codes.NotFound, "no contract found")
		}

		return &pb.GetContractABIResponse{
			Abi: contracts[0].ABI,
		}, nil
	case blockchain.SolanaSymbol:
		contracts, err := s.storageContract.GetSOLContracts(ctx, []models.ContractRequest{
			{
				Address: req.BlockchainAddress,
				Network: blockchainSymbol.String(),
				Type:    pb.FilterType_DEX.String(),
			},
		})
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		if len(contracts) == 0 {
			return nil, status.Error(codes.NotFound, "no contract found")
		}

		return &pb.GetContractABIResponse{
			Abi: []byte(contracts[0].DataIDL[len(contracts[0].DataIDL)-1].IDL),
		}, nil
	}

	return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("unsuported blockhain type %s", req.BlockchainSymbol))
}

func validateGetContractByAddressReq(req *pb.SaveContractByAddressRequest, symbol blockchain.BlockchainSymbol, maxAddressesPerRequest int) error {
	switch {
	case len(req.Address) == 0:
		return status.Error(codes.InvalidArgument, "at least one address is required")
	case len(req.Address) > maxAddressesPerRequest:
		return status.Errorf(codes.InvalidArgument, "too many addresses: max %d allowed", maxAddressesPerRequest)
	case !symbol.IsValid():
		return status.Error(codes.InvalidArgument, "invalid blockchain symbol")
	}

	// Проверяем каждый адрес на пустоту и допустимые символы
	for i, addr := range req.Address {
		if addr.Address == "" {
			return status.Errorf(codes.InvalidArgument, "address at index %d is empty", i)
		}
		// Здесь можно добавить дополнительную валидацию адреса
		// например, проверку формата для конкретного блокчейна

		switch req.BlockchainSymbol {
		case blockchain.SolanaSymbol.String():
			_, err := solana.PublicKeyFromBase58(addr.Address)
			if err != nil {
				return status.Errorf(codes.InvalidArgument, "address at index %d is not valid", i)
			}
		}
	}

	return nil
}

func convertETHToFilterPb(contracts []models.ETHContract) ([]*pb.ContractModelResponse, error) {
	rspPb := make([]*pb.ContractModelResponse, len(contracts))
	for i := range contracts {
		filterType, err := convertTypeToPbType(contracts[i].Type)
		if err != nil {
			return nil, err
		}

		rspPb[i] = &pb.ContractModelResponse{
			Address: contracts[i].Address,
			Name:    contracts[i].Name,
			Type:    filterType,
			Abi:     contracts[i].ABI,
		}
	}

	return rspPb, nil
}

func convertSOLToFilterPb(contracts []models.SOLContract) ([]*pb.ContractModelResponse, error) {
	rspPb := make([]*pb.ContractModelResponse, len(contracts))
	for i := range contracts {
		filterType, err := convertTypeToPbType(contracts[i].Type)
		if err != nil {
			return nil, err
		}

		// ABI????
		rspPb[i] = &pb.ContractModelResponse{
			Address: contracts[i].Address,
			Name:    contracts[i].Name,
			Type:    filterType,
		}
	}

	return rspPb, nil
}

func convertTypeToPbType(raw string) (pb.FilterType, error) {
	switch raw {
	case pb.FilterType_DEX.String():
		return pb.FilterType_DEX, nil
	case pb.FilterType_Coin.String():
		return pb.FilterType_Coin, nil
	}

	return pb.FilterType_DEX, errors.New("invalid filter type")
}
