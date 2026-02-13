package events

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository repository.EventsRepository
}

func NewService(repository repository.EventsRepository) *service {
	return &service{
		repository: repository,
	}
}
