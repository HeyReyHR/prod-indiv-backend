package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) ApproveExperiment(ctx context.Context, id, approverId string, comment *string) (model.ExperimentStatus, int, int, error) {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return "", 0, 0, err
	}

	if exp.Status != model.ExperimentStatusPendingReview {
		return "", 0, 0, model.ErrExperimentNotPendingReview
	}

	group, err := s.validateApproverGroup(ctx, exp.CreatedBy, approverId)
	if err != nil {
		return "", 0, 0, err
	}

	reviews, err := s.repository.GetReviews(ctx, exp.Id, exp.Version)
	if err != nil {
		return "", 0, 0, err
	}

	reviewCnt := 0
	for _, review := range reviews {
		if review.ReviewerId == approverId && review.Status == model.ReviewStatusApproved {
			return "", 0, 0, model.ErrAlreadyApproved
		}
		if review.Status == model.ReviewStatusApproved {
			reviewCnt++
		}
	}

	err = s.repository.CreateReview(ctx, exp.Id, exp.Version, approverId, repoModel.ReviewStatusApproved, comment)
	if err != nil {
		return "", 0, 0, err
	}
	reviewCnt += 1
	if reviewCnt >= group.ApprovalThreshold {
		reason := "Overcame threshold"
		err = s.repository.UpdateStatus(ctx, id, approverId, repoModel.ExperimentStatusDraft, repoModel.ExperimentStatusApproved, &reason)
		if err != nil {
			return "", 0, 0, err
		}
		return model.ExperimentStatusApproved, reviewCnt, 0, nil
	}

	return model.ExperimentStatusPendingReview, reviewCnt, group.ApprovalThreshold - reviewCnt, nil
}
