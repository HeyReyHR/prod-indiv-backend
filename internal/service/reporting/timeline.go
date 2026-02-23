package reporting

import (
	"context"
	"time"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (s *service) GetTimeline(ctx context.Context, experimentId, metricKey, granularity string, start, end *time.Time) (*model.TimelineData, error) {
	experiment, err := s.experimentsRepo.GetExperiment(ctx, experimentId)
	if err != nil {
		return nil, err
	}

	if _, ok := reportableStatuses[experiment.Status]; !ok {
		return nil, model.ErrReportUnavailable
	}

	metric, err := s.metricsRepo.GetByKey(ctx, metricKey)
	if err != nil {
		return nil, err
	}

	libItem, err := s.eventLibRepo.GetByName(ctx, metric.EventName)
	if err != nil {
		return nil, err
	}

	window := resolveWindow(experiment, start, end)

	rows, err := s.reportingRepo.GetTimeline(
		ctx,
		experimentId,
		metric.EventName,
		metric.ValueField,
		repoModel.MetricType(metric.MetricType),
		libItem.RequiresExposure,
		granularity,
		window.start, window.end,
	)
	if err != nil {
		return nil, err
	}

	points := make([]*model.TimelineDataPoint, 0, len(rows))
	for _, row := range rows {
		points = append(points, &model.TimelineDataPoint{
			Timestamp:  row.Bucket,
			VariantId:  row.VariantId,
			Value:      applyRate(metric.MetricType, row.Value, row.SampleSize),
			SampleSize: int(row.SampleSize), //nolint:gosec
		})
	}

	return &model.TimelineData{
		MetricKey:    metricKey,
		ExperimentId: experimentId,
		Granularity:  granularity,
		DataPoints:   points,
	}, nil
}
