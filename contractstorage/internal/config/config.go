// Package config конфиг проекта
package config

import "time"

// Config - содержит основные конфиги проекта.
type Config struct {
	LogLevel        string          `yaml:"log_level" env:"CONTRACT_STORAGE_LOG_LEVEL"`
	Env             string          `yaml:"env" env:"CONTRACT_STORAGE_ENV"`
	Redis           Redis           `yaml:"redis" env:",inline"`
	SolanaCluster   SolanaCluster   `yaml:"solana_cluster" env:",inline"`
	ContractStorage ContractStorage `yaml:"contract_storage" env:",inline"`
	TimeOuts        TimeOuts        `yaml:"time_outs" env:",inline"`
	ContractManager ContractManager `yaml:"contract_manager" env:",inline"`
	Ethereum        Ethereum        `yaml:"ethereum" env:",inline"`
	JupiterWorker   JupiterWorker   `yaml:"jupiter_worker" env:",inline"`
	JupiterIngest   JupiterIngest   `yaml:"jupiter_ingest_worker" env:",inline"`
}

// Redis ...
type Redis struct {
	Host     string `yaml:"host" env:"CONTRACT_STORAGE_REDIS_HOST"`
	Port     int    `yaml:"port" env:"CONTRACT_STORAGE_REDIS_PORT"`
	Password string `yaml:"password" env:"CONTRACT_STORAGE_REDIS_PASSWORD"`
	DB       int    `yaml:"db" env:"CONTRACT_STORAGE_REDIS_DB"`
	PoolSize int    `yaml:"pool_size" env:"CONTRACT_STORAGE_REDIS_POOL_SIZE"`

	LowExecutionTime time.Duration `yaml:"low_execution_time" env:"CONTRACT_STORAGE_REDIS_LOW_EXECATION_TIME"`

	MaxRetries      int           `yaml:"max_retries" env:"CONTRACT_STORAGE_REDIS_MAX_RETIES"`
	MinRetryBackoff time.Duration `yaml:"min_retry_backoff" env:"CONTRACT_STORAGE_REDIS_MIN_RETRY_BACKOFF"`
	MaxRetryBackoff time.Duration `yaml:"max_retry_backoff" env:"CONTRACT_STORAGE_REDIS_MAX_RETRY_BACKOFF"`

	DialTimeout  time.Duration `yaml:"dial_timeout" env:"CONTRACT_STORAGE_REDIS_DIAL_TIMEOUT"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env:"CONTRACT_STORAGE_REDIS_READ_TIMEOUT"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"CONTRACT_STORAGE_REDIS_WRITE_TIMEOUT"`
}

type ContractStorage struct {
	MaxAddressesPerRequest int `yaml:"max_addresses_per_request" env:"CONTRACT_STORAGE_CONTRACT_MAX_ADDRESSES_PER_REQUEST"`
}

// TimeOuts ...
type TimeOuts struct {
	GracefulShutdown time.Duration `yaml:"graceful_shutdown" env:"CONTRACT_STORAGE_TIME_OUTS_GRACEFUL_SHUTDOWN"`
}

// ContractManager ...
type ContractManager struct {
	EthAPIKey  string        `yaml:"eth_api_key" env:"CONTRACT_STORAGE_CONTRACT_MANAGER_ETH_API_KEY"`
	BaseAPIKey string        `yaml:"base_api_key" env:"CONTRACT_STORAGE_CONTRACT_MANAGER_BASE_API_KEY"`
	BSCAPIKey  string        `yaml:"bsc_api_key" env:"CONTRACT_STORAGE_CONTRACT_MANAGER_BSC_API_KEY"`
	Timeout    time.Duration `yaml:"timeout" env:"CONTRACT_STORAGE_CONTRACT_MANAGER_TIMEOUT"`
}

type SolanaCluster struct {
	ClusterName string `yaml:"cluster_name" env:"SOLANA_CLUSTER_NAME"`
	ClusterWS   string `yaml:"cluster_ws" env:"SOLANA_CLUSTER_WS"`
	ClusterRPC  string `yaml:"cluster_rpc" env:"SOLANA_CLUSTER_RPC"`
	RPS         int    `yaml:"rps" env:"SOLANA_CLUSTER_RPS"`
}

// Ethereum ...
type Ethereum struct {
	ConnectionType string        `yaml:"connection_type" env:"CONTRACT_STORAGE_CONNECTION_TYPE" env-default:"http"`
	EthAPIURL      string        `yaml:"eth_url" env:"CONTRACT_STORAGE_ETH_URL"`
	BaseAPIURL     string        `yaml:"base_url" env:"CONTRACT_STORAGE_BASE_URL"`
	BSCAPIURL      string        `yaml:"bsc_url" env:"CONTRACT_STORAGE_BSC_URL"`
	Ticker         time.Duration `yaml:"poller_time" env:"CONTRACT_STORAGE_POLLER_TIME" env-default:"1s"`
}

type JupiterWorker struct {
	Enabled      bool          `yaml:"enabled" env:"CONTRACT_STORAGE_JUPITER_WORKER_ENABLED"`
	PollInterval time.Duration `yaml:"poll_interval" env:"CONTRACT_STORAGE_JUPITER_WORKER_POLL_INTERVAL"`
	BatchSize    int           `yaml:"batch_size" env:"CONTRACT_STORAGE_JUPITER_WORKER_BATCH_SIZE"`
	APIEndpoint  string        `yaml:"api_endpoint" env:"CONTRACT_STORAGE_JUPITER_WORKER_API_ENDPOINT"`
	HTTPTimeout  time.Duration `yaml:"http_timeout" env:"CONTRACT_STORAGE_JUPITER_WORKER_HTTP_TIMEOUT"`
}

type JupiterIngest struct {
	Enabled       bool          `yaml:"enabled" env:"CONTRACT_STORAGE_JUPITER_INGEST_ENABLED"`
	Source        string        `yaml:"source" env:"CONTRACT_STORAGE_JUPITER_INGEST_SOURCE" env-default:"strict"`
	Interval      time.Duration `yaml:"interval" env:"CONTRACT_STORAGE_JUPITER_INGEST_INTERVAL" env-default:"1h"`
	BatchSize     int           `yaml:"batch_size" env:"CONTRACT_STORAGE_JUPITER_INGEST_BATCH_SIZE" env-default:"1000"`
	HTTPTimeout   time.Duration `yaml:"http_timeout" env:"CONTRACT_STORAGE_JUPITER_INGEST_HTTP_TIMEOUT" env-default:"30s"`
	Override      bool          `yaml:"override" env:"CONTRACT_STORAGE_JUPITER_INGEST_OVERRIDE" env-default:"true"`
	APIEndpoint   string        `yaml:"api_endpoint" env:"CONTRACT_STORAGE_JUPITER_INGEST_API_ENDPOINT"`
	SearchAPI     string        `yaml:"search_api_endpoint" env:"CONTRACT_STORAGE_JUPITER_INGEST_SEARCH_API_ENDPOINT"`
}
