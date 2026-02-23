package user

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
)

func (s *service) GetUsers(ctx context.Context, page, size int) ([]*model.User, int64, error) {
	users, err := s.repository.GetUsers(ctx, page, size)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repository.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}

	serviceUsers := make([]*model.User, 0, len(users))
	for _, user := range users {
		serviceUsers = append(serviceUsers, repoConvert.RepoToServiceUser(user))
	}

	return serviceUsers, total, nil
}
