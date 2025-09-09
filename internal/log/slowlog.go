package log

import (
	"log"
	"time"
)

// SlowLogConfig configures slow query logging
type SlowLogConfig struct {
	Threshold time.Duration
	Enabled   bool
}

// SlowLogger logs slow requests
type SlowLogger struct {
	config *SlowLogConfig
}

// NewSlowLogger creates a new slow logger
func NewSlowLogger(config *SlowLogConfig) *SlowLogger {
	return &SlowLogger{config: config}
}

// LogIfSlow logs the request if it's slower than the threshold
func (s *SlowLogger) LogIfSlow(method string, duration time.Duration, args interface{}) {
	if !s.config.Enabled || duration < s.config.Threshold {
		return
	}
	
	log.Printf("[SLOW] Method: %s, Duration: %v, Args: %+v", method, duration, args)
}

// SetThreshold updates the slow log threshold
func (s *SlowLogger) SetThreshold(threshold time.Duration) {
	s.config.Threshold = threshold
}