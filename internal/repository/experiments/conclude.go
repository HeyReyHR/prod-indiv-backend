package experiments

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) ConcludeExperiment(ctx context.Context, id string, outcome repoModel.ExperimentOutcome,
	winningVariantId *string, reasoning string,
) error {
	_, err := r.db.Exec(ctx, `UPDATE experiments SET outcome = $1, winning_variant_id = $2, reasoning = $3
		WHERE id = $4`, outcome, winningVariantId, reasoning, id)

	return err
}
