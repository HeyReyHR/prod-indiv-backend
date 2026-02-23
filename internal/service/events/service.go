package events

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	eventLibraryRepo repository.EventLibraryRepository
	eventsRepo       repository.EventsRepository
	idempotencyRepo  repository.IdempotencyRepository
}

func NewService(
	eventLibraryRepo repository.EventLibraryRepository,
	eventsRepo repository.EventsRepository,
	idempotencyRepo repository.IdempotencyRepository,
) *service {
	return &service{
		eventLibraryRepo: eventLibraryRepo,
		eventsRepo:       eventsRepo,
		idempotencyRepo:  idempotencyRepo,
	}
}
