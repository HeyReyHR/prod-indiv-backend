package decisions

import (
	"context"
)

func (r *repository) AddUserActiveExperiment(ctx context.Context, subjectId, experimentId string) error {
	key := buildUserExperimentsKey(subjectId)

	if err := r.cache.SAdd(ctx, key, experimentId); err != nil {
		return err
	}

	// set TTL for the set to expire after configured period
	if err := r.cache.Expire(ctx, key, r.userExperimentsTTL); err != nil {
		return err
	}

	return nil
}
