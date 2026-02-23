package decisions

import "context"

func (r *repository) InvalidateFeatureDecisions(
	ctx context.Context,
	featureKey string,
) error {
	indexKey := buildFeatureIndexKey(featureKey)

	keys, err := r.cache.SMembers(ctx, indexKey)
	if err != nil {
		return err
	}

	for _, key := range keys {
		if err := r.cache.Del(ctx, key); err != nil {
			return err
		}
	}

	return r.cache.Del(ctx, indexKey)
}
