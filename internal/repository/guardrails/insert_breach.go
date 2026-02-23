package guardrails

import (
	"context"

	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) InsertBreach(ctx context.Context, breach *model.GuardrailBreach) error {
	return r.db.Exec(ctx, `
		INSERT INTO guardrail_breaches
			(breach_id, experiment_id, guardrail_id, dsl_expression, involved_metrics,
			 window_minutes, action, actual_values, triggered_at, received_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		breach.BreachId,
		breach.ExperimentId,
		breach.GuardrailId,
		breach.DslExpression,
		breach.InvolvedMetrics,
		breach.WindowMinutes,
		breach.Action,
		breach.ActualValues,
		breach.TriggeredAt,
		breach.ReceivedAt,
	)
}
