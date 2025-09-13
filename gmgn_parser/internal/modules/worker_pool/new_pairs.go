package worker_pool

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/google/uuid"
	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseNewPairsUrl = "https://gmgn.ai/defi/quotation/v1/pairs/sol/new_pairs/"

var validNewPairsPeriod = []string{"1m", "5m", "1h", "6h", "24h"}

var validNewPairsOrderBy = []string{
	"liquidity", "market_cap", "base_token_info.holder_count", "swaps",
	"volume", "price", "price_change_percent5m", "price_change_percent1m", "price_change_percent1h",
}

var validNewPairsDirection = []string{"asc", "desc"}

var validNewPairsPlatforms = []string{"pump", "pumpamm", "moonshot", "raydium", "meteora", "fluxbeam", "ocra", "ray_launchpad", "boop"}

var validNewPairsFilters = []string{
	"renounced", "frozen", "burn", "distribed", "token_burnt",
}

func convertNewPairsUrl(m *gmgn_parser.NewPairsRequest) (string, error) {
	if m.Period == "" {
		return "", fmt.Errorf("period cannot be empty")
	} else {
		if !slices.Contains(validNewPairsPeriod, m.Period) {
			return "", fmt.Errorf("invalid period value")
		}
	}

	u, err := url.Parse(baseNewPairsUrl + m.Period)
	if err != nil {
		return "", err
	}

	q := url.Values{}

	if m.OrderBy != "" {
		if !slices.Contains(validNewPairsOrderBy, m.OrderBy) {
			return "", fmt.Errorf("invalid orderby value")
		}
		q.Set("orderby", m.OrderBy)
	}

	if m.Direction != "" {
		if !slices.Contains(validNewPairsDirection, m.Direction) {
			return "", fmt.Errorf("invalid direction value")
		}
		q.Set("direction", m.Direction)
	}

	for _, platform := range m.Platforms {
		if !slices.Contains(validNewPairsPlatforms, platform) {
			return "", fmt.Errorf("invalid platform value")
		}
		q.Add("platforms[]", platform)
	}

	for _, filter := range m.Filters {
		if !slices.Contains(validNewPairsFilters, filter) {
			return "", fmt.Errorf("invalid filter value")
		}
		q.Add("filters[]", filter)
	}

	if m.AddFilters != nil {
		additionalFilters := m.AddFilters

		if additionalFilters.InitLiquidityRange != nil {
			addFloatParam(&q, "min_liquidity", additionalFilters.InitLiquidityRange.Min)
			addFloatParam(&q, "max_liquidity", additionalFilters.InitLiquidityRange.Max)
		}

		if additionalFilters.MarketcapRange != nil {
			addFloatParam(&q, "min_marketcap", additionalFilters.MarketcapRange.Min)
			addFloatParam(&q, "max_marketcap", additionalFilters.MarketcapRange.Max)
		}
		if additionalFilters.SwapsRange != nil {
			addFloatParam(&q, "min_holder_count", additionalFilters.HolderCountRange.Min)
			addFloatParam(&q, "max_holder_count", additionalFilters.HolderCountRange.Max)
		}

		if additionalFilters.SwapsRange != nil {
			addFloatParam(&q, "min_swaps", additionalFilters.SwapsRange.Min)
			addFloatParam(&q, "max_swaps", additionalFilters.SwapsRange.Max)
		}
		if additionalFilters.VolumeRange != nil {
			addFloatParam(&q, "min_volume", additionalFilters.VolumeRange.Min)
			addFloatParam(&q, "max_volume", additionalFilters.VolumeRange.Max)
		}
		if additionalFilters.InsiderRateRange != nil {
			addFloatParam(&q, "min_insider_rate", additionalFilters.InsiderRateRange.Min)
			addFloatParam(&q, "max_insider_rate", additionalFilters.InsiderRateRange.Max)
		}
	}

	deviceID := uuid.New().String()
	q.Add("device_id", deviceID)

	u.RawQuery = q.Encode()
	return u.String(), nil
}
