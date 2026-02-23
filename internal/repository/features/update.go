package features

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/utils"
)

func (r *repository) UpdateFeature(
	ctx context.Context,
	key string,
	defaultValue interface{},
	description *string,
	tags []string,
) error {
	var args []interface{}
	var setClauses []string
	argCount := 1

	if defaultValue != nil {
		defaultValueJSON, err := json.Marshal(defaultValue)
		if err != nil {
			return err
		}
		setClauses = append(setClauses, fmt.Sprintf("default_value = $%d", argCount))
		args = append(args, defaultValueJSON)
		argCount++
	}

	utils.AddSet(&setClauses, &args, &argCount, "description", description)

	if tags != nil {
		setClauses = append(setClauses, fmt.Sprintf("tags = $%d", argCount))
		args = append(args, tags)
		argCount++
	}

	if len(setClauses) == 0 {
		return nil
	}

	query := fmt.Sprintf(`
		UPDATE feature_flags
		SET %s
		WHERE key = $%d
	`, strings.Join(setClauses, ", "), argCount)

	args = append(args, key)

	result, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return model.ErrFeatureFlagNotFound
	}

	return nil
}
