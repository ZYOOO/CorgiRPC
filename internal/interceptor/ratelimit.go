package interceptor

import (
	"context"
	"fmt"
	"sync"
	"time"
	
	"github.com/ZYOOO/CorgiRPC/internal/ratelimit"
)

// DegradedResponse 降级响应结构体
// 当系统超载时返回降级响应而不是错误
type DegradedResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// RateLimitStrategy 限流策略
type RateLimitStrategy int

const (
	TokenBucket RateLimitStrategy = iota
	SlidingWindow
	FixedWindow
	Combined // 组合限流（令牌桶 + 并发数）
)

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	// 基本配置
	Strategy     RateLimitStrategy `json:"strategy"`
	Enabled      bool             `json:"enabled"`
	PerPeer      bool             `json:"per_peer"` // 是否按peer进行限流
	
	// QPS和突发配置
	Rate         int           `json:"rate"`         // 每秒允许的请求数
	Burst        int           `json:"burst"`        // 突发容量
	WindowSize   time.Duration `json:"window_size"`  // 窗口大小（仅滑动窗口使用）
	
	// 限制配置
	GlobalLimit    int   `json:"global_limit"`    // 全局QPS限制
	PeerLimit      int   `json:"peer_limit"`      // 单个peer QPS限制  
	MaxConcurrency int64 `json:"max_concurrency"` // 最大并发数
	
	// 超时和降级配置
	WaitTimeout       time.Duration `json:"wait_timeout"`       // 等待超时时间
	EnableDegradation bool          `json:"enable_degradation"` // 是否启用降级
	DegradationRate   float64       `json:"degradation_rate"`   // 降级比例
	
	// 动态调整配置
	EnableDynamicAdjust bool          `json:"enable_dynamic_adjust"` 
	AdjustInterval      time.Duration `json:"adjust_interval"`      
	AdjustThreshold     float64       `json:"adjust_threshold"`     
}

func DefaultRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		Strategy:            Combined,
		Enabled:             true,
		PerPeer:             true,
		Rate:                1000,              // 1000 QPS
		Burst:               100,               // 允许100的突发
		WindowSize:          time.Second,
		GlobalLimit:         10000,             // 全局10000 QPS
		PeerLimit:           1000,              // 单peer 1000 QPS
		MaxConcurrency:      500,               // 最大500并发
		WaitTimeout:         100 * time.Millisecond, // 100ms等待超时
		EnableDegradation:   true,              // 启用降级
		DegradationRate:     0.1,               // 10%降级率
		EnableDynamicAdjust: false,             // 默认不启用动态调整
		AdjustInterval:      30 * time.Second,  // 30秒调整间隔
		AdjustThreshold:     0.8,               // 80%阈值
	}
}

// RateLimiter 限流器接口
type RateLimiter interface {
	Allow() bool
	AllowN(n int64) bool
	Wait(ctx context.Context) error
	WaitN(ctx context.Context, n int64) error
	Done()     // 标记请求完成
	DoneN(n int64) // 标记n个请求完成
	GetStats() interface{} // 获取统计信息
	Reset()    // 重置状态
	Start() error // 启动限流器
	Stop()     // 停止限流器
}

// CustomRateLimiterAdapter 限流器适配器结构体
// 封装我们的自定义限流器实现
type CustomRateLimiterAdapter struct {
	limiter *ratelimit.Limiter
}

// NewCustomRateLimiterAdapter 创建自定义限流器适配器
func NewCustomRateLimiterAdapter(config *RateLimitConfig) (*CustomRateLimiterAdapter, error) {
	// 转换配置为内部限流器配置
	limiterConfig := &ratelimit.LimiterConfig{
		MaxConcurrency:      config.MaxConcurrency,
		WaitTimeout:         config.WaitTimeout,
		EnableDegradation:   config.EnableDegradation,
		DegradationRate:     config.DegradationRate,
		EnableMetrics:       true,
		EnableDynamicAdjust: config.EnableDynamicAdjust,
		AdjustInterval:      config.AdjustInterval,
		AdjustThreshold:     config.AdjustThreshold,
	}
	
	// 根据策略设置限流器类型
	switch config.Strategy {
	case TokenBucket:
		limiterConfig.Type = ratelimit.TypeTokenBucket
	case Combined:
		limiterConfig.Type = ratelimit.TypeCombined
	default:
		limiterConfig.Type = ratelimit.TypeTokenBucket
	}
	
	// 设置令牌桶配置
	if config.Strategy == TokenBucket || config.Strategy == Combined {
		limiterConfig.TokenBucket = &ratelimit.TokenBucketConfig{
			QPS:            config.Rate,
			Burst:          config.Burst,
			FillInterval:   time.Second,
			MaxConcurrency: config.MaxConcurrency,
			WaitTimeout:    config.WaitTimeout,
		}
	}
	
	// 创建限流器
	limiter, err := ratelimit.NewLimiter(limiterConfig)
	if err != nil {
		return nil, fmt.Errorf("创建限流器失败: %w", err)
	}
	
	return &CustomRateLimiterAdapter{
		limiter: limiter,
	}, nil
}

