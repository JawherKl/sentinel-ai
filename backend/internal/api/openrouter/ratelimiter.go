package openrouter

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu         sync.Mutex
	requests   []time.Time
	window     time.Duration
	maxRequests int
}

func NewRateLimiter(window time.Duration, maxRequests int) *RateLimiter {
	return &RateLimiter{
		window:     window,
		maxRequests: maxRequests,
		requests:   make([]time.Time, 0),
	}
}

func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	
	// Remove old requests outside the window
	var validRequests []time.Time
	for _, t := range rl.requests {
		if now.Sub(t) <= rl.window {
			validRequests = append(validRequests, t)
		}
	}
	rl.requests = validRequests

	// Check if we can allow the request
	if len(rl.requests) < rl.maxRequests {
		rl.requests = append(rl.requests, now)
		return true
	}

	return false
}

func (rl *RateLimiter) Wait() {
	for !rl.Allow() {
		time.Sleep(100 * time.Millisecond) // Wait a bit before retrying
	}
}

// Global rate limiter for OpenRouter API (60 requests per minute)
var globalRateLimiter = NewRateLimiter(time.Minute, 60)

// GetGlobalRateLimiter returns the shared rate limiter
func GetGlobalRateLimiter() *RateLimiter {
	return globalRateLimiter
}