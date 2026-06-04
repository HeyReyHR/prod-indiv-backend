package decisions

import (
	"sync"
	"time"

	"github.com/HeyReyHR/app/internal/model"
	"github.com/HeyReyHR/app/platform/cache"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	cache              cache.RedisClient
	asyncCache         cache.RedisClient
	decisionTTL        time.Duration
	userExperimentsTTL time.Duration
	db                 *pgxpool.Pool
	contextCache       map[string]*model.EvaluationContext
	contextCacheMu     sync.RWMutex
}

func NewRepository(cache cache.RedisClient, asyncCache cache.RedisClient, decisionTTL, userExperimentsTTL time.Duration, db *pgxpool.Pool) *repository {
	return &repository{
		cache:              cache,
		asyncCache:         asyncCache,
		decisionTTL:        decisionTTL,
		userExperimentsTTL: userExperimentsTTL,
		db:                 db,
		contextCache:       make(map[string]*model.EvaluationContext),
	}
}
