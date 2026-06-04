package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	redigo "github.com/gomodule/redigo/redis"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/api/lotty"
	lottyV1API "github.com/HeyReyHR/app/internal/api/lotty/v1"
	"github.com/HeyReyHR/app/internal/config"
	"github.com/HeyReyHR/app/internal/repository"
	decisionsRepository "github.com/HeyReyHR/app/internal/repository/decisions"
	eventLibraryRepository "github.com/HeyReyHR/app/internal/repository/event_library"
	eventsRepository "github.com/HeyReyHR/app/internal/repository/events"
	experimentsRepository "github.com/HeyReyHR/app/internal/repository/experiments"
	featuresRepository "github.com/HeyReyHR/app/internal/repository/features"
	guardrailsRepository "github.com/HeyReyHR/app/internal/repository/guardrails"
	idempotencyRepository "github.com/HeyReyHR/app/internal/repository/idempotency"
	metricsRepository "github.com/HeyReyHR/app/internal/repository/metrics"
	reportingRepository "github.com/HeyReyHR/app/internal/repository/reporting"
	userRepository "github.com/HeyReyHR/app/internal/repository/user"
	"github.com/HeyReyHR/app/internal/service"
	decisionsService "github.com/HeyReyHR/app/internal/service/decisions"
	eventLibraryService "github.com/HeyReyHR/app/internal/service/event_library"
	eventsService "github.com/HeyReyHR/app/internal/service/events"
	experimentsService "github.com/HeyReyHR/app/internal/service/experiments"
	featuresService "github.com/HeyReyHR/app/internal/service/features"
	guardrailsService "github.com/HeyReyHR/app/internal/service/guardrails"
	metricsService "github.com/HeyReyHR/app/internal/service/metrics"
	reportingService "github.com/HeyReyHR/app/internal/service/reporting"
	systemService "github.com/HeyReyHR/app/internal/service/system"
	userService "github.com/HeyReyHR/app/internal/service/user"
	"github.com/HeyReyHR/app/platform/cache"
	"github.com/HeyReyHR/app/platform/cache/redis"
	"github.com/HeyReyHR/app/platform/closer"
	"github.com/HeyReyHR/app/platform/dsl"
	"github.com/HeyReyHR/app/platform/dsl/cel"
	"github.com/HeyReyHR/app/platform/hash"
	"github.com/HeyReyHR/app/platform/logger"
	"github.com/HeyReyHR/app/platform/migrator"
)

type diContainer struct {
	lottyV1API      lottyV1.Handler
	securityHandler lottyV1.SecurityHandler

	decisionsService    service.DecisionsService
	eventsService       service.EventsService
	userService         service.UserService
	eventLibraryService service.EventLibraryService
	experimentsService  service.ExperimentsService
	featuresService     service.FeaturesService
	guardrailsService   service.GuardrailsService
	metricsService      service.MetricsService
	reportingService    service.ReportingService
	systemService       service.SystemService

	experimentsRepository  repository.ExperimentsRepository
	featuresRepository     repository.FeaturesRepository
	metricsRepository      repository.MetricsRepository
	userRepository         repository.UserRepository
	eventLibraryRepository repository.EventLibraryRepository
	decisionsRepository    repository.DecisionsRepository
	guardrailsRepository   repository.GuardrailsRepository
	idempotencyRepository  repository.IdempotencyRepository
	eventsRepository       repository.EventsRepository
	reportingRepo          repository.ReportingRepository

	dsl    dsl.DslCel
	hasher hash.Hasher

	postgresDBConn *pgxpool.Pool

	redisPool        *redigo.Pool
	redisAsyncPool   *redigo.Pool
	redisAsyncClient cache.RedisClient
	redisClient      cache.RedisClient

	clickHouseConn clickhouse.Conn
}

func NewDiContainer() *diContainer {
	return &diContainer{}
}

