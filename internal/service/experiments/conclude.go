package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) ConcludeExperiment(
	ctx context.Context,
	id string,
	concludedBy string,
	outcome model.ExperimentOutcome,
	winningVariantId *string,
	reasoning string,
) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusStopped {
		return model.ErrExperimentNotStopped
	}

	claims := model.ClaimsFromContext(ctx)
	if exp.CreatedBy != claims.Id && claims.Role != model.ADMIN {
		return model.ErrNotExperimentOwner
	}

	err = s.repository.ConcludeExperiment(ctx, id, repoModel.ExperimentOutcome(outcome), winningVariantId, reasoning)
	if err != nil {
		return err
	}

	err = s.repository.UpdateStatus(ctx, id, concludedBy, repoModel.ExperimentStatusStopped, repoModel.ExperimentStatusConcluded, &reasoning)
	if err != nil {
		return err
	}

	return nil
}
