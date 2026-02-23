package env

import "github.com/caarlos0/env/v11"

type fatigueProtectionCapEnvConfig struct {
	Cap int `env:"FATIGUE_PROTECTION_CAP,required"`
}

type fatigueProtectionCapConfig struct {
	raw fatigueProtectionCapEnvConfig
}

func NewFatigueProtectionCapConfig() (*fatigueProtectionCapConfig, error) {
	var raw fatigueProtectionCapEnvConfig
	err := env.Parse(&raw)
	if err != nil {
		return nil, err
	}

	return &fatigueProtectionCapConfig{raw: raw}, nil
}

func (cfg *fatigueProtectionCapConfig) Cap() int {
	return cfg.raw.Cap
}
