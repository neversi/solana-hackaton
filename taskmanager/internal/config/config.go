package config

import "time"

type Config struct {
	LogLevel    string      `yaml:"log_level" env:"TASKMANAGER_LOG_LEVEL"`
	Env         string      `yaml:"env" env:"TASKMANAGER_ENV"`
	TimeOuts    TimeOuts    `yaml:"time_outs" env:",inline"`
	PostgreSQL  PostgreSQL  `yaml:"postgre_sql" env:",inline"`
	Kafka       Kafka       `yaml:"kafka" env:",inline"`
	Cron        Cron        `yaml:"cron" env:",inline"`
	Taskmanager Taskmanager `yaml:"taskmanager" env:",inline"`
}

// TimeOuts ...
type TimeOuts struct {
	GracefulShutdown time.Duration `yaml:"graceful_shutdown" env:"TASKMANAGER_TIME_OUTS_GRACEFUL_SHUTDOWN"`
}

type Taskmanager struct {
	GrpcAddress string `yaml:"grpc_address" env:"TASKMANAGER_GRPC_ADDRESS"`
}

type PostgreSQL struct {
	Host              string        `yaml:"host" env:"TASKMANAGER_POSTGRESQL_HOST"`
	MasterPort        int           `yaml:"master_port" env:"TASKMANAGER_POSTGRESQL_MASTER_PORT"`
	DbName            string        `yaml:"db" env:"TASKMANAGER_POSTGRESQL_DBNAME"`
	Login             string        `yaml:"login" env:"TASKMANAGER_POSTGRESQL_USER"`
	LoginAdmin        string        `yaml:"login_admin" env:"TASKMANAGER_POSTGRESQL_USER_ADMIN"`
	Password          string        `yaml:"password" env:"TASKMANAGER_POSTGRESQL_PASSWORD"`
	PasswordAdmin     string        `yaml:"password_admin" env:"TASKMANAGER_POSTGRESQL_PASSWORD_ADMIN"`
	MaxConns          int32         `yaml:"max_conns" env:"TASKMANAGER_POSTGRESQL_MAX_CONNS" env-default:"200"`
	MinConns          int32         `yaml:"min_conns" env:"TASKMANAGER_POSTGRESQL_MIN_CONNS" env-default:"0"`
	MaxConnLifetime   time.Duration `yaml:"max_conn_lifetime" env:"TASKMANAGER_POSTGRESQL_MAX_CONN_LIFETIME" env-default:"1h"`
	MaxConnIdleTime   time.Duration `yaml:"max_conn_idle_time" env:"TASKMANAGER_POSTGRESQL_MAX_CONN_IDLE_TIME" env-default:"30m"`
	HealthcheckPeriod time.Duration `yaml:"healthcheck_period" env:"TASKMANAGER_POSTGRESQL_HEALTHCHECK_PERIOD" env-default:"1m"`
	ConnectTimeout    time.Duration `yaml:"connect_timeout" env:"TASKMANAGER_POSTGRESQL_CONNECT_TIMEOUT" env-default:"5s"`
}

type Kafka struct {
	Brokers               []string      `yaml:"brokers" env:"TASKMANAGER_KAFKA_BROKERS"`
	Login                 string        `yaml:"login" env:"TASKMANAGER_KAFKA_LOGIN"`
	Password              string        `yaml:"password" env:"TASKMANAGER_KAFKA_PASSWORD"`
	ClientId              string        `yaml:"client_id" env:"TASKMANAGER_KAFKA_CLIENT_ID"`
	SaslMechanism         string        `yaml:"sasl_mechanism" env:"TASKMANAGER_KAFKA_SASL_MECHANISM" env-default:"PLAIN"`
	ConsumerCount         int           `yaml:"consumer_count" env:"TASKMANAGER_KAFKA_CONSUMER_COUNT" env-default:"1"`
	ConsumerWorkerCount   int           `yaml:"consumer_worker_count" env:"TASKMANAGER_KAFKA_CONSUMER_WORKER_COUNT" env-default:"1"`
	ConsumerGroup         string        `yaml:"consumer_group_id" env:"TASKMANAGER_KAFKA_CONSUMER_GROUP_ID"`
	MaxProcessingTime     time.Duration `yaml:"max_processing_time" env:"TASKMANAGER_KAFKA_MAX_PROCESSING_TIME" env-default:"100ms"`
	TaskStatusUpdateTopic string        `yaml:"task_status_update_topic" env:"TASKMANAGER_KAFKA_TASK_STATUS_UPDATE_TOPIC"`
	TaskRequestTopic      string        `yaml:"task_request_topic" env:"TASKMANAGER_KAFKA_TASK_REQUEST_TOPIC"`
}

type Cron struct {
	DumpChunkSize int `yaml:"dump_chunk_size" env:"DUMP_CHUNK_SIZE"`
}
