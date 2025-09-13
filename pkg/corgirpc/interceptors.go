// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 拦截器功能的公共API包装器 - 暴露所有内部拦截器功能

package corgirpc

import (
	"github.com/ZYOOO/CorgiRPC/internal/interceptor"
)

// ==================== 拦截器核心类型 ====================

// CallInfo 调用信息 - 公共API
type CallInfo = interceptor.CallInfo

// Invoker 下一个调用者 - 公共API
type Invoker = interceptor.Invoker

// UnaryServerInterceptor 一元服务端拦截器 - 公共API
type UnaryServerInterceptor = interceptor.UnaryServerInterceptor

// UnaryClientInterceptor 一元客户端拦截器 - 公共API
type UnaryClientInterceptor = interceptor.UnaryClientInterceptor

// InterceptorType 拦截器类型 - 公共API
type InterceptorType = interceptor.InterceptorType

// Interceptor 拦截器接口 - 公共API
type Interceptor = interceptor.Interceptor

// 拦截器类型常量
const (
	TypeLogging        = interceptor.TypeLogging
	TypeMetrics        = interceptor.TypeMetrics
	TypeRateLimit      = interceptor.TypeRateLimit
	TypeCircuitBreaker = interceptor.TypeCircuitBreaker
	TypeRetry          = interceptor.TypeRetry
	TypeAuth           = interceptor.TypeAuth
	TypeCustom         = interceptor.TypeCustom
)

// ==================== 认证拦截器 ====================

// InterceptorAuthConfig 拦截器认证配置 - 公共API (避免与config.go中AuthConfig冲突)
type InterceptorAuthConfig = interceptor.AuthConfig

// AuthInterceptor 认证拦截器 - 公共API
type AuthInterceptor = interceptor.AuthInterceptor

// NewAuthInterceptor 创建认证拦截器 - 公共API
func NewAuthInterceptor(config *InterceptorAuthConfig) *AuthInterceptor {
	return interceptor.NewAuthInterceptor(config)
}

// DefaultInterceptorAuthConfig 默认认证配置 - 公共API
func DefaultInterceptorAuthConfig() *InterceptorAuthConfig {
	return interceptor.DefaultAuthConfig()
}

// ==================== 重试拦截器 ====================

// InterceptorRetryPolicy 拦截器重试策略配置 - 公共API
type InterceptorRetryPolicy = interceptor.RetryPolicy

// RetryInterceptor 重试拦截器 - 公共API
type RetryInterceptor = interceptor.RetryInterceptor

// NewRetryInterceptor 创建重试拦截器 - 公共API
func NewRetryInterceptor(policy *InterceptorRetryPolicy) *RetryInterceptor {
	return interceptor.NewRetryInterceptor(policy)
}

// DefaultInterceptorRetryPolicy 默认重试策略 - 公共API
func DefaultInterceptorRetryPolicy() *InterceptorRetryPolicy {
	return interceptor.DefaultRetryPolicy()
}

// ==================== 限流拦截器 ====================

// RateLimitInterceptor 限流拦截器 - 公共API
type RateLimitInterceptor = interceptor.RateLimitInterceptor

// InterceptorRateLimitConfig 拦截器限流配置 - 公共API (避免与config.go中RateLimitConfig冲突)
type InterceptorRateLimitConfig = interceptor.RateLimitConfig

// NewRateLimitInterceptor 创建限流拦截器 - 公共API
func NewRateLimitInterceptor(config *InterceptorRateLimitConfig) *RateLimitInterceptor {
	return interceptor.NewRateLimitInterceptor(config)
}

// ==================== 熔断器拦截器 ====================

// CircuitBreakerInterceptor 熔断器拦截器 - 公共API
type CircuitBreakerInterceptor = interceptor.CircuitBreakerInterceptor

// InterceptorCircuitBreakerConfig 拦截器熔断器配置 - 公共API (避免与config.go冲突)
type InterceptorCircuitBreakerConfig = interceptor.CircuitBreakerConfig

// NewCircuitBreakerInterceptor 创建熔断器拦截器 - 公共API
func NewCircuitBreakerInterceptor(config *InterceptorCircuitBreakerConfig) (*CircuitBreakerInterceptor, error) {
	return interceptor.NewCircuitBreakerInterceptor(config)
}

// ==================== 日志拦截器 ====================

// LoggingInterceptor 日志拦截器 - 公共API
type LoggingInterceptor = interceptor.LoggingInterceptor

// InterceptorLoggingConfig 拦截器日志配置 - 公共API
type InterceptorLoggingConfig = interceptor.LoggingConfig

// NewLoggingInterceptor 创建日志拦截器 - 公共API
func NewLoggingInterceptor(config *InterceptorLoggingConfig) *LoggingInterceptor {
	return interceptor.NewLoggingInterceptor(config)
}

// ==================== 指标拦截器 ====================

// MetricsInterceptor 指标拦截器 - 公共API
type MetricsInterceptor = interceptor.MetricsInterceptor

