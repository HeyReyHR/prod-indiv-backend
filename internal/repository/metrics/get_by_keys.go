package metrics

import (
	"context"

	serviceModel "github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetByKeys(ctx context.Context, keys []string) (map[string]*serviceModel.Metric, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	rows, err := r.db.Query(ctx, `
		SELECT key, event_name, metric_type, value_field
		FROM metrics
		WHERE key = ANY($1)
	`, keys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]*serviceModel.Metric, len(keys))
	for rows.Next() {
		var m model.Metric
		if err := rows.Scan(&m.Key, &m.EventName, &m.MetricType, &m.ValueField); err != nil {
			return nil, err
		}
		result[m.Key] = &serviceModel.Metric{
			Key:        m.Key,
			EventName:  m.EventName,
			MetricType: serviceModel.MetricType(m.MetricType),
			ValueField: m.ValueField,
		}
	}

	return result, nil
}
