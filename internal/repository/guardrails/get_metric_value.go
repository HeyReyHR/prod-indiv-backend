package guardrails

import (
	"context"
	"fmt"

	"github.com/HeyReyHR/app/internal/repository/model"
)

// GetMetricValue computes a single aggregated metric value across all variants
// of an experiment within a sliding window of windowMinutes.
// Returns (value, sampleSize, error). If sampleSize == 0 there is not enough
// data; the caller is responsible for checking the minimum threshold.
func (r *repository) GetMetricValue(
	ctx context.Context,
	experimentId string,
	eventName string,
	valueField string,
	metricType model.MetricType,
	windowMinutes int,
) (float64, uint64, error) {
	switch metricType {
	case model.MetricTypeConversionRate, model.MetricTypeErrorRate:
		return r.getRateMetricValue(ctx, experimentId, eventName, windowMinutes)
	default:
		return r.getSimpleMetricValue(ctx, experimentId, eventName, valueField, metricType, windowMinutes)
	}
}

func (r *repository) getSimpleMetricValue(
	ctx context.Context,
	experimentId string,
	eventName string,
	valueField string,
	metricType model.MetricType,
	windowMinutes int,
) (float64, uint64, error) {
	agg, err := simpleAggExpr(metricType, valueField)
	if err != nil {
		return 0, 0, err
	}

	query := fmt.Sprintf(`
		SELECT %s AS value, toUInt64(count()) AS sample_size
		FROM events
		WHERE experiment_id = ?
		  AND event_name    = ?
		  AND occurred_at  >= now() - toIntervalMinute(?)
	`, agg)

	var value float64
	var sampleSize uint64

	row := r.db.QueryRow(ctx, query, experimentId, eventName, windowMinutes)
	if err := row.Scan(&value, &sampleSize); err != nil {
		return 0, 0, err
	}

	return value, sampleSize, nil
}

// getRateMetricValue computes conversion_rate or error_rate:
//
//	numerator   = countDistinct(subjects with the target event_name)
//	denominator = countDistinct(subjects with category='exposure')
//
// within the sliding window.
func (r *repository) getRateMetricValue(
	ctx context.Context,
	experimentId string,
	eventName string,
	windowMinutes int,
) (float64, uint64, error) {
	row := r.db.QueryRow(ctx, `
		SELECT
			toFloat64(countDistinctIf(subject_id, event_name = ?)) AS numerator,
			toFloat64(countDistinctIf(subject_id, category   = 'exposure')) AS denominator,
			toUInt64(countIf(event_name = ?)) AS sample_size
		FROM events
		WHERE experiment_id = ?
		  AND occurred_at  >= now() - toIntervalMinute(?)
	`, eventName, eventName, experimentId, windowMinutes)

	var numerator, denominator float64
	var sampleSize uint64

	if err := row.Scan(&numerator, &denominator, &sampleSize); err != nil {
		return 0, 0, err
	}

	if denominator == 0 {
		return 0, sampleSize, nil
	}

	return numerator / denominator, sampleSize, nil
}

func simpleAggExpr(mt model.MetricType, valueField string) (string, error) {
	switch mt {
	case model.MetricTypeCount:
		return "toFloat64(count())", nil
	case model.MetricTypeAvgValue:
		return fmt.Sprintf("avg(toFloat64OrZero(properties['%s']))", valueField), nil
	case model.MetricTypeSumValue:
		return fmt.Sprintf("sum(toFloat64OrZero(properties['%s']))", valueField), nil
	case model.MetricTypeP95Value:
		return fmt.Sprintf("quantile(0.95)(toFloat64OrZero(properties['%s']))", valueField), nil
	default:
		return "", fmt.Errorf("unsupported metric type: %s", mt)
	}
}
