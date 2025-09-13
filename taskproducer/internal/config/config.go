package config

import "time"

type Config struct {
	LogLevel string `mapstructure:"log_level" json:"log_level" yaml:"log_level"`
	Kafka    Kafka  `yaml:"kafka" env:",inline"`
}

type Kafka struct {
	Brokers           []string      `yaml:"kafka_brokers" env:"TASK_PRODUCER_KAFKA_BROKERS"`
	ClientId          string        `yaml:"client_id" env:"TASK_PRODUCER_KAFKA_CLIENT_ID"`
	TaskResponseTopic string        `yaml:"task_response_topic" env:"TASK_PRODUCER_KAFKA_TASK_RESPONSE_TOPIC"`
	SaslMechanism     string        `yaml:"sasl_mechanism" env:"TASK_PRODUCER_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
	Login             string        `yaml:"kafka_login" env:"TASK_PRODUCER_KAFKA_LOGIN"`
	Password          string        `yaml:"kafka_password" env:"TASK_PRODUCER_KAFKA_PASSWORD"`
	MaxProcessingTime time.Duration `yaml:"max_processing_time" env:"TASK_PRODUCER_KAFKA_MAX_PROCESSING_TIME" env-default:"100ms"`
}
