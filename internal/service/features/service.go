package features

import "github.com/HeyReyHR/app/internal/repository"

type service struct {
	repository            repository.FeaturesRepository
	experimentsRepository repository.ExperimentsRepository
	decideRepository      repository.DecisionsRepository
}

func NewService(repository repository.FeaturesRepository, experimentsRepository repository.ExperimentsRepository, decideRepository repository.DecisionsRepository) *service {
	return &service{
		repository:            repository,
		experimentsRepository: experimentsRepository,
		decideRepository:      decideRepository,
	}
}
