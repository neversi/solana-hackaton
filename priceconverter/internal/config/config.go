// Package config конфиг проекта
package config

import "time"

// Config - содержит основные конфиги проекта.
type Config struct {
	LogLevel      string        `yaml:"log_level" env:"PRICE_CONVERTER_LOG_LEVEL"`
	Env           string        `yaml:"env" env:"PRICE_CONVERTER_ENV"`
	TimeOuts      TimeOuts      `yaml:"time_outs" env:",inline"`
	MoralisClient MoralisClient `yaml:"moralis_client" env:",inline"`
	Redis         Redis         `yaml:"redis" env:",inline"`
	Ethereum      Ethereum      `yaml:"ethereum" env:",inline"`
	Kafka         Kafka         `yaml:"kafka" env:",inline"`
	TrimLimit     int           `yaml:"trim_limit" env:"PRICE_CONVERTER_TRIM_LIMIT" env-default:"1000"`
}

// Redis ...
type Redis struct {
	Host     string `yaml:"host" env:"PRICE_CONVERTER_REDIS_HOST" json:"host,omitempty"`
	Port     int    `yaml:"port" env:"PRICE_CONVERTER_REDIS_PORT" json:"port,omitempty"`
	Password string `yaml:"password" env:"PRICE_CONVERTER_REDIS_PASSWORD" json:"password,omitempty"`
	DB       int    `yaml:"db" env:"PRICE_CONVERTER_REDIS_DB" json:"db,omitempty"`
	PoolSize int    `yaml:"pool_size" env:"PRICE_CONVERTER_REDIS_POOL_SIZE" json:"pool_size,omitempty"`

	LowExecutionTime time.Duration `yaml:"low_execution_time" env:"PRICE_CONVERTER_REDIS_LOW_EXECATION_TIME" json:"low_execution_time,omitempty"`

	MaxRetries      int           `yaml:"max_retries" env:"PRICE_CONVERTER_REDIS_MAX_RETIES" json:"max_retries,omitempty"`
	MinRetryBackoff time.Duration `yaml:"min_retry_backoff" env:"PRICE_CONVERTER_REDIS_MIN_RETRY_BACKOFF" json:"min_retry_backoff,omitempty"`
	MaxRetryBackoff time.Duration `yaml:"max_retry_backoff" env:"PRICE_CONVERTER_REDIS_MAX_RETRY_BACKOFF" json:"max_retry_backoff,omitempty"`

	DialTimeout  time.Duration `yaml:"dial_timeout" env:"PRICE_CONVERTER_REDIS_DIAL_TIMEOUT" json:"dial_timeout,omitempty"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env:"PRICE_CONVERTER_REDIS_READ_TIMEOUT" json:"read_timeout,omitempty"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"PRICE_CONVERTER_REDIS_WRITE_TIMEOUT" json:"write_timeout,omitempty"`

	ErcPriceCacheDuration time.Duration `yaml:"erc_price_cache_duration" env:"PRICE_CONVERTER_REDIS_ERC_PRICE_DURATION"`
}

type MoralisClient struct {
	Timeout time.Duration `yaml:"timeout" env:"PRICE_CONVERTER_MORALIS_CLIENT_TIMEOUT"`
	ApiKey  string        `yaml:"api_key" env:"PRICE_CONVERTER_MORALIS_CLIENT_API_KEY"`
}

// TimeOuts ...
type TimeOuts struct {
	GracefulShutdown time.Duration `yaml:"graceful_shutdown" env:"PRICE_CONVERTER_TIME_OUTS_GRACEFUL_SHUTDOWN"`
}

// Ethereum ...
type Ethereum struct {
	ConnectionType string        `yaml:"connection_type" env:"PRICE_CONVERTER_CONNECTION_TYPE" env-default:"http"`
	EthAPIURL      string        `yaml:"eth_url" env:"PRICE_CONVERTER_CONTRACT_MANAGER_ETH_URL"`
	Ticker         time.Duration `yaml:"poller_time" env:"PRICE_CONVERTER_POLLER_TIME" env-default:"1s"`
}

type Kafka struct {
	Brokers               []string      `yaml:"kafka_brokers" env:"PRICE_CONVERTER_KAFKA_BROKERS"`
	Login                 string        `yaml:"kafka_login" env:"PRICE_CONVERTER_KAFKA_LOGIN"`
	Password              string        `yaml:"kafka_password" env:"PRICE_CONVERTER_KAFKA_PASSWORD"`
	ConsumerGroup         string        `yaml:"consumer_group" env:"PRICE_CONVERTER_KAFKA_CONSUMER_GROUP"`
	InitialConsumerOffset int           `yaml:"kafka_initial_consumer_offset" env:"PRICE_CONVERTER_KAFKA_INITIAL_CONSUMER_OFFSET"`
	SolanaPoolsTopic      string        `yaml:"solana_pools_topic" env:"PRICE_CONVERTER_KAFKA_SOLANA_POOLS_TOPIC"`
	ClientID              string        `yaml:"client_id" env:"PRICE_CONVERTER_KAFKA_CLIENT_ID"`
	SASLMechanism         string        `yaml:"sasl_mechanism" env:"PRICE_CONVERTER_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
	MaxProcessingTime     time.Duration `yaml:"max_processing_time" env:"PRICE_CONVERTER_KAFKA_MAX_PROCESSING_TIME" env-default:"100ms"`
}
