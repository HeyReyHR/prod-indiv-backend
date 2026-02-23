package experiments

import (
	"context"
	"time"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) StartExperiment(ctx context.Context, id, startedBy string) error {
	exp, err := s.repository.GetExperiment(ctx, id)
	if err != nil {
		return err
	}

	if exp.Status != model.ExperimentStatusApproved {
		return model.ErrExperimentNotApproved
	}

	foundId, err := s.repository.GetActiveOrPausedExperimentIdByFeatureFlag(ctx, exp.FeatureKey)
	if err == nil {
		return &model.OneActivePerFeatureError{
			AlreadyId: foundId,
		}
	}

	claims := model.ClaimsFromContext(ctx)
	if exp.CreatedBy != claims.Id && claims.Role != model.ADMIN {
		return model.ErrNotExperimentOwner
	}

	if exp.DurationDays == nil {
		return model.ErrDurationDaysIsNotSet
	}

	endDate := time.Now().AddDate(0, 0, *exp.DurationDays)
	err = s.repository.SetEndDate(ctx, id, endDate)
	if err != nil {
		return err
	}

	err = s.repository.UpdateStatus(ctx, id, startedBy, repoModel.ExperimentStatusApproved, repoModel.ExperimentStatusActive, nil)
	if err != nil {
		return err
	}

	return nil
}
