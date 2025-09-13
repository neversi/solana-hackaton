package config

import "time"

type Config struct {
	LogLevel string  `mapstructure:"log_level" json:"log_level" yaml:"log_level"`
	Polling  Polling `yaml:"polling" env:",inline"`

	SolanaCluster SolanaCluster `yaml:"solana_cluster" env:",inline"`
	Kafka         Kafka         `yaml:"kafka" env:",inline"`
	PostgreSQL    PostgreSQL    `yaml:"postgresql" env:",inline"`
}

type SolanaCluster struct {
	ClusterName string `yaml:"cluster_name" env:"SOLANA_CLUSTER_NAME"`
	ClusterWS   string `yaml:"cluster_ws" env:"SOLANA_CLUSTER_WS"`
	ClusterRPC  string `yaml:"cluster_rpc" env:"SOLANA_CLUSTER_RPC"`
}

type Polling struct {
	Mint    string `yaml:"mint" env:"POLLING_MINT_ADDRESS"`
	Account string `yaml:"account" env:"POLLING_ACCOUNT_ADDRESS"`
	Type    string `yaml:"type" env:"POLLING_TYPE"` // "trader" or "lender"
}

type Kafka struct {
	Brokers    []string `yaml:"kafka_brokers" env:"POLLER_KAFKA_BROKERS"`
	ClientId   string   `yaml:"client_id" env:"POLLER_KAFKA_CLIENT_ID"`
	EventTopic string   `yaml:"event_topic" env:"POLLER_KAFKA_EVENT_TOPIC"`

	SaslMechanism     string        `yaml:"sasl_mechanism" env:"POLLER_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
	Login             string        `yaml:"kafka_login" env:"POLLER_KAFKA_LOGIN"`
	Password          string        `yaml:"kafka_password" env:"POLLER_KAFKA_PASSWORD"`
	MaxProcessingTime time.Duration `yaml:"max_processing_time" env:"POLLER_KAFKA_MAX_PROCESSING_TIME" env-default:"100ms"`
}

// PostgreSQL is a postgresql config
type PostgreSQL struct {
	Host              string        `yaml:"host" env:"POLLER_POSTGRESQL_HOST"`
	MasterPort        int           `yaml:"master_port" env:"POLLER_POSTGRESQL_MASTER_PORT"`
	DbName            string        `yaml:"db" env:"POLLER_POSTGRESQL_DBNAME"`
	Login             string        `yaml:"login" env:"POLLER_POSTGRESQL_USER"`
	LoginAdmin        string        `yaml:"login_admin" env:"POLLER_POSTGRESQL_USER_ADMIN"`
	Password          string        `yaml:"password" env:"POLLER_POSTGRESQL_PASSWORD"`
	PasswordAdmin     string        `yaml:"password_admin" env:"POLLER_POSTGRESQL_PASSWORD_ADMIN"`
	MaxConns          int32         `yaml:"max_conns" env:"POLLER_POSTGRESQL_MAX_CONNS" env-default:"200"`
	MinConns          int32         `yaml:"min_conns" env:"POLLER_POSTGRESQL_MIN_CONNS" env-default:"0"`
	MaxConnLifetime   time.Duration `yaml:"max_conn_lifetime" env:"POLLER_POSTGRESQL_MAX_CONN_LIFETIME" env-default:"1h"`
	MaxConnIdleTime   time.Duration `yaml:"max_conn_idle_time" env:"POLLER_POSTGRESQL_MAX_CONN_IDLE_TIME" env-default:"30m"`
	HealthcheckPeriod time.Duration `yaml:"healthcheck_period" env:"POLLER_POSTGRESQL_HEALTHCHECK_PERIOD" env-default:"1m"`
	ConnectTimeout    time.Duration `yaml:"connect_timeout" env:"POLLER_POSTGRESQL_CONNECT_TIMEOUT" env-default:"5s"`
	PollerTable       string        `yaml:"poller_table" env:"POLLER_POSTGRESQL_TABLE" env-default:"trader_poller"`
}
