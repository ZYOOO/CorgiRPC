package interceptor

import "time"

// MetricsInterceptor provides metrics collection functionality
type MetricsInterceptor struct {
	startTime time.Time
}

// NewMetricsInterceptor creates a new metrics interceptor
func NewMetricsInterceptor() *MetricsInterceptor {
	return &MetricsInterceptor{startTime: time.Now()}
}

// Intercept implements the Interceptor interface
func (m *MetricsInterceptor) Intercept() error {
	// TODO: Implement metrics collection logic
	return nil
}