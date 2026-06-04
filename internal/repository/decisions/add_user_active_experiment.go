package decisions

import (
	"context"

	"github.com/HeyReyHR/app/platform/cache"
)

func (r *repository) AddUserActiveExperiment(ctx context.Context, subjectId, experimentId string) error {
	key := buildUserExperimentsKey(subjectId)

	return r.cache.Pipeline(ctx, func(p cache.Pipeliner) error {
		if err := p.SAdd(key, experimentId); err != nil {
			return err
		}
		// set TTL for the set to expire after configured period
		if err := p.Expire(key, r.userExperimentsTTL); err != nil {
			return err
		}

		return nil
	})
}
