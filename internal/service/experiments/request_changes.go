package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) RequestChanges(ctx context.Context, id, reviewerId, reason string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusPendingReview {
		return model.ErrExperimentNotPendingReview
	}

	_, err = s.validateApproverGroup(ctx, exp.CreatedBy, reviewerId)
	if err != nil {
		return err
	}

	err = s.repository.UpdateStatus(ctx, id, reviewerId, repoModel.ExperimentStatusPendingReview, repoModel.ExperimentStatusDraft, &reason)
	if err != nil {
		return err
	}

	return nil
}
