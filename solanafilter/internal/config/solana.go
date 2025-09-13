package config

type FilterType string

const (
	TransferFilter = "transfer"
	SwapFilter     = "swap"
	CoinFilter     = "coin"
)

// SolanaTxFilter ...
type SolanaTxFilter struct {
	LogLevel string `yaml:"log_level" env:"LOG_LEVEL"`

	Kafka Kafka `yaml:"kafka" env:",inline"`
	Nats  Nats  `yaml:"nats" env:",inline"`
	Redis Redis `yaml:"redis" env:",inline"`

	FilterType FilterType `yaml:"filter_type" env:"FILTER_TYPE"`

	SolanaCluster SolanaCluster `yaml:"solana_cluster" env:",inline"`
	Dump          Dump          `yaml:"dump" env:",inline"`
	TxGroup       string        `yaml:"tx_group" env:"TX_TOPIC_GROUP"`

	IsDev       bool `yaml:"is_dev" env:"IS_DEV"`
	GetParsedTx bool `yaml:"get_parsed_tx" env-default:"false" env:"PARSED_TX"`

	PriceConvertor PriceConvertor `yaml:"price_converter" env:",inline"`

	WorkersCount          int    `yaml:"workers_count" env:"SOLANAFILTER_FILTER_WORKERS_COUNT" env-default:"1"`
	AccountManagerAddress string `yaml:"account_manager_addr" env:"SOLANAFILTER_ACCOUNT_MANAGER_ADDRESS"`
}

type PriceConvertor struct {
	ConnectionURL string `yaml:"connection_url" env:"SOLANAFILTER_PRICE_CONVERTOR_CONNECTION_URL"`
}

type SolanaCluster struct {
	ClusterName string `yaml:"cluster_name" env:"SOLANA_CLUSTER_NAME"`
	ClusterWS   string `yaml:"cluster_ws" env:"SOLANA_CLUSTER_WS"`
	ClusterRPC  string `yaml:"cluster_rpc" env:"SOLANA_CLUSTER_RPC"`
	RPS         int    `yaml:"rps" env:"SOLANA_CLUSTER_RPS"`
}

type Redis struct {
	Address  string `yaml:"address" env:"REDIS_ADDRESS"`
	Password string `yaml:"password" env:"REDIS_PASSWORD"`
	DB       int    `yaml:"db" env:"REDIS_DB"`
}
