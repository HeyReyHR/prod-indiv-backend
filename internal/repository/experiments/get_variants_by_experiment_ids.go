package experiments

import (
	"context"
	"encoding/json"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetVariantsByExperimentIds(ctx context.Context, experimentIds []string) (map[string][]*repoModel.Variant, error) {
	if len(experimentIds) == 0 {
		return make(map[string][]*repoModel.Variant), nil
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, experiment_id, variant_id, name, value, weight, is_control, created_at
		FROM variants
		WHERE experiment_id = ANY($1)
		ORDER BY experiment_id, created_at
	`, experimentIds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	variantsByExpId := make(map[string][]*repoModel.Variant)
	for rows.Next() {
		var v repoModel.Variant
		var valueJSON []byte

		err := rows.Scan(
			&v.Id,
			&v.ExperimentId,
			&v.VariantId,
			&v.Name,
			&valueJSON,
			&v.Weight,
			&v.IsControl,
			&v.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(valueJSON, &v.Value); err != nil {
			return nil, err
		}

		variantsByExpId[v.ExperimentId] = append(variantsByExpId[v.ExperimentId], &v)
	}

	return variantsByExpId, nil
}
