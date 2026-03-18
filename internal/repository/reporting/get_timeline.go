package reporting

import (
	"context"
	"fmt"
	"time"

	"github.com/HeyReyHR/app/internal/repository/model"
)

// GetTimeline returns time-bucketed metric values per variant.
// granularity must be one of: "hour", "day", "week".
func (r *repository) GetTimeline(
	ctx context.Context,
	experimentId string,
	eventName string,
	valueField string,
	metricType model.MetricType,
	requiresExposure bool,
	granularity string,
	start, end time.Time,
) ([]*model.TimelineRow, error) {
	bucketFn, err := bucketFunction(granularity)
	if err != nil {
		return nil, err
	}

	agg, err := aggregationExpr(metricType, valueField)
	if err != nil {
		return nil, err
	}

	isRatioMetric := metricType == model.MetricTypeConversionRate || metricType == model.MetricTypeErrorRate

	var query string
	var args []any

	switch {
	case requiresExposure && isRatioMetric:
		// Ratio metric with exposure attribution: denominator = total exposed subjects
		// per variant (constant across buckets), numerator = converters per bucket.
		query = fmt.Sprintf(`
			SELECT
				%s(e.occurred_at)                      AS bucket,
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
				FROM exposure_events FINAL
				WHERE experiment_id = ?
				GROUP BY variant_id
			) ve ON e.variant_id = ve.variant_id
			WHERE e.experiment_id = ?
			  AND e.event_name    = ?
			  AND e.occurred_at  >= ?
			  AND e.occurred_at   < ?
			GROUP BY bucket, e.variant_id
			ORDER BY bucket, e.variant_id
		`, bucketFn)
		args = []any{experimentId, experimentId, experimentId, eventName, start, end}

	case requiresExposure:
		query = fmt.Sprintf(`
			SELECT
				%s(e.occurred_at)           AS bucket,
				e.variant_id,
				%s                          AS value,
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
			GROUP BY bucket, e.variant_id
			ORDER BY bucket, e.variant_id
		`, bucketFn, agg)
		args = []any{experimentId, experimentId, eventName, start, end}

	case isRatioMetric:
		// Ratio metric without exposure: denominator = all subjects per variant.
		query = fmt.Sprintf(`
			SELECT
				%s(e.occurred_at)                      AS bucket,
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
			GROUP BY bucket, e.variant_id
			ORDER BY bucket, e.variant_id
		`, bucketFn)
		args = []any{experimentId, experimentId, eventName, start, end}

	default:
		query = fmt.Sprintf(`
			SELECT
				%s(occurred_at)            AS bucket,
				variant_id,
				%s                         AS value,
				countDistinct(subject_id)  AS sample_size
			FROM events
			WHERE experiment_id = ?
			  AND event_name    = ?
			  AND occurred_at  >= ?
			  AND occurred_at   < ?
			GROUP BY bucket, variant_id
			ORDER BY bucket, variant_id
		`, bucketFn, agg)
		args = []any{experimentId, eventName, start, end}
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var result []*model.TimelineRow
	for rows.Next() {
		row := &model.TimelineRow{}
		if err := rows.Scan(&row.Bucket, &row.VariantId, &row.Value, &row.SampleSize); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func bucketFunction(granularity string) (string, error) {
	switch granularity {
	case "hour":
		return "toStartOfHour", nil
	case "day":
		return "toStartOfDay", nil
	case "week":
		return "toStartOfWeek", nil
	default:
		return "", fmt.Errorf("unsupported granularity: %s", granularity)
	}
}
