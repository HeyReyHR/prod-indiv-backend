package features

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) CreateFeature(
	ctx context.Context,
	id string,
	key string,
	name string,
	description *string,
	valueType repoModel.ValueType,
	defaultValue interface{},
	ownerTeam *string,
	tags []string,
) error {
	defaultValueJSON, err := json.Marshal(defaultValue)
	if err != nil {
		return err
	}

	if tags == nil {
		tags = []string{}
	}

	query := `
		INSERT INTO feature_flags (id, key, name, description, value_type, default_value, owner_team, tags)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err = r.db.Exec(
		ctx,
		query,
		id,
		key,
		name,
		description,
		valueType,
		defaultValueJSON,
		ownerTeam,
		tags,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrFeatureFlagAlreadyExists
		}
		return err
	}

	return nil
}
