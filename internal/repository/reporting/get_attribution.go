package reporting

import (
	"context"

	"github.com/HeyReyHR/app/internal/repository/model"
)

// GetAttribution returns aggregate attribution stats for the experiment:
// how many distinct decision_ids have at least one attributed event vs none.
func (r *repository) GetAttribution(ctx context.Context, experimentId string) (*model.AttributionRow, error) {
	// Single LEFT JOIN replaces two identical subqueries on exposure_events.
	query := `
		SELECT
			countDistinct(e.decision_id)                                             AS total_decisions,
			countDistinctIf(e.decision_id, exp.decision_id != '')                    AS with_attribution,
			countDistinctIf(e.decision_id, exp.decision_id  = '')                    AS without_attribution
		FROM events e
		LEFT JOIN (
			SELECT DISTINCT decision_id
			FROM exposure_events
			WHERE experiment_id = ?
		) exp ON e.decision_id = exp.decision_id
		WHERE e.experiment_id = ?
		  AND e.decision_id  != ''
	`

	row := r.db.QueryRow(ctx, query, experimentId, experimentId)

	result := &model.AttributionRow{}
	if err := row.Scan(&result.TotalDecisions, &result.DecisionsWithAttribution, &result.DecisionsWithoutAttribution); err != nil {
		return nil, err
	}
	return result, nil
}
