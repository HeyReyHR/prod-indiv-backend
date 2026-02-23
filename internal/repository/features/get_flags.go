package features

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (r *repository) GetFeatures(
	ctx context.Context,
	page int,
	limit int,
	team *string,
	tags []string,
	status *repoModel.FeatureStatus,
) ([]*repoModel.FeatureFlag, error) {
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

	offset := (page - 1) * limit

	query := fmt.Sprintf(`
		SELECT id, key, name, description, value_type, default_value, owner_team, tags, status, created_at, updated_at
		FROM feature_flags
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

	var features []*repoModel.FeatureFlag

	for rows.Next() {
		var feature repoModel.FeatureFlag
		var defaultValueJSON []byte

		err := rows.Scan(
			&feature.Id,
			&feature.Key,
			&feature.Name,
			&feature.Description,
			&feature.ValueType,
			&defaultValueJSON,
			&feature.OwnerTeam,
			&feature.Tags,
			&feature.Status,
			&feature.CreatedAt,
			&feature.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(defaultValueJSON, &feature.DefaultValue); err != nil {
			return nil, err
		}

		features = append(features, &feature)
	}

	return features, nil
}
