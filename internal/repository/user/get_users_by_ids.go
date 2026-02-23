package user

import (
	"context"
	"fmt"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetUsersByIds(ctx context.Context, approverIDs []string) ([]*repoModel.User, error) {
	if len(approverIDs) == 0 {
		return nil, fmt.Errorf("approver IDs list is empty")
	}

	query := `
        SELECT id, username, role, created_at, updated_at
        FROM users
        WHERE id = ANY($1)
    `

	rows, err := r.db.Query(ctx, query, approverIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	approvers := make([]*repoModel.User, 0, len(approverIDs))
	for rows.Next() {
		var user repoModel.User
		if err = rows.Scan(&user.Id, &user.Username, &user.Role, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, err
		}
		approvers = append(approvers, &user)
	}

	return approvers, nil
}
