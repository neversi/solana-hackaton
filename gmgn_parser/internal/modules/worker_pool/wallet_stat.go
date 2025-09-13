package worker_pool

import (
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/google/uuid"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseWalletStatsURL = "https://gmgn.ai/api/v1/wallet_stat/sol/"

var validPeriod = map[string]bool{
	"1d": true, "7d": true, "30d": true, "all": true,
}

func convertWalletStatsURL(t *pb.WalletStatsRequest) (string, error) {
	if t.WalletAddress == "" {
		return "", fmt.Errorf("wallet_address cannot be empty")
	}
	if !validPeriod[t.Period] {
		return "", fmt.Errorf("invalid period value")
	}
	deviceID := uuid.New().String()

	if !IsValidSolanaAddress(t.WalletAddress) {
		return "", fmt.Errorf("invalid wallet_address : %s", t.WalletAddress)
	}
	return baseWalletStatsURL + t.WalletAddress + "/" + t.Period + "?device_id=" + deviceID, nil
}

func IsValidSolanaAddress(addr string) bool {
	if addr == "" {
		return false
	}

	_, err := solana.PublicKeyFromBase58(addr)
	return err == nil
}
