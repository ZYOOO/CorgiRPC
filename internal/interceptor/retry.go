package interceptor

import (
	"errors"
	"time"
)

// RetryInterceptor provides retry functionality
type RetryInterceptor struct {
	maxRetries int
	delay      time.Duration
}

// NewRetryInterceptor creates a new retry interceptor
func NewRetryInterceptor(maxRetries int, delay time.Duration) *RetryInterceptor {
	return &RetryInterceptor{
		maxRetries: maxRetries,
		delay:      delay,
	}
}

// Intercept implements the Interceptor interface
func (r *RetryInterceptor) Intercept() error {
	// TODO: Implement retry logic
	return errors.New("retry logic not implemented")
}