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
}

type DslConfig interface {
	GetGuardrailVariables() []cel.Variable
	GetTargetingVariables() []cel.Variable
}
