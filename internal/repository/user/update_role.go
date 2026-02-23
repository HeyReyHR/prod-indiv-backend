package user

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) UpdateRole(ctx context.Context, id string, role repoModel.Role) error {
	result, err := r.db.Exec(ctx, "UPDATE users SET role = $2 WHERE id = $1",
		id,
		role,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return model.ErrUserNotFound
	}

	return nil
}
