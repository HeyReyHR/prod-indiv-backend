package idempotency

import (
	"time"

	"github.com/HeyReyHR/app/platform/cache"
)

type repository struct {
	cache cache.RedisClient
	ttl   time.Duration
}

func NewRepository(cache cache.RedisClient, ttl time.Duration) *repository {
	return &repository{
		cache: cache,
		ttl:   ttl,
	}
}
