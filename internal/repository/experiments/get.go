package experiments

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetExperiment(ctx context.Context, id string) (
	*model.Experiment,
	error,
) {
	exp, err := r.getExperiment(ctx, id)
	if err != nil {
		return nil, err
	}
	variants, err := r.getExperimentVariants(ctx, id)
	if err != nil {
		return nil, err
	}

	metrics, err := r.getMetrics(ctx, id)
	if err != nil {
		return nil, err
	}

	guardrails, err := r.getGuardrails(ctx, id)
	if err != nil {
		return nil, err
	}

	history, err := r.getStatusHistory(ctx, id)
	if err != nil {
		return nil, err
	}

	return convert.RepoToServiceExperiment(exp, variants, history, metrics, guardrails), nil
}

func (r *repository) getExperiment(ctx context.Context, id string) (*repoModel.Experiment, error) {
	var exp repoModel.Experiment
	err := r.db.QueryRow(ctx, `SELECT
			id, version, name, description, feature_key, hypothesis, status,
			allocation_percentage, targeting_expression, conflict_domain,
			created_at, created_by, updated_at, duration_days, end_date, outcome, winning_variant_id, reasoning
			FROM experiments WHERE id = $1`, id,
	).Scan(&exp.Id, &exp.Version, &exp.Name, &exp.Description, &exp.FeatureKey, &exp.Hypothesis, &exp.Status,
		&exp.AllocationPercentage, &exp.TargetingExpression, &exp.ConflictDomain,
		&exp.CreatedAt, &exp.CreatedBy, &exp.UpdatedAt, &exp.DurationDays, &exp.EndDate, &exp.Outcome,
		&exp.WinningVariantId, &exp.Reasoning)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrExperimentNotFound
		}
		return nil, err
	}

	return &exp, nil
}

func (r *repository) getExperimentVariants(ctx context.Context, expId string) ([]*repoModel.Variant, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, experiment_id, variant_id, name, value, weight, is_control, created_at
		FROM variants
		WHERE experiment_id = $1
		ORDER BY created_at
	`, expId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var variants []*repoModel.Variant
	for rows.Next() {
		var v repoModel.Variant
		var valueJSON []byte

		err = rows.Scan(
			&v.Id,
			&v.ExperimentId,
			&v.VariantId,
			&v.Name,
			&valueJSON,
			&v.Weight,
			&v.IsControl,
			&v.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(valueJSON, &v.Value); err != nil {
			return nil, err
		}

		variants = append(variants, &v)
	}

	return variants, nil
}

func (r *repository) getStatusHistory(ctx context.Context, expId string) ([]*repoModel.ExperimentStatusHistory, error) {
	rows, err := r.db.Query(ctx, `
        SELECT id, experiment_id, from_status, to_status, changed_by, reason, changed_at
        FROM experiments_status_history 
        WHERE experiment_id = $1 
        ORDER BY changed_at DESC
    `, expId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []*repoModel.ExperimentStatusHistory
	for rows.Next() {
		var h repoModel.ExperimentStatusHistory
		if err := rows.Scan(&h.Id, &h.ExperimentId, &h.FromStatus, &h.ToStatus,
			&h.ChangedBy, &h.Reason, &h.ChangedAt); err != nil {
			return nil, err
		}
		history = append(history, &h)
	}
	return history, nil
}

func (r *repository) getMetrics(ctx context.Context, expId string) ([]*repoModel.ExperimentMetric, error) {
	rows, err := r.db.Query(ctx, `
        SELECT id, experiment_id, metric_key, role, created_at
        FROM experiment_metrics 
        WHERE experiment_id = $1
    `, expId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []*repoModel.ExperimentMetric
	for rows.Next() {
		var m repoModel.ExperimentMetric
		if err := rows.Scan(&m.Id, &m.ExperimentId, &m.MetricKey, &m.Role, &m.CreatedAt); err != nil {
			return nil, err
		}
		metrics = append(metrics, &m)
	}
	return metrics, nil
}

func (r *repository) getGuardrails(ctx context.Context, expId string) ([]*repoModel.ExperimentGuardrail, error) {
	rows, err := r.db.Query(ctx, `
        SELECT id, experiment_id, involved_metrics, dsl_expression, window_minutes, created_at
        FROM experiment_guardrails
        WHERE experiment_id = $1
    `, expId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var guardrails []*repoModel.ExperimentGuardrail
	for rows.Next() {
		var g repoModel.ExperimentGuardrail
		if err := rows.Scan(&g.Id, &g.ExperimentId, &g.InvolvedMetrics, &g.DslExpression, &g.WindowMinutes, &g.CreatedAt); err != nil {
			return nil, err
		}
		guardrails = append(guardrails, &g)
	}
	return guardrails, nil
}
