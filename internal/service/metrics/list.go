package metrics

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) List(
	ctx context.Context,
	page int,
	limit int,
	status *model.MetricStatus,
	metricType *model.MetricType,
	eventName *string,
) ([]*model.Metric, int, error) {
	var repoStatus *repoModel.MetricStatus
	if status != nil {
		st := repoModel.MetricStatus(*status)
		repoStatus = &st
	}

	var repoType *repoModel.MetricType
	if metricType != nil {
		t := repoModel.MetricType(*metricType)
		repoType = &t
	}

	metrics, err := s.repository.List(ctx, page, limit, repoStatus, repoType, eventName)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repository.Count(ctx, repoStatus, repoType, eventName)
	if err != nil {
		return nil, 0, err
	}

	return metrics, totalCount, nil
}
