package cache

import (
	"context"
	"time"

	cacheEntity "github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/driven/cache"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	rdb *redis.Client
}

func NewRedisCache(rdb *redis.Client) cacheEntity.Cache {
	return &RedisCache{
		rdb,
	}
}

func (r *RedisCache) Increment(ctx context.Context, key string) (int64, error) {
	return r.rdb.Incr(ctx, key).Result()
}

func (r *RedisCache) ExpiresIn(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return r.rdb.Expire(ctx, key, expiration).Result()
}

func (r *RedisCache) ExecuteScript(ctx context.Context, script string, keys []string, args ...interface{}) (any, error) {
	return r.rdb.Eval(ctx, script, keys, args...).Result()
}
