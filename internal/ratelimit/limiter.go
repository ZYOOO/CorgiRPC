// Copyright 2024 CorgiRPC Authors. All rights reserved.  
// 综合限流器 - 集成令牌桶和并发控制
package ratelimit

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// LimiterType 限流器类型
type LimiterType int

const (
	// TypeTokenBucket 令牌桶限流
	TypeTokenBucket LimiterType = iota
	// TypeConcurrency 并发数限流
	TypeConcurrency
	// TypeCombined 组合限流（令牌桶 + 并发数）
	TypeCombined
)

// String 返回限流器类型的字符串表示
func (lt LimiterType) String() string {
	switch lt {
	case TypeTokenBucket:
		return "token_bucket"
	case TypeConcurrency:
		return "concurrency"
	case TypeCombined:
		return "combined"
	default:
		return "unknown"
	}
}

// LimiterConfig 综合限流器配置
type LimiterConfig struct {
	// 限流器类型
	Type LimiterType `json:"type"`
	
	// 令牌桶配置
	TokenBucket *TokenBucketConfig `json:"token_bucket"`
	
	// 并发数限制
	MaxConcurrency int64 `json:"max_concurrency"`
	
	// 超时配置
	WaitTimeout time.Duration `json:"wait_timeout"`
	
	// 降级配置
	EnableDegradation bool   `json:"enable_degradation"` // 是否启用降级
	DegradationRate   float64 `json:"degradation_rate"`   // 降级比例 (0.0-1.0)
	
	// 监控配置  
	EnableMetrics bool `json:"enable_metrics"`
	
	// 动态调整配置
	EnableDynamicAdjust bool          `json:"enable_dynamic_adjust"`
	AdjustInterval      time.Duration `json:"adjust_interval"`
	AdjustThreshold     float64       `json:"adjust_threshold"` // 调整阈值
}

// DefaultLimiterConfig 返回默认限流器配置
func DefaultLimiterConfig() *LimiterConfig {
	return &LimiterConfig{
		Type:                TypeCombined,
		TokenBucket:         DefaultTokenBucketConfig(),
		MaxConcurrency:      1000,
		WaitTimeout:         100 * time.Millisecond,
		EnableDegradation:   true,
		DegradationRate:     0.1, // 10%降级
		EnableMetrics:       true,
		EnableDynamicAdjust: false,
		AdjustInterval:      30 * time.Second,
		AdjustThreshold:     0.8, // 80%使用率时调整
	}
}

// Validate 验证配置
func (config *LimiterConfig) Validate() error {
	if config.MaxConcurrency < 0 {
		return fmt.Errorf("最大并发数不能为负数")
	}
	if config.WaitTimeout < 0 {
		return fmt.Errorf("等待超时时间不能为负数")
	}
	if config.DegradationRate < 0 || config.DegradationRate > 1 {
		return fmt.Errorf("降级比例必须在0.0-1.0之间")
	}
	if config.AdjustThreshold < 0 || config.AdjustThreshold > 1 {
		return fmt.Errorf("调整阈值必须在0.0-1.0之间")
	}
	if config.TokenBucket != nil {
		if err := config.TokenBucket.Validate(); err != nil {
			return fmt.Errorf("令牌桶配置无效: %w", err)
		}
	}
	return nil
}

// Limiter 综合限流器
// 支持令牌桶限流、并发数限制、降级处理等功能
type Limiter struct {
	config *LimiterConfig
	
	// 令牌桶限流器
	tokenBucket *TokenBucket
	
	// 并发控制
	concurrencyMutex   sync.Mutex
	currentConcurrency int64
	maxConcurrency     int64
	
	// 统计信息（使用原子操作）
	totalRequests      int64 // 总请求数
	allowedRequests    int64 // 允许的请求数
	rejectedRequests   int64 // 拒绝的请求数 
	degradedRequests   int64 // 降级的请求数
	concurrencyRejects int64 // 因并发限制拒绝的请求数
	tokenRejects       int64 // 因令牌不足拒绝的请求数
	
	// 动态调整
	adjustMutex    sync.Mutex
	lastAdjust     time.Time
	adjustStopCh   chan struct{}
	adjustStarted  bool
	
	// 生命周期
	started bool
	stopCh  chan struct{}
	once    sync.Once
}

