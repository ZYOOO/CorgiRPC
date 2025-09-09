package corgirpc

import (
	"time"
	"corgirpc/internal/interceptor"
)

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
	// 重试相关配置
	EnableRetry     bool                        // 是否启用重试
	RetryPolicy     *interceptor.RetryPolicy    // 重试策略配置
	ForceRetry      bool                        // 强制重试（包括非幂等方法）
	RetryToken      string                      // 去重token，用于非幂等方法重试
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
		// 默认启用重试，使用默认策略
		EnableRetry:       true,
		RetryPolicy:       interceptor.DefaultRetryPolicy(),
		ForceRetry:        false,
		RetryToken:        "",
	}
}

// WithRetryPolicy 设置重试策略
func (c *ClientOptions) WithRetryPolicy(policy *interceptor.RetryPolicy) *ClientOptions {
	c.RetryPolicy = policy
	return c
}

// WithRetryEnabled 启用或禁用重试
func (c *ClientOptions) WithRetryEnabled(enabled bool) *ClientOptions {
	c.EnableRetry = enabled
	return c
}

// WithForceRetry 设置强制重试（包括非幂等方法）
func (c *ClientOptions) WithForceRetry(force bool) *ClientOptions {
	c.ForceRetry = force
	return c
}

// WithRetryToken 设置去重token
func (c *ClientOptions) WithRetryToken(token string) *ClientOptions {
	c.RetryToken = token
	return c
}