package rate_limiter

import (
	"time"
	"sync"
)

type Algorithm interface {
	Allow(now time.Time, requests int) bool
	NextAvailable(now time.Time) time.Time
}

type Bucket struct {
	capacity int
	refillRate time.Duration
	tokens float64
	lastRefill time.Time
	mu sync.Mutex
}

type RateLimiter struct {
	algorithm Algorithm
	bucket map[string]*Bucket
	my sync.RWMutex
}

// Factory Design Pattern
func NewRateLimiter(algorithm Algorithm) *RateLimiter {
	return &RateLimiter{algorithm: algorithm, bucket: make(map[string]*Bucket)}
}

func (rl *RateLimiter) Allow(key string) bool {
	
}
