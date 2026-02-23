package user

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoConvert "github.com/HeyReyHR/app/internal/repository/convert"
)

func (s *service) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	user, err := s.repository.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}

	return repoConvert.RepoToServiceUser(user), nil
}
