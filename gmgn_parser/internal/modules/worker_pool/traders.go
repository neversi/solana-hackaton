package worker_pool

import (
	"fmt"
	"net/url"
	"slices"

	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseTradersURL = "https://gmgn.ai/vas/api/v1/token_traders/sol/"

var validTradersOrderBy = []string{
	"realized_profit", "buy_volume_cur", "sell_volume_curr", "profit", "unrealized_profit",
}
var defaultOrderBy = "realized_profit"

var validTradersTags = []string{
	"smart_degen", "renowned", "fresh_wallet", "dev", "rat_trader", "transfer_in", "dex_bot", "bundler",
}

func convertTradersURL(t *pb.TradersRequest) (string, error) {
	if t.Token == "" {
		return "", fmt.Errorf("token cannot be empty")
	}
	if !IsValidSolanaAddress(t.WalletAddress) {
		return "", fmt.Errorf("invalid wallet_address : %s", t.WalletAddress)
	}

	u, err := url.Parse(baseTradersURL + t.Token)
	if err != nil {
		return "", err
	}

	q := url.Values{}

	if t.Orderby == "" {
		t.Orderby = defaultOrderBy
	} else {
		if !slices.Contains(validTradersOrderBy, t.Orderby) {
			return "", fmt.Errorf("invalid orderby value")
		}
	}
	q.Set("orderby", t.Orderby)

	if t.Tag != "" {
		if !slices.Contains(validTradersTags, t.Tag) {
			return "", fmt.Errorf("invalid tag value")
		}
		q.Set("tag", t.Tag)
	}

	if t.WalletAddress != "" {
		q.Add("wallet_address", t.WalletAddress)
	}

	u.RawQuery = q.Encode()

	return u.String(), nil
}
