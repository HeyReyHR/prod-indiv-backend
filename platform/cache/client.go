package cache

import (
	"context"
	"time"

	redigo "github.com/gomodule/redigo/redis"
)

type RedisClient interface {
	Set(ctx context.Context, key string, value any) error
	SetWithTTL(ctx context.Context, key string, value any, ttl time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	HashSet(ctx context.Context, key string, values any) error
	HGetAll(ctx context.Context, key string) ([]any, error)
	Del(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	GetConn(ctx context.Context) (redigo.Conn, error)
	Expire(ctx context.Context, key string, expiration time.Duration) error
	Ping(ctx context.Context) error
	Pipeline(ctx context.Context, fn func(p Pipeliner) error) error
	SetOperator
}

type SetOperator interface {
	SAdd(ctx context.Context, key, value string) error
	SRem(ctx context.Context, key, value string) error
	SIsMember(ctx context.Context, key, value string) (bool, error)
	SMembers(ctx context.Context, key string) ([]string, error)
}

type Pipeliner interface {
	Set(key string, value any) error
	SetWithTTL(key string, value any, ttl time.Duration) error
	HashSet(key string, values any) error
	Del(key string) error
	Expire(key string, expiration time.Duration) error
	SAdd(key, value string) error
	SRem(key, value string) error
	Get(key string) error
	SMembers(key string) error
}
