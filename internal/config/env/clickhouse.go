package env

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type clickhouseEnvConfig struct {
	Host          string `env:"CLICKHOUSE_HOST,required"`
	Port          string `env:"CLICKHOUSE_PORT,required"`
	User          string `env:"CLICKHOUSE_USER,required"`
	Password      string `env:"CLICKHOUSE_PASSWORD,required"`
	Database      string `env:"CLICKHOUSE_DB,required"`
	MigrationsDir string `env:"CLICKHOUSE_MIGRATION_DIRECTORY,required"`
}

type clickhouseConfig struct {
	raw clickhouseEnvConfig
}

func NewClickHouseConfig() (*clickhouseConfig, error) {
	var raw clickhouseEnvConfig
	err := env.Parse(&raw)
	if err != nil {
		return nil, err
	}

	return &clickhouseConfig{raw: raw}, nil
}

func (cfg *clickhouseConfig) DatabaseName() string {
	return cfg.raw.Database
}

func (cfg *clickhouseConfig) Username() string {
	return cfg.raw.User
}

func (cfg *clickhouseConfig) Password() string {
	return cfg.raw.Password
}

func (cfg *clickhouseConfig) URI() string {
	return fmt.Sprintf("%s:%s", cfg.raw.Host, cfg.raw.Port)
}

func (cfg *clickhouseConfig) MigrationsDir() string {
	return cfg.raw.MigrationsDir
}
