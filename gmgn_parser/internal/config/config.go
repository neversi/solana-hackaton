package config

import "time"

type GmgnParser struct {
	WorkerPoolSize        int  `yaml:"worker_pool_size" env:"WORKER_POOL_SIZE"`
	WalletActivityEnabled bool `yaml:"wallet_activity_enabled" env:"WALLET_ACTIVITY_ENABLED"`
	WalletStatsEnabled    bool `yaml:"wallet_stats_enabled" env:"WALLET_STATS_ENABLED"`
	WalletHoldingsEnabled bool `yaml:"wallet_holdings_enabled" env:"WALLET_HOLDINGS_ENABLED"`
	PairsEnabled          bool `yaml:"pairs_enabled" env:"PAIRS_ENABLED"`
	TradersEnabled        bool `yaml:"traders_enabled" env:"TRADERS_ENABLED"`
	SwapsEnabled          bool `yaml:"swaps_enabled" env:"SWAPS_ENABLED"`
	WalletsEnabled        bool `yaml:"wallets_enabled" env:"WALLETS_ENABLED"`
	CandlesEnabled        bool `yaml:"candles_enabled" env:"CANDLES_ENABLED"`
	HoldersEnabled        bool `yaml:"holders_enabled" env:"HOLDERS_ENABLED"`
	DailyProfitsEnabled   bool `yaml:"daily_profits_enabled" env:"DAILY_PROFITS_ENABLED"`
	HotWalletEnabled      bool `yaml:"hot_wallet_enabled" env:"HOT_WALLET_ENABLED"`
	TokenStatsEnabled     bool `yaml:"token_stats_enabled" env:"TOKEN_STATS_ENABLED"`
	TokenMcapEnabled      bool `yaml:"token_mcap_enabled" env:"TOKEN_MCAP_ENABLED"`
}

type Config struct {
	LogLevel   string     `mapstructure:"log_level" json:"log_level" yaml:"log_level"`
	GmgnParser GmgnParser `yaml:"gmgn_parser" env:",inline"`
	Kafka      Kafka      `yaml:"kafka" env:",inline"`
	PostgreSQL PostgreSQL `yaml:"postgresql" env:",inline"`
}

type Kafka struct {
	Brokers             []string      `yaml:"kafka_brokers" env:"GMGN_PARSER_KAFKA_BROKERS"`
	ClientId            string        `yaml:"client_id" env:"GMGN_PARSER_KAFKA_CLIENT_ID"`
	TaskRequestTopic    string        `yaml:"task_request_topic" env:"GMGN_PARSER_KAFKA_TASK_REQUEST_TOPIC"`
	TaskStatusTopic     string        `yaml:"task_status_topic" env:"GMGN_PARSER_KAFKA_TASK_STATUS_TOPIC"`
	ConsumerCount       int           `yaml:"consumer_count" env:"GMGN_PARSER_KAFKA_CONSUMER_COUNT" env-default:"1"`
	ConsumerWorkerCount int           `yaml:"consumer_worker_count" env:"GMGN_PARSER_KAFKA_CONSUMER_WORKER_COUNT" env-default:"1"`
	ConsumerGroup       string        `yaml:"consumer_group" env:"GMGN_PARSER_KAFKA_CONSUMER_GROUP"`
	SaslMechanism       string        `yaml:"sasl_mechanism" env:"GMGN_PARSER_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
	Login               string        `yaml:"kafka_login" env:"GMGN_PARSER_KAFKA_LOGIN"`
	Password            string        `yaml:"kafka_password" env:"GMGN_PARSER_KAFKA_PASSWORD"`
	MaxProcessingTime   time.Duration `yaml:"max_processing_time" env:"GMGN_PARSER_KAFKA_MAX_PROCESSING_TIME" env-default:"100ms"`
}

// PostgreSQL is a postgresql config
type PostgreSQL struct {
	Host              string        `yaml:"host" env:"GMGN_PARSER_POSTGRESQL_HOST"`
	MasterPort        int           `yaml:"master_port" env:"GMGN_PARSER_POSTGRESQL_MASTER_PORT"`
	DbName            string        `yaml:"db" env:"GMGN_PARSER_POSTGRESQL_DBNAME"`
	Login             string        `yaml:"login" env:"GMGN_PARSER_POSTGRESQL_USER"`
	LoginAdmin        string        `yaml:"login_admin" env:"GMGN_PARSER_POSTGRESQL_USER_ADMIN"`
	Password          string        `yaml:"password" env:"GMGN_PARSER_POSTGRESQL_PASSWORD"`
	PasswordAdmin     string        `yaml:"password_admin" env:"GMGN_PARSER_POSTGRESQL_PASSWORD_ADMIN"`
	MaxConns          int32         `yaml:"max_conns" env:"GMGN_PARSER_POSTGRESQL_MAX_CONNS" env-default:"200"`
	MinConns          int32         `yaml:"min_conns" env:"GMGN_PARSER_POSTGRESQL_MIN_CONNS" env-default:"0"`
	MaxConnLifetime   time.Duration `yaml:"max_conn_lifetime" env:"GMGN_PARSER_POSTGRESQL_MAX_CONN_LIFETIME" env-default:"1h"`
	MaxConnIdleTime   time.Duration `yaml:"max_conn_idle_time" env:"GMGN_PARSER_POSTGRESQL_MAX_CONN_IDLE_TIME" env-default:"30m"`
	HealthcheckPeriod time.Duration `yaml:"healthcheck_period" env:"GMGN_PARSER_POSTGRESQL_HEALTHCHECK_PERIOD" env-default:"1m"`
	ConnectTimeout    time.Duration `yaml:"connect_timeout" env:"GMGN_PARSER_POSTGRESQL_CONNECT_TIMEOUT" env-default:"5s"`
}