// NewLimiter 创建新的限流器
func NewLimiter(config *LimiterConfig) (*Limiter, error) {
	if config == nil {
		config = DefaultLimiterConfig()
	}
	
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("无效的限流器配置: %w", err)
	}
	
	limiter := &Limiter{
		config:             config,
		maxConcurrency:     config.MaxConcurrency,
		currentConcurrency: 0,
		totalRequests:      0,
		allowedRequests:    0,
		rejectedRequests:   0,
		degradedRequests:   0,
		concurrencyRejects: 0,
		tokenRejects:       0,
		lastAdjust:         time.Now(),
		adjustStopCh:       make(chan struct{}),
		adjustStarted:      false,
		started:            false,
		stopCh:             make(chan struct{}),
	}
	
	// 创建令牌桶（如果需要）
	if config.Type == TypeTokenBucket || config.Type == TypeCombined {
		if config.TokenBucket == nil {
			return nil, fmt.Errorf("令牌桶配置不能为空")
		}
		
		var err error
		limiter.tokenBucket, err = NewTokenBucket(config.TokenBucket)
		if err != nil {
			return nil, fmt.Errorf("创建令牌桶失败: %w", err)
		}
	}
	
	return limiter, nil
}

// Start 启动限流器
func (l *Limiter) Start() error {
	l.once.Do(func() {
		l.started = true
		
		// 启动令牌桶
		if l.tokenBucket != nil {
			l.tokenBucket.Start()
		}
		
		// 启动动态调整（如果启用）
		if l.config.EnableDynamicAdjust {
			go l.dynamicAdjustLoop()
		}
	})
	
	return nil
}

// Stop 停止限流器
func (l *Limiter) Stop() {
	if l.started {
		close(l.stopCh)
		
		if l.tokenBucket != nil {
			l.tokenBucket.Stop()
		}
		
		if l.adjustStarted {
			close(l.adjustStopCh)
		}
	}
}

// Allow 检查是否允许请求通过
func (l *Limiter) Allow() bool {
	return l.AllowN(1)
}

// AllowN 检查是否允许n个请求通过
func (l *Limiter) AllowN(n int64) bool {
	if n <= 0 {
		return true
	}
	
	atomic.AddInt64(&l.totalRequests, n)
	
	// 根据配置类型进行不同的限流检查
	switch l.config.Type {
	case TypeTokenBucket:
		return l.checkTokenBucket(n)
	case TypeConcurrency:
		return l.checkConcurrency(n)
	case TypeCombined:
		return l.checkCombined(n)
	default:
		return false
	}
}

// Wait 等待直到允许请求通过
func (l *Limiter) Wait(ctx context.Context) error {
	return l.WaitN(ctx, 1)
}

// WaitN 等待直到允许n个请求通过
func (l *Limiter) WaitN(ctx context.Context, n int64) error {
	if n <= 0 {
		return nil
	}
	
	timeout := l.config.WaitTimeout
	if timeout <= 0 {
		timeout = 100 * time.Millisecond
	}
	
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	
	ticker := time.NewTicker(1 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		if l.AllowN(n) {
			return nil
		}
		
		select {
		case <-waitCtx.Done():
			return waitCtx.Err()
		case <-ticker.C:
			// 继续重试
		}
	}
}

// checkTokenBucket 检查令牌桶限流
func (l *Limiter) checkTokenBucket(n int64) bool {
	if l.tokenBucket == nil {
		return false
	}
	
	if l.tokenBucket.AllowN(n) {
		atomic.AddInt64(&l.allowedRequests, n)
		return true
	}
	
	atomic.AddInt64(&l.tokenRejects, n)
	atomic.AddInt64(&l.rejectedRequests, n)
	return false
}

// checkConcurrency 检查并发数限流
func (l *Limiter) checkConcurrency(n int64) bool {
	if l.maxConcurrency <= 0 {
		atomic.AddInt64(&l.allowedRequests, n)
		return true // 不限制并发
	}
	
	l.concurrencyMutex.Lock()
	defer l.concurrencyMutex.Unlock()
	
	if l.currentConcurrency+n > l.maxConcurrency {
		atomic.AddInt64(&l.concurrencyRejects, n)
		atomic.AddInt64(&l.rejectedRequests, n)
		return false
	}
	
	l.currentConcurrency += n
	atomic.AddInt64(&l.allowedRequests, n)
	return true
}