func (c *CustomRateLimiterAdapter) Allow() bool {
	return c.limiter.Allow()
}

func (c *CustomRateLimiterAdapter) AllowN(n int64) bool {
	return c.limiter.AllowN(n)
}

func (c *CustomRateLimiterAdapter) Wait(ctx context.Context) error {
	return c.limiter.Wait(ctx)
}

func (c *CustomRateLimiterAdapter) WaitN(ctx context.Context, n int64) error {
	return c.limiter.WaitN(ctx, n)
}

func (c *CustomRateLimiterAdapter) Done() {
	c.limiter.Done()
}

func (c *CustomRateLimiterAdapter) DoneN(n int64) {
	c.limiter.DoneN(n)
}

func (c *CustomRateLimiterAdapter) GetStats() interface{} {
	return c.limiter.GetStats()
}

func (c *CustomRateLimiterAdapter) Reset() {
	c.limiter.Reset()
}

func (c *CustomRateLimiterAdapter) Start() error {
	return c.limiter.Start()
}

func (c *CustomRateLimiterAdapter) Stop() {
	c.limiter.Stop()
}

// TokenBucketLimiter 为了向后兼容保留的令牌桶限流器（已废弃）
// 请使用 CustomRateLimiterAdapter 替代
type TokenBucketLimiter struct {
	adapter *CustomRateLimiterAdapter
}

func NewTokenBucketLimiter(rate, capacity int) *TokenBucketLimiter {
	config := &RateLimitConfig{
		Strategy: TokenBucket,
		Enabled:  true,
		Rate:     rate,
		Burst:    capacity,
	}
	
	adapter, err := NewCustomRateLimiterAdapter(config)
	if err != nil {
		// 降级处理：返回一个基本的实现
		return &TokenBucketLimiter{adapter: nil}
	}
	
	adapter.Start()
	return &TokenBucketLimiter{adapter: adapter}
}

func (tb *TokenBucketLimiter) Allow() bool {
	if tb.adapter == nil {
		return true // 降级处理
	}
	return tb.adapter.Allow()
}

func (tb *TokenBucketLimiter) AllowN(n int64) bool {
	if tb.adapter == nil {
		return true // 降级处理
	}
	return tb.adapter.AllowN(n)
}

func (tb *TokenBucketLimiter) Wait(ctx context.Context) error {
	if tb.adapter == nil {
		return nil // 降级处理
	}
	return tb.adapter.Wait(ctx)
}

func (tb *TokenBucketLimiter) WaitN(ctx context.Context, n int64) error {
	if tb.adapter == nil {
		return nil
	}
	return tb.adapter.WaitN(ctx, n)
}

func (tb *TokenBucketLimiter) Done() {
	if tb.adapter != nil {
		tb.adapter.Done()
	}
}

func (tb *TokenBucketLimiter) DoneN(n int64) {
	if tb.adapter != nil {
		tb.adapter.DoneN(n)
	}
}

func (tb *TokenBucketLimiter) GetStats() interface{} {
	if tb.adapter == nil {
		return nil
	}
	return tb.adapter.GetStats()
}

func (tb *TokenBucketLimiter) Reset() {
	if tb.adapter != nil {
		tb.adapter.Reset()
	}
}

func (tb *TokenBucketLimiter) Start() error {
	if tb.adapter != nil {
		return tb.adapter.Start()
	}
	return nil
}

func (tb *TokenBucketLimiter) Stop() {
	if tb.adapter != nil {
		tb.adapter.Stop()
	}
}

// SlidingWindowLimiter 为了向后兼容保留的滑动窗口限流器（已废弃）
// 请使用 CustomRateLimiterAdapter 替代 
type SlidingWindowLimiter struct {
	adapter *CustomRateLimiterAdapter
}

