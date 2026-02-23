package reporting

import (
	"context"
	"fmt"
	"time"

	model "github.com/HeyReyHR/app/internal/repository/model"
)

// GetMetricResults computes the metric value per variant for the given window.
// When requiresExposure is true an INNER JOIN with exposure_events is performed
// so that only attributed events are counted.
func (r *repository) GetMetricResults(
	ctx context.Context,
	experimentId string,
	eventName string,
	valueField string,
	metricType model.MetricType,
	requiresExposure bool,
	start, end time.Time,
) ([]*model.MetricVariantRow, error) {
	agg, err := aggregationExpr(metricType, valueField)
	if err != nil {
		return nil, err
	}

	// For ratio metrics (conversion_rate, error_rate) the denominator must be
	// the number of EXPOSED subjects per variant, not the subjects who had events.
	// We join an extra subquery from exposure_events for the per-variant count.
	isRatioMetric := metricType == model.MetricTypeConversionRate || metricType == model.MetricTypeErrorRate

	// requiresExposure=true  + ratio  → exposed subjects as denominator (Query 1)
	// requiresExposure=true  + other  → attribution JOIN, event subjects as denominator (Query 2)
	// requiresExposure=false + ratio  → all subjects per variant as denominator (Query 4)
	// requiresExposure=false + other  → simple aggregation (Query 3)
	useExposedDenominator := requiresExposure && isRatioMetric
	useAllSubjectsDenominator := !requiresExposure && isRatioMetric

	var query string
	var args []any

	if useExposedDenominator { //nolint:gocritic
		// Both conversion_rate and error_rate count distinct subjects as numerator.
		// Use e.subject_id explicitly to avoid ambiguity with the exp subquery.
		// Three placeholders for experimentId: exp subquery, ve subquery, WHERE clause.
		query = `
			SELECT
				e.variant_id,
				toFloat64(countDistinct(e.subject_id)) AS value,
				any(ve.n)                              AS sample_size
			FROM events e
			INNER JOIN (
				SELECT subject_id, decision_id, minMerge(first_exposure_at) AS first_exp
				FROM exposure_events
				WHERE experiment_id = ?
				GROUP BY subject_id, decision_id
			) exp
			  ON  e.subject_id  = exp.subject_id
			  AND e.decision_id = exp.decision_id
			  AND e.occurred_at >= exp.first_exp
			JOIN (
				SELECT variant_id, toUInt64(countDistinct(subject_id)) AS n
				FROM exposure_events
				WHERE experiment_id = ?
				GROUP BY variant_id
			) ve ON e.variant_id = ve.variant_id
			WHERE e.experiment_id = ?
			  AND e.event_name    = ?
			  AND e.occurred_at  >= ?
			  AND e.occurred_at   < ?
			GROUP BY e.variant_id
		`
		args = []any{experimentId, experimentId, experimentId, eventName, start, end}
	} else if requiresExposure {
		query = fmt.Sprintf(`
			SELECT
				e.variant_id,
				%s AS value,
				countDistinct(e.subject_id) AS sample_size
			FROM events e
			INNER JOIN (
				SELECT subject_id, decision_id, minMerge(first_exposure_at) AS first_exp
				FROM exposure_events
				WHERE experiment_id = ?
				GROUP BY subject_id, decision_id
			) exp
			  ON  e.subject_id  = exp.subject_id
			  AND e.decision_id = exp.decision_id
			  AND e.occurred_at >= exp.first_exp
			WHERE e.experiment_id = ?
			  AND e.event_name    = ?
			  AND e.occurred_at  >= ?
			  AND e.occurred_at   < ?
			GROUP BY e.variant_id
		`, agg)
		args = []any{experimentId, experimentId, eventName, start, end}
	} else if useAllSubjectsDenominator {
		// For ratio metrics without requires_exposure the denominator must be
		// all distinct subjects per variant (not just those who had the metric event).
		// Otherwise value == sample_size and the rate is always 1.0.
		query = `
			SELECT
				e.variant_id,
				toFloat64(countDistinct(e.subject_id)) AS value,
				any(vs.n)                              AS sample_size
			FROM events e
			JOIN (
				SELECT variant_id, toUInt64(countDistinct(subject_id)) AS n
				FROM events
				WHERE experiment_id = ?
				GROUP BY variant_id
			) vs ON e.variant_id = vs.variant_id
			WHERE e.experiment_id = ?
			  AND e.event_name    = ?
			  AND e.occurred_at  >= ?
			  AND e.occurred_at   < ?
			GROUP BY e.variant_id
		`
		args = []any{experimentId, experimentId, eventName, start, end}
	} else {
		query = fmt.Sprintf(`
			SELECT
				variant_id,
				%s AS value,
				countDistinct(subject_id) AS sample_size
			FROM events
			WHERE experiment_id = ?
			  AND event_name    = ?
			  AND occurred_at  >= ?
			  AND occurred_at   < ?
			GROUP BY variant_id
		`, agg)
		args = []any{experimentId, eventName, start, end}
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var result []*model.MetricVariantRow
	for rows.Next() {
		row := &model.MetricVariantRow{}
		if err := rows.Scan(&row.VariantId, &row.Value, &row.SampleSize); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// aggregationExpr returns the ClickHouse aggregation expression for the given
// metric type. valueField is the key inside the properties map used for numeric
// aggregations (avg, sum, p95).
func aggregationExpr(mt model.MetricType, valueField string) (string, error) {
	switch mt {
	case model.MetricTypeConversionRate:
		// ratio of distinct converting subjects to distinct exposed subjects;
		// the caller handles the denominator (sample_size).
		return "toFloat64(countDistinct(subject_id))", nil
	case model.MetricTypeCount:
		return "toFloat64(count())", nil
	case model.MetricTypeAvgValue:
		return fmt.Sprintf("avg(toFloat64OrZero(properties['%s']))", valueField), nil
	case model.MetricTypeSumValue:
		return fmt.Sprintf("sum(toFloat64OrZero(properties['%s']))", valueField), nil
	case model.MetricTypeErrorRate:
		// error_rate = distinct subjects with error events / exposed subjects;
		// numerator here, denominator (exposed) handled via useExposedDenominator.
		return "toFloat64(countDistinct(subject_id))", nil
	case model.MetricTypeP95Value:
		return fmt.Sprintf("quantile(0.95)(toFloat64OrZero(properties['%s']))", valueField), nil
	default:
		return "", fmt.Errorf("unsupported metric type: %s", mt)
	}
}
