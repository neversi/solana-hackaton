package worker_pool

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseHoldersUrl = "https://gmgn.ai/vas/api/v1/token_holders/sol/"

var validHoldersOrderBy = []string{"amount_percentage", "buy_volume_cur", "sell_volume_cur"}

var validHoldersTags = []string{
	"smart_degen", "renowned", "fresh_wallet", "dev", "rat_trader", "transfer_in", "dex_bot", "bundler",
}

var validHoldersDirection = []string{"asc", "desc"}

func convertHoldersUrl(m *gmgn_parser.HoldersRequest) (string, error) {
	if m.TokenAddress == "" {
		return "", fmt.Errorf("Token address cannot be empty")
	}

	u, err := url.Parse(baseHoldersUrl + m.TokenAddress)
	if err != nil {
		return "", err
	}

	q := url.Values{}

	if m.OrderBy != "" {
		if !slices.Contains(validHoldersOrderBy, m.OrderBy) {
			return "", fmt.Errorf("invalid orderby value")
		}
		q.Set("orderby", m.OrderBy)
	}

	if m.Direction != "" {
		if !slices.Contains(validHoldersDirection, m.Direction) {
			return "", fmt.Errorf("invalid direction value")
		}
		q.Set("direction", m.Direction)
	}

	if m.Tag != "" {
		if !slices.Contains(validHoldersTags, m.Tag) {
			return "", fmt.Errorf("invalid tag value")
		}
		q.Set("tag", m.Tag)
	}

	q.Set("following", "false")

	if m.Following {
		q.Set("following", "true")
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
}
