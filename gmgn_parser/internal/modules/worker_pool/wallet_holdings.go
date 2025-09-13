package worker_pool

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/google/uuid"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseWalletHoldingsURL = "https://gmgn.ai/api/v1/wallet_holdings/sol/"

var validWalletHoldingsOrderBy = []string{
	"realized_profit", "buy_volume_cur", "sell_volume_curr", "profit", "unrealized_profit", "last_active_timestamp",
}
var defaultWalletHoldingsOrderBy = "realized_profit"

func convertWalletHoldingsURL(t *pb.WalletHoldingsRequest) (string, error) {
	if !IsValidSolanaAddress(t.WalletAddress) {
		return "", fmt.Errorf("invalid wallet_address : %s", t.WalletAddress)
	}
	if t.WalletAddress == "" {
		return "", fmt.Errorf("wallet_address cannot be empty")
	}

	u, err := url.Parse(baseWalletHoldingsURL + t.WalletAddress)
	if err != nil {
		return "", err
	}

	q := url.Values{}

	if t.OrderBy == "" {
		t.OrderBy = defaultWalletHoldingsOrderBy
	} else {
		if !slices.Contains(validWalletHoldingsOrderBy, t.OrderBy) {
			return "", fmt.Errorf("invalid orderby value")
		}
	}
	q.Set("orderby", t.OrderBy)

	if t.Direction == "" || t.Direction == "desc" {
		q.Set("direction", "desc")
	} else {
		q.Set("direction", "asc")
	}

	deviceID := uuid.New().String()
	q.Add("device_id", deviceID)

	// Add cursor for pagination if provided
	if t.Next != "" {
		q.Set("cursor", t.Next)
	}

	u.RawQuery = q.Encode()

	return u.String(), nil
}
