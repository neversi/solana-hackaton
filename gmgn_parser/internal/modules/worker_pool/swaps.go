package worker_pool

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"github.com/google/uuid"
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseSwapsUrl = "https://gmgn.ai/defi/quotation/v1/rank/sol/swaps/"

var validSwapsPeriod = []string{"1m", "5m", "1h", "6h", "24h"}

var validSwapsOrderBy = []string{
	"swaps", "liquidity", "marketcap", "bluechip_owner_percentage", "holder_count",
	"smart_degen_count", "renowned_count", "volume", "price",
	"change1m", "change5m", "change1h",
}

var validSwapsDirection = []string{"asc", "desc"}

var validSwapsPlatforms = []string{"pump", "pumpamm", "moonshot", "raydium", "meteora", "fluxbeam", "ocra", "ray_launchpad", "boop"}

var validSwapsFilters = []string{
	"renounced", "frozen", "burn", "distribed", "token_burnt",
}

func convertSwapsUrl(m *pb.SwapsRequest) (string, error) {
	if m.Period == "" {
		return "", fmt.Errorf("period cannot be empty")
	} else {
		if !slices.Contains(validSwapsPeriod, m.Period) {
			return "", fmt.Errorf("invalid period value")
		}
	}

	u, err := url.Parse(baseSwapsUrl + m.Period)
	if err != nil {
		return "", err
	}

	q := url.Values{}

	if m.Orderby != "" {
		if !slices.Contains(validSwapsOrderBy, m.Orderby) {
			return "", fmt.Errorf("invalid orderby value")
		}
		q.Set("orderby", m.Orderby)
	}

	if m.Direction != "" {
		if !slices.Contains(validSwapsDirection, m.Direction) {
			return "", fmt.Errorf("invalid direction value")
		}
		q.Set("direction", m.Direction)
	}

	for _, platform := range m.Platforms {
		if !slices.Contains(validSwapsPlatforms, platform) {
			return "", fmt.Errorf("invalid platform value")
		}
		q.Add("platforms[]", platform)
	}

	for _, filter := range m.Filters {
		if !slices.Contains(validSwapsFilters, filter) {
			return "", fmt.Errorf("invalid filter value")
		}
		q.Add("filters[]", filter)
	}

	if m.AddFilters != nil {
		af := m.AddFilters
		if m.AddFilters.CreatedRange != nil {
			max := m.AddFilters.CreatedRange.Max
			min := m.AddFilters.CreatedRange.Min

			if min != "" && containsTime(min) {
				q.Add("min_created", m.AddFilters.CreatedRange.Min)
			}
			if max != "" && containsTime(max) {
				q.Add("max_created", m.AddFilters.CreatedRange.Max)
			}
		}
		if af.LiquidityRange != nil {
			addFloatParam(&q, "min_liquidity", af.LiquidityRange.Min)
			addFloatParam(&q, "max_liquidity", af.LiquidityRange.Max)
		}

		if af.MarketcapRange != nil {
			addFloatParam(&q, "min_marketcap", af.MarketcapRange.Min)
			addFloatParam(&q, "max_marketcap", af.MarketcapRange.Max)
		}
		if af.SwapsRange != nil {
			addFloatParam(&q, "min_holder_count", af.HolderCountRange.Min)
			addFloatParam(&q, "max_holder_count", af.HolderCountRange.Max)
		}

		if af.SwapsRange != nil {
			addFloatParam(&q, "min_swaps", af.SwapsRange.Min)
			addFloatParam(&q, "max_swaps", af.SwapsRange.Max)
		}
		if af.VolumeRange != nil {
			addFloatParam(&q, "min_volume", af.VolumeRange.Min)
			addFloatParam(&q, "max_volume", af.VolumeRange.Max)
		}
		if af.InsiderRateRange != nil {
			addFloatParam(&q, "min_insider_rate", af.InsiderRateRange.Min)
			addFloatParam(&q, "max_insider_rate", af.InsiderRateRange.Max)
		}
	}

	deviceID := uuid.New().String()
	q.Add("device_id", deviceID)

	u.RawQuery = q.Encode()
	return u.String(), nil
}

func addFloatParam(q *url.Values, key string, val float64) {
	if val != 0 {
		q.Add(key, strconv.FormatFloat(val, 'g', -1, 64))
	}
}

func containsTime(s string) bool {
	if len(s) < 2 {
		return false
	}

	unit := s[len(s)-1]
	if unit != 'm' && unit != 'h' {
		return false
	}

	for _, c := range s[:len(s)-1] {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}
