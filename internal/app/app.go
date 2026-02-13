package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/config"
	appMetrics "github.com/HeyReyHR/app/internal/metrics"
	"github.com/HeyReyHR/app/platform/closer"
	"github.com/HeyReyHR/app/platform/logger"
	"github.com/HeyReyHR/app/platform/metrics"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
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
		a.initHTTPServer,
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

func (a *App) initHTTPServer(ctx context.Context) error {
	lottyApi := a.diContainer.LottyV1API(ctx)

	lottyServer, err := lottyV1.NewServer(lottyApi)
	if err != nil {
		logger.Error(ctx, "❌ Error occurred when creating OpenAPI server", zap.Error(err))
	}

	r := chi.NewRouter()

	r.Group(func(r chi.Router) {
		r.Use(middleware.Recoverer)
		r.Use(middleware.Timeout(requestTimeout))

		r.Mount("/", lottyServer)
	})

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

func (a *App) runHTTPServer(ctx context.Context) error {
	logger.Info(ctx, fmt.Sprintf("starting HTTP server on %s", config.AppConfig().HTTP.Address()))
	
	err := a.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error(ctx, fmt.Sprintf("❌ Error occurred when starting server: %s", err))
		return err
	}

	return nil
}
