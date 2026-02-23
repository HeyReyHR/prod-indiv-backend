package experiments

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetActiveOrPausedExperimentIdByFeatureFlag(ctx context.Context, featureFlag string) (string, error) {
	statuses := []string{
		string(repoModel.ExperimentStatusActive),
		string(repoModel.ExperimentStatusPaused),
	}

	var expId string

	err := r.db.QueryRow(ctx, `SELECT id FROM experiments WHERE feature_key = $1 AND status = ANY($2)`, featureFlag, statuses).Scan(&expId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", model.ErrExperimentNotFound
		}
		return "", err
	}

	return expId, nil
}
