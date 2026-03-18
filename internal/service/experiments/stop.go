package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) StopExperiment(ctx context.Context, id, reason string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status == model.ExperimentStatusActive || exp.Status == model.ExperimentStatusPaused {
		claims := model.ClaimsFromContext(ctx)
		if exp.CreatedBy != claims.Id && claims.Role != model.ADMIN {
			return model.ErrNotExperimentOwner
		}

		err = s.repository.UpdateStatus(ctx, id, claims.Id, repoModel.ExperimentStatus(exp.Status), repoModel.ExperimentStatusStopped, &reason)
		if err != nil {
			return err
		}

		if err := s.decisionsRepository.InvalidateFeatureDecisions(ctx, exp.FeatureKey); err != nil {
			return err
		}

		// GG BRUH
	}
	return model.ErrExperimentNotActive
}
