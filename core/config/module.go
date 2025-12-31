package config

import (
	"time"

	"go.uber.org/fx"
)

var Module = fx.Module("persistence",
	fx.Provide(
		ProvideAppConfig,
	),
)

func ProvideAppConfig() *AppConfig {
	return &AppConfig{
		Redis: RedisConfig{
			Url: "localhost:6379",
		},
		API: APIConfig{
			Prefix: "/api/v1",
		},
		RateLimiter: RateLimiterConfig{
			EndpointLimit: 100,
			UserLimit:     10,
			Window:        time.Minute,
		},
	}
}
