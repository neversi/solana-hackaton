package config

type AccountManager struct {
	LogLevel string `yaml:"log_level" env:"LOG_LEVEL"`

	SolanaCluster SolanaCluster `yaml:"solana_cluster" env:",inline"`
	Redis         Redis         `yaml:"redis" env:",inline"`

	PollingFrequency int `yaml:"polling_frequency" env:"POLLING_FREQUENCY"`
}
