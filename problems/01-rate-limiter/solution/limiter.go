package rate_limiter

import (
	"context"
)

type Limiter interface {
	Allow(key string) bool
	AllowN(key string, n int) bool
	Wait(ctx context.Context, key string)
	Stats(key string)
}

type LimiterConfig struct {
	capacity int
	refillRatePerSecond int
	WindowSize int
}
