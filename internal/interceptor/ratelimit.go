package interceptor

import (
	"errors"
	"sync"
)

// RateLimitInterceptor provides rate limiting functionality
type RateLimitInterceptor struct {
	mu       sync.Mutex
	requests int
	limit    int
}

// NewRateLimitInterceptor creates a new rate limit interceptor
func NewRateLimitInterceptor(limit int) *RateLimitInterceptor {
	return &RateLimitInterceptor{limit: limit}
}

// Intercept implements the Interceptor interface
func (r *RateLimitInterceptor) Intercept() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.requests >= r.limit {
		return errors.New("rate limit exceeded")
	}
	r.requests++
	return nil
}