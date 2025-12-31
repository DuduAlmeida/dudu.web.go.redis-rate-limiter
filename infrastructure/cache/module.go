package cache

import (
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/core/config"
	cacheEntity "github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/driven/cache"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

var Module = fx.Module("persistence",
	fx.Provide(
		ProvideCache,
	),
)

func ProvideCache(cfg *config.AppConfig, rdb *redis.Client) cacheEntity.Cache {
	return NewRedisCache(rdb)
}
