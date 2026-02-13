package experiments

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository repository.ExperimentsRepository
}

func NewService(repository repository.ExperimentsRepository) *service {
	return &service{
		repository: repository,
	}
}
