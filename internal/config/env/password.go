package env

import (
	"github.com/caarlos0/env/v11"
)

type passwordEnvConfig struct {
	PasswordSalt string `env:"RANDOM_SECRET,required"`
}

type passwordConfig struct {
	raw passwordEnvConfig
}

func NewPasswordConfig() (*passwordConfig, error) {
	var raw passwordEnvConfig
	err := env.Parse(&raw)
	if err != nil {
		return nil, err
	}

	return &passwordConfig{raw: raw}, nil
}

func (cfg *passwordConfig) PasswordSalt() string {
	return cfg.raw.PasswordSalt
}

func (cfg *passwordConfig) JWTSecret() string {
	return cfg.raw.PasswordSalt
}
