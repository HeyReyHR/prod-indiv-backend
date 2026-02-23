package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Create(ctx context.Context, id, username, passwordHash string, role repoModel.Role) error {
	_, err := r.db.Exec(ctx, "INSERT INTO users (id, username, password_hash, role) VALUES ($1, $2, $3, $4)", id, username, passwordHash, role)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrUserAlreadyExists
		}
		return err
	}

	return nil
}