func (d *diContainer) LottyV1API(ctx context.Context) lottyV1.Handler {
	if d.lottyV1API == nil {
		d.lottyV1API = lottyV1API.NewApi(d.UserService(ctx), d.FeaturesService(ctx), d.ExperimentsService(ctx), d.EventLibraryService(ctx), d.EventsService(ctx), d.DecisionsService(ctx), d.MetricsService(ctx), d.ReportingService(ctx), d.GuardrailsService(ctx), d.SystemService(ctx))
	}

	return d.lottyV1API
}

func (d *diContainer) SecurityHandler(ctx context.Context) lottyV1.SecurityHandler {
	if d.securityHandler == nil {
		d.securityHandler = lotty.NewSecurityHandler(d.UserService(ctx))
	}

	return d.securityHandler
}

func (d *diContainer) UserService(ctx context.Context) service.UserService {
	if d.userService == nil {
		d.userService = userService.NewService(d.UserRepository(ctx))
	}

	return d.userService
}

func (d *diContainer) EventLibraryService(ctx context.Context) service.EventLibraryService {
	if d.eventLibraryService == nil {
		d.eventLibraryService = eventLibraryService.NewService(
			d.EventLibraryRepository(ctx),
		)
	}

	return d.eventLibraryService
}

func (d *diContainer) FeaturesService(ctx context.Context) service.FeaturesService {
	if d.featuresService == nil {
		d.featuresService = featuresService.NewService(d.FeaturesRepository(ctx), d.ExperimentsRepository(ctx), d.DecisionsRepository(ctx))
	}

	return d.featuresService
}

func (d *diContainer) ExperimentsService(ctx context.Context) service.ExperimentsService {
	if d.experimentsService == nil {
		d.experimentsService = experimentsService.NewService(d.ExperimentsRepository(ctx), d.UserRepository(ctx), d.MetricsRepository(ctx), d.DecisionsRepository(ctx), d.FeaturesService(ctx), d.Dsl(ctx))
	}

	return d.experimentsService
}

func (d *diContainer) DecisionsService(ctx context.Context) service.DecisionsService {
	if d.decisionsService == nil {
		d.decisionsService = decisionsService.NewService(
			d.DecisionsRepository(ctx),
			d.ExperimentsRepository(ctx),
			d.FeaturesRepository(ctx),
			d.Hasher(),
			d.Dsl(ctx),
			config.AppConfig().FatigueProtectionCap.Cap(),
		)
	}

	return d.decisionsService
}

func (d *diContainer) Hasher() hash.Hasher {
	if d.hasher == nil {
		d.hasher = hash.New()
	}

	return d.hasher
}

func (d *diContainer) DecisionsRepository(ctx context.Context) repository.DecisionsRepository {
	if d.decisionsRepository == nil {
		d.decisionsRepository = decisionsRepository.NewRepository(
			d.RedisClient(),
			d.RedisAsyncClient(),
			config.AppConfig().CacheTTL.DecisionTTL(),
			config.AppConfig().CacheTTL.UserExperimentsTTL(),
			d.PostgresDBConn(ctx),
		)
	}

	return d.decisionsRepository
}

func (d *diContainer) EventLibraryRepository(ctx context.Context) repository.EventLibraryRepository {
	if d.eventLibraryRepository == nil {
		d.eventLibraryRepository = eventLibraryRepository.NewRepository(d.PostgresDBConn(ctx))
	}

	return d.eventLibraryRepository
}

func (d *diContainer) EventsRepository(ctx context.Context) repository.EventsRepository {
	if d.eventsRepository == nil {
		d.eventsRepository = eventsRepository.NewRepository(d.ClickHouseConn(ctx))
	}

	return d.eventsRepository
}

func (d *diContainer) GuardrailsRepository(ctx context.Context) repository.GuardrailsRepository {
	if d.guardrailsRepository == nil {
		d.guardrailsRepository = guardrailsRepository.NewRepository(d.ClickHouseConn(ctx))
	}

	return d.guardrailsRepository
}

func (d *diContainer) IdempotencyRepository() repository.IdempotencyRepository {
	if d.idempotencyRepository == nil {
		d.idempotencyRepository = idempotencyRepository.NewRepository(
			d.RedisClient(),
			config.AppConfig().CacheTTL.IdempotencyTTL(),
		)
	}

	return d.idempotencyRepository
}

