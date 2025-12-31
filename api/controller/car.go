package controller

import (
	"net/http"

	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/api/middlewares"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/application/services"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/core/config"
	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/mocks"
	"github.com/labstack/echo/v4"
)

type CarController struct {
	rateLimiterService *services.RateLimiterService
	cfg                *config.AppConfig
}

func NewCarController(rateLimiterService *services.RateLimiterService, cfg *config.AppConfig) Controller {
	return &CarController{
		rateLimiterService,
		cfg,
	}
}

func (c *CarController) GetAllCars(ctx echo.Context) error {
	return ctx.JSON(http.StatusOK, mocks.CarsMocked)
}

func (c *CarController) RegisterRoutes(g *echo.Group) {
	g.GET("/cars", c.GetAllCars, middlewares.EndpointRateLimitMiddleware("cars", c.rateLimiterService, c.cfg.RateLimiter))
}
