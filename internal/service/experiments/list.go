package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) GetExperiments(
	ctx context.Context,
	page int,
	limit int,
	status *model.ExperimentStatus,
	featureKey *string,
	createdBy *string,
) ([]*model.Experiment, int, error) {
	var repoStatus *repoModel.ExperimentStatus
	if status != nil {
		rs := repoModel.ExperimentStatus(*status)
		repoStatus = &rs
	}

	experiments, err := s.repository.GetExperiments(ctx, page, limit, repoStatus, featureKey, createdBy)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repository.CountExperiments(ctx, repoStatus, featureKey, createdBy)
	if err != nil {
		return nil, 0, err
	}

	return experiments, total, nil
}
