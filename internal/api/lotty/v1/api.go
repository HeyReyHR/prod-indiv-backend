package v1

import (
	"context"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/service"
)

type api struct {
	userService         service.UserService
	featuresService     service.FeaturesService
	experimentsService  service.ExperimentsService
	eventLibraryService service.EventLibraryService
	eventsService       service.EventsService
	decisionsService    service.DecisionsService
	metricsService      service.MetricsService
	reportingService    service.ReportingService
	guardrailsService   service.GuardrailsService
	systemService       service.SystemService
}

func NewApi(
	userService service.UserService,
	featuresService service.FeaturesService,
	experimentsService service.ExperimentsService,
	eventLibraryService service.EventLibraryService,
	eventsService service.EventsService,
	decisionsService service.DecisionsService,
	metricsService service.MetricsService,
	reportingService service.ReportingService,
	guardrailsService service.GuardrailsService,
	systemService service.SystemService,
) *api {
	return &api{
		userService:         userService,
		featuresService:     featuresService,
		experimentsService:  experimentsService,
		eventLibraryService: eventLibraryService,
		eventsService:       eventsService,
		decisionsService:    decisionsService,
		metricsService:      metricsService,
		reportingService:    reportingService,
		guardrailsService:   guardrailsService,
		systemService:       systemService,
	}
}

func (a *api) HealthCheck(ctx context.Context) (lottyV1.HealthCheckRes, error) {
	return &lottyV1.HealthCheckOK{}, nil
}

func (a *api) ReadinessCheck(ctx context.Context) error {
	return nil
}
