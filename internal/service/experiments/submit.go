package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) SubmitExperiment(ctx context.Context, id, submittedBy string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusDraft {
		return model.ErrExperimentNotDraft
	}

	claims := model.ClaimsFromContext(ctx)
	if exp.CreatedBy != claims.Id && claims.Role != model.ADMIN {
		return model.ErrNotExperimentOwner
	}

	approverGroup, err := s.userRepository.GetApproverGroup(ctx, exp.CreatedBy)
	if err != nil {
		return err
	}

	if approverGroup == nil {
		return model.ErrNoApproverGroup
	}

	err = s.repository.UpdateStatus(ctx, id, submittedBy, repoModel.ExperimentStatusDraft, repoModel.ExperimentStatusPendingReview, nil)
	if err != nil {
		return err
	}

	return nil
}
