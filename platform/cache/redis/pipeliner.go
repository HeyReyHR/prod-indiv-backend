package redis

import (
	"time"

	redigo "github.com/gomodule/redigo/redis"
)

type pipeliner struct {
	conn redigo.Conn
}

func (p *pipeliner) Set(key string, value any) error {
	return p.conn.Send("SET", key, value)
}

func (p *pipeliner) SetWithTTL(key string, value any, ttl time.Duration) error {
	return p.conn.Send("SET", key, value, "EX", int(ttl.Seconds()))
}

func (p *pipeliner) SMembers(key string) error {
	return p.conn.Send("SMEMBERS", key)
}

func (p *pipeliner) Get(key string) error {
	return p.conn.Send("GET", key)
}

func (p *pipeliner) HashSet(key string, values any) error {
	return p.conn.Send("HSET", redigo.Args{key}.AddFlat(values)...)
}

func (p *pipeliner) Del(key string) error {
	return p.conn.Send("DEL", key)
}

func (p *pipeliner) Expire(key string, expiration time.Duration) error {
	return p.conn.Send("EXPIRE", key, int(expiration.Seconds()))
}

func (p *pipeliner) SAdd(key, value string) error {
	return p.conn.Send("SADD", key, value)
}

func (p *pipeliner) SRem(key, value string) error {
	return p.conn.Send("SREM", key, value)
}