func (d *diContainer) EventsService(ctx context.Context) service.EventsService {
	if d.eventsService == nil {
		d.eventsService = eventsService.NewService(
			d.EventLibraryRepository(ctx),
			d.EventsRepository(ctx),
			d.IdempotencyRepository(),
		)
	}

	return d.eventsService
}

func (d *diContainer) ExperimentsRepository(ctx context.Context) repository.ExperimentsRepository {
	if d.experimentsRepository == nil {
		d.experimentsRepository = experimentsRepository.NewRepository(d.PostgresDBConn(ctx))
	}

	return d.experimentsRepository
}

func (d *diContainer) UserRepository(ctx context.Context) repository.UserRepository {
	if d.userRepository == nil {
		d.userRepository = userRepository.NewRepository(d.PostgresDBConn(ctx))
	}

	return d.userRepository
}

func (d *diContainer) FeaturesRepository(ctx context.Context) repository.FeaturesRepository {
	if d.featuresRepository == nil {
		d.featuresRepository = featuresRepository.NewRepository(d.PostgresDBConn(ctx))
	}

	return d.featuresRepository
}

func (d *diContainer) MetricsService(ctx context.Context) service.MetricsService {
	if d.metricsService == nil {
		d.metricsService = metricsService.NewService(d.MetricsRepository(ctx), d.EventLibraryRepository(ctx))
	}

	return d.metricsService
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

		err := celDsl.AddDSLEnv(ctx, "targeting", config.AppConfig().DSL.GetTargetingVariables())
		if err != nil {
			logger.Error(ctx, "failed to add dsl env", zap.Error(err))
			return nil
		}

		err = celDsl.AddDSLEnv(ctx, "guardrail", config.AppConfig().DSL.GetGuardrailVariables())
		if err != nil {
			logger.Error(ctx, "failed to add dsl env", zap.Error(err))
			return nil
		}

		d.dsl = celDsl
	}

	return d.dsl
}

func (d *diContainer) PostgresDBConn(ctx context.Context) *pgxpool.Pool {
	if d.postgresDBConn == nil {
		poolConfig, err := pgxpool.ParseConfig(config.AppConfig().Postgres.URI())
		if err != nil {
			panic(fmt.Sprintf("failed to parse postgres uri: %s\n", err.Error()))
		}

		poolConfig.MaxConns = 200
		poolConfig.MinConns = 50
		poolConfig.MaxConnLifetime = 30 * time.Minute
		poolConfig.MaxConnIdleTime = 5 * time.Minute

		pool, dbErr := pgxpool.NewWithConfig(ctx, poolConfig)
		if dbErr != nil {
			panic(fmt.Sprintf("failed to connect to postgres: %s\n", dbErr.Error()))
		}

		if dbErr = pool.Ping(ctx); dbErr != nil {
			panic(fmt.Sprintf("failed to ping database: %s\n", dbErr.Error()))
		}

		migratorRunner := migrator.NewPgMigrator(stdlib.OpenDB(*pool.Config().ConnConfig), config.AppConfig().Postgres.MigrationsDir())
		if dbErr = migratorRunner.Up(); dbErr != nil {
			logger.Error(ctx, "failed to run pg migrations", zap.Error(dbErr))
			return nil
		}

		closer.AddNamed("postgres conn", func(_ context.Context) error {
			pool.Close()
			return nil
		})

		d.postgresDBConn = pool
	}

	return d.postgresDBConn
}

func (d *diContainer) RedisPool() *redigo.Pool {
	if d.redisPool == nil {
		d.redisPool = &redigo.Pool{
			MaxIdle:     config.AppConfig().Redis.MaxIdle(),
			IdleTimeout: config.AppConfig().Redis.IdleTimeout(),
			MaxActive:   400,
			Wait:        true,
			DialContext: func(ctx context.Context) (redigo.Conn, error) {
				return redigo.DialContext(ctx, "tcp", config.AppConfig().Redis.Address())
			},
		}
	}

	return d.redisPool
}

