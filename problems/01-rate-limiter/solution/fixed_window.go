package rate_limiter

import (
	"time"
)

type FixedWindow struct {
	Bucket
	windowSize time.Duration
	currentWindow time.Time
}

func (fw *FixedWindow) Allow(now time.Time, requests int) bool {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	windowStart := now.Truncate(fw.windowSize)
	if windowStart.After(fw.currentWindow) {
		fw.currentWindow = windowStart
		fw.lastRefill = now
		fw.tokens = 0
	}
	
	if float64(fw.tokens) + float64(requests) > float64(fw.capacity) {
		return false
	}

	fw.tokens += float64(requests)
	return true
}

func (fw *FixedWindow) NextAvailable(now time.Time) time.Time {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	windowStart := now.Truncate(fw.windowSize)
	if windowStart.After(fw.currentWindow) {
		fw.currentWindow = windowStart
		fw.lastRefill = now
		fw.tokens = 0
	}

	return fw.currentWindow.Add(fw.windowSize)
}

func NewFixedWindow(limiter LimiterConfig) Algorithm {
	fixedWindow := &FixedWindow {
		Bucket: Bucket {
			capacity: limiter.capacity,
			refillRate: time.Duration(limiter.refillRatePerSecond) * time.Second,
		},
		windowSize: time.Duration(limiter.WindowSize),
	}
	return fixedWindow
}

