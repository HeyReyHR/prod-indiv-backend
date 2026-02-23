package experiments

import (
	"context"
	"time"
)

func (r *repository) SetEndDate(ctx context.Context, id string, endDate time.Time) error {
	_, err := r.db.Exec(ctx, `UPDATE experiments SET end_date = $1 WHERE id = $2`, endDate, id)

	return err
}
