package middlewares

import (
	"fmt"
	"net/http"

	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/application/services"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/core/config"
	"github.com/labstack/echo/v4"
)

func EndpointRateLimitMiddleware(endpointName string, rateLimiterService *services.RateLimiterService, cfg config.RateLimiterConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()

			globalResult, err := rateLimiterService.CheckLimit(ctx, fmt.Sprintf("rl:endpoint:%s", endpointName), cfg.EndpointLimit, cfg.Window)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
			if !globalResult.Allowed {
				return echo.NewHTTPError(http.StatusTooManyRequests, "endpoint rate limit exceeded, try again in some seconds")
			}

			return next(c)
		}
	}
}
