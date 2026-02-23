package event_library

import "github.com/HeyReyHR/app/internal/repository"

type service struct {
	repository repository.EventLibraryRepository
}

func NewService(repository repository.EventLibraryRepository) *service {
	return &service{
		repository: repository,
	}
}
