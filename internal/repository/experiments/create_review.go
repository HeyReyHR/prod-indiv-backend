package experiments

import (
	"context"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) CreateReview(ctx context.Context, experimentId string, version int, reviewerId string, status repoModel.ReviewStatus, comment *string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO experiment_reviews (id, experiment_id, experiment_version, reviewer_id, status, comment, reviewed_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, NOW())
	`, experimentId, version, reviewerId, status, comment)

	return err
}
