package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetApproverGroup(ctx context.Context, experimenterId string) (*repoModel.ApproverGroup, error) {
	query := `
        SELECT id, experimenter_id, approvers, approval_threshold, created_at, updated_at
        FROM approver_groups
        WHERE experimenter_id = $1
    `

	var group repoModel.ApproverGroup

	err := r.db.QueryRow(ctx, query, experimenterId).Scan(
		&group.Id,
		&group.ExperimenterId,
		&group.Approvers,
		&group.ApprovalThreshold,
		&group.CreatedAt,
		&group.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &group, nil
}
