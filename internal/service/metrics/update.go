package metrics

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) UpdateMetric(ctx context.Context, key string, description *string, direction *model.MetricDirection) (*model.Metric, error) {
	metric, err := s.repository.GetByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	if metric.Status == model.MetricStatusArchived {
		return nil, model.ErrMetricArchived
	}

	var repoDirection *repoModel.MetricDirection
	if direction != nil {
		d := repoModel.MetricDirection(*direction)
		repoDirection = &d
	}

	if err = s.repository.Update(ctx, key, description, repoDirection); err != nil {
		return nil, err
	}

	return s.repository.GetByKey(ctx, key)
}
