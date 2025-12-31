package main

import (
	"context"

	"github.com/DuduAlmeida/dudu.web.go.jwt-poc/application/services"
	"github.com/DuduAlmeida/dudu.web.go.jwt-poc/core/config"
	"github.com/DuduAlmeida/dudu.web.go.jwt-poc/core/server"
	"github.com/DuduAlmeida/dudu.web.go.jwt-poc/infrastructure/cache"
	"github.com/DuduAlmeida/dudu.web.go.jwt-poc/infrastructure/redis"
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
