package guardrails

import (
	"context"

	"github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetBreaches(ctx context.Context, experimentId *string, hours int) ([]*model.GuardrailBreach, error) {
	query := `
		SELECT breach_id, experiment_id, guardrail_id, dsl_expression, involved_metrics,
		       window_minutes, action, actual_values, triggered_at, received_at
		FROM guardrail_breaches
		WHERE triggered_at >= now() - toIntervalHour(?)
	`
	args := []any{hours}
	if experimentId != nil {
		query += " AND experiment_id = ?"
		args = append(args, *experimentId)
	}
	query += " ORDER BY triggered_at DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var breaches []*model.GuardrailBreach
	for rows.Next() {
		b := &model.GuardrailBreach{}
		var windowMinutes uint32
		if err := rows.Scan(
			&b.BreachId,
			&b.ExperimentId,
			&b.GuardrailId,
			&b.DslExpression,
			&b.InvolvedMetrics,
			&windowMinutes,
			&b.Action,
			&b.ActualValues,
			&b.TriggeredAt,
			&b.ReceivedAt,
		); err != nil {
			return nil, err
		}
		b.WindowMinutes = int(windowMinutes)
		breaches = append(breaches, b)
	}
	return breaches, rows.Err()
}

func (r *repository) GetLatestBreach(ctx context.Context, experimentId string) (*model.GuardrailBreach, error) {
	rows, err := r.db.Query(ctx, `
		SELECT breach_id, experiment_id, guardrail_id, dsl_expression, involved_metrics,
		       window_minutes, action, actual_values, triggered_at, received_at
		FROM guardrail_breaches
		WHERE experiment_id = ?
		ORDER BY triggered_at DESC
		LIMIT 1
	`, experimentId)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	if !rows.Next() {
		return nil, rows.Err()
	}

	b := &model.GuardrailBreach{}
	var windowMinutes uint32
	if err := rows.Scan(
		&b.BreachId,
		&b.ExperimentId,
		&b.GuardrailId,
		&b.DslExpression,
		&b.InvolvedMetrics,
		&windowMinutes,
		&b.Action,
		&b.ActualValues,
		&b.TriggeredAt,
		&b.ReceivedAt,
	); err != nil {
		return nil, err
	}
	b.WindowMinutes = int(windowMinutes)
	return b, rows.Err()
}