func NewSlidingWindowLimiter(limit int, windowSize time.Duration) *SlidingWindowLimiter {
	config := &RateLimitConfig{
		Strategy:   SlidingWindow,
		Enabled:    true,
		Rate:       limit,
		WindowSize: windowSize,
	}
	
	adapter, err := NewCustomRateLimiterAdapter(config)
	if err != nil {
		return &SlidingWindowLimiter{adapter: nil}
	}
	
	adapter.Start()
	return &SlidingWindowLimiter{adapter: adapter}
}

func (sw *SlidingWindowLimiter) Allow() bool {
	if sw.adapter == nil {
		return true
	}
	return sw.adapter.Allow()
}

func (sw *SlidingWindowLimiter) AllowN(n int64) bool {
	if sw.adapter == nil {
		return true
	}
	return sw.adapter.AllowN(n)
}

func (sw *SlidingWindowLimiter) Wait(ctx context.Context) error {
	if sw.adapter == nil {
		return nil
	}
	return sw.adapter.Wait(ctx)
}

func (sw *SlidingWindowLimiter) WaitN(ctx context.Context, n int64) error {
	if sw.adapter == nil {
		return nil
	}
	return sw.adapter.WaitN(ctx, n)
}

func (sw *SlidingWindowLimiter) Done() {
	if sw.adapter != nil {
		sw.adapter.Done()
	}
}

func (sw *SlidingWindowLimiter) DoneN(n int64) {
	if sw.adapter != nil {
		sw.adapter.DoneN(n)
	}
}

func (sw *SlidingWindowLimiter) GetStats() interface{} {
	if sw.adapter == nil {
		return nil
	}
	return sw.adapter.GetStats()
}

func (sw *SlidingWindowLimiter) Reset() {
	if sw.adapter != nil {
		sw.adapter.Reset()
	}
}

func (sw *SlidingWindowLimiter) Start() error {
	if sw.adapter != nil {
		return sw.adapter.Start()
	}
	return nil
}

func (sw *SlidingWindowLimiter) Stop() {
	if sw.adapter != nil {
		sw.adapter.Stop()
	}
}

// RateLimitInterceptor 限流拦截器
type RateLimitInterceptor struct {
	config        *RateLimitConfig
	globalLimiter RateLimiter
	peerLimiters  map[string]RateLimiter
	mu            sync.RWMutex
}

func NewRateLimitInterceptor(config *RateLimitConfig) *RateLimitInterceptor {
	if config == nil {
		config = DefaultRateLimitConfig()
	}
	
	interceptor := &RateLimitInterceptor{
		config:       config,
		peerLimiters: make(map[string]RateLimiter),
	}
	
	// 创建全局限流器
	if config.GlobalLimit > 0 {
		interceptor.globalLimiter = interceptor.createLimiter(config.GlobalLimit, config.GlobalLimit/10)
	}
	
	return interceptor
}

func (r *RateLimitInterceptor) createLimiter(rate, burst int) RateLimiter {
	// 创建限流器配置
	config := &RateLimitConfig{
		Strategy:            r.config.Strategy,
		Enabled:             r.config.Enabled,
		PerPeer:             r.config.PerPeer,
		Rate:                rate,
		Burst:               burst,
		WindowSize:          r.config.WindowSize,
		GlobalLimit:         r.config.GlobalLimit,
		PeerLimit:           r.config.PeerLimit,
		MaxConcurrency:      r.config.MaxConcurrency,
		WaitTimeout:         r.config.WaitTimeout,
		EnableDegradation:   r.config.EnableDegradation,
		DegradationRate:     r.config.DegradationRate,
		EnableDynamicAdjust: r.config.EnableDynamicAdjust,
		AdjustInterval:      r.config.AdjustInterval,
		AdjustThreshold:     r.config.AdjustThreshold,
	}
	
	// 使用自定义限流器适配器
	adapter, err := NewCustomRateLimiterAdapter(config)
	if err != nil {
		// 降级处理：返回旧的令牌桶实现
		return NewTokenBucketLimiter(rate, burst)
	}
	
	adapter.Start()
	return adapter
}

func (r *RateLimitInterceptor) Type() InterceptorType {
	return TypeRateLimit
}

func (r *RateLimitInterceptor) Priority() int {
	return 300
}

func (r *RateLimitInterceptor) Name() string {
	return "ratelimit"
}

