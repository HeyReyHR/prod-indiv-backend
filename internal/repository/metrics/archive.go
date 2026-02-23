package metrics

import (
	"context"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Archive(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `UPDATE metrics SET status = $2 WHERE id = $1`, id, model.MetricStatusArchived)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return serviceModel.ErrMetricNotFound
	}

	return nil
}

func (r *repository) ArchiveByKey(ctx context.Context, key string) error {
	tag, err := r.db.Exec(ctx, `UPDATE metrics SET status = $2 WHERE key = $1`, key, model.MetricStatusArchived)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return serviceModel.ErrMetricNotFound
	}

	return nil
}
