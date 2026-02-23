package features

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) GetFeatures(
	ctx context.Context,
	page int,
	limit int,
	team *string,
	tags []string,
	status *model.FeatureStatus,
) ([]*model.FeatureFlag, int, error) {
	var repoStatus *repoModel.FeatureStatus
	if status != nil {
		s := repoModel.FeatureStatus(*status)
		repoStatus = &s
	}

	features, err := s.repository.GetFeatures(ctx, page, limit, team, tags, repoStatus)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repository.CountFeatureFlags(ctx, team, tags, repoStatus)
	if err != nil {
		return nil, 0, err
	}

	serviceFeatures := make([]*model.FeatureFlag, 0, len(features))
	for _, feature := range features {
		serviceFeatures = append(serviceFeatures, repoConvert.RepoToServiceFeatureFlag(feature))
	}

	return serviceFeatures, total, nil
}
