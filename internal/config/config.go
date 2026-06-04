package config

import (
	"os"

	"github.com/joho/godotenv"

	"github.com/HeyReyHR/app/internal/config/env"
)

var appConfig *config

type config struct {
	Logger               LoggerConfig
	HTTP                 HTTPConfig
	DSL                  DslConfig
	CacheTTL             CacheTTLConfig
	Metrics              MetricsConfig
	Redis                RedisConfig
	FatigueProtectionCap CapConfig
	Tracing              TracingConfig
	Guardrails           GuardrailsConfig
	Password             PasswordConfig
	ClickHouse           ClickHouseConfig
	Postgres             PostgresConfig
}

func Load(path ...string) error {
	err := godotenv.Load(path...)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	loggerCfg, err := env.NewLoggerConfig()
	if err != nil {
		return err
	}

	httpCfg, err := env.NewHTTPConfig()
	if err != nil {
		return err
	}

	redisCfg, err := env.NewRedisConfig()
	if err != nil {
		return err
	}
	guardrailsCfg, err := env.NewGuardrailsConfig()
	if err != nil {
		return err
	}
	passwordCfg, err := env.NewPasswordConfig()
	if err != nil {
		return err
	}

	tracingCfg, err := env.NewTracingConfig()
	if err != nil {
		return err
	}

	fatigueProtectionCapCfg, err := env.NewFatigueProtectionCapConfig()
	if err != nil {
		return err
	}

	cacheTTLCfg, err := env.NewCacheTTLConfig()
	if err != nil {
		return err
	}

	clickHouseCfg, err := env.NewClickHouseConfig()
	if err != nil {
		return err
	}

	postgresCfg, err := env.NewPostgresConfig()
	if err != nil {
		return err
	}
	dslCfg := env.NewDSLConfig()

	metricsCfg, err := env.NewMetricsConfig()
	if err != nil {
		return err
	}

	appConfig = &config{
		Logger:               loggerCfg,
		HTTP:                 httpCfg,
		Metrics:              metricsCfg,
		CacheTTL:             cacheTTLCfg,
		DSL:                  dslCfg,
		Guardrails:           guardrailsCfg,
		ClickHouse:           clickHouseCfg,
		Password:             passwordCfg,
		Redis:                redisCfg,
		Tracing:              tracingCfg,
		FatigueProtectionCap: fatigueProtectionCapCfg,
		Postgres:             postgresCfg,
	}

	return nil
}

func AppConfig() *config {
	return appConfig
}
