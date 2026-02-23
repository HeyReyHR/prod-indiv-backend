package decisions

import (
	"context"
	"encoding/json"
	"fmt"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
)

func (r *repository) StoreDecision(ctx context.Context, subjectId, featureKey string, decision *repoModel.Decision) error {
	key := buildDecisionKey(subjectId, featureKey)

	data, err := json.Marshal(decision)
	if err != nil {
		return err
	}

	if err = r.cache.SetWithTTL(ctx, key, data, r.decisionTTL); err != nil {
		return err
	}

	indexKey := buildFeatureIndexKey(featureKey)
	if err = r.cache.SAdd(ctx, indexKey, key); err != nil {
		return err
	}
	if err = r.cache.Expire(ctx, indexKey, r.decisionTTL); err != nil {
		return err
	}

	return nil
}

func buildFeatureIndexKey(featureKey string) string {
	return fmt.Sprintf("decision_index:%s", featureKey)
}
