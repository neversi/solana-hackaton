package worker_pool

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/google/uuid"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseWalletsUrl = "https://gmgn.ai/defi/quotation/v1/rank/sol/wallets/"

var validWalletsPeriod = []string{"1m", "5m", "1h", "6h", "24h", "7d"}

var validWalletsOrderBy = []string{
	"pnl_1d", "pnl_7d", "pnl_30d",
	"winrate_7d", "txs", "last_active",
}

var validWalletsDirection = []string{"asc", "desc"}

func convertWalletsUrl(m *pb.WalletsRequest) (string, error) {
	if m.Period == "" {
		return "", fmt.Errorf("period cannot be empty")
	} else {
		if !slices.Contains(validWalletsPeriod, m.Period) {
			return "", fmt.Errorf("invalid period value")
		}
	}

	u, err := url.Parse(baseWalletsUrl + m.Period)
	if err != nil {
		return "", fmt.Errorf("invalid base url: %w", err)
	}

	q := url.Values{}

	if m.Orderby != "" {
		if !slices.Contains(validWalletsOrderBy, m.Orderby) {
			return "", fmt.Errorf("invalid orderby value: %s", m.Orderby)
		}
		q.Set("orderby", m.Orderby)
	}

	if m.Direction != "" {
		if !slices.Contains(validWalletsDirection, m.Direction) {
			return "", fmt.Errorf("invalid direction value: %s", m.Direction)
		}
		q.Set("direction", m.Direction)
	}

	for _, tag := range m.Tag {
		q.Add("tag[]", tag)
	}

	if m.AddFilters != nil {
		af := m.AddFilters

		if af.Pnl_1DRange != nil {
			addFloatParam(&q, "min_pnl_1d", af.Pnl_1DRange.Min)
			addFloatParam(&q, "max_pnl_1d", af.Pnl_1DRange.Max)
			addFloatParam(&q, "min_profit_1d", af.Pnl_1DRange.Min)
			addFloatParam(&q, "max_profit_1d", af.Pnl_1DRange.Max)
		}
		if af.Pnl_7DRange != nil {
			addFloatParam(&q, "min_pnl_7d", af.Pnl_7DRange.Min)
			addFloatParam(&q, "max_pnl_7d", af.Pnl_7DRange.Max)
			addFloatParam(&q, "min_profit_7d", af.Pnl_7DRange.Min)
			addFloatParam(&q, "max_profit_7d", af.Pnl_7DRange.Max)
		}
		if af.Pnl_30DRange != nil {
			addFloatParam(&q, "min_pnl_30d", af.Pnl_30DRange.Min)
			addFloatParam(&q, "max_pnl_30d", af.Pnl_30DRange.Max)
			addFloatParam(&q, "min_profit_30d", af.Pnl_30DRange.Min)
			addFloatParam(&q, "max_profit_30d", af.Pnl_30DRange.Max)
		}
		if af.Winrate_7DRange != nil {
			addFloatParam(&q, "min_winrate", af.Winrate_7DRange.Min)
			addFloatParam(&q, "max_winrate", af.Winrate_7DRange.Max)
		}
		if af.Txs_7DRange != nil {
			addFloatParam(&q, "min_txs", af.Txs_7DRange.Min)
			addFloatParam(&q, "max_txs", af.Txs_7DRange.Max)
		}
		if af.AvgCost_7DRange != nil {
			addFloatParam(&q, "min_avg_cost", af.AvgCost_7DRange.Min)
			addFloatParam(&q, "max_avg_cost", af.AvgCost_7DRange.Max)
		}
	}

	deviceID := uuid.New().String()
	q.Add("device_id", deviceID)

	u.RawQuery = q.Encode()
	return u.String(), nil
}
