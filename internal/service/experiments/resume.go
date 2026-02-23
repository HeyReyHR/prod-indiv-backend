package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) ResumeExperiment(ctx context.Context, id string, reason *string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusPaused {
		return model.ErrExperimentNotPaused
	}

	claims := model.ClaimsFromContext(ctx)
	if exp.CreatedBy != claims.Id && claims.Role != model.ADMIN {
		return model.ErrNotExperimentOwner
	}

	err = s.repository.UpdateStatus(ctx, id, claims.Id, repoModel.ExperimentStatusPaused, repoModel.ExperimentStatusActive, reason)
	if err != nil {
		return err
	}

	return nil
}
