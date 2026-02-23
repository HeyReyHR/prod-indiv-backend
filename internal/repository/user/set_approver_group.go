package user

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) SetApproverGroup(ctx context.Context, id, experimenterId string, approverIds []string, threshold int) (*repoModel.ApproverGroup, error) {
	query := `
        INSERT INTO approver_groups (id, experimenter_id, approvers, approval_threshold, created_at, updated_at)
        VALUES ($1, $2, $3, $4, NOW(), NOW())
        ON CONFLICT (experimenter_id) 
        DO UPDATE SET
            approvers = EXCLUDED.approvers,
            approval_threshold = EXCLUDED.approval_threshold,
            updated_at = NOW()
        RETURNING id, experimenter_id, approvers, approval_threshold, created_at, updated_at
    `

	var group repoModel.ApproverGroup
	err := r.db.QueryRow(ctx, query, id, experimenterId, approverIds, threshold).Scan(
		&group.Id,
		&group.ExperimenterId,
		&group.Approvers,
		&group.ApprovalThreshold,
		&group.CreatedAt,
		&group.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &group, nil
}
