package config

import (
	"flag"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

func LoadWithConfigFunc(cfg interface{}, f func() string) error {
	if f == nil {
		f = fetchConfigPath
	}

	configPath := f()
	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, cfg); err == nil {
			return nil
		}
	}

	return cleanenv.ReadEnv(cfg)
}

func Load(cfg interface{}) error {
	return LoadWithConfigFunc(cfg, fetchConfigPath)
}

// fetchConfigPath fetches config path from command line flag or environment variable.
// Priority: flag > env > default.
// Default value is empty string.
func fetchConfigPath() string {
	var res string

	flag.StringVar(&res, "config_path", "", "path to config file")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}

	return res
}
