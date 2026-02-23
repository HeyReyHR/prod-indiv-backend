package user

import (
	"context"

	"github.com/google/uuid"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) SetApproverGroup(ctx context.Context, experimenterId string, approverIds []string, threshold int) (*model.ApproverGroup, error) {
	if len(approverIds) < threshold {
		return nil, model.ErrThresholdExceedsApprovers
	}

	users, err := s.repository.GetUsersByIds(ctx, approverIds)
	if err != nil {
		return nil, err
	}

	validationErr := s.validateApprovers(approverIds, users)
	if validationErr != nil {
		return nil, validationErr
	}

	groupId := uuid.NewString()
	repoGroup, err := s.repository.SetApproverGroup(ctx, groupId, experimenterId, approverIds, threshold)
	if err != nil {
		return nil, err
	}

	return repoConvert.RepoToServiceGroup(repoGroup), nil
}

func (s *service) validateApprovers(requestedIds []string, users []*repoModel.User) error {
	foundIds := make(map[string]*repoModel.User)
	for _, user := range users {
		foundIds[user.Id] = user
	}

	var missingIds []string
	invalidRoleIds := make(map[string]string)

	for _, id := range requestedIds {
		user, ok := foundIds[id]
		if !ok {
			missingIds = append(missingIds, id)
		} else if user.Role != repoModel.APPROVER && user.Role != repoModel.ADMIN {
			invalidRoleIds[id] = string(user.Role)
		}
	}
	if len(missingIds) > 0 || len(invalidRoleIds) > 0 {
		return &model.ApproverValidationError{
			MissingIds:     missingIds,
			InvalidRoleIds: invalidRoleIds,
		}
	}

	return nil
}
