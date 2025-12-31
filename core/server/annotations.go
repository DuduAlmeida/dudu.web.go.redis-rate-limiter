package server

import (
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/api/controller"
	"go.uber.org/fx"
)

func AsController(f any) any {
	return fx.Annotate(
		f,
		fx.As(new(controller.Controller)),
		fx.ResultTags(`group:"controllers"`),
	)
}