// checkCombined 检查组合限流（令牌桶 + 并发数）
func (l *Limiter) checkCombined(n int64) bool {
	// 首先检查令牌桶
	if l.tokenBucket != nil && !l.tokenBucket.AllowN(n) {
		atomic.AddInt64(&l.tokenRejects, n)
		atomic.AddInt64(&l.rejectedRequests, n)
		return false
	}
	
	// 然后检查并发数
	if l.maxConcurrency > 0 {
		l.concurrencyMutex.Lock()
		defer l.concurrencyMutex.Unlock()
		
		if l.currentConcurrency+n > l.maxConcurrency {
			// 令牌桶已经扣减了令牌，这里需要归还
			if l.tokenBucket != nil {
				// 注意：这里简化处理，实际场景中可能需要更复杂的补偿机制
			}
			atomic.AddInt64(&l.concurrencyRejects, n)
			atomic.AddInt64(&l.rejectedRequests, n)
			return false
		}
		
		l.currentConcurrency += n
	}
	
	atomic.AddInt64(&l.allowedRequests, n)
	return true
}

// Done 标记请求完成，释放资源
func (l *Limiter) Done() {
	l.DoneN(1)
}

// DoneN 标记n个请求完成
func (l *Limiter) DoneN(n int64) {
	if n <= 0 {
		return
	}
	
	// 释放令牌桶并发计数
	if l.tokenBucket != nil {
		for i := int64(0); i < n; i++ {
			l.tokenBucket.Done()
		}
	}
	
	// 释放限流器并发计数
	if l.maxConcurrency > 0 {
		l.concurrencyMutex.Lock()
		defer l.concurrencyMutex.Unlock()
		
		l.currentConcurrency -= n
		if l.currentConcurrency < 0 {
			l.currentConcurrency = 0
		}
	}
}

// ShouldDegrade 检查是否应该降级
func (l *Limiter) ShouldDegrade() bool {
	if !l.config.EnableDegradation {
		return false
	}
	
	// 简单的降级策略：基于随机数
	// 实际项目中可以根据系统负载、错误率等指标进行更智能的判断
	stats := l.GetStats()
	if stats.RejectRate > l.config.AdjustThreshold {
		return fastRand() < l.config.DegradationRate
	}
	
	return false
}

// GetStats 获取限流器统计信息  
type LimiterStats struct {
	Config               *LimiterConfig `json:"config"`
	CurrentConcurrency   int64          `json:"current_concurrency"`
	TotalRequests        int64          `json:"total_requests"`
	AllowedRequests      int64          `json:"allowed_requests"`
	RejectedRequests     int64          `json:"rejected_requests"`
	DegradedRequests     int64          `json:"degraded_requests"`
	ConcurrencyRejects   int64          `json:"concurrency_rejects"`
	TokenRejects         int64          `json:"token_rejects"`
	AllowRate            float64        `json:"allow_rate"`
	RejectRate           float64        `json:"reject_rate"`
	DegradationRate      float64        `json:"degradation_rate"`
	TokenBucketStats     *TokenBucketStats `json:"token_bucket_stats,omitempty"`
}

func (l *Limiter) GetStats() *LimiterStats {
	totalRequests := atomic.LoadInt64(&l.totalRequests)
	allowedRequests := atomic.LoadInt64(&l.allowedRequests)
	rejectedRequests := atomic.LoadInt64(&l.rejectedRequests)
	degradedRequests := atomic.LoadInt64(&l.degradedRequests)
	concurrencyRejects := atomic.LoadInt64(&l.concurrencyRejects)
	tokenRejects := atomic.LoadInt64(&l.tokenRejects)
	
	var allowRate, rejectRate, degradationRate float64
	if totalRequests > 0 {
		allowRate = float64(allowedRequests) / float64(totalRequests)
		rejectRate = float64(rejectedRequests) / float64(totalRequests)
		degradationRate = float64(degradedRequests) / float64(totalRequests)
	}
	
	l.concurrencyMutex.Lock()
	currentConcurrency := l.currentConcurrency
	l.concurrencyMutex.Unlock()
	
	stats := &LimiterStats{
		Config:             l.config,
		CurrentConcurrency: currentConcurrency,
		TotalRequests:      totalRequests,
		AllowedRequests:    allowedRequests,
		RejectedRequests:   rejectedRequests,
		DegradedRequests:   degradedRequests,
		ConcurrencyRejects: concurrencyRejects,
		TokenRejects:       tokenRejects,
		AllowRate:          allowRate,
		RejectRate:         rejectRate,
		DegradationRate:    degradationRate,
	}
	
	if l.tokenBucket != nil {
		stats.TokenBucketStats = l.tokenBucket.GetStats()
	}
	
	return stats
}

