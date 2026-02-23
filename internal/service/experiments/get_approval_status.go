package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) GetApprovalStatus(ctx context.Context, id string) (*model.ApprovalStatusDetails, error) {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return nil, model.ErrExperimentNotFound
	}

	reviews, err := s.repository.GetReviews(ctx, exp.Id, exp.Version)
	if err != nil {
		return nil, err
	}

	approverGroup, err := s.userRepository.GetApproverGroup(ctx, exp.CreatedBy)
	if err != nil {
		return nil, err
	}

	approvalsCnt := 0
	for _, review := range reviews {
		if review.Status == model.ReviewStatusApproved {
			approvalsCnt++
		}
	}

	approvalsRemaining := approverGroup.ApprovalThreshold - approvalsCnt
	if approvalsRemaining < 0 {
		approvalsRemaining = 0
	}

	return &model.ApprovalStatusDetails{
		ExperimentId:       exp.Id,
		ExperimentVersion:  exp.Version,
		Status:             exp.Status,
		ApprovalThreshold:  approverGroup.ApprovalThreshold,
		ApprovalsCount:     approvalsCnt,
		ApprovalsRemaining: approvalsRemaining,
		Reviews:            reviews,
	}, nil
}
