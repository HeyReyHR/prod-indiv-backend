package idempotency

import (
	"context"
	"fmt"
)

func (r *repository) Mark(ctx context.Context, key string) error {
	return r.cache.SetWithTTL(ctx, fmt.Sprintf("idem:%s", key), 1, r.ttl)
}