// UpdateConfig 动态更新配置
func (l *Limiter) UpdateConfig(config *LimiterConfig) error {
	if config == nil {
		return fmt.Errorf("配置不能为nil")
	}
	
	if err := config.Validate(); err != nil {
		return fmt.Errorf("无效的配置: %w", err)
	}
	
	// 更新基本配置
	l.config = config
	l.maxConcurrency = config.MaxConcurrency
	
	// 更新令牌桶配置
	if l.tokenBucket != nil && config.TokenBucket != nil {
		if err := l.tokenBucket.UpdateConfig(config.TokenBucket); err != nil {
			return fmt.Errorf("更新令牌桶配置失败: %w", err)
		}
	}
	
	return nil
}

// Reset 重置限流器状态
func (l *Limiter) Reset() {
	// 重置统计信息
	atomic.StoreInt64(&l.totalRequests, 0)
	atomic.StoreInt64(&l.allowedRequests, 0)
	atomic.StoreInt64(&l.rejectedRequests, 0)
	atomic.StoreInt64(&l.degradedRequests, 0)
	atomic.StoreInt64(&l.concurrencyRejects, 0)
	atomic.StoreInt64(&l.tokenRejects, 0)
	
	// 重置并发计数
	l.concurrencyMutex.Lock()
	l.currentConcurrency = 0
	l.concurrencyMutex.Unlock()
	
	// 重置令牌桶
	if l.tokenBucket != nil {
		l.tokenBucket.Reset()
	}
}

// dynamicAdjustLoop 动态调整循环
func (l *Limiter) dynamicAdjustLoop() {
	l.adjustStarted = true
	interval := l.config.AdjustInterval
	if interval <= 0 {
		interval = 30 * time.Second
	}
	
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-l.adjustStopCh:
			return
		case <-ticker.C:
			l.performDynamicAdjust()
		}
	}
}

// performDynamicAdjust 执行动态调整
func (l *Limiter) performDynamicAdjust() {
	l.adjustMutex.Lock()
	defer l.adjustMutex.Unlock()
	
	stats := l.GetStats()
	
	// 简单的动态调整策略：根据拒绝率调整QPS
	if stats.RejectRate > l.config.AdjustThreshold && l.tokenBucket != nil {
		// 降低QPS
		newQPS := int(float64(l.tokenBucket.config.QPS) * 0.9)
		if newQPS < 1 {
			newQPS = 1
		}
		newConfig := *l.tokenBucket.config
		newConfig.QPS = newQPS
		l.tokenBucket.UpdateConfig(&newConfig)
	} else if stats.RejectRate < l.config.AdjustThreshold*0.5 && l.tokenBucket != nil {
		// 适当提高QPS
		newQPS := int(float64(l.tokenBucket.config.QPS) * 1.1)
		newConfig := *l.tokenBucket.config
		newConfig.QPS = newQPS
		l.tokenBucket.UpdateConfig(&newConfig)
	}
	
	l.lastAdjust = time.Now()
}

// String 返回限流器的字符串表示
func (l *Limiter) String() string {
	stats := l.GetStats()
	return fmt.Sprintf("Limiter{type: %s, concurrency: %d/%d, allow_rate: %.2f%%, reject_rate: %.2f%%}",
		l.config.Type, stats.CurrentConcurrency, l.maxConcurrency, 
		stats.AllowRate*100, stats.RejectRate*100)
}

// 简单的快速随机数生成器（用于降级决策）
var randState int64 = 1

func fastRand() float64 {
	randState = randState*1103515245 + 12345
	return float64(randState&0x7fffffff) / float64(0x7fffffff)
}