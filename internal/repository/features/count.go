package features

import (
	"context"
	"fmt"
	"strings"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (r *repository) CountFeatureFlags(
	ctx context.Context,
	team *string,
	tags []string,
	status *repoModel.FeatureStatus,
) (int, error) {
	var args []interface{}
	var whereClauses []string
	argCount := 1

	utils.AddWhere(&whereClauses, &args, &argCount, "owner_team", team)

	if len(tags) > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("tags && $%d", argCount))
		args = append(args, tags)
		argCount++
	}

	utils.AddWhere(&whereClauses, &args, &argCount, "status", status)

	whereClause := ""
	if len(whereClauses) > 0 {
		whereClause = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM feature_flags
		%s
	`, whereClause)

	var count int
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