func (r *RateLimitInterceptor) ServerInterceptor() UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		if !r.config.Enabled {
			return handler(ctx, req)
		}

		// 检查全局限流
		var globalAllowed bool
		if r.globalLimiter != nil {
			globalAllowed = r.globalLimiter.Allow()
			if !globalAllowed {
				// 检查是否应该降级
				if adapter, ok := r.globalLimiter.(*CustomRateLimiterAdapter); ok {
					if adapter.limiter.ShouldDegrade() {
						// 返回降级响应而不是错误
						return &DegradedResponse{Message: "系统繁忙，请稍后重试"}, nil
					}
				}
				return nil, fmt.Errorf("全局限流: 请求过多")
			}
			// 标记全局请求开始
			defer r.globalLimiter.Done()
		}

		// 检查per-peer限流
		var peerLimiter RateLimiter
		if r.config.PerPeer && r.config.PeerLimit > 0 {
			peerLimiter = r.getPeerLimiter(info.Peer)
			if !peerLimiter.Allow() {
				// 检查是否应该降级
				if adapter, ok := peerLimiter.(*CustomRateLimiterAdapter); ok {
					if adapter.limiter.ShouldDegrade() {
						return &DegradedResponse{Message: fmt.Sprintf("Peer %s 繁忙，请稍后重试", info.Peer)}, nil
					}
				}
				return nil, fmt.Errorf("Peer限流 %s: 请求过多", info.Peer)
			}
			// 标记peer请求开始
			defer peerLimiter.Done()
		}

		return handler(ctx, req)
	}
}

func (r *RateLimitInterceptor) ClientInterceptor() UnaryClientInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		if !r.config.Enabled {
			return invoker(ctx, req)
		}

		// 客户端也可以进行限流，防止过度请求
		var globalAllowed bool
		if r.globalLimiter != nil {
			globalAllowed = r.globalLimiter.Allow()
			if !globalAllowed {
				// 客户端不进行降级处理，直接返回错误
				return nil, fmt.Errorf("客户端全局限流: 请求过多")
			}
			defer r.globalLimiter.Done()
		}

		// 检查per-peer限流
		var peerLimiter RateLimiter
		if r.config.PerPeer && r.config.PeerLimit > 0 {
			peerLimiter = r.getPeerLimiter(info.Peer)
			if !peerLimiter.Allow() {
				return nil, fmt.Errorf("客户端Peer限流 %s: 请求过多", info.Peer)
			}
			defer peerLimiter.Done()
		}

		return invoker(ctx, req)
	}
}

func (r *RateLimitInterceptor) getPeerLimiter(peer string) RateLimiter {
	r.mu.RLock()
	limiter, exists := r.peerLimiters[peer]
	r.mu.RUnlock()
	
	if exists {
		return limiter
	}
	
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 双重检查
	if limiter, exists := r.peerLimiters[peer]; exists {
		return limiter
	}
	
	// 创建新的peer限流器
	burst := r.config.PeerLimit / 10
	if burst < 1 {
		burst = 1
	}
	limiter = r.createLimiter(r.config.PeerLimit, burst)
	r.peerLimiters[peer] = limiter
	
	return limiter
}

// GetStats 获取限流统计信息
func (r *RateLimitInterceptor) GetStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	stats := make(map[string]interface{})
	
	// 全局限流器统计
	if r.globalLimiter != nil {
		stats["global"] = r.globalLimiter.GetStats()
	}
	
	// Peer限流器统计
	peerStats := make(map[string]interface{})
	for peer, limiter := range r.peerLimiters {
		peerStats[peer] = limiter.GetStats()
	}
	stats["peers"] = peerStats
	
	return stats
}

// Reset 重置限流器状态
func (r *RateLimitInterceptor) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 重置全局限流器
	if r.globalLimiter != nil {
		r.globalLimiter.Reset()
	}
	
	// 重置所有peer限流器
	for _, limiter := range r.peerLimiters {
		limiter.Reset()
	}
}

// Stop 停止限流拦截器
func (r *RateLimitInterceptor) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 停止全局限流器
	if r.globalLimiter != nil {
		r.globalLimiter.Stop()
	}
	
	// 停止所有peer限流器
	for _, limiter := range r.peerLimiters {
		limiter.Stop()
	}
}

// 工厂函数
func NewServerRateLimitInterceptor(config *RateLimitConfig) UnaryServerInterceptor {
	interceptor := NewRateLimitInterceptor(config)
	return interceptor.ServerInterceptor()
}

func NewClientRateLimitInterceptor(config *RateLimitConfig) UnaryClientInterceptor {
	interceptor := NewRateLimitInterceptor(config)
	return interceptor.ClientInterceptor()
}