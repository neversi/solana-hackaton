package config

import "time"

type Config struct {
	LogLevel   string     `yaml:"log_level" env:"ORDER_LOG_LEVEL"`
	PostgreSQL PostgreSQL `yaml:"postgre_sql" env:",inline"`
	Swap       SwapClient `yaml:"swap" env:",inline"`
	Auth       Auth       `yaml:"auth" env:",inline"`
	Secret     Secret     `yaml:"secret" env:",inline"`
}

// PostgreSQL is a postgresql config
type PostgreSQL struct {
	Host              string        `yaml:"host" env:"ORDER_POSTGRESQL_HOST"`
	MasterPort        int           `yaml:"master_port" env:"ORDER_POSTGRESQL_MASTER_PORT"`
	DbName            string        `yaml:"db" env:"ORDER_POSTGRESQL_DBNAME"`
	Login             string        `yaml:"login" env:"ORDER_POSTGRESQL_USER"`
	LoginAdmin        string        `yaml:"login_admin" env:"ORDER_POSTGRESQL_USER_ADMIN"`
	Password          string        `yaml:"password" env:"ORDER_POSTGRESQL_PASSWORD"`
	PasswordAdmin     string        `yaml:"password_admin" env:"ORDER_POSTGRESQL_PASSWORD_ADMIN"`
	MaxConns          int32         `yaml:"max_conns" env:"ORDER_POSTGRESQL_MAX_CONNS" env-default:"200"`
	MinConns          int32         `yaml:"min_conns" env:"ORDER_POSTGRESQL_MIN_CONNS" env-default:"0"`
	MaxConnLifetime   time.Duration `yaml:"max_conn_lifetime" env:"ORDER_POSTGRESQL_MAX_CONN_LIFETIME" env-default:"1h"`
	MaxConnIdleTime   time.Duration `yaml:"max_conn_idle_time" env:"ORDER_POSTGRESQL_MAX_CONN_IDLE_TIME" env-default:"30m"`
	HealthcheckPeriod time.Duration `yaml:"healthcheck_period" env:"ORDER_POSTGRESQL_HEALTHCHECK_PERIOD" env-default:"1m"`
	ConnectTimeout    time.Duration `yaml:"connect_timeout" env:"ORDER_POSTGRESQL_CONNECT_TIMEOUT" env-default:"5s"`
}

// Nats ...
// type Nats struct {
// 	Host                  string `yaml:"host" env:"ORDER_NATS_HOST"`
// 	Password              string `yaml:"password" env:"ORDER_NATS_PASSWORD"`
// 	User                  string `yaml:"user" env:"ORDER_NATS_USER"`
// 	EthereumFilterSubject string `yaml:"filter_ethereum_subject" env:"ORDER_NATS_ETHEREUM_FILTER_SUBJECT"`
// 	BaseFilterSubject     string `yaml:"filter_base_subject" env:"ORDER_NATS_BASE_FILTER_SUBJECT"`
// 	BSCFilterSubject      string `yaml:"filter_bsc_subject" env:"ORDER_NATS_BSC_FILTER_SUBJECT"`
// 	SOLFilterSubject      string `yaml:"filter_sol_subject" env:"ORDER_NATS_SOL_FILTER_SUBJECT"`

// 	EthereumFilterDeleteSubject      string `yaml:"filter_ethereum_delete_subject" env:"ORDER_NATS_ETHEREUM_FILTER_DELETE_SUBJECT"`
// 	EthereumFilterBatchDeleteSubject string `yaml:"filter_ethereum_batch_delete_subject" env:"ORDER_NATS_ETHEREUM_FILTER_BATCH_DELETE_SUBJECT"`
// 	BaseFilterDeleteSubject          string `yaml:"filter_base_delete_subject" env:"ORDER_NATS_BASE_FILTER_DELETE_SUBJECT"`
// 	BaseFilterBatchDeleteSubject     string `yaml:"filter_base_batch_delete_subject" env:"ORDER_NATS_BASE_FILTER_BATCH_DELETE_SUBJECT"`
// 	BSCFilterDeleteSubject           string `yaml:"filter_bsc_delete_subject" env:"ORDER_NATS_BSC_FILTER_DELETE_SUBJECT"`
// 	BSCFilterBatchDeleteSubject      string `yaml:"filter_bsc_batch_delete_subject" env:"ORDER_NATS_BSC_FILTER_BATCH_DELETE_SUBJECT"`
// 	SOLFilterDeleteSubject           string `yaml:"filter_sol_delete_subject" env:"ORDER_NATS_SOL_FILTER_DELETE_SUBJECT"`
// 	SOLFilterBatchDeleteSubject      string `yaml:"filter_sol_batch_delete_subject" env:"ORDER_NATS_SOL_FILTER_BATCH_DELETE_SUBJECT"`

// 	EthereumFilterRuleSubject string `yaml:"filter_ethereum_rule_subject" env:"ORDER_NATS_ETHEREUM_FILTER_RULE_SUBJECT"`
// 	BaseFilterRuleSubject     string `yaml:"filter_base_rule_subject" env:"ORDER_NATS_BASE_FILTER_RULE_SUBJECT"`
// 	BSCFilterRuleSubject      string `yaml:"filter_bsc_rule_subject" env:"ORDER_NATS_BSC_FILTER_RULE_SUBJECT"`
// 	SOLFilterRuleSubject      string `yaml:"filter_sol_rule_subject" env:"ORDER_NATS_SOL_FILTER_RULE_SUBJECT"`
// }

// type SolanaCluster struct {
// 	ClusterName string `yaml:"cluster_name" env:"SOLANA_CLUSTER_NAME"`
// 	ClusterWS   string `yaml:"cluster_ws" env:"SOLANA_CLUSTER_WS"`
// 	ClusterRPC  string `yaml:"cluster_rpc" env:"SOLANA_CLUSTER_RPC"`
// 	RPS         int    `yaml:"rps" env:"SOLANA_CLUSTER_RPS"`
// }

// type Redis struct {
// 	Address  string `yaml:"address" env:"REDIS_ADDRESS"`
// 	Password string `yaml:"password" env:"REDIS_PASSWORD"`
// 	DB       int    `yaml:"db" env:"REDIS_DB"`
// }

// SwapClient -
type SwapClient struct {
	Address           string `yaml:"address" env:"ORDER_GRPC_CLIENT_SWAP_ADDRESS"`
	BaseToken         string `yaml:"base_token" env:"ORDER_GRPC_CLIENT_SWAP_BASE_TOKEN"`
	BaseTokenDecimals int    `yaml:"base_token_decimals" env:"ORDER_GRPC_CLIENT_SWAP_BASE_TOKEN_DECIMALS"`
}

type Auth struct {
	JWTPublicKeyPEMBase64 string `yaml:"jwt_public_key_pem_base64" env:"JWT_PUBLIC_KEY_PEM_BASE64"`
	BotApiKey             string `yaml:"bot_api_key" env:"BOT_API_KEY"`
}

type Secret struct {
	Key string `yaml:"key" env:"ORDER_KEY"`
}
