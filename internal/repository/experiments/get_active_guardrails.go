package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetActiveGuardrails(ctx context.Context) ([]string, []*model.ExperimentGuardrail, error) {
	rows, err := r.db.Query(ctx, `
		SELECT g.id, g.experiment_id, g.involved_metrics, g.dsl_expression, g.window_minutes, g.created_at
		FROM experiment_guardrails g
		INNER JOIN experiments e ON e.id = g.experiment_id
		WHERE e.status = 'active'
		ORDER BY g.experiment_id, g.created_at
	`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var repoGuardrails []*repoModel.ExperimentGuardrail
	seenIDs := make(map[string]struct{})
	var experimentIDs []string

	for rows.Next() {
		var g repoModel.ExperimentGuardrail
		if err := rows.Scan(
			&g.Id,
			&g.ExperimentId,
			&g.InvolvedMetrics,
			&g.DslExpression,
			&g.WindowMinutes,
			&g.CreatedAt,
		); err != nil {
			return nil, nil, err
		}

		if _, ok := seenIDs[g.ExperimentId]; !ok {
			seenIDs[g.ExperimentId] = struct{}{}
			experimentIDs = append(experimentIDs, g.ExperimentId)
		}

		repoGuardrails = append(repoGuardrails, &g)
	}

	return experimentIDs, convert.RepoToServiceExperimentGuardrails(repoGuardrails), nil
}
