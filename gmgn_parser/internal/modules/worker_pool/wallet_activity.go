package worker_pool

import (
	"fmt"
	"net/url"

	"github.com/google/uuid"
	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseWalletActivityUrl = "https://gmgn.ai/vas/api/v1/wallet_activity/sol"

func convertWalletActivityUrl(m *gmgn_parser.WalletActivityRequest) (string, error) {
	if m.WalletAddress == "" {
		return "", fmt.Errorf("wallet address cannot be empty")
	}
	if !IsValidSolanaAddress(m.WalletAddress) {
		return "", fmt.Errorf("invalid wallet_address : %s", m.WalletAddress)
	}
	deviceID := uuid.New().String()

	u, err := url.Parse(baseWalletActivityUrl)
	if err != nil {
		return "", err
	}

	q := url.Values{}
	q.Set("wallet", m.WalletAddress)
	q.Set("limit", "50")

	// Add cursor for pagination if provided
	if m.Next != "" {
		q.Set("cursor", m.Next)
	}
	q.Add("device_id", deviceID)

	u.RawQuery = q.Encode()
	return u.String(), nil
}
