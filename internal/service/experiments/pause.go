package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) PauseExperiment(ctx context.Context, id string, reason *string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusActive {
		return model.ErrExperimentNotActive
	}

	claims := model.ClaimsFromContext(ctx)
	if exp.CreatedBy != claims.Id && claims.Role != model.ADMIN {
		return model.ErrNotExperimentOwner
	}

	err = s.repository.UpdateStatus(ctx, id, claims.Id, repoModel.ExperimentStatusActive, repoModel.ExperimentStatusPaused, reason)
	if err != nil {
		return err
	}

	if err := s.decisionsRepository.InvalidateFeatureDecisions(ctx, exp.FeatureKey); err != nil {
		return err
	}

	return nil
}
