package user

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) CreateUser(ctx context.Context, username, password string, role model.Role) (*model.User, error) {
	id := uuid.NewString()

	passwordHash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Id:        uuid.New().String(),
		Username:  username,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = s.repository.Create(ctx, id, username, passwordHash, repoModel.Role(role))
	if err != nil {
		return nil, err
	}

	return user, nil
}
