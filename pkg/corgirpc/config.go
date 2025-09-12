// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 配置管理 - 统一的配置结构和默认值定义
package corgirpc

import (
	"fmt"
	"time"
)

// Config CorgiRPC完整配置
type Config struct {
	Server         *ServerConfig         `yaml:"server" json:"server"`
	Retry          *RetryConfig          `yaml:"retry" json:"retry"`
	Pool           *PoolConfig           `yaml:"pool" json:"pool"`
	Monitor        *MonitorConfig        `yaml:"monitor" json:"monitor"`
	LoadBalancer   *LoadBalancerConfig   `yaml:"lb" json:"lb"`
	CircuitBreaker *CircuitBreakerConfig `yaml:"breaker" json:"breaker"`
	RateLimit      *RateLimitConfig      `yaml:"ratelimit" json:"ratelimit"`
	Concurrency    *ConcurrencyConfig    `yaml:"concurrency" json:"concurrency"`
	Serialization  *SerializationConfig  `yaml:"serialization" json:"serialization"`
	Registry       *RegistryConfig       `yaml:"registry" json:"registry"`
	Transport      *TransportConfig      `yaml:"transport" json:"transport"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Addr string `yaml:"addr" json:"addr"`
	Name string `yaml:"name" json:"name"`
}

// RetryConfig 重试配置
type RetryConfig struct {
	MaxAttempts int           `yaml:"maxAttempts" json:"maxAttempts"` // 最大重试次数
	BaseDelay   time.Duration `yaml:"base" json:"base"`               // 基础重试间隔
	MaxDelay    time.Duration `yaml:"cap" json:"cap"`                 // 重试间隔上限
	Jitter      time.Duration `yaml:"jitter" json:"jitter"`           // 抖动时间
}

// PoolConfig 连接池配置
type PoolConfig struct {
	MaxConnsPerHost     int           `yaml:"maxConnsPerHost" json:"maxConnsPerHost"`         // 每个主机最大连接数
	IdleConnTimeout     time.Duration `yaml:"idleTTL" json:"idleTTL"`                         // 空闲连接存活时间
	MaxInFlightPerConn  int           `yaml:"maxInFlightPerConn" json:"maxInFlightPerConn"`   // 每连接最大并发请求
	HealthCheckInterval time.Duration `yaml:"healthCheck" json:"healthCheck"`                 // 健康检查间隔
}

// MonitorConfig 监控配置
type MonitorConfig struct {
	MetricsAddr      string        `yaml:"metricsAddr" json:"metricsAddr"`           // Prometheus指标地址
	PprofAddr        string        `yaml:"pprofAddr" json:"pprofAddr"`               // pprof分析地址
	SlowlogThreshold time.Duration `yaml:"slowlogThreshold" json:"slowlogThreshold"` // 慢查询阈值
}

// LoadBalancerConfig 负载均衡配置
type LoadBalancerConfig struct {
	Strategy  string  `yaml:"strategy" json:"strategy"`   // 负载均衡策略
	EWMAAlpha float64 `yaml:"ewmaAlpha" json:"ewmaAlpha"` // EWMA平滑因子
}

// CircuitBreakerConfig 熔断器配置
type CircuitBreakerConfig struct {
	ErrorThreshold      float64       `yaml:"errorRate" json:"errorRate"`         // 错误率阈值
	MinRequestThreshold int           `yaml:"minCalls" json:"minCalls"`           // 最小调用次数
	CooldownPeriod      time.Duration `yaml:"coolDown" json:"coolDown"`           // 冷却时间
	HalfOpenProbes      int           `yaml:"halfOpenProbes" json:"halfOpenProbes"` // 半开状态探测次数
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	QPS   int `yaml:"qps" json:"qps"`     // 每秒查询数限制
	Burst int `yaml:"burst" json:"burst"` // 突发容量
}

// ConcurrencyConfig 并发控制配置
type ConcurrencyConfig struct {
	Limit int `yaml:"limit" json:"limit"` // 并发限制，0表示关闭
}

// SerializationConfig 序列化配置
type SerializationConfig struct {
	Serializer           string `yaml:"serializer" json:"serializer"`                     // 序列化格式
	Compressor           string `yaml:"compressor" json:"compressor"`                     // 压缩算法
	CompressionThreshold int    `yaml:"compressionThreshold" json:"compressionThreshold"` // 压缩阈值
}

// RegistryConfig 注册中心配置
type RegistryConfig struct {
	Type string      `yaml:"type" json:"type"` // 注册中心类型
	Etcd *EtcdConfig `yaml:"etcd" json:"etcd"` // etcd配置
}

// EtcdConfig etcd注册中心配置
type EtcdConfig struct {
	Endpoints   []string      `yaml:"endpoints" json:"endpoints"`     // etcd集群地址
	DialTimeout time.Duration `yaml:"dialTimeout" json:"dialTimeout"` // 连接超时
	Username    string        `yaml:"username" json:"username"`       // 用户名
	Password    string        `yaml:"password" json:"password"`       // 密码
}

// TransportConfig 传输配置
type TransportConfig struct {
	HeartbeatInterval time.Duration `yaml:"heartbeat" json:"heartbeat"` // 心跳间隔
	TLS               *TLSConfig    `yaml:"tls" json:"tls"`             // TLS配置
	Auth              *AuthConfig   `yaml:"auth" json:"auth"`           // 认证配置
}

// TLSMode TLS模式
type TLSMode string

const (
	// TLSModeDisabled 禁用TLS
	TLSModeDisabled TLSMode = "disabled"
	
	// TLSModeOptional 可选TLS
	TLSModeOptional TLSMode = "optional"
	
	// TLSModeRequired 强制TLS
	TLSModeRequired TLSMode = "required"
	
	// TLSModeMutual 双向TLS认证
	TLSModeMutual TLSMode = "mutual"
)

// TLSConfig TLS配置
type TLSConfig struct {
	Mode     TLSMode `yaml:"mode" json:"mode"`         // TLS模式
	CertFile string  `yaml:"certFile" json:"certFile"` // 证书文件
	KeyFile  string  `yaml:"keyFile" json:"keyFile"`   // 密钥文件
	CAFile   string  `yaml:"caFile" json:"caFile"`     // CA证书文件
}

// AuthConfig 认证配置
type AuthConfig struct {
	Token string `yaml:"token" json:"token"` // 认证令牌
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Server: &ServerConfig{
			Addr: ":8080",
			Name: "corgirpc-server",
		},
		Retry: &RetryConfig{
			MaxAttempts: 2,
			BaseDelay:   20 * time.Millisecond,
			MaxDelay:    200 * time.Millisecond,
			Jitter:      100 * time.Millisecond,
		},
		Pool: &PoolConfig{
			MaxConnsPerHost:     4,
			IdleConnTimeout:     60 * time.Second,
			MaxInFlightPerConn:  64,
			HealthCheckInterval: 10 * time.Second,
		},
		Monitor: &MonitorConfig{
			MetricsAddr:      ":2112",
			PprofAddr:        ":6060",
			SlowlogThreshold: 200 * time.Millisecond,
		},
		LoadBalancer: &LoadBalancerConfig{
			Strategy:  "ewma",
			EWMAAlpha: 0.7,
		},
		CircuitBreaker: &CircuitBreakerConfig{
			ErrorThreshold:      0.5,
			MinRequestThreshold: 20,
			CooldownPeriod:      5 * time.Second,
			HalfOpenProbes:      3,
		},
		RateLimit: &RateLimitConfig{
			QPS:   1000,
			Burst: 200,
		},
		Concurrency: &ConcurrencyConfig{
			Limit: 0, // 0表示关闭
		},
		Serialization: &SerializationConfig{
			Serializer:           "json",
			Compressor:           "none",
			CompressionThreshold: 1024,
		},
		Registry: &RegistryConfig{
			Type: "memory",
			Etcd: &EtcdConfig{
				Endpoints:   []string{"localhost:2379"},
				DialTimeout: 5 * time.Second,
			},
		},
		Transport: &TransportConfig{
			HeartbeatInterval: 15 * time.Second,
			TLS: &TLSConfig{
				Mode: TLSModeDisabled,
			},
			Auth: &AuthConfig{
				Token: "",
			},
		},
	}
}

// Validate 验证配置有效性
func (c *Config) Validate() error {
	// 服务器配置验证
	if c.Server.Addr == "" {
		return fmt.Errorf("server address cannot be empty")
	}

	// 重试配置验证
	if c.Retry.MaxAttempts < 1 || c.Retry.MaxAttempts > 10 {
		return fmt.Errorf("retry max attempts should be between 1 and 10, got %d", c.Retry.MaxAttempts)
	}
	if c.Retry.BaseDelay <= 0 {
		return fmt.Errorf("retry base delay should be positive, got %v", c.Retry.BaseDelay)
	}
	if c.Retry.MaxDelay < c.Retry.BaseDelay {
		return fmt.Errorf("retry max delay should be >= base delay")
	}

	// 连接池配置验证
	if c.Pool.MaxConnsPerHost < 1 {
		return fmt.Errorf("max connections per host should be at least 1, got %d", c.Pool.MaxConnsPerHost)
	}
	if c.Pool.MaxInFlightPerConn < 1 {
		return fmt.Errorf("max in-flight per connection should be at least 1, got %d", c.Pool.MaxInFlightPerConn)
	}
	if c.Pool.IdleConnTimeout <= 0 {
		return fmt.Errorf("idle connection timeout should be positive, got %v", c.Pool.IdleConnTimeout)
	}

	// 熔断器配置验证
	if c.CircuitBreaker.ErrorThreshold <= 0 || c.CircuitBreaker.ErrorThreshold >= 1 {
		return fmt.Errorf("circuit breaker error threshold should be between 0 and 1, got %f", c.CircuitBreaker.ErrorThreshold)
	}
	if c.CircuitBreaker.MinRequestThreshold < 1 {
		return fmt.Errorf("circuit breaker min request threshold should be at least 1, got %d", c.CircuitBreaker.MinRequestThreshold)
	}

	// 限流配置验证
	if c.RateLimit.QPS <= 0 {
		return fmt.Errorf("rate limit QPS should be greater than 0, got %d", c.RateLimit.QPS)
	}
	if c.RateLimit.Burst <= 0 {
		return fmt.Errorf("rate limit burst should be greater than 0, got %d", c.RateLimit.Burst)
	}

	// 负载均衡配置验证
	validStrategies := map[string]bool{
		"round_robin":          true,
		"random":               true,
		"weighted_round_robin": true,
		"least_connections":    true,
		"ewma":                 true,
	}
	if !validStrategies[c.LoadBalancer.Strategy] {
		return fmt.Errorf("invalid load balancer strategy: %s", c.LoadBalancer.Strategy)
	}
	if c.LoadBalancer.EWMAAlpha <= 0 || c.LoadBalancer.EWMAAlpha >= 1 {
		return fmt.Errorf("EWMA alpha should be between 0 and 1, got %f", c.LoadBalancer.EWMAAlpha)
	}

	// 序列化配置验证
	validSerializers := map[string]bool{
		"json":     true,
		"protobuf": true,
		"msgpack":  true,
	}
	if !validSerializers[c.Serialization.Serializer] {
		return fmt.Errorf("invalid serializer: %s", c.Serialization.Serializer)
	}

	validCompressors := map[string]bool{
		"none":   true,
		"gzip":   true,
		"snappy": true,
	}
	if !validCompressors[c.Serialization.Compressor] {
		return fmt.Errorf("invalid compressor: %s", c.Serialization.Compressor)
	}

	// 注册中心配置验证
	validRegistries := map[string]bool{
		"memory": true,
		"etcd":   true,
	}
	if !validRegistries[c.Registry.Type] {
		return fmt.Errorf("invalid registry type: %s", c.Registry.Type)
	}

	if c.Registry.Type == "etcd" && len(c.Registry.Etcd.Endpoints) == 0 {
		return fmt.Errorf("etcd endpoints cannot be empty when using etcd registry")
	}

	return nil
}

// Clone 深拷贝配置
func (c *Config) Clone() *Config {
	if c == nil {
		return nil
	}

	cloned := *c

	// 深拷贝嵌套结构
	if c.Server != nil {
		server := *c.Server
		cloned.Server = &server
	}

	if c.Retry != nil {
		retry := *c.Retry
		cloned.Retry = &retry
	}

	if c.Pool != nil {
		pool := *c.Pool
		cloned.Pool = &pool
	}

	if c.Monitor != nil {
		monitor := *c.Monitor
		cloned.Monitor = &monitor
	}

	if c.LoadBalancer != nil {
		lb := *c.LoadBalancer
		cloned.LoadBalancer = &lb
	}

	if c.CircuitBreaker != nil {
		breaker := *c.CircuitBreaker
		cloned.CircuitBreaker = &breaker
	}

	if c.RateLimit != nil {
		rateLimit := *c.RateLimit
		cloned.RateLimit = &rateLimit
	}

	if c.Concurrency != nil {
		concurrency := *c.Concurrency
		cloned.Concurrency = &concurrency
	}

	if c.Serialization != nil {
		serialization := *c.Serialization
		cloned.Serialization = &serialization
	}

	if c.Registry != nil {
		registry := *c.Registry
		cloned.Registry = &registry

		if c.Registry.Etcd != nil {
			etcd := *c.Registry.Etcd
			// 深拷贝切片
			if len(c.Registry.Etcd.Endpoints) > 0 {
				etcd.Endpoints = make([]string, len(c.Registry.Etcd.Endpoints))
				copy(etcd.Endpoints, c.Registry.Etcd.Endpoints)
			}
			cloned.Registry.Etcd = &etcd
		}
	}

	if c.Transport != nil {
		transport := *c.Transport
		cloned.Transport = &transport

		if c.Transport.TLS != nil {
			tls := *c.Transport.TLS
			cloned.Transport.TLS = &tls
		}

		if c.Transport.Auth != nil {
			auth := *c.Transport.Auth
			cloned.Transport.Auth = &auth
		}
	}

	return &cloned
}

// String 配置的字符串表示（隐藏敏感信息）
func (c *Config) String() string {
	if c == nil {
		return "<nil>"
	}

	// 克隆配置以隐藏敏感信息
	cloned := c.Clone()

	// 隐藏敏感信息
	if cloned.Registry != nil && cloned.Registry.Etcd != nil {
		if cloned.Registry.Etcd.Password != "" {
			cloned.Registry.Etcd.Password = "***"
		}
	}

	if cloned.Transport != nil && cloned.Transport.Auth != nil {
		if cloned.Transport.Auth.Token != "" {
			cloned.Transport.Auth.Token = "***"
		}
	}

	return fmt.Sprintf(`Config{
  Server: %+v,
  Retry: %+v,
  Pool: %+v,
  Monitor: %+v,
  LoadBalancer: %+v,
  CircuitBreaker: %+v,
  RateLimit: %+v,
  Concurrency: %+v,
  Serialization: %+v,
  Registry: %+v,
  Transport: %+v,
}`,
		cloned.Server,
		cloned.Retry,
		cloned.Pool,
		cloned.Monitor,
		cloned.LoadBalancer,
		cloned.CircuitBreaker,
		cloned.RateLimit,
		cloned.Concurrency,
		cloned.Serialization,
		cloned.Registry,
		cloned.Transport,
	)
}

// ConfigOption 配置选项函数类型
type ConfigOption func(*Config)

// WithServerConfig 设置服务器配置
func WithServerConfig(addr, name string) ConfigOption {
	return func(c *Config) {
		c.Server = &ServerConfig{
			Addr: addr,
			Name: name,
		}
	}
}

// WithRetryConfig 设置重试配置
func WithRetryConfig(maxAttempts int, baseDelay, maxDelay, jitter time.Duration) ConfigOption {
	return func(c *Config) {
		c.Retry = &RetryConfig{
			MaxAttempts: maxAttempts,
			BaseDelay:   baseDelay,
			MaxDelay:    maxDelay,
			Jitter:      jitter,
		}
	}
}

// WithPoolConfig 设置连接池配置
func WithPoolConfig(maxConns, maxInFlight int, idleTimeout, healthCheckInterval time.Duration) ConfigOption {
	return func(c *Config) {
		c.Pool = &PoolConfig{
			MaxConnsPerHost:     maxConns,
			IdleConnTimeout:     idleTimeout,
			MaxInFlightPerConn:  maxInFlight,
			HealthCheckInterval: healthCheckInterval,
		}
	}
}

// WithLoadBalancerConfig 设置负载均衡配置
func WithLoadBalancerConfig(strategy string, ewmaAlpha float64) ConfigOption {
	return func(c *Config) {
		c.LoadBalancer = &LoadBalancerConfig{
			Strategy:  strategy,
			EWMAAlpha: ewmaAlpha,
		}
	}
}

// WithCircuitBreakerConfig 设置熔断器配置
func WithCircuitBreakerConfig(errorThreshold float64, minCalls int, cooldown time.Duration, halfOpenProbes int) ConfigOption {
	return func(c *Config) {
		c.CircuitBreaker = &CircuitBreakerConfig{
			ErrorThreshold:      errorThreshold,
			MinRequestThreshold: minCalls,
			CooldownPeriod:      cooldown,
			HalfOpenProbes:      halfOpenProbes,
		}
	}
}

// WithRateLimitConfig 设置限流配置
func WithRateLimitConfig(qps, burst int) ConfigOption {
	return func(c *Config) {
		c.RateLimit = &RateLimitConfig{
			QPS:   qps,
			Burst: burst,
		}
	}
}

// WithEtcdRegistry 设置etcd注册中心
func WithEtcdRegistry(endpoints []string, dialTimeout time.Duration, username, password string) ConfigOption {
	return func(c *Config) {
		c.Registry = &RegistryConfig{
			Type: "etcd",
			Etcd: &EtcdConfig{
				Endpoints:   endpoints,
				DialTimeout: dialTimeout,
				Username:    username,
				Password:    password,
			},
		}
	}
}

// WithTLSConfig 设置TLS配置
func WithTLSConfig(enabled bool, certFile, keyFile string) ConfigOption {
	return func(c *Config) {
		if c.Transport == nil {
			c.Transport = &TransportConfig{}
		}
		
		mode := TLSModeDisabled
		if enabled {
			mode = TLSModeRequired
		}
		
		c.Transport.TLS = &TLSConfig{
			Mode:     mode,
			CertFile: certFile,
			KeyFile:  keyFile,
		}
	}
}

// WithAuthToken 设置认证令牌
func WithAuthToken(token string) ConfigOption {
	return func(c *Config) {
		if c.Transport == nil {
			c.Transport = &TransportConfig{}
		}
		c.Transport.Auth = &AuthConfig{
			Token: token,
		}
	}
}

// NewConfig 创建配置，支持选项模式
func NewConfig(options ...ConfigOption) *Config {
	config := DefaultConfig()
	
	for _, option := range options {
		option(config)
	}
	
	return config
}

// 预定义的配置模板

// DevelopmentConfig 开发环境配置
func DevelopmentConfig() *Config {
	return NewConfig(
		WithServerConfig(":8080", "dev-service"),
		WithRetryConfig(2, 10*time.Millisecond, 100*time.Millisecond, 50*time.Millisecond),
		WithPoolConfig(2, 32, 30*time.Second, 5*time.Second),
		WithLoadBalancerConfig("round_robin", 0.5),
		WithRateLimitConfig(100, 50),
	)
}

// ProductionConfig 生产环境配置
func ProductionConfig() *Config {
	return NewConfig(
		WithServerConfig(":8080", "prod-service"),
		WithRetryConfig(3, 50*time.Millisecond, 500*time.Millisecond, 100*time.Millisecond),
		WithPoolConfig(8, 128, 120*time.Second, 15*time.Second),
		WithLoadBalancerConfig("ewma", 0.8),
		WithCircuitBreakerConfig(0.6, 30, 10*time.Second, 5),
		WithRateLimitConfig(2000, 500),
		WithEtcdRegistry([]string{"etcd1:2379", "etcd2:2379", "etcd3:2379"}, 5*time.Second, "", ""),
		WithTLSConfig(true, "/etc/ssl/certs/server.crt", "/etc/ssl/private/server.key"),
	)
}

// HighThroughputConfig 高吞吐量配置
func HighThroughputConfig() *Config {
	return NewConfig(
		WithRetryConfig(2, 20*time.Millisecond, 200*time.Millisecond, 50*time.Millisecond),
		WithPoolConfig(16, 256, 300*time.Second, 30*time.Second),
		WithLoadBalancerConfig("least_connections", 0.9),
		WithCircuitBreakerConfig(0.7, 50, 5*time.Second, 3),
		WithRateLimitConfig(5000, 1000),
	)
}

// LowLatencyConfig 低延迟配置
func LowLatencyConfig() *Config {
	return NewConfig(
		WithRetryConfig(1, 5*time.Millisecond, 50*time.Millisecond, 10*time.Millisecond),
		WithPoolConfig(4, 64, 60*time.Second, 5*time.Second),
		WithLoadBalancerConfig("least_connections", 0.9),
		WithCircuitBreakerConfig(0.3, 10, 3*time.Second, 2),
		WithRateLimitConfig(1000, 200),
	)
}