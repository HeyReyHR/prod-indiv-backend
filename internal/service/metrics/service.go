package metrics

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository      repository.MetricsRepository
	eventRepository repository.EventLibraryRepository
}

func NewService(repository repository.MetricsRepository, eventRepository repository.EventLibraryRepository) *service {
	return &service{
		repository:      repository,
		eventRepository: eventRepository,
	}
}
