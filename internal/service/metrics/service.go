package metrics

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository repository.MetricsRepository
}

func NewService(repository repository.MetricsRepository) *service {
	return &service{
		repository: repository,
	}
}
