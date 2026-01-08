package cache

import (
	"context"
	"time"
)

type Cache interface {
	Increment(ctx context.Context, key string) (int64, error)
	ExpiresIn(ctx context.Context, key string, expiration time.Duration) (bool, error)
	ExecuteScript(ctx context.Context, script string, keys []string, args ...interface{}) (any, error)
}
