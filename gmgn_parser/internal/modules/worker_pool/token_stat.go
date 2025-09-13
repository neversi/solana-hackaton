package worker_pool

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseTokenStatUrl = "https://gmgn.ai/api/v1/token_stat/sol/"

func convertTokenStatUrl(m *gmgn_parser.TokenStatsRequest) (string, error) {
	if m.TokenAddress == "" {
		return "", fmt.Errorf("token address cannot be empty")
	}

	if !IsValidSolanaAddress(m.TokenAddress) {
		return "", fmt.Errorf("invalid token_address %s", m.TokenAddress)
	}
	deviceID := uuid.New().String()

	return baseTokenStatUrl + m.TokenAddress + "?device_id=" + deviceID, nil
}
