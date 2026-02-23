package idempotency

import (
	"context"
	"fmt"
)

func (r *repository) Exists(ctx context.Context, key string) (bool, error) {
	return r.cache.Exists(ctx, fmt.Sprintf("idem:%s", key))
}
