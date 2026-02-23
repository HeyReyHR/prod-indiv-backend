package experiments

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) UpdateStatus(ctx context.Context, id, changedBy string, prev, new repoModel.ExperimentStatus, reason *string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	_, err = tx.Exec(ctx, `UPDATE experiments SET status = $1 WHERE id = $2`, new, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO experiments_status_history (
			experiment_id,
			from_status,
			to_status,
			changed_by,
			reason
		) VALUES ($1, $2, $3, $4, $5)
	`,
		id,
		prev,
		new,
		changedBy,
		reason,
	)
	if err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}