// InterceptorMetricsConfig 拦截器指标配置 - 公共API
type InterceptorMetricsConfig = interceptor.MetricsConfig

// NewMetricsInterceptor 创建指标拦截器 - 公共API
func NewMetricsInterceptor(config *InterceptorMetricsConfig) *MetricsInterceptor {
	return interceptor.NewMetricsInterceptor(config)
}

// ==================== 拦截器链 ====================

// Chain 拦截器链 - 公共API
type Chain = interceptor.Chain

// InterceptorChainConfig 拦截器链配置 - 公共API
type InterceptorChainConfig = interceptor.ChainConfig

// NewChain 创建拦截器链 - 公共API
func NewChain(interceptors ...interceptor.Interceptor) *Chain {
	return interceptor.NewChain(interceptors...)
}

// ==================== 便捷拦截器构建器 ====================

// NewServerLoggingInterceptor 创建服务端日志拦截器 - 公共API
func NewServerLoggingInterceptor(config *InterceptorLoggingConfig) UnaryServerInterceptor {
	return interceptor.NewServerLoggingInterceptor(config)
}

// NewClientLoggingInterceptor 创建客户端日志拦截器 - 公共API
func NewClientLoggingInterceptor(config *InterceptorLoggingConfig) UnaryClientInterceptor {
	return interceptor.NewClientLoggingInterceptor(config)
}

// NewServerMetricsInterceptor 创建服务端指标拦截器 - 公共API
func NewServerMetricsInterceptor(config *InterceptorMetricsConfig) UnaryServerInterceptor {
	return interceptor.NewServerMetricsInterceptor(config)
}

// NewClientMetricsInterceptor 创建客户端指标拦截器 - 公共API
func NewClientMetricsInterceptor(config *InterceptorMetricsConfig) UnaryClientInterceptor {
	return interceptor.NewClientMetricsInterceptor(config)
}

// NewServerRetryInterceptor 创建服务端重试拦截器 - 公共API
func NewServerRetryInterceptor(policy *InterceptorRetryPolicy) UnaryServerInterceptor {
	return interceptor.NewServerRetryInterceptor(policy)
}

// NewClientRetryInterceptor 创建客户端重试拦截器 - 公共API
func NewClientRetryInterceptor(policy *InterceptorRetryPolicy) UnaryClientInterceptor {
	return interceptor.NewClientRetryInterceptor(policy)
}

// NewServerRateLimitInterceptor 创建服务端限流拦截器 - 公共API
func NewServerRateLimitInterceptor(config *InterceptorRateLimitConfig) UnaryServerInterceptor {
	return interceptor.NewServerRateLimitInterceptor(config)
}

// NewClientRateLimitInterceptor 创建客户端限流拦截器 - 公共API
func NewClientRateLimitInterceptor(config *InterceptorRateLimitConfig) UnaryClientInterceptor {
	return interceptor.NewClientRateLimitInterceptor(config)
}

// NewServerCircuitBreakerInterceptor 创建服务端熔断器拦截器 - 公共API
func NewServerCircuitBreakerInterceptor(config *InterceptorCircuitBreakerConfig) (UnaryServerInterceptor, error) {
	return interceptor.NewServerCircuitBreakerInterceptor(config)
}

// NewClientCircuitBreakerInterceptor 创建客户端熔断器拦截器 - 公共API
func NewClientCircuitBreakerInterceptor(config *InterceptorCircuitBreakerConfig) (UnaryClientInterceptor, error) {
	return interceptor.NewClientCircuitBreakerInterceptor(config)
}

// ==================== Context拦截器 (统一系统) ====================

// ContextInterceptorUnified 统一的Context拦截器 - 公共API
type ContextInterceptorUnified = interceptor.ContextInterceptor

// InterceptorContextConfig Context拦截器配置 - 公共API
type InterceptorContextConfig = interceptor.ContextConfig

// NewContextInterceptorUnified 创建统一的Context拦截器 - 公共API
func NewContextInterceptorUnified(config *InterceptorContextConfig) *ContextInterceptorUnified {
	return interceptor.NewContextInterceptor(config)
}

// DefaultInterceptorContextConfig 默认Context配置 - 公共API
func DefaultInterceptorContextConfig() *InterceptorContextConfig {
	return interceptor.DefaultContextConfig()
}

// NewServerContextInterceptor 创建服务端Context拦截器 - 公共API
func NewServerContextInterceptor(config *InterceptorContextConfig) UnaryServerInterceptor {
	contextInterceptor := interceptor.NewContextInterceptor(config)
	return contextInterceptor.ServerInterceptor()
}

// NewClientContextInterceptor 创建客户端Context拦截器 - 公共API
func NewClientContextInterceptor(config *InterceptorContextConfig) UnaryClientInterceptor {
	contextInterceptor := interceptor.NewContextInterceptor(config)
	return contextInterceptor.ClientInterceptor()
}