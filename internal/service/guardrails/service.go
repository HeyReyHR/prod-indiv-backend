package guardrails

import (
	"time"

	"github.com/HeyReyHR/app/internal/repository"
	"github.com/HeyReyHR/app/platform/dsl"
)

type service struct {
	repository            repository.GuardrailsRepository
	experimentsRepository repository.ExperimentsRepository
	metricsRepository     repository.MetricsRepository
	decisionsRepository   repository.DecisionsRepository
	dsl                   dsl.DslCel
	minEventAmount        int
	interval              time.Duration
	systemUserId          string
}

func NewService(
	repo repository.GuardrailsRepository,
	experimentsRepo repository.ExperimentsRepository,
	metricsRepo repository.MetricsRepository,
	decisionsRepo repository.DecisionsRepository,
	dslCel dsl.DslCel,
	minEventAmount int,
	interval time.Duration,
	systemUserId string,
) *service {
	return &service{
		repository:            repo,
		experimentsRepository: experimentsRepo,
		metricsRepository:     metricsRepo,
		decisionsRepository:   decisionsRepo,
		dsl:                   dslCel,
		minEventAmount:        minEventAmount,
		interval:              interval,
		systemUserId:          systemUserId,
	}
}
