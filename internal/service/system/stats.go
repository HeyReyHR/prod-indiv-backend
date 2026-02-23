package system

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) GetStats(ctx context.Context) (*model.SystemStats, error) {
	featuresCount, err := s.featuresRepository.CountFeatureFlags(ctx, nil, nil, nil)
	if err != nil {
		return nil, err
	}

	experimentsTotal, err := s.experimentsRepository.CountExperiments(ctx, nil, nil, nil)
	if err != nil {
		return nil, err
	}

	activeStatus := repoModel.ExperimentStatusActive
	experimentsActive, err := s.experimentsRepository.CountExperiments(ctx, &activeStatus, nil, nil)
	if err != nil {
		return nil, err
	}

	events24h, err := s.eventsRepository.CountEvents24h(ctx)
	if err != nil {
		return nil, err
	}

	return &model.SystemStats{
		FeaturesCount:     featuresCount,
		ExperimentsTotal:  experimentsTotal,
		ExperimentsActive: experimentsActive,
		Events24h:         events24h,
	}, nil
}
