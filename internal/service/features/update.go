package features

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) UpdateFeature(
	ctx context.Context,
	key string,
	defaultValue interface{},
	description *string,
	tags []string,
) (*model.FeatureFlag, error) {
	feature, _, err := s.GetFeatureByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	if feature.Status == model.FeatureStatusArchived {
		return nil, model.ErrFlagArchived
	}

	if err = s.repository.UpdateFeature(ctx, key, defaultValue, description, tags); err != nil {
		return nil, err
	}

	if err = s.decideRepository.InvalidateFeatureDecisions(ctx, key); err != nil {
		return nil, err
	}

	feature, _, err = s.GetFeatureByKey(ctx, key)
	if err != nil {
		return nil, err
	}

	return feature, nil
}
