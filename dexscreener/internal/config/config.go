package config

import "time"

type Config struct {
	LogLevel    string      `yaml:"log_level" env:"DEX_LOG_LEVEL"`
	Env         string      `yaml:"env" env:"DEX_ENV"`
	TimeOuts    TimeOuts    `yaml:"time_outs" env:",inline"`
	Kafka       Kafka       `yaml:"kafka" env:",inline"`
	DexScreener DexScreener `yaml:"dex_screener" env:",inline"`
}

type TimeOuts struct {
	GracefulShutdown time.Duration `yaml:"graceful_shutdown" env:"DEX_TIME_OUTS_GRACEFUL_SHUTDOWN"`
}

type DexScreener struct {
	BaseURL   string        `yaml:"base_url" env:"DEX_BASE_URL"`
	UserAgent string        `yaml:"user_agent" env:"DEX_USER_AGENT"`
	Timeout   time.Duration `yaml:"timeout" env:"DEX_TIMEOUT"`
}

type Kafka struct {
	Brokers               []string      `yaml:"brokers" env:"DEX_KAFKA_BROKERS"`
	Login                 string        `yaml:"login" env:"DEX_KAFKA_LOGIN"`
	Password              string        `yaml:"password" env:"DEX_KAFKA_PASSWORD"`
	ClientId              string        `yaml:"client_id" env:"DEX_KAFKA_CLIENT_ID"`
	SaslMechanism         string        `yaml:"sasl_mechanism" env:"DEX_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
	ConsumerCount         int           `yaml:"consumer_count" env:"DEX_KAFKA_CONSUMER_COUNT" env-default:"1"`
	ConsumerWorkerCount   int           `yaml:"consumer_worker_count" env:"DEX_KAFKA_CONSUMER_WORKER_COUNT" env-default:"1"`
	ConsumerGroup         string        `yaml:"consumer_group" env:"DEX_KAFKA_CONSUMER_GROUP"`
	MaxProcessingTime     time.Duration `yaml:"max_processing_time" env:"DEX_KAFKA_MAX_PROCESSING_TIME" env-default:"100ms"`
	TaskStatusUpdateTopic string        `yaml:"task_status_update_topic" env:"DEX_KAFKA_TASK_STATUS_TOPIC"`
	TaskRequestTopic      string        `yaml:"task_request_topic" env:"DEX_KAFKA_TASK_REQUEST_TOPIC"`
	TaskResultTopic       string        `yaml:"dex_screener_result_topic" env:"DEX_KAFKA_TASK_RESULT_TOPIC"`
}
