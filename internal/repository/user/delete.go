package user

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (r *repository) DeleteUser(ctx context.Context, id string) error {
	result, err := r.db.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return model.ErrUserNotFound
	}

	return nil
}
