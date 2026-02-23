package experiments

import (
	"context"
	"fmt"
	"strings"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (r *repository) GetExperiments(
	ctx context.Context,
	page int,
	limit int,
	status *repoModel.ExperimentStatus,
	featureKey *string,
	createdBy *string,
) ([]*model.Experiment, error) {
	var args []interface{}
	var whereClauses []string
	argCount := 1

	utils.AddWhere(&whereClauses, &args, &argCount, "status", status)
	utils.AddWhere(&whereClauses, &args, &argCount, "feature_key", featureKey)
	utils.AddWhere(&whereClauses, &args, &argCount, "created_by", createdBy)

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	offset := (page - 1) * limit

	query := fmt.Sprintf(`
        SELECT
            id, version, name, description, feature_key, hypothesis, status,
            allocation_percentage, targeting_expression, conflict_domain,
            created_at, created_by, updated_at, duration_days, end_date,
            outcome, winning_variant_id, reasoning
        FROM experiments
        %s
        ORDER BY created_at DESC
        LIMIT $%d OFFSET $%d
    `, whereClause, argCount, argCount+1)

	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var experiments []*model.Experiment
	for rows.Next() {
		var exp repoModel.Experiment

		err := rows.Scan(
			&exp.Id,
			&exp.Version,
			&exp.Name,
			&exp.Description,
			&exp.FeatureKey,
			&exp.Hypothesis,
			&exp.Status,
			&exp.AllocationPercentage,
			&exp.TargetingExpression,
			&exp.ConflictDomain,
			&exp.CreatedAt,
			&exp.CreatedBy,
			&exp.UpdatedAt,
			&exp.DurationDays,
			&exp.EndDate,
			&exp.Outcome,
			&exp.WinningVariantId,
			&exp.Reasoning,
		)
		if err != nil {
			return nil, err
		}

		experiments = append(experiments, convert.RepoToServiceExperiment(&exp, nil, nil, nil, nil))
	}

	return experiments, nil
}
