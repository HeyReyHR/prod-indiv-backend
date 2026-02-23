package experiments

import (
	"github.com/HeyReyHR/app/internal/repository"
	svc "github.com/HeyReyHR/app/internal/service"
	"github.com/HeyReyHR/app/platform/dsl"
)

type service struct {
	repository          repository.ExperimentsRepository
	userRepository      repository.UserRepository
	metricsRepository   repository.MetricsRepository
	decisionsRepository repository.DecisionsRepository
	featuresService     svc.FeaturesService
	dslValidator        dsl.DslCel
}

func NewService(repository repository.ExperimentsRepository, userRepository repository.UserRepository, metricsRepository repository.MetricsRepository, decisionsRepository repository.DecisionsRepository, featuresService svc.FeaturesService, dslValidator dsl.DslCel) *service {
	return &service{
		repository:          repository,
		userRepository:      userRepository,
		metricsRepository:   metricsRepository,
		decisionsRepository: decisionsRepository,
		featuresService:     featuresService,
		dslValidator:        dslValidator,
	}
}
