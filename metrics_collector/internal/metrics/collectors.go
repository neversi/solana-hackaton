package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Collectors struct {
	TradingInfoUniqueWallets  *prometheus.GaugeVec
	TradingInfoOverallRows    *prometheus.GaugeVec
	TokenMcapDataUniqueTokens *prometheus.GaugeVec

	WalletInfoUniqueWallets *prometheus.GaugeVec
	WalletInfoOverallRows   *prometheus.GaugeVec

	EndpointDataUniqueWallets *prometheus.GaugeVec
	EndpointDataOverallRows   *prometheus.GaugeVec

	HotWalletsUniqueWallets *prometheus.GaugeVec
	HotWalletsOverallRows   *prometheus.GaugeVec
}

// Add helper methods like gmgn does
func (c *Collectors) SetTradingInfoUniqueWallets(source, table string, value float64) {
	c.TradingInfoUniqueWallets.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetTradingInfoOverallRows(source, table string, value float64) {
	c.TradingInfoOverallRows.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetTokenMcapDataUniqueTokens(source, table string, value float64) {
	c.TokenMcapDataUniqueTokens.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetWalletInfoUniqueWallets(source, table string, value float64) {
	c.WalletInfoUniqueWallets.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetWalletInfoOverallRows(source, table string, value float64) {
	c.WalletInfoOverallRows.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetEndpointDataUniqueWallets(source, table string, value float64) {
	c.EndpointDataUniqueWallets.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetEndpointDataOverallRows(source, table string, value float64) {
	c.EndpointDataOverallRows.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetHotWalletsUniqueWallets(source, table string, value float64) {
	c.HotWalletsUniqueWallets.WithLabelValues(source, table).Set(value)
}

func (c *Collectors) SetHotWalletsOverallRows(source, table string, value float64) {
	c.HotWalletsOverallRows.WithLabelValues(source, table).Set(value)
}

var CollectorsInstance = &Collectors{
	TradingInfoUniqueWallets: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "trading_info_unique_wallets",
			Help: "Number of unique wallets in trading_info table (ClickHouse)",
		},
		[]string{"source", "table"},
	),
	TradingInfoOverallRows: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "trading_info_overall_rows",
			Help: "Total number of rows in trading_info table (ClickHouse)",
		},
		[]string{"source", "table"},
	),
	TokenMcapDataUniqueTokens: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "token_mcap_data_unique_tokens",
			Help: "Number of unique tokens in token_mcap_data table (ClickHouse)",
		},
		[]string{"source", "table"},
	),
	WalletInfoUniqueWallets: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "wallet_info_unique_wallets",
			Help: "Number of unique wallets in wallet_info table (PostgreSQL)",
		},
		[]string{"source", "table"},
	),
	WalletInfoOverallRows: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "wallet_info_overall_rows",
			Help: "Total number of rows in wallet_info table (PostgreSQL)",
		},
		[]string{"source", "table"},
	),
	EndpointDataUniqueWallets: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "endpoint_data_unique_wallets",
			Help: "Number of unique wallets in endpoint_data table (PostgreSQL)",
		},
		[]string{"source", "table"},
	),
	EndpointDataOverallRows: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "endpoint_data_overall_rows",
			Help: "Total number of rows in endpoint_data table (PostgreSQL)",
		},
		[]string{"source", "table"},
	),
	HotWalletsUniqueWallets: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "hot_wallets_unique_wallets",
			Help: "Number of unique wallets in hot_wallets table (PostgreSQL)",
		},
		[]string{"source", "table"},
	),
	HotWalletsOverallRows: prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "hot_wallets_overall_rows",
			Help: "Total number of rows in hot_wallets table (PostgreSQL)",
		},
		[]string{"source", "table"},
	),
}

func GetCollectors() *Collectors {
	return CollectorsInstance
}

func init() {
	prometheus.MustRegister(CollectorsInstance.TradingInfoUniqueWallets)
	prometheus.MustRegister(CollectorsInstance.TradingInfoOverallRows)
	prometheus.MustRegister(CollectorsInstance.TokenMcapDataUniqueTokens)
	prometheus.MustRegister(CollectorsInstance.WalletInfoUniqueWallets)
	prometheus.MustRegister(CollectorsInstance.WalletInfoOverallRows)
	prometheus.MustRegister(CollectorsInstance.EndpointDataUniqueWallets)
	prometheus.MustRegister(CollectorsInstance.EndpointDataOverallRows)
}
