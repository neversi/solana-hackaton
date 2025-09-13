package worker_pool

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseDailyProfitUrl = "https://gmgn.ai/api/v1/daily_profit/sol/"

var validPeriodDailyProfit = []string{"1d", "7d", "30d", "all"}

func convertDailyProfitUrl(m *gmgn_parser.DailyProfitRequest) (string, error) {
	if m.WalletAddress == "" {
		return "", fmt.Errorf("wallet address cannot be empty")
	}

	if !IsValidSolanaAddress(m.WalletAddress) {
		return "", fmt.Errorf("invalid wallet_address : %s", m.WalletAddress)
	}
	deviceID := uuid.New().String()

	return baseDailyProfitUrl + m.WalletAddress + "/" + m.Period + "?device_id=" + deviceID, nil
}
