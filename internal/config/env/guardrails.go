package env

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type guardrailsEnvConfig struct {
	GuardrailInterval    time.Duration `env:"GUARDRAIL_CHECK_INTERVAL,required"`
	GuardrailEventAmount int           `env:"GUARDRAIL_EVENT_AMOUNT,required"`
}

type guardrailsConfig struct {
	raw guardrailsEnvConfig
}

func NewGuardrailsConfig() (*guardrailsConfig, error) {
	var raw guardrailsEnvConfig
	if err := env.Parse(&raw); err != nil {
		return nil, err
	}

	return &guardrailsConfig{raw: raw}, nil
}

func (cfg *guardrailsConfig) GuardrailInterval() time.Duration {
	return cfg.raw.GuardrailInterval
}

func (cfg *guardrailsConfig) GuardrailEventAmount() int {
	return cfg.raw.GuardrailEventAmount
}
