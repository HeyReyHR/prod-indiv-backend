package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetByUsername(ctx context.Context, username string) (*repoModel.User, error) {
	var user repoModel.User

	err := r.db.QueryRow(ctx, "SELECT id, username, password_hash, role, created_at, updated_at FROM users WHERE username = $1", username).Scan(&user.Id, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
