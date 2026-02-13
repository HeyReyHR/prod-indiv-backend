package decisions

import (
	"github.com/HeyReyHR/app/platform/cache"
)

type repository struct {
	cache cache.RedisClient
}

func NewRepository(cache cache.RedisClient) *repository {
	return &repository{
		cache: cache,
	}
}
