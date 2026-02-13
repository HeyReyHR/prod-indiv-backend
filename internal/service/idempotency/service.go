package idempotency

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository repository.IdempotencyRepository
}

func NewService(repository repository.IdempotencyRepository) *service {
	return &service{
		repository: repository,
	}
}
