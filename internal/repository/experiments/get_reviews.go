package experiments

import (
	"context"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/internal/repository/convert"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetReviews(ctx context.Context, experimentId string, version int) ([]*model.ExperimentReview, error) {
	query := `
			SELECT id, experiment_id, reviewer_id, status, experiment_version, comment, reviewed_at
			FROM experiment_reviews
			WHERE experiment_id = $1 AND experiment_version = $2
			ORDER BY reviewed_at
		`

	rows, err := r.db.Query(ctx, query, experimentId, version)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*model.ExperimentReview
	for rows.Next() {
		var review repoModel.ExperimentReview
		err = rows.Scan(
			&review.Id,
			&review.ExperimentId,
			&review.ReviewerId,
			&review.Status,
			&review.Comment,
			&review.ExperimentVersion,
			&review.ReviewedAt,
		)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, convert.RepoToServiceExperimentReview(&review))
	}

	return reviews, nil
}
