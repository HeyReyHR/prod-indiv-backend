package reporting

import (
	"context"
	"time"

	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetVariantsSummary(ctx context.Context, experimentId string, start, end time.Time) ([]*model.VariantSummaryRow, error) {
	query := `
		SELECT
			variant_id,
			countDistinct(subject_id) AS subjects_exposed,
			count()                   AS exposures_count
		FROM events
		WHERE experiment_id = ?
		  AND category      = 'exposure'
		  AND occurred_at  >= ?
		  AND occurred_at   < ?
		GROUP BY variant_id
	`

	rows, err := r.db.Query(ctx, query, experimentId, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var result []*model.VariantSummaryRow
	for rows.Next() {
		row := &model.VariantSummaryRow{}
		if err := rows.Scan(&row.VariantId, &row.SubjectsExposed, &row.ExposuresCount); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}
