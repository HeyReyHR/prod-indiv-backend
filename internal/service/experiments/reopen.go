package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) ReopenExperiment(ctx context.Context, id, reopenedBy string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusRejected {
		return model.ErrExperimentNotRejected
	}

	claims := model.ClaimsFromContext(ctx)
	if exp.CreatedBy != claims.Id && claims.Role != model.ADMIN {
		return model.ErrNotExperimentOwner
	}

	return s.repository.UpdateStatus(ctx, id, reopenedBy, repoModel.ExperimentStatusRejected, repoModel.ExperimentStatusDraft, nil)
}
