package cache

import (
	"context"
	"time"
)

type Cache interface {
	Increment(ctx context.Context, key string) (int64, error)
	ExpiresIn(ctx context.Context, key string, expiration time.Duration) (bool, error)
}
