package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) RejectExperiment(ctx context.Context, id, rejectedBy, reason string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusPendingReview {
		return model.ErrExperimentNotPendingReview
	}

	_, err = s.validateApproverGroup(ctx, exp.CreatedBy, rejectedBy)
	if err != nil {
		return err
	}

	err = s.repository.UpdateStatus(ctx, id, rejectedBy, repoModel.ExperimentStatusPendingReview, repoModel.ExperimentStatusRejected, &reason)
	if err != nil {
		return err
	}

	return nil
}
