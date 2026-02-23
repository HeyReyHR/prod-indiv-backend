package decisions

import (
	"time"

	"github.com/HeyReyHR/app/platform/cache"
)

type repository struct {
	cache              cache.RedisClient
	decisionTTL        time.Duration
	userExperimentsTTL time.Duration
}

func NewRepository(cache cache.RedisClient, decisionTTL, userExperimentsTTL time.Duration) *repository {
	return &repository{
		cache:              cache,
		decisionTTL:        decisionTTL,
		userExperimentsTTL: userExperimentsTTL,
	}
}
