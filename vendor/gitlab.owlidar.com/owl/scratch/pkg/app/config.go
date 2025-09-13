package app

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"gitlab.owlidar.com/owl/scratch/pkg/config"
)

var applicationConfig Config

// GetAppName Имя приложения
func GetAppName() string {
	return applicationConfig.AppName
}

type Config struct {
	AppName      string        `yaml:"SCRATCH_APP_NAME" env:"SCRATCH_APP_NAME"`
	AppVersion   string        `yaml:"SCRATCH_APP_VERSION" env:"SCRATCH_APP_VERSION"`
	Environment  string        `yaml:"SCRATCH_ENVIRONMENT" env:"SCRATCH_ENVIRONMENT" env-default:"production"`
	SentryDNS    string        `yaml:"SCRATCH_SENTRY_DNS" env:"SCRATCH_SENTRY_DNS"`
	LogLevel     string        `yaml:"SCRATCH_LOG_LEVEL" env:"SCRATCH_LOG_LEVEL" env-default:"INFO"`
	GrpcPort     string        `yaml:"SCRATCH_GRPC_PORT" env:"SCRATCH_GRPC_PORT" env-default:"0.0.0.0:9049"`
	AdminPort    string        `yaml:"SCRATCH_ADMIN_PORT" env:"SCRATCH_ADMIN_PORT" env-default:"0.0.0.0:9050"`
	BatchTimeout time.Duration `yaml:"SCRATCH_BATCH_TIMEOUT" env:"SCRATCH_BATCH_TIMEOUT" env-default:"1s"`
	StartSentry  bool          `yaml:"SCRATCH_START_SENTRY" env:"SCRATCH_START_SENTRY" env-default:"false"`
}

func (c *Config) GetAppVersion() string {
	return c.AppVersion
}

func (c *Config) GetAppName() string {
	return c.AppName
}

func (c *Config) GetSentryDNS() string {
	return c.SentryDNS
}

func (c *Config) GetEnvironment() string {
	return c.Environment
}

func (c *Config) GetBatchTimeout() time.Duration {
	return c.BatchTimeout
}

func (c *Config) GetStartSentry() bool {
	return c.StartSentry
}

func loadConfig() (*Config, error) {

	return &applicationConfig, config.LoadWithConfigFunc(&applicationConfig, func() string {
		var res string

		flag.StringVar(&res, "scratch_path", "", "path to config file")
		flag.Parse()

		if res == "" {
			res = os.Getenv("SCRATCH_PATH")
		}

		return res
	})
}

type AppVersion struct {
	ReleaseTime      time.Time `env:"APP_RELEASE_TIME" json:"release_time"`
	AppCommit        string    `env:"APP_COMMIT" env-default:"unknown" json:"app_commit"`
	AppTag           string    `env:"APP_TAG" env-default:"unknown" json:"app_tag"`
	ReleaseAuthor    string    `env:"APP_RELEASE_AUTHOR" env-default:"unknown" json:"release_author"`
	ScratchVersion   string    `json:"scratch_version"`
	AppCommitAuthour string    `env:"APP_COMMIT_AUTHOR" env-default:"unknown" json:"commit_author"`
}

func loadAppVersion() (AppVersion, error) {
	var version AppVersion
	if err := cleanenv.ReadEnv(&version); err != nil {
		return AppVersion{}, err
	}
	version.ScratchVersion = ScratchVersion

	return version, nil
}
