package experiments

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) CreateExperiment(
	ctx context.Context,
	id string,
	name string,
	description *string,
	featureKey string,
	hypothesis *string,
	variants []*repoModel.Variant,
	allocationPercentage int,
	targetingExpression *string,

	conflictDomain *string,
	createdBy string,
	durationDays int,

	metrics []*repoModel.ExperimentMetric,
	guardrails []*repoModel.ExperimentGuardrail,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	_, err = tx.Exec(ctx, `
		INSERT INTO experiments (
			id, name, description, feature_key, hypothesis, status,
			allocation_percentage, targeting_expression, conflict_domain, created_by, duration_days
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`,
		id,
		name,
		description,
		featureKey,
		hypothesis,
		repoModel.ExperimentStatusDraft,
		allocationPercentage,
		targetingExpression,
		conflictDomain,
		createdBy,
		durationDays,
	)
	if err != nil {
		return err
	}

	variantsJSON, err := json.Marshal(variants)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
    INSERT INTO variants (experiment_id, variant_id, name, value, weight, is_control)
    SELECT
        $1::uuid,
        v->>'variant_id',
        v->>'name',
        v->'value',
        (v->>'weight')::int,
        (v->>'is_control')::boolean
    FROM jsonb_array_elements($2::jsonb) AS v
    `, id, variantsJSON)
	if err != nil {
		return fmt.Errorf("insert variants: %w", err)
	}

	if len(metrics) > 0 {
		batch := &pgx.Batch{}
		for _, metric := range metrics {
			batch.Queue(
				`INSERT INTO experiment_metrics (experiment_id, metric_key, role)
                 VALUES ($1, $2, $3)`,
				id, metric.MetricKey, metric.Role,
			)
		}

		br := tx.SendBatch(ctx, batch)
		for range metrics {
			_, err = br.Exec()
			if err != nil {
				br.Close() //nolint:errcheck,gosec
				return err
			}
		}
		br.Close() //nolint:errcheck,gosec
	}

	if len(guardrails) > 0 {
		batch := &pgx.Batch{}
		for _, guardrail := range guardrails {
			batch.Queue(
				`INSERT INTO experiment_guardrails (id, experiment_id, involved_metrics, dsl_expression, window_minutes)
                 VALUES (gen_random_uuid(), $1, $2::varchar[], $3, $4)`,
				id, guardrail.InvolvedMetrics, guardrail.DslExpression, guardrail.WindowMinutes,
			)
		}

		br := tx.SendBatch(ctx, batch)
		for range guardrails {
			_, err := br.Exec()
			if err != nil {
				br.Close() //nolint:errcheck,gosec
				return fmt.Errorf("insert guardrails batch: %w", err)
			}
		}
		br.Close() //nolint:errcheck,gosec
	}

	return tx.Commit(ctx)
}
