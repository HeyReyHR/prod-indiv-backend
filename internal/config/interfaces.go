package config

import (
	"time"

	"github.com/HeyReyHR/app/platform/dsl/cel"
)

type LoggerConfig interface {
	Level() string
	AsJson() bool
}

type HTTPConfig interface {
	Address() string
}

type PostgresConfig interface {
	URI() string
	MigrationsDir() string
	DatabaseName() string
}

type MetricsConfig interface {
	CollectorEndpoint() string
	CollectorInterval() time.Duration
}

type RedisConfig interface {
	Address() string
	ConnectionTimeout() time.Duration
	MaxIdle() int
	IdleTimeout() time.Duration
}

type ClickHouseConfig interface {
	DatabaseName() string
	Username() string
	Password() string
	URI() string
	MigrationsDir() string
}

type TracingConfig interface {
	CollectorEndpoint() string
	ServiceName() string
	Environment() string
	ServiceVersion() string
}

type DslConfig interface {
	GetGuardrailVariables() []cel.Variable
	GetTargetingVariables() []cel.Variable
}

type PasswordConfig interface {
	PasswordSalt() string
	JWTSecret() string
}

type CacheTTLConfig interface {
	DecisionTTL() time.Duration
	UserExperimentsTTL() time.Duration
	IdempotencyTTL() time.Duration
}

type CapConfig interface {
	Cap() int
}

type GuardrailsConfig interface {
	GuardrailInterval() time.Duration
	GuardrailEventAmount() int
}
