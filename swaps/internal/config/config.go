package config

import "time"

type Config struct {
	LogLevel   string     `yaml:"log_level" env:"SWAPS_LOG_LEVEL"`
	PostgreSQL PostgreSQL `yaml:"postgre_sql" env:",inline"`
	TimeOuts   TimeOuts   `yaml:"time_outs" env:",inline"`
	Jupiter    Jupiter    `yaml:"jupiter" env:",inline"`
	Solana     Solana     `yaml:"solana" env:",inline"`
	Auth       Auth       `yaml:"auth" env:",inline"`
	Secret     Secret     `yaml:"secret" env:",inline"`
	Fee        Fee        `yaml:"fee" env:",inline"`
}

// PostgreSQL is a postgresql config
type PostgreSQL struct {
	Host              string        `yaml:"host" env:"SWAPS_POSTGRESQL_HOST"`
	MasterPort        int           `yaml:"master_port" env:"SWAPS_POSTGRESQL_MASTER_PORT"`
	DbName            string        `yaml:"db" env:"SWAPS_POSTGRESQL_DBNAME"`
	Login             string        `yaml:"login" env:"SWAPS_POSTGRESQL_USER"`
	LoginAdmin        string        `yaml:"login_admin" env:"SWAPS_POSTGRESQL_USER_ADMIN"`
	Password          string        `yaml:"password" env:"SWAPS_POSTGRESQL_PASSWORD"`
	PasswordAdmin     string        `yaml:"password_admin" env:"SWAPS_POSTGRESQL_PASSWORD_ADMIN"`
	MaxConns          int32         `yaml:"max_conns" env:"SWAPS_POSTGRESQL_MAX_CONNS" env-default:"200"`
	MinConns          int32         `yaml:"min_conns" env:"SWAPS_POSTGRESQL_MIN_CONNS" env-default:"0"`
	MaxConnLifetime   time.Duration `yaml:"max_conn_lifetime" env:"SWAPS_POSTGRESQL_MAX_CONN_LIFETIME" env-default:"1h"`
	MaxConnIdleTime   time.Duration `yaml:"max_conn_idle_time" env:"SWAPS_POSTGRESQL_MAX_CONN_IDLE_TIME" env-default:"30m"`
	HealthcheckPeriod time.Duration `yaml:"healthcheck_period" env:"SWAPS_POSTGRESQL_HEALTHCHECK_PERIOD" env-default:"1m"`
	ConnectTimeout    time.Duration `yaml:"connect_timeout" env:"SWAPS_POSTGRESQL_CONNECT_TIMEOUT" env-default:"5s"`
}

// Jupiter ...
type Jupiter struct {
	Timeout      time.Duration `yaml:"time_out" env:"SWAPS_TIMEOUT"`
	BaseQuoteUrl string        `yaml:"quote_url" env:"SWAPS_BASE_QUOTE_URL"`
	BaseSwapURL  string        `yaml:"swap_url" env:"SWAPS_BASE_SWAP_URL"`
}

// Solana ...
type Solana struct {
	RpcURL string `yaml:"rpc_url" env:"SWAPS_SOLANA_RPC_URL"`
}

// TimeOuts ...
type TimeOuts struct {
	GracefulShutdown time.Duration `yaml:"graceful_shutdown" env:"SWAPS_TIME_OUTS_GRACEFUL_SHUTDOWN"`
}

// Auth ...
type Auth struct {
	JWTPublicKeyPEMBase64 string `yaml:"jwt_public_key_pem_base64" env:"JWT_PUBLIC_KEY_PEM_BASE64"`
	BotApiKey             string `yaml:"bot_api_key" env:"BOT_API_KEY"`
}

// Secret ...
type Secret struct {
	Key string `yaml:"key" env:"SWAPS_KEY"`
}

// Fee ..
type Fee struct {
	FeeAccount string `yaml:"fee_account" env:"SWAPS_FEE_ACCOUNT"`
	FeePercent string `yaml:"fee_percent" env:"SWAPS_FEE_PERCENT"`
}
