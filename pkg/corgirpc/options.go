package corgirpc

import "time"

// ServerOptions holds server configuration options
type ServerOptions struct {
	Network         string
	Addr            string
	Timeout         time.Duration
	MaxConnections  int
	EnableMetrics   bool
	EnablePprof     bool
	PprofAddr      string
}

// ClientOptions holds client configuration options
type ClientOptions struct {
	Network           string
	ConnectTimeout    time.Duration
	RequestTimeout    time.Duration
	MaxRetries        int
	RetryDelay        time.Duration
	EnableLoadBalance bool
	LoadBalanceType   string
}

// DefaultServerOptions returns default server options
func DefaultServerOptions() *ServerOptions {
	return &ServerOptions{
		Network:        "tcp",
		Addr:          ":0",
		Timeout:       30 * time.Second,
		MaxConnections: 1000,
		EnableMetrics:  false,
		EnablePprof:    false,
		PprofAddr:     ":6060",
	}
}

// DefaultClientOptions returns default client options
func DefaultClientOptions() *ClientOptions {
	return &ClientOptions{
		Network:           "tcp",
		ConnectTimeout:    10 * time.Second,
		RequestTimeout:    30 * time.Second,
		MaxRetries:        3,
		RetryDelay:        time.Second,
		EnableLoadBalance: true,
		LoadBalanceType:   "random",
	}
}