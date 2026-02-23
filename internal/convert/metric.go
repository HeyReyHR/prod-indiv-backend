package convert

import (
	"github.com/google/uuid"

	lottyV1 "github.com/HeyReyHR/app/api/lotty/v1/gen"
	"github.com/HeyReyHR/app/internal/model"
)

func ServiceToApiMetric(m *model.Metric) lottyV1.Metric {
	out := lottyV1.Metric{
		ID:         uuid.MustParse(m.Id),
		Key:        m.Key,
		Name:       m.Name,
		MetricType: lottyV1.MetricType(m.MetricType),
		EventName:  m.EventName,
		Direction:  lottyV1.MetricDirection(m.Direction),
		Status:     lottyV1.MetricStatus(m.Status),
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
	if m.Description != nil {
		out.Description = lottyV1.NewOptNilString(*m.Description)
	}
	if m.ValueField != "" {
		out.ValueField = lottyV1.NewOptString(m.ValueField)
	}
	return out
}

func ServiceToApiMetricList(metrics []*model.Metric) []lottyV1.Metric {
	out := make([]lottyV1.Metric, 0, len(metrics))
	for _, m := range metrics {
		out = append(out, ServiceToApiMetric(m))
	}
	return out
}
