package metrics

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
)

func (s *service) ArchiveMetric(ctx context.Context, key string) error {
	metric, err := s.repository.GetByKey(ctx, key)
	if err != nil {
		return err
	}
	if metric.Status == model.MetricStatusArchived {
		return model.ErrMetricArchived
	}

	return s.repository.ArchiveByKey(ctx, key)
}
