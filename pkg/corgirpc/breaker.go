// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 熔断器功能的公共API包装器

package corgirpc

import (
	"github.com/ZYOOO/CorgiRPC/internal/breaker"
)

// BreakerConfig 熔断器配置 - 公共API
type BreakerConfig = breaker.BreakerConfig

// BreakerState 熔断器状态 - 公共API
type BreakerState = breaker.State

// CircuitBreaker 熔断器接口 - 公共API
type CircuitBreaker = breaker.CircuitBreaker

// 熔断器状态常量
const (
	BreakerClosed   = breaker.StateClosed
	BreakerOpen     = breaker.StateOpen
	BreakerHalfOpen = breaker.StateHalfOpen
)

// NewCircuitBreaker 创建新的熔断器 - 公共API
func NewCircuitBreaker(config *BreakerConfig) (*CircuitBreaker, error) {
	return breaker.NewCircuitBreaker(config)
}

// DefaultBreakerConfig 默认熔断器配置 - 公共API
func DefaultBreakerConfig() *BreakerConfig {
	return breaker.DefaultBreakerConfig()
}