package app

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"
	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/platform/cache"
	"github.com/HeyReyHR/app/platform/cache/redis"
	"github.com/HeyReyHR/app/platform/dsl"
	"github.com/HeyReyHR/app/platform/dsl/cel"
	redigo "github.com/gomodule/redigo/redis"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"

	lottyV1API "github.com/HeyReyHR/app/internal/api/lotty/v1"
	"github.com/HeyReyHR/app/internal/config"
	"github.com/HeyReyHR/app/internal/repository"
	experimentsRepository "github.com/HeyReyHR/app/internal/repository/experiments"
	featureFlagRepository "github.com/HeyReyHR/app/internal/repository/feature_flag"
	metricsRepository "github.com/HeyReyHR/app/internal/repository/metrics"
	"github.com/HeyReyHR/app/internal/service"
	"github.com/HeyReyHR/app/platform/closer"
	"github.com/HeyReyHR/app/platform/logger"
	"github.com/HeyReyHR/app/platform/migrator"
)

type diContainer struct {
	lottyV1API lottyV1.Handler

	exampleService service.ExampleService

	experimentsRepository  repository.ExperimentsRepository
	featureFlagsRepository repository.FeatureFlagRepository
	metricsRepository      repository.MetricsRepository

	dsl dsl.DslCel

	postgresDBConn *pgx.Conn

	redisPool   *redigo.Pool
	redisClient cache.RedisClient

	clickHouseConn clickhouse.Conn
}

func NewDiContainer() *diContainer {
	return &diContainer{}
}

func (d *diContainer) LottyV1API(ctx context.Context) lottyV1.Handler {
	if d.lottyV1API == nil {
		d.lottyV1API = lottyV1API.NewApi(d.ExampleService(ctx))
	}

	return d.lottyV1API
}

func (d *diContainer) ExampleService(ctx context.Context) service.ExampleService {
	if d.exampleService == nil {
		// TODO: initialize service with dependencies
		// d.exampleService = exampleService.NewService(d.ExampleRepository(ctx))
	}

	return d.exampleService
}

func (d *diContainer) ExperimentsRepository(ctx context.Context) repository.ExperimentsRepository {
	if d.experimentsRepository == nil {
		d.experimentsRepository = experimentsRepository.NewRepository(d.PostgresDBConn(ctx))
	}

	return d.experimentsRepository
}

func (d *diContainer) FeatureFlagRepository(ctx context.Context) repository.FeatureFlagRepository {
	if d.featureFlagsRepository == nil {
		d.featureFlagsRepository = featureFlagRepository.NewRepository(d.PostgresDBConn(ctx))
	}

	return d.featureFlagsRepository
}
func (d *diContainer) MetricsRepository(ctx context.Context) repository.MetricsRepository {
	if d.metricsRepository == nil {
		d.metricsRepository = metricsRepository.NewRepository(d.PostgresDBConn(ctx))
	}

	return d.metricsRepository
}

func (d *diContainer) Dsl(ctx context.Context) dsl.DslCel {
	if d.dsl == nil {
		celDsl := cel.NewDsl(logger.Logger())

		err := d.dsl.AddDSLEnv(ctx, "targeting", config.AppConfig().DSL.GetTargetingVariables())
		if err != nil {
			logger.Error(ctx, "failed to add dsl env", zap.Error(err))
			return nil
		}

		err = d.dsl.AddDSLEnv(ctx, "guardrail", config.AppConfig().DSL.GetGuardrailVariables())
		if err != nil {
			logger.Error(ctx, "failed to add dsl env", zap.Error(err))
			return nil
		}

		d.dsl = celDsl
	}

	return d.dsl
}

func (d *diContainer) PostgresDBConn(ctx context.Context) *pgx.Conn {
	if d.postgresDBConn == nil {
		dbConn, dbErr := pgx.Connect(ctx, config.AppConfig().Postgres.URI())
		if dbErr != nil {
			panic(fmt.Sprintf("failed to connect to postgres: %s\n", dbErr.Error()))
		}

		dbErr = dbConn.Ping(ctx)
		if dbErr != nil {
			panic(fmt.Sprintf("failed to ping database: %s\n", dbErr.Error()))
		}
		fmt.Println(config.AppConfig().Postgres.MigrationsDir())
		migratorRunner := migrator.NewPgMigrator(stdlib.OpenDB(*dbConn.Config().Copy()), config.AppConfig().Postgres.MigrationsDir())
		dbErr = migratorRunner.Up()
		if dbErr != nil {
			logger.Error(ctx, "failed to run migrations", zap.Error(dbErr))
			return nil
		}

		closer.AddNamed("postgres conn", func(ctx context.Context) error {
			return dbConn.Close(ctx)
		})

		d.postgresDBConn = dbConn
	}

	return d.postgresDBConn
}

func (d *diContainer) RedisPool() *redigo.Pool {
	if d.redisPool == nil {
		d.redisPool = &redigo.Pool{
			MaxIdle:     config.AppConfig().Redis.MaxIdle(),
			IdleTimeout: config.AppConfig().Redis.IdleTimeout(),
			DialContext: func(ctx context.Context) (redigo.Conn, error) {
				return redigo.DialContext(ctx, "tcp", config.AppConfig().Redis.Address())
			},
		}
	}

	return d.redisPool
}

func (d *diContainer) RedisClient() cache.RedisClient {
	if d.redisClient == nil {
		d.redisClient = redis.NewClient(d.RedisPool(), logger.Logger(), config.AppConfig().Redis.ConnectionTimeout())
	}

	return d.redisClient
}

func (d *diContainer) ClickHouseConn(ctx context.Context) (clickhouse.Conn, error) {
	if d.clickHouseConn == nil {
		conn, err := clickhouse.Open(&clickhouse.Options{
			Addr: []string{config.AppConfig().ClickHouse.URI()},
			Auth: clickhouse.Auth{
				Database: config.AppConfig().ClickHouse.DatabaseName(),
				Username: config.AppConfig().ClickHouse.Username(),
				Password: config.AppConfig().ClickHouse.Password(),
			},
			ClientInfo: clickhouse.ClientInfo{
				Products: []struct {
					Name    string
					Version string
				}{
					{Name: "app", Version: "0.1"},
				},
			},
			TLS: &tls.Config{
				InsecureSkipVerify: true,
			},
		})
		if err != nil {
			return nil, err
		}

		closer.AddNamed("clickHouse conn", func(ctx context.Context) error {
			return conn.Close()
		})

		if err = conn.Ping(ctx); err != nil {
			var exception *clickhouse.Exception
			if errors.As(err, &exception) {
				logger.Error(ctx, "Exception", zap.Int32("code", exception.Code), zap.String("message", exception.Message), zap.String("stackTrace", exception.StackTrace))
			}
			return nil, err
		}

		d.clickHouseConn = conn
	}
	return d.clickHouseConn, nil
}
