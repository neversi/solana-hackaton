package config

import (
	"time"
)

type Config struct {
	LogLevel           string        `yaml:"log_level" env:"METRICS_COLLECTOR_LOG_LEVEL" env-default:"INFO"`
	CollectionInterval time.Duration `yaml:"collection_interval" env:"METRICS_COLLECTOR_COLLECTION_INTERVAL" env-default:"30s"`

	ClickHouse ClickHouse `yaml:"clickhouse"`
	PostgreSQL PostgreSQL `yaml:"postgresql"`
}

type ClickHouse struct {
	Database string `yaml:"database" env:"METRICS_COLLECTOR_CLICK_HOUSE_DATABASE"`
	Host     string `yaml:"host" env:"METRICS_COLLECTOR_CLICK_HOUSE_HOST"`
	Password string `yaml:"password" env:"METRICS_COLLECTOR_CLICK_HOUSE_PASSWORD"`
	Port     int    `yaml:"port" env:"METRICS_COLLECTOR_CLICK_HOUSE_PORT"`
	Protocol int    `yaml:"protocol" env:"METRICS_COLLECTOR_CLICK_HOUSE_PROTOCOL"`
	Username string `yaml:"username" env:"METRICS_COLLECTOR_CLICK_HOUSE_USERNAME"`
}

type PostgreSQL struct {
	Host     string `yaml:"host" env:"METRICS_COLLECTOR_POSTGRESQL_HOST"`
	Port     int    `yaml:"port" env:"METRICS_COLLECTOR_POSTGRESQL_PORT"`
	Database string `yaml:"database" env:"METRICS_COLLECTOR_POSTGRESQL_DATABASE"`
	Username string `yaml:"username" env:"METRICS_COLLECTOR_POSTGRESQL_USERNAME"`
	Password string `yaml:"password" env:"METRICS_COLLECTOR_POSTGRESQL_PASSWORD"`
	SSLMode  string `yaml:"ssl_mode" env:"METRICS_COLLECTOR_POSTGRESQL_SSL_MODE" env-default:"disable"`

	MaxConns        int           `yaml:"max_conns" env:"METRICS_COLLECTOR_POSTGRESQL_MAX_CONNS" env-default:"25"`
	MinConns        int           `yaml:"min_conns" env:"METRICS_COLLECTOR_POSTGRESQL_MIN_CONNS" env-default:"5"`
	MaxConnLifetime time.Duration `yaml:"max_conn_lifetime" env:"METRICS_COLLECTOR_POSTGRESQL_MAX_CONN_LIFETIME" env-default:"1h"`
	MaxConnIdleTime time.Duration `yaml:"max_conn_idle_time" env:"METRICS_COLLECTOR_POSTGRESQL_MAX_CONN_IDLE_TIME" env-default:"30m"`
	ConnectTimeout  time.Duration `yaml:"connect_timeout" env:"METRICS_COLLECTOR_POSTGRESQL_CONNECT_TIMEOUT" env-default:"5s"`
}