func (d *diContainer) RedisAsyncPool() *redigo.Pool {
	if d.redisAsyncPool == nil {
		d.redisAsyncPool = &redigo.Pool{
			MaxIdle:     400,
			IdleTimeout: config.AppConfig().Redis.IdleTimeout(),
			MaxActive:   500,
			DialContext: func(ctx context.Context) (redigo.Conn, error) {
				return redigo.DialContext(ctx, "tcp", config.AppConfig().Redis.Address())
			},
		}
	}

	return d.redisAsyncPool
}

func (d *diContainer) RedisAsyncClient() cache.RedisClient {
	if d.redisAsyncClient == nil {
		d.redisAsyncClient = redis.NewClient(d.RedisAsyncPool(), logger.Logger(), config.AppConfig().Redis.ConnectionTimeout())
	}

	return d.redisAsyncClient
}

func (d *diContainer) RedisClient() cache.RedisClient {
	if d.redisClient == nil {
		d.redisClient = redis.NewClient(d.RedisPool(), logger.Logger(), config.AppConfig().Redis.ConnectionTimeout())
	}

	return d.redisClient
}

func (d *diContainer) ReportingRepository(ctx context.Context) repository.ReportingRepository {
	if d.reportingRepo == nil {
		d.reportingRepo = reportingRepository.NewRepository(d.ClickHouseConn(ctx))
	}

	return d.reportingRepo
}

func (d *diContainer) GuardrailsService(ctx context.Context) service.GuardrailsService {
	if d.guardrailsService == nil {
		adminUser, err := d.UserRepository(ctx).GetByUsername(ctx, "Gleb")
		if err != nil {
			logger.Error(ctx, "failed to get admin user for guardrails service", zap.Error(err))
			return nil
		}
		d.guardrailsService = guardrailsService.NewService(
			d.GuardrailsRepository(ctx),
			d.ExperimentsRepository(ctx),
			d.MetricsRepository(ctx),
			d.DecisionsRepository(ctx),
			d.Dsl(ctx),
			config.AppConfig().Guardrails.GuardrailEventAmount(),
			config.AppConfig().Guardrails.GuardrailInterval(),
			adminUser.Id,
		)
	}

	return d.guardrailsService
}

func (d *diContainer) SystemService(ctx context.Context) service.SystemService {
	if d.systemService == nil {
		d.systemService = systemService.NewService(
			d.FeaturesRepository(ctx),
			d.ExperimentsRepository(ctx),
			d.EventsRepository(ctx),
		)
	}
	return d.systemService
}

func (d *diContainer) ReportingService(ctx context.Context) service.ReportingService {
	if d.reportingService == nil {
		d.reportingService = reportingService.NewService(
			d.ReportingRepository(ctx),
			d.ExperimentsRepository(ctx),
			d.MetricsRepository(ctx),
			d.EventLibraryRepository(ctx),
		)
	}

	return d.reportingService
}

func (d *diContainer) ClickHouseConn(ctx context.Context) clickhouse.Conn {
	if d.clickHouseConn == nil {
		opts := &clickhouse.Options{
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
		}
		conn, err := clickhouse.Open(opts)
		if err != nil {
			panic(fmt.Sprintf("failed to connect to clickhouse: %s\n", err))
		}

		closer.AddNamed("clickHouse conn", func(ctx context.Context) error {
			return conn.Close()
		})

		if err = conn.Ping(ctx); err != nil {
			var exception *clickhouse.Exception
			if errors.As(err, &exception) {
				logger.Error(ctx, "Exception", zap.Int32("code", exception.Code), zap.String("message", exception.Message), zap.String("stackTrace", exception.StackTrace))
			}
			panic(fmt.Sprintf("failed to ping clickhouse: %s\n", err))
		}
		chMigrator := migrator.NewChMigrator(clickhouse.OpenDB(opts), config.AppConfig().ClickHouse.MigrationsDir())
		if err = chMigrator.Up(); err != nil {
			logger.Error(ctx, "failed to run ch migrations", zap.Error(err))
			return nil
		}

		d.clickHouseConn = conn
	}
	return d.clickHouseConn
}
