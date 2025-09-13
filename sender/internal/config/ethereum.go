package config

import "time"

type Config struct {
	LogLevel string   `yaml:"log_level" env:"SENDER_LOG_LEVEL"`
	Ethereum Ethereum `yaml:"ethereum" env:",inline"`
	Kafka    Kafka    `yaml:"kafka" env:",inline"`
}

type Ethereum struct {
	ConnectionType   string        `yaml:"connection_type" env:"SENDER_CONNECTION_TYPE" env-default:"http"`
	EthAPIURL        string        `yaml:"eth_url" env:"CONTRACT_STORAGE_CONTRACT_MANAGER_ETH_URL"`
	BaseAPIURL       string        `yaml:"base_url" env:"CONTRACT_STORAGE_CONTRACT_MANAGER_BASE_URL"`
	BSCAPIURL        string        `yaml:"bsc_url" env:"CONTRACT_STORAGE_CONTRACT_MANAGER_BSC_URL"`
	Ticker           time.Duration `yaml:"poller_time" env:"SENDER_POLLER_TIME" env-default:"1s"`
	BlockchainSymbol string
	CacheDelay       time.Duration `yaml:"cache_delay" env:"SENDER_CACHE_DELAY"`
	WorkerCount      int           `yaml:"worker_count" env:"SENDER_WORKER_COUNT"`
}

type Kafka struct {
	Brokers                  []string `yaml:"kafka_brokers" env:"SENDER_KAFKA_BROKERS"`
	Login                    string   `yaml:"kafka_login" env:"SENDER_KAFKA_LOGIN"`
	Password                 string   `yaml:"kafka_password" env:"SENDER_KAFKA_PASSWORD"`
	InitialConsumerOffset    int      `yaml:"kafka_initial_consumer_offset" env:"SENDER_KAFKA_INITIAL_CONSUMER_OFFSET"`
	EthereumTransactionTopic string   `yaml:"ethereum_transaction_topic" env:"SENDER_ETHEREUM_KAFKA_TOKEN_TOPIC"`
	BaseTransactionTopic     string   `yaml:"base_transaction_topic" env:"SENDER_BASE_KAFKA_TOKEN_TOPIC"`
	BSCTransactionTopic      string   `yaml:"bsc_transaction_topic" env:"SENDER_BSC_KAFKA_TOKEN_TOPIC"`
	SolanaSlotTopic          string   `yaml:"solana_slot_topic" env:"SENDER_KAFKA_SOLANA_SLOT_TOPIC"`
	SolanaTransactionTopic   string   `yaml:"solana_transaction_topic" env:"SENDER_KAFKA_SOLANA_TRANSACTION_TOPIC"`
	ClientID                 string   `yaml:"client_id" env:"SENDER_KAFKA_CLIENT_ID"`
	SASLMechanism            string   `yaml:"sasl_mechanism" env:"SENDER_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
}
