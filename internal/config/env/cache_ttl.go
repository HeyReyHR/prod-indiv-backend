package env

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type cacheTTLEnvConfig struct {
	DecisionTTL        time.Duration `env:"DECISION_CACHE_TTL,required"`
	UserExperimentsTTL time.Duration `env:"USER_ACTIVE_EXPERIMENTS_CACHE_TTL,required"`
	IdempotencyTTL     time.Duration `env:"IDEMPOTENCY_CACHE_TTL,required"`
}

type cacheTTLConfig struct {
	raw cacheTTLEnvConfig
}

func NewCacheTTLConfig() (*cacheTTLConfig, error) {
	var raw cacheTTLEnvConfig
	err := env.Parse(&raw)
	if err != nil {
		return nil, err
	}

	return &cacheTTLConfig{raw: raw}, nil
}

func (cfg *cacheTTLConfig) DecisionTTL() time.Duration {
	return cfg.raw.DecisionTTL
}

func (cfg *cacheTTLConfig) UserExperimentsTTL() time.Duration {
	return cfg.raw.UserExperimentsTTL
}

func (cfg *cacheTTLConfig) IdempotencyTTL() time.Duration {
	return cfg.raw.IdempotencyTTL
}
