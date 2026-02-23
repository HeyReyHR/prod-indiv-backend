package decisions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	redigo "github.com/gomodule/redigo/redis"

	"github.com/HeyReyHR/app/internal/model"
	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) GetDecision(ctx context.Context, subjectId, featureKey string) (*repoModel.Decision, error) {
	key := buildDecisionKey(subjectId, featureKey)

	data, err := r.cache.Get(ctx, key)
	if err != nil {
		if errors.Is(err, redigo.ErrNil) {
			return nil, model.ErrDecisionNotFound
		}
		return nil, err
	}

	var decision repoModel.Decision
	if err := json.Unmarshal(data, &decision); err != nil {
		return nil, err
	}

	return &decision, nil
}

func buildDecisionKey(subjectId, featureKey string) string {
	return fmt.Sprintf("decision:%s:%s", subjectId, featureKey)
}
