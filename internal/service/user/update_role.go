package user

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) UpdateRole(ctx context.Context, id string, role model.Role) (*model.User, error) {
	user, err := s.repository.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}

	err = s.repository.UpdateRole(ctx, id, repoModel.Role(role))
	if err != nil {
		return nil, err
	}
	updatedUser := model.User{
		Id:        user.Id,
		Username:  user.Username,
		Role:      role,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return &updatedUser, nil
}
