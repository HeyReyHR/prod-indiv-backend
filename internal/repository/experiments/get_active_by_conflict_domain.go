package experiments

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetActiveExperimentIdsByConflictDomain(ctx context.Context, conflictDomain string) ([]string, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id FROM experiments WHERE conflict_domain = $1 AND status = $2`,
		conflictDomain, repoModel.ExperimentStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var experimentIds []string
	for rows.Next() {
		var expId string
		err := rows.Scan(&expId)
		if err != nil {
			return nil, err
		}
		experimentIds = append(experimentIds, expId)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return experimentIds, nil
}
