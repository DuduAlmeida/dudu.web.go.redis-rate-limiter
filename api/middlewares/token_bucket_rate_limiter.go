package middlewares

import (
	"fmt"
	"net/http"

	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/application/services"
	"github.com/labstack/echo/v4"
)

func TokenBucketMiddleware(endpointName string, rateLimiterService *services.RateLimiterService, capacity int64, refillRate float64) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()
			key := fmt.Sprintf("rl:tb:%s", endpointName)

			result, err := rateLimiterService.CheckTokenBucket(ctx, key, capacity, refillRate)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}

			if !result.Allowed {
				return echo.NewHTTPError(http.StatusTooManyRequests, "rate limit exceeded")
			}

			return next(c)
		}
	}
}
