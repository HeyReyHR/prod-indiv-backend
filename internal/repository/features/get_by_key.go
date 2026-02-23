package features

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetFeatureByKey(ctx context.Context, key string) (*repoModel.FeatureFlag, error) {
	var feature repoModel.FeatureFlag
	var defaultValueJSON []byte

	query := `
		SELECT id, key, name, description, value_type, default_value, owner_team, tags, status, created_at, updated_at
		FROM feature_flags
		WHERE key = $1
	`

	err := r.db.QueryRow(ctx, query, key).Scan(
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrFeatureFlagNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(defaultValueJSON, &feature.DefaultValue); err != nil {
		return nil, err
	}

	return &feature, nil
}
