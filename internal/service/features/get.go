package features

import (
	"context"
	"errors"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
)

func (s *service) GetFeatureByKey(ctx context.Context, key string) (*model.FeatureFlag, string, error) {
	feature, err := s.repository.GetFeatureByKey(ctx, key)
	if err != nil {
		return nil, "", err
	}
	expId, err := s.experimentsRepository.GetActiveOrPausedExperimentIdByFeatureFlag(ctx, key)
	if err != nil {
		if !errors.Is(err, model.ErrExperimentNotFound) {
			return nil, "", err
		}
	}
	return repoConvert.RepoToServiceFeatureFlag(feature), expId, nil
}
