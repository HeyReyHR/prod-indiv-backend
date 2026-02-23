package experiments

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/internal/utils"
)

//nolint:cyclop
func (r *repository) UpdateExperiment(
	ctx context.Context,
	id string,

	name *string,
	description *string,
	featureKey *string,
	hypothesis *string,
	allocationPercentage *int,
	targetingExpression *string,
	conflictDomain *string,
	durationDays *int,

	variants []*repoModel.Variant,
	metrics []*repoModel.ExperimentMetric,
	guardrails []*repoModel.ExperimentGuardrail,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var setClauses []string
	var args []interface{}
	argCount := 1

	utils.AddSet(&setClauses, &args, &argCount, "name", name)
	utils.AddSet(&setClauses, &args, &argCount, "description", description)
	utils.AddSet(&setClauses, &args, &argCount, "feature_key", featureKey)
	utils.AddSet(&setClauses, &args, &argCount, "hypothesis", hypothesis)
	utils.AddSet(&setClauses, &args, &argCount, "allocation_percentage", allocationPercentage)
	utils.AddSet(&setClauses, &args, &argCount, "targeting_expression", targetingExpression)
	utils.AddSet(&setClauses, &args, &argCount, "conflict_domain", conflictDomain)
	utils.AddSet(&setClauses, &args, &argCount, "duration_days", durationDays)

	if len(setClauses) > 0 {
		setClause := setClauses[0]
		for i := 1; i < len(setClauses); i++ {
			setClause += ", " + setClauses[i]
		}
		query := fmt.Sprintf(`UPDATE experiments SET %s WHERE id = $%d`, setClause, argCount)
		args = append(args, id)

		if _, err = tx.Exec(ctx, query, args...); err != nil {
			return err
		}
	}

	if variants != nil {
		if _, err = tx.Exec(ctx, `DELETE FROM variants WHERE experiment_id = $1`, id); err != nil {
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
				(v->>'value')::jsonb,
				(v->>'weight')::int,
				(v->>'is_control')::boolean
			FROM jsonb_array_elements($2::jsonb) AS v
		`, id, variantsJSON)
		if err != nil {
			return err
		}
	}

	if metrics != nil {
		if _, err = tx.Exec(ctx, `DELETE FROM experiment_metrics WHERE experiment_id = $1`, id); err != nil {
			return err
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
			defer br.Close() //nolint:errcheck

			for range metrics {
				if _, err := br.Exec(); err != nil {
					return err
				}
			}
		}
	}

	if guardrails != nil {
		if _, err = tx.Exec(ctx, `DELETE FROM experiment_guardrails WHERE experiment_id = $1`, id); err != nil {
			return err
		}

		if len(guardrails) > 0 {
			batch := &pgx.Batch{}
			for _, guardrail := range guardrails {
				batch.Queue(
					`INSERT INTO experiment_guardrails (id, experiment_id, involved_metrics, dsl_expression, window_minutes)
					 VALUES (gen_random_uuid(), $1, $2, $3, $4)`,
					id,
					guardrail.InvolvedMetrics,
					guardrail.DslExpression,
					guardrail.WindowMinutes,
				)
			}

			br := tx.SendBatch(ctx, batch)
			defer br.Close() //nolint:errcheck

			for range guardrails {
				if _, err := br.Exec(); err != nil {
					return fmt.Errorf("insert guardrails batch: %w", err)
				}
			}
		}
	}

	return tx.Commit(ctx)
}
