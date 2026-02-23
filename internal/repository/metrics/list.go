package metrics

import (
	"context"
	"fmt"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) List(ctx context.Context, page, limit int, status *model.MetricStatus, metricType *model.MetricType, eventName *string) ([]*serviceModel.Metric, error) {
	offset := (page - 1) * limit

	query := `
        SELECT 
            m.id, m.key, m.name, m.description, m.metric_type, m.event_name, m.property_id, m.value_field, m.direction, m.status, m.created_at, m.updated_at,
            p.id, p.event_id, p.name, p.type, p.created_at
        FROM metrics m
        JOIN event_properties p ON m.property_id = p.id
        WHERE 1=1
    `

	args := []interface{}{}
	argCounter := 1

	if status != nil {
		query += fmt.Sprintf(" AND m.status = $%d", argCounter)
		args = append(args, *status)
		argCounter++
	}
	if metricType != nil {
		query += fmt.Sprintf(" AND m.metric_type = $%d", argCounter)
		args = append(args, *metricType)
		argCounter++
	}
	if eventName != nil {
		query += fmt.Sprintf(" AND m.event_name = $%d", argCounter)
		args = append(args, *eventName)
		argCounter++
	}

	query += fmt.Sprintf(" ORDER BY m.created_at DESC LIMIT $%d OFFSET $%d", argCounter, argCounter+1)
	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []*serviceModel.Metric
	for rows.Next() {
		var m model.Metric
		var p model.EventProperty

		err = rows.Scan(
			&m.Id, &m.Key, &m.Name, &m.Description, &m.MetricType, &m.EventName, &m.PropertyId, &m.ValueField, &m.Direction, &m.Status, &m.CreatedAt, &m.UpdatedAt,
			&p.Id, &p.EventId, &p.Name, &p.Type, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		metrics = append(metrics, convert.RepoToServiceMetric(m, p))
	}

	return metrics, nil
}
