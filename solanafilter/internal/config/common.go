package config

import "time"

// Nats ...
type Nats struct {
	Host                     string `yaml:"host" env:"SOLANAFILTER_NATS_HOST"`
	Password                 string `yaml:"password" env:"SOLANAFILTER_NATS_PASSWORD"`
	User                     string `yaml:"user" env:"SOLANAFILTER_NATS_USER"`
	FilterCreateSubject      string `yaml:"filter_create_subject" env:"SOLANAFILTER_NATS_FILTER_CREATE_SUBJECT"`
	FilterDeleteSubject      string `yaml:"filter_delete_subject" env:"SOLANAFILTER_NATS_FILTER_DELETE_SUBJECT"`
	FilterBatchDeleteSubject string `yaml:"filter_batch_delete_subject" env:"SOLANAFILTER_NATS_FILTER_BATCH_DELETE_SUBJECT"`
	SOLFilterRuleSubject     string `yaml:"filter_rule_subject" env:"SOLANAFILTER_NATS_FILTER_RULE_SUBJECT"`
}

// Kafka ...
type Kafka struct {
	Brokers                    []string      `yaml:"kafka_brokers" env:"SOLANAFILTER_KAFKA_BROKERS"`
	Login                      string        `yaml:"kafka_login" env:"SOLANAFILTER_KAFKA_LOGIN"`
	Password                   string        `yaml:"kafka_password" env:"SOLANAFILTER_KAFKA_PASSWORD"`
	InitialConsumerOffset      int           `yaml:"kafka_initial_consumer_offset" env:"SOLANAFILTER_KAFKA_INITIAL_CONSUMER_OFFSET"`
	EthereumTransactionTopic   string        `yaml:"ethereum_transaction_topic" env:"SOLANAFILTER_KAFKA_TOKEN_TOPIC"`
	SolanaTransactionTopic     string        `yaml:"solana_transaction_topic" env:"SOLANAFILTER_KAFKA_SOLANA_TRANSACTION_TOPIC"`
	SolanaPoolsTopic           string        `yaml:"solana_pools_topic" env:"SOLANAFILTER_KAFKA_SOLANA_POOLS_TOPIC"`
	SolanaTransferTopic        string        `yaml:"solana_transfer_topic" env:"SOLANAFILTER_KAFKA_SOLANA_WALLET_TOPIC"`
	SolanaDEXTopic             string        `yaml:"solana_dex_topic" env:"SOLANAFILTER_KAFKA_SOLANA_DEX_TOPIC"`
	SolanaSwapTopic            string        `yaml:"solana_swap_topic" env:"SOLANAFILTER_KAFKA_SOLANA_SWAP_TOPIC"`
	SolanaTokenTopic           string        `yaml:"solana_token_topic" env:"SOLANAFILTER_KAFKA_SOLANA_COIN_TOPIC"`
	SolanaTransactionBatchSize int           `yaml:"solana_transaction_batch_size" env:"SOLANAFILTER_KAFKA_SOLANA_TRANSACTION_BATCH_SIZE" env-default:"200"`
	ClientID                   string        `yaml:"client_id" env:"SOLANAFILTER_KAFKA_CLIENT_ID"`
	SASLMechanism              string        `yaml:"sasl_mechanism" env:"SOLANAFILTER_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
	MaxProcessingTime          time.Duration `yaml:"max_processing_time" env:"SOLANAFILTER_KAFKA_MAX_PROCESSING_TIME" env-default:"100ms"`
}

type Dump struct {
	Attempts      int           `yaml:"attempts" env:"SOLANAFILTER_DUMP_ATTEMPTS"`
	RetryInterval time.Duration `yaml:"retry_interval" env:"SOLANAFILTER_DUMP_RETRY_INTERVAL"`
	ConnectionURL string        `yaml:"connection_url" env:"SOLANAFILTER_DUMP_CONNECTION_URL"`
}
