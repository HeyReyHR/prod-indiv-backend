package system

import "github.com/HeyReyHR/app/internal/repository"

type service struct {
	featuresRepository    repository.FeaturesRepository
	experimentsRepository repository.ExperimentsRepository
	eventsRepository      repository.EventsRepository
}

func NewService(
	featuresRepo repository.FeaturesRepository,
	experimentsRepo repository.ExperimentsRepository,
	eventsRepo repository.EventsRepository,
) *service {
	return &service{
		featuresRepository:    featuresRepo,
		experimentsRepository: experimentsRepo,
		eventsRepository:      eventsRepo,
	}
}
