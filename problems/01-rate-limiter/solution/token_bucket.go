package rate_limiter

import (
	"time"
)

type TokenBucket struct {
	Bucket
}

func (tb *TokenBucket) Allow(now time.Time, requests int) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	timeElapsed := now.Sub(tb.lastRefill)
	tokensToAdd := float64(timeElapsed) / float64(tb.refillRate)
	tb.tokens += tokensToAdd
	tb.lastRefill = now

	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}

	if tb.tokens < float64(requests) {
		return false
	}

	tb.tokens -= float64(requests)
	return true
}

func (tb *TokenBucket) NextAvailable(now time.Time) time.Time {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	timeElapsed := now.Sub(tb.lastRefill)
	tokensToAdd := float64(timeElapsed) / float64(tb.refillRate)
	tb.tokens += tokensToAdd
	tb.lastRefill = now

	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}

	return tb.lastRefill
}

func NewTokenBucket(limiter LimiterConfig) Algorithm {
	tokenBucket := &TokenBucket{
		Bucket: Bucket {			
			capacity: limiter.capacity,
			refillRate: time.Duration(limiter.refillRatePerSecond),
			tokens: float64(limiter.capacity),
		},
	}
	return tokenBucket
}
