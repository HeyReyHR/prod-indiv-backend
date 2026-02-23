package features

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HeyReyHR/app/internal/model"
)

func (r *repository) ArchiveFeature(ctx context.Context, key string) (time.Time, error) {
	var archivedAt time.Time

	query := `
		UPDATE feature_flags
		SET status = 'archived'
		WHERE key = $1
		RETURNING updated_at
	`

	err := r.db.QueryRow(ctx, query, key).Scan(&archivedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return time.Time{}, model.ErrFeatureFlagNotFound
		}
		return time.Time{}, err
	}

	return archivedAt, nil
}
