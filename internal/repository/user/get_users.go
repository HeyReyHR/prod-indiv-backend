package user

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetUsers(ctx context.Context, page, size int) ([]*repoModel.User, error) {
	offset := (page - 1) * size

	rows, err := r.db.Query(ctx, "SELECT id, username, password_hash, role, created_at, updated_at FROM users LIMIT $1 OFFSET $2", size, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]*repoModel.User, 0)
	for rows.Next() {
		var user repoModel.User
		err = rows.Scan(
			&user.Id,
			&user.Username,
			&user.PasswordHash,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
