package decisions

import (
	"context"
	"fmt"
)

func (r *repository) GetUserActiveExperiments(ctx context.Context, subjectId string) ([]string, error) {
	key := buildUserExperimentsKey(subjectId)

	experiments, err := r.cache.SMembers(ctx, key)
	if err != nil {
		return nil, err
	}

	return experiments, nil
}

func buildUserExperimentsKey(subjectId string) string {
	return fmt.Sprintf("user_experiments:%s", subjectId)
}
