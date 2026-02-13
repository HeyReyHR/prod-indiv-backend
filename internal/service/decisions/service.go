package decisions

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository repository.DecisionsRepository
}

func NewService(repository repository.DecisionsRepository) *service {
	return &service{
		repository: repository,
	}
}
