package decisions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/jackc/pgx/v5"
)

const getEvaluationContextQuery = `
		SELECT
			f.key,
			f.default_value,
			e.id AS experiment_id,
			e.name AS experiment_name,
			e.allocation_percentage,
			e.targeting_expression,
			e.conflict_domain,
			(
				SELECT COALESCE(jsonb_agg(
					jsonb_build_object(
						'id',            v.id,
						'experiment_id', v.experiment_id,
						'variant_id',    v.variant_id,
						'name',          v.name,
						'value',         v.value,
						'weight',        v.weight,
						'is_control',    v.is_control
					)
				), '[]'::jsonb)
				FROM variants v
				WHERE v.experiment_id = e.id
			) AS variants_json,
			(
				SELECT COALESCE(array_agg(ce.id ORDER BY ce.id), '{}')
				FROM experiments ce
				WHERE ce.conflict_domain = e.conflict_domain
				  AND ce.status = $1
				  AND e.conflict_domain IS NOT NULL
				  AND e.conflict_domain != ''
			) AS conflict_domain_ids
		FROM feature_flags f
		LEFT JOIN experiments e ON e.feature_key = f.key AND e.status = $1
		WHERE f.key = $2
	`

func (r *repository) GetEvaluationContext(ctx context.Context, featureKey string) (*model.EvaluationContext, error) {
	r.contextCacheMu.RLock()
	if evalCtxCached, ok := r.contextCache[featureKey]; ok {
		r.contextCacheMu.RUnlock()
		return evalCtxCached, nil
	}
	r.contextCacheMu.RUnlock()

	var (
		evalCtx      model.EvaluationContext
		variantsJSON []byte
	)

	err := r.db.QueryRow(ctx, getEvaluationContextQuery, repoModel.ExperimentStatusActive, featureKey).Scan(
		&evalCtx.FeatureKey,
		&evalCtx.FeatureDefaultValue,
		&evalCtx.ExperimentId,
		&evalCtx.ExperimentName,
		&evalCtx.AllocationPercentage,
		&evalCtx.TargetingExpression,
		&evalCtx.ConflictDomain,
		&variantsJSON,
		&evalCtx.ConflictDomainIds,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrFeatureFlagNotFound
		}
		return nil, err
	}

	if evalCtx.ExperimentId != nil && len(variantsJSON) > 0 {
		if err := json.Unmarshal(variantsJSON, &evalCtx.Variants); err != nil {
			return nil, fmt.Errorf("failed to unmarshal variants: %w", err)
		}
	}

	r.contextCacheMu.Lock()
	r.contextCache[featureKey] = &evalCtx
	r.contextCacheMu.Unlock()

	return &evalCtx, nil
}
