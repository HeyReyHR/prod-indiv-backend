package feature_flag

import (
	"github.com/HeyReyHR/app/internal/repository"
)

type service struct {
	repository repository.FeatureFlagRepository
}

func NewService(repository repository.FeatureFlagRepository) *service {
	return &service{
		repository: repository,
	}
}
