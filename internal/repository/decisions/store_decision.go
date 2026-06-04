package decisions

import (
	"context"
	"encoding/json"
	"fmt"

	repoModel "github.com/HeyReyHR/app/internal/repository/model"
	"github.com/HeyReyHR/app/platform/cache"
)

func (r *repository) StoreDecision(ctx context.Context, subjectId, featureKey string, decision *repoModel.Decision) error {
	key := buildDecisionKey(subjectId, featureKey)

	data, err := json.Marshal(decision)
	if err != nil {
		return err
	}
	indexKey := buildFeatureIndexKey(featureKey)

	return r.asyncCache.Pipeline(ctx, func(p cache.Pipeliner) error {
		if err = p.SetWithTTL(key, data, r.decisionTTL); err != nil {
			return err
		}

		if err = p.SAdd(indexKey, key); err != nil {
			return err
		}
		if err = p.Expire(indexKey, r.decisionTTL); err != nil {
			return err
		}

		return nil
	})
}

func buildFeatureIndexKey(featureKey string) string {
	return fmt.Sprintf("decision_index:%s", featureKey)
}
