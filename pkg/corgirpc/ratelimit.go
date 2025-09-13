// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 限流器功能的公共API包装器

package corgirpc

import (
	"github.com/ZYOOO/CorgiRPC/internal/ratelimit"
)

// RateLimiter 限流器接口 - 公共API
type RateLimiter = ratelimit.Limiter

// LimiterConfig 限流器配置 - 公共API
type LimiterConfig = ratelimit.LimiterConfig

// LimiterType 限流器类型 - 公共API
type LimiterType = ratelimit.LimiterType

// TokenBucketConfig 令牌桶配置 - 公共API
type TokenBucketConfig = ratelimit.TokenBucketConfig

// 限流器类型常量
const (
	TypeTokenBucket = ratelimit.TypeTokenBucket
	TypeConcurrency = ratelimit.TypeConcurrency
	TypeCombined    = ratelimit.TypeCombined
)

// NewRateLimiter 创建新的限流器 - 公共API
func NewRateLimiter(config *LimiterConfig) (*RateLimiter, error) {
	return ratelimit.NewLimiter(config)
}