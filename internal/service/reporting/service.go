package reporting

import "github.com/HeyReyHR/app/internal/repository"

type service struct {
	reportingRepo   repository.ReportingRepository
	experimentsRepo repository.ExperimentsRepository
	metricsRepo     repository.MetricsRepository
	eventLibRepo    repository.EventLibraryRepository
}

func NewService(
	reportingRepo repository.ReportingRepository,
	experimentsRepo repository.ExperimentsRepository,
	metricsRepo repository.MetricsRepository,
	eventLibRepo repository.EventLibraryRepository,
) *service {
	return &service{
		reportingRepo:   reportingRepo,
		experimentsRepo: experimentsRepo,
		metricsRepo:     metricsRepo,
		eventLibRepo:    eventLibRepo,
	}
}
