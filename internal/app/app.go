package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	appMetrics "github.com/HeyReyHR/app/internal/metrics"
	"github.com/HeyReyHR/app/platform/metrics"
	"github.com/HeyReyHR/app/platform/tracing"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/config"
	"github.com/HeyReyHR/app/platform/closer"
	"github.com/HeyReyHR/app/platform/logger"
)

const (
	readHeaderTimeout = 5 * time.Second
	requestTimeout    = 10 * time.Second
)

type App struct {
	diContainer *diContainer
	httpServer  *http.Server
}

func New(ctx context.Context) (*App, error) {
	a := &App{}

	err := a.initDeps(ctx)
	if err != nil {
		return nil, err
	}

	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	return a.runHTTPServer(ctx)
}

func (a *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		a.initDI,
		a.initLogger,
		a.initCloser,
		a.initMetricsProvider,
		a.initMetrics,
		a.initTracing,
		a.initAdminUser,
		a.initHTTPServer,
		a.initGuardrails,
	}

	for _, f := range inits {
		err := f(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}

func (a *App) initDI(_ context.Context) error {
	a.diContainer = NewDiContainer()
	return nil
}

func (a *App) initLogger(_ context.Context) error {
	return logger.Init(
		config.AppConfig().Logger.Level(),
		config.AppConfig().Logger.AsJson(),
	)
}

func (a *App) initTracing(ctx context.Context) error {
	err := tracing.InitTracer(ctx, config.AppConfig().Tracing)
	if err != nil {
		return err
	}

	closer.AddNamed("tracer", tracing.ShutdownTracer)

	return nil
}

func (a *App) initMetricsProvider(ctx context.Context) error {
	err := metrics.InitProvider(ctx, config.AppConfig().Metrics)
	if err != nil {
		return err
	}

	closer.AddNamed("Metrics provider", func(ctx context.Context) error {
		return metrics.Shutdown(ctx)
	})

	return nil
}

func (a *App) initMetrics(_ context.Context) error {
	return appMetrics.InitMetrics()
}

func (a *App) initCloser(_ context.Context) error {
	closer.SetLogger(logger.Logger())
	return nil
}

func (a *App) initAdminUser(ctx context.Context) error {
	userService := a.diContainer.UserService(ctx)

	username := "Gleb"
	password := "123" //nolint:gosec // hardcoded initial admin credentials
	userRepo := a.diContainer.UserRepository(ctx)
	_, err := userRepo.GetByUsername(ctx, username)
	if err == nil {
		logger.Info(ctx, "admin user already exists")
		return nil
	}

	_, err = userService.CreateUser(
		ctx,
		username,
		password,
		"admin",
	)
	if err != nil {
		return fmt.Errorf("failed to create initial admin user: %w", err)
	}

	logger.Info(ctx, "admin user created successfully")
	return nil
}

func (a *App) initHTTPServer(ctx context.Context) error {
	lottyApi := a.diContainer.LottyV1API(ctx)
	securityHandler := a.diContainer.SecurityHandler(ctx)

	lottyServer, err := lottyV1.NewServer(lottyApi, securityHandler)
	if err != nil {
		logger.Error(ctx, "❌ Error occurred when creating OpenAPI server", zap.Error(err))
	}

	r := chi.NewRouter()

	r.Use(middleware.Recoverer, tracing.Handle(config.AppConfig().Tracing.ServiceName()))
	
	r.Use(middleware.Timeout(requestTimeout))

	r.Mount("/", lottyServer)

	a.httpServer = &http.Server{
		Addr:              config.AppConfig().HTTP.Address(),
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	closer.AddNamed("HTTP server", func(ctx context.Context) error {
		err = a.httpServer.Shutdown(ctx)
		if err != nil {
			logger.Error(ctx, "Cannot shutdown server")
		}
		return nil
	})

	return nil
}

func (a *App) initGuardrails(ctx context.Context) error {
	guardrailCtx, cancel := context.WithCancel(ctx)

	closer.AddNamed("guardrails", func(_ context.Context) error {
		cancel()
		return nil
	})
	logger.Info(ctx, "starting guardrail service")
	go a.diContainer.GuardrailsService(ctx).Run(guardrailCtx)
	return nil
}

func (a *App) runHTTPServer(ctx context.Context) error {
	logger.Info(ctx, fmt.Sprintf("starting HTTP server on %s", config.AppConfig().HTTP.Address()))

	err := a.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error(ctx, fmt.Sprintf("❌ Error occurred when starting server: %s", err))
		return err
	}

	return nil
}
