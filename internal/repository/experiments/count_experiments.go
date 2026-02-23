package experiments

import (
	"context"
	"fmt"
	"strings"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (r *repository) CountExperiments(
	ctx context.Context,
	status *repoModel.ExperimentStatus,
	featureKey *string,
	createdBy *string,
) (int, error) {
	var args []interface{}
	var whereClauses []string
	argCount := 1

	utils.AddWhere(&whereClauses, &args, &argCount, "status", status)
	utils.AddWhere(&whereClauses, &args, &argCount, "feature_key", featureKey)
	utils.AddWhere(&whereClauses, &args, &argCount, "createdBy", createdBy)

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM experiments
		%s
	`, whereClause)

	var count int
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
