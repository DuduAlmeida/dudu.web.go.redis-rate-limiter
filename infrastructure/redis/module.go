package redis

import (
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/core/config"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

var Module = fx.Module("persistence",
	fx.Provide(
		ProvideRedis,
	),
)

func ProvideRedis(cfg *config.AppConfig) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: cfg.Redis.Url})
}
