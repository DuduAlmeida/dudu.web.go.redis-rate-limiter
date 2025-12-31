package server

import (
	"context"

	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/api/controller"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/core/config"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/fx"
)

var Module = fx.Module("server",
	fx.Provide(
		ProvideControllers,
		ProvideEcho,
	),
	fx.Invoke(RegisterRoutes),
	fx.Invoke(InvokeEcho),
	// fx.Invoke(func(*echo.Echo) {}),
)

func AsController(f any) any {
	return fx.Annotate(
		f,
		fx.As(new(controller.Controller)),
		fx.ResultTags(`group:"controllers"`),
	)
}

func ProvideControllers() fx.Option {
	controllers := []any{
		controller.NewCarController,
	}

	var options []fx.Option
	for _, c := range controllers {
		options = append(options, fx.Provide(AsController(c)))
	}

	return fx.Options(options...)
}

func ProvideEcho(lc fx.Lifecycle) *echo.Echo {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go e.Start(":8080")
			return nil
		},
		OnStop: func(ctx context.Context) error { return e.Shutdown(ctx) },
	})
	return e
}

type registerRoutesParams struct {
	fx.In
	controllers []controller.Controller `group:"controllers"`
}

func RegisterRoutes(e *echo.Echo, cfg *config.AppConfig, params registerRoutesParams) {
	for _, c := range params.controllers {
		c.RegisterRoutes(e.Group(cfg.API.Prefix))
	}
}

func InvokeEcho(lc fx.Lifecycle, e *echo.Echo) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go e.Start(":8080")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return e.Shutdown(ctx)
		},
	})
}
