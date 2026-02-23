package reporting

import (
	"context"
	"math"
	"time"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

var reportableStatuses = map[model.ExperimentStatus]struct{}{
	model.ExperimentStatusActive:    {},
	model.ExperimentStatusPaused:    {},
	model.ExperimentStatusStopped:   {},
	model.ExperimentStatusConcluded: {},
}

func (s *service) GetReport(ctx context.Context, experimentId string, start, end *time.Time) (*model.ExperimentReport, error) {
	experiment, err := s.experimentsRepo.GetExperiment(ctx, experimentId)
	if err != nil {
		return nil, err
	}

	if _, ok := reportableStatuses[experiment.Status]; !ok {
		return nil, model.ErrReportUnavailable
	}

	window := resolveWindow(experiment, start, end)

	variantRows, err := s.reportingRepo.GetVariantsSummary(ctx, experimentId, window.start, window.end)
	if err != nil {
		return nil, err
	}

	variantMeta := buildVariantMeta(experiment.Variants)
	controlId := findControlId(experiment.Variants)

	summary := make([]*model.VariantSummary, 0, len(variantRows))
	for _, row := range variantRows {
		meta := variantMeta[row.VariantId]
		summary = append(summary, &model.VariantSummary{
			VariantId:       row.VariantId,
			VariantName:     meta.name,
			IsControl:       meta.isControl,
			SubjectsExposed: int(row.SubjectsExposed), //nolint:gosec
			ExposuresCount:  int(row.ExposuresCount),  //nolint:gosec
		})
	}

	var primaryMetrics []*model.MetricResult
	var secondaryMetrics []*model.MetricResult

	for _, em := range experiment.Metrics {
		result, err := s.computeMetricResult(ctx, experimentId, em.MetricKey, controlId, window)
		if err != nil {
			return nil, err
		}
		if em.Role == model.ExperimentMetricRolePrimary {
			primaryMetrics = append(primaryMetrics, result)
		} else {
			secondaryMetrics = append(secondaryMetrics, result)
		}
	}

	return &model.ExperimentReport{
		ExperimentId:      experiment.Id,
		ExperimentName:    experiment.Name,
		Status:            experiment.Status,
		ReportPeriodStart: window.start,
		ReportPeriodEnd:   window.end,
		VariantsSummary:   summary,
		PrimaryMetrics:    primaryMetrics,
		SecondaryMetrics:  secondaryMetrics,
	}, nil
}

func (s *service) computeMetricResult(
	ctx context.Context,
	experimentId, metricKey, controlId string,
	w reportWindow,
) (*model.MetricResult, error) {
	metric, err := s.metricsRepo.GetByKey(ctx, metricKey)
	if err != nil {
		return nil, err
	}

	libItem, err := s.eventLibRepo.GetByName(ctx, metric.EventName)
	if err != nil {
		return nil, err
	}

	rows, err := s.reportingRepo.GetMetricResults(
		ctx,
		experimentId,
		metric.EventName,
		metric.ValueField,
		repoModel.MetricType(metric.MetricType),
		libItem.RequiresExposure,
		w.start, w.end,
	)
	if err != nil {
		return nil, err
	}

	controlValue := 0.0
	for _, row := range rows {
		if row.VariantId == controlId {
			controlValue = finalValue(metric.MetricType, row)
			break
		}
	}

	results := make([]*model.MetricVariantResult, 0, len(rows))
	for _, row := range rows {
		val := finalValue(metric.MetricType, row)
		lift := 0.0
		if controlValue != 0 {
			lift = (val - controlValue) / controlValue
		}
		results = append(results, &model.MetricVariantResult{
			VariantId:     row.VariantId,
			Value:         val,
			SampleSize:    int(row.SampleSize), //nolint:gosec
			LiftVsControl: lift,
			IsSignificant: isSignificant(int(row.SampleSize), lift), //nolint:gosec
		})
	}

	return &model.MetricResult{
		MetricKey:  metric.Key,
		MetricName: metric.Name,
		MetricType: metric.MetricType,
		Results:    results,
	}, nil
}

// finalValue converts the raw CH value to the final metric value.
// For ratio metrics the raw value is the numerator (distinct subjects);
// we divide by sample_size to get the rate.
func finalValue(mt model.MetricType, row *repoModel.MetricVariantRow) float64 {
	return applyRate(mt, row.Value, row.SampleSize)
}

// applyRate applies ratio division for conversion_rate / error_rate.
// Used by both report and timeline computations.
func applyRate(mt model.MetricType, value float64, sampleSize uint64) float64 {
	if sampleSize == 0 {
		return 0
	}
	switch mt {
	case model.MetricTypeConversionRate, model.MetricTypeErrorRate:
		return value / float64(sampleSize)
	default:
		return value
	}
}

// isSignificant applies a simple heuristic: sample >= 100 and |lift| >= 5%.
func isSignificant(sampleSize int, lift float64) bool {
	return sampleSize >= 100 && math.Abs(lift) >= 0.05
}

type reportMeta struct {
	name      string
	isControl bool
}

func buildVariantMeta(variants []*model.ExperimentVariant) map[string]reportMeta {
	m := make(map[string]reportMeta, len(variants))
	for _, v := range variants {
		m[v.VariantId] = reportMeta{name: v.Name, isControl: v.IsControl}
	}
	return m
}

func findControlId(variants []*model.ExperimentVariant) string {
	for _, v := range variants {
		if v.IsControl {
			return v.VariantId
		}
	}
	return ""
}

type reportWindow struct {
	start time.Time
	end   time.Time
}

func resolveWindow(exp *model.Experiment, start, end *time.Time) reportWindow {
	w := reportWindow{
		start: exp.CreatedAt,
		end:   time.Now().UTC(),
	}
	if exp.EndDate != nil {
		w.end = *exp.EndDate
	}
	if start != nil {
		w.start = *start
	}
	if end != nil {
		w.end = *end
	}
	return w
}
