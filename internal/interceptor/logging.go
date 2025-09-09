package interceptor

import "log"

// LoggingInterceptor provides logging functionality
type LoggingInterceptor struct {
	prefix string
}

// NewLoggingInterceptor creates a new logging interceptor
func NewLoggingInterceptor(prefix string) *LoggingInterceptor {
	return &LoggingInterceptor{prefix: prefix}
}

// Intercept implements the Interceptor interface
func (l *LoggingInterceptor) Intercept() error {
	log.Printf("[%s] Request intercepted", l.prefix)
	return nil
}