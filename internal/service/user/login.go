package user

import (
	"context"
	"errors"
	"time"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) Login(ctx context.Context, username, password string) (string, error) {
	user, err := s.repository.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return "", model.ErrInvalidCredentials
		}
		return "", err
	}

	if !CheckPasswordHash(password, user.PasswordHash) {
		return "", model.ErrInvalidCredentials
	}

	token, err := GenerateAccessToken(user.Id, model.Role(user.Role), 1*time.Hour)
	if err != nil {
		return "", err
	}

	return token, nil
}
