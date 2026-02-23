package metrics

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) Create(ctx context.Context, key, name string,
	description *string, metricType model.MetricType, eventName, propertyId string,
	valueField string, direction model.MetricDirection,
) (string, error) {
	var metricId string
	err := r.db.QueryRow(ctx, `INSERT INTO metrics 
    (key, name, description, metric_type, event_name, property_id, value_field, direction)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`, key, name, description, metricType, eventName,
		propertyId, valueField, direction).Scan(&metricId)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", serviceModel.ErrMetricAlreadyExists
		}
		return "", err
	}

	return metricId, nil
}
