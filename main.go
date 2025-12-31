package main

import (
	"context"

	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/application/services"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/core/config"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/core/server"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/infrastructure/cache"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/infrastructure/redis"
	"go.uber.org/fx"
)

func main() {
	fx.New(
		fx.Provide(
			context.Background,
		),
		config.Module,
		redis.Module,
		cache.Module,
		services.Module,
		server.Module,
	).Run()
}
