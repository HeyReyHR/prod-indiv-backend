package guardrails

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository repository.GuardrailsRepository
}

func NewService(repository repository.GuardrailsRepository) *service {
	return &service{
		repository: repository,
	}
}
