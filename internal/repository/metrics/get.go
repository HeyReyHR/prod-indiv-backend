package metrics

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Get(ctx context.Context, id string) (*serviceModel.Metric, error) {
	var metric model.Metric
	err := r.db.QueryRow(ctx, `SELECT
    id, key, name, description, metric_type, event_name, property_id, value_field, direction, 
    status, created_at, updated_at FROM metrics WHERE id = $1`, id).Scan(&metric.Id, &metric.Key, &metric.Name, &metric.Description,
		&metric.MetricType, &metric.EventName, &metric.PropertyId, &metric.ValueField, &metric.Direction,
		&metric.Status, &metric.CreatedAt, &metric.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, serviceModel.ErrMetricNotFound
		}
		return nil, err
	}

	var prop model.EventProperty
	err = r.db.QueryRow(ctx, `
		SELECT id, event_id, name, type, created_at
        FROM event_properties
        WHERE id = $1
    `, metric.PropertyId).Scan(&prop.Id, &prop.EventId, &prop.Name, &prop.Type, &prop.CreatedAt)
	if err != nil {
		return nil, err
	}

	return convert.RepoToServiceMetric(metric, prop), nil
}
