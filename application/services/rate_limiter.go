package services

import (
	"context"
	"time"

	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/driven/cache"
)

type RateLimiterService struct {
	cache cache.Cache
}

func NewRateLimiterService(cache cache.Cache) *RateLimiterService {
	return &RateLimiterService{
		cache,
	}
}

type LimitResult struct {
	Allowed   bool
	Remaining int64
}

func (s *RateLimiterService) CheckLimit(ctx context.Context, key string, limit int64, window time.Duration) (LimitResult, error) {
	count, err := s.cache.Increment(ctx, key)
	if err != nil {
		return LimitResult{}, err
	}

	if count == 1 {
		s.cache.ExpiresIn(ctx, key, window)
	}

	if count > limit {
		return LimitResult{Allowed: false, Remaining: 0}, nil
	}

	return LimitResult{Allowed: true, Remaining: limit - count}, nil
}
