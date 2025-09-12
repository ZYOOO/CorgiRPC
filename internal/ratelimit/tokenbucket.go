// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 令牌桶限流算法 - 并发安全的自定义实现
package ratelimit

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// TokenBucketConfig 令牌桶配置
type TokenBucketConfig struct {
	// QPS 每秒生成的令牌数量（Query Per Second）
	QPS int `json:"qps"`
	
	// Burst 桶的容量，支持突发流量
	// 当流量较低时，桶中会积累令牌，突发时可以消费这些令牌
	Burst int `json:"burst"`
	
	// FillInterval 填充令牌的时间间隔
	// 默认为1秒，表示每秒填充QPS个令牌
	FillInterval time.Duration `json:"fill_interval"`
	
	// MaxConcurrency 最大并发数限制
	// 0表示不限制并发数
	MaxConcurrency int64 `json:"max_concurrency"`
	
	// WaitTimeout 等待令牌的超时时间
	WaitTimeout time.Duration `json:"wait_timeout"`
}

// DefaultTokenBucketConfig 返回默认的令牌桶配置
func DefaultTokenBucketConfig() *TokenBucketConfig {
	return &TokenBucketConfig{
		QPS:            1000,              // 1000 QPS
		Burst:          100,               // 100突发容量
		FillInterval:   time.Second,       // 每秒填充
		MaxConcurrency: 0,                 // 不限制并发
		WaitTimeout:    100 * time.Millisecond, // 100ms等待超时
	}
}

// Validate 验证配置的有效性
func (config *TokenBucketConfig) Validate() error {
	if config.QPS <= 0 {
		return fmt.Errorf("QPS必须大于0")
	}
	if config.Burst <= 0 {
		return fmt.Errorf("Burst必须大于0")
	}
	if config.FillInterval <= 0 {
		return fmt.Errorf("FillInterval必须大于0")
	}
	if config.MaxConcurrency < 0 {
		return fmt.Errorf("MaxConcurrency不能为负数")
	}
	if config.WaitTimeout < 0 {
		return fmt.Errorf("WaitTimeout不能为负数")
	}
	return nil
}

// TokenBucket 令牌桶限流器
// 使用原子操作和时间戳实现无锁的高并发令牌桶算法
type TokenBucket struct {
	config *TokenBucketConfig
	
	// 令牌桶状态（使用原子操作）
	tokens    int64 // 当前令牌数量，使用原子操作
	capacity  int64 // 桶的容量
	qps       int64 // 每秒生成令牌数
	
	// 时间相关（使用原子操作）
	lastUpdate int64 // 最后更新时间（纳秒时间戳）
	interval   int64 // 填充间隔（纳秒）
	
	// 并发控制
	currentConcurrency int64    // 当前并发数
	maxConcurrency     int64    // 最大并发数
	concurrencyMutex   sync.Mutex // 并发计数器保护
	
	// 统计信息
	totalRequests  int64 // 总请求数
	allowedCount   int64 // 允许通过的请求数
	rejectedCount  int64 // 拒绝的请求数
	concurrencyRejects int64 // 因并发限制拒绝的请求数
	
	// 生命周期
	started bool
	stopCh  chan struct{}
	once    sync.Once
}

// NewTokenBucket 创建新的令牌桶
func NewTokenBucket(config *TokenBucketConfig) (*TokenBucket, error) {
	if config == nil {
		config = DefaultTokenBucketConfig()
	}
	
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("无效的令牌桶配置: %w", err)
	}
	
	now := time.Now().UnixNano()
	
	tb := &TokenBucket{
		config:     config,
		tokens:     int64(config.Burst), // 初始填满令牌桶
		capacity:   int64(config.Burst),
		qps:        int64(config.QPS),
		lastUpdate: now,
		interval:   config.FillInterval.Nanoseconds(),
		maxConcurrency: config.MaxConcurrency,
		currentConcurrency: 0,
		totalRequests:  0,
		allowedCount:   0,
		rejectedCount:  0,
		concurrencyRejects: 0,
		started: false,
		stopCh:  make(chan struct{}),
	}
	
	return tb, nil
}

// Start 启动令牌桶（如果需要后台填充）
func (tb *TokenBucket) Start() {
	tb.once.Do(func() {
		tb.started = true
		// 当前实现使用按需填充，不需要后台goroutine
		// 如果需要定期填充，可以在这里启动goroutine
	})
}

// Stop 停止令牌桶
func (tb *TokenBucket) Stop() {
	if tb.started {
		close(tb.stopCh)
	}
}

// Allow 尝试获取一个令牌
// 如果成功获取令牌，返回true；否则返回false
func (tb *TokenBucket) Allow() bool {
	return tb.AllowN(1)
}

// AllowN 尝试获取n个令牌
// 使用原子操作和CAS保证并发安全
func (tb *TokenBucket) AllowN(n int64) bool {
	if n <= 0 {
		return true
	}
	
	atomic.AddInt64(&tb.totalRequests, 1)
	
	// 检查并发限制
	if !tb.checkConcurrency() {
		atomic.AddInt64(&tb.concurrencyRejects, 1)
		atomic.AddInt64(&tb.rejectedCount, 1)
		return false
	}
	
	// 填充令牌（原子操作）
	tb.refillTokens()
	
	// 尝试获取令牌（使用CAS操作保证原子性）
	for {
		currentTokens := atomic.LoadInt64(&tb.tokens)
		if currentTokens < n {
			// 令牌不足，拒绝请求
			tb.releaseConcurrency()
			atomic.AddInt64(&tb.rejectedCount, 1)
			return false
		}
		
		// 使用CAS原子操作尝试扣减令牌
		if atomic.CompareAndSwapInt64(&tb.tokens, currentTokens, currentTokens-n) {
			// 成功获取令牌
			atomic.AddInt64(&tb.allowedCount, 1)
			return true
		}
		// CAS失败，重试
	}
}

// Wait 等待获取一个令牌
// 如果无法立即获取，会等待直到获取到令牌或超时
func (tb *TokenBucket) Wait(ctx context.Context) error {
	return tb.WaitN(ctx, 1)
}

// WaitN 等待获取n个令牌
func (tb *TokenBucket) WaitN(ctx context.Context, n int64) error {
	if n <= 0 {
		return nil
	}
	
	// 设置超时
	timeout := tb.config.WaitTimeout
	if timeout <= 0 {
		timeout = 100 * time.Millisecond // 默认100ms超时
	}
	
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	
	// 使用较小的等待间隔进行重试
	ticker := time.NewTicker(1 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		if tb.AllowN(n) {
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

// checkConcurrency 检查并增加并发数
func (tb *TokenBucket) checkConcurrency() bool {
	if tb.maxConcurrency <= 0 {
		return true // 不限制并发
	}
	
	tb.concurrencyMutex.Lock()
	defer tb.concurrencyMutex.Unlock()
	
	if tb.currentConcurrency >= tb.maxConcurrency {
		return false
	}
	
	tb.currentConcurrency++
	return true
}

// releaseConcurrency 释放并发数
func (tb *TokenBucket) releaseConcurrency() {
	if tb.maxConcurrency <= 0 {
		return
	}
	
	tb.concurrencyMutex.Lock()
	defer tb.concurrencyMutex.Unlock()
	
	if tb.currentConcurrency > 0 {
		tb.currentConcurrency--
	}
}

// Done 完成请求，释放并发数
// 在请求完成后调用，用于释放并发计数
func (tb *TokenBucket) Done() {
	tb.releaseConcurrency()
}

// refillTokens 填充令牌（原子操作实现）
func (tb *TokenBucket) refillTokens() {
	now := time.Now().UnixNano()
	lastUpdate := atomic.LoadInt64(&tb.lastUpdate)
	
	// 计算需要添加的令牌数
	elapsed := now - lastUpdate
	if elapsed <= 0 {
		return
	}
	
	// 计算应该生成的令牌数
	// tokensToAdd = (elapsed / interval) * qps
	tokensToAdd := (elapsed * tb.qps) / tb.interval
	
	if tokensToAdd <= 0 {
		return
	}
	
	// 使用CAS更新最后更新时间
	if !atomic.CompareAndSwapInt64(&tb.lastUpdate, lastUpdate, now) {
		return // 其他goroutine已经更新了
	}
	
	// 原子地添加令牌，但不超过容量
	for {
		currentTokens := atomic.LoadInt64(&tb.tokens)
		newTokens := currentTokens + tokensToAdd
		if newTokens > tb.capacity {
			newTokens = tb.capacity
		}
		
		if newTokens == currentTokens {
			break // 无需更新
		}
		
		if atomic.CompareAndSwapInt64(&tb.tokens, currentTokens, newTokens) {
			break // 更新成功
		}
		// CAS失败，重试
	}
}

// GetStats 获取令牌桶统计信息
type TokenBucketStats struct {
	Config             *TokenBucketConfig `json:"config"`
	CurrentTokens      int64              `json:"current_tokens"`
	CurrentConcurrency int64              `json:"current_concurrency"`
	TotalRequests      int64              `json:"total_requests"`
	AllowedCount       int64              `json:"allowed_count"`
	RejectedCount      int64              `json:"rejected_count"`
	ConcurrencyRejects int64              `json:"concurrency_rejects"`
	AllowRate          float64            `json:"allow_rate"`
	RejectRate         float64            `json:"reject_rate"`
}

func (tb *TokenBucket) GetStats() *TokenBucketStats {
	totalRequests := atomic.LoadInt64(&tb.totalRequests)
	allowedCount := atomic.LoadInt64(&tb.allowedCount)
	rejectedCount := atomic.LoadInt64(&tb.rejectedCount)
	concurrencyRejects := atomic.LoadInt64(&tb.concurrencyRejects)
	
	var allowRate, rejectRate float64
	if totalRequests > 0 {
		allowRate = float64(allowedCount) / float64(totalRequests)
		rejectRate = float64(rejectedCount) / float64(totalRequests)
	}
	
	tb.concurrencyMutex.Lock()
	currentConcurrency := tb.currentConcurrency
	tb.concurrencyMutex.Unlock()
	
	return &TokenBucketStats{
		Config:             tb.config,
		CurrentTokens:      atomic.LoadInt64(&tb.tokens),
		CurrentConcurrency: currentConcurrency,
		TotalRequests:      totalRequests,
		AllowedCount:       allowedCount,
		RejectedCount:      rejectedCount,
		ConcurrencyRejects: concurrencyRejects,
		AllowRate:          allowRate,
		RejectRate:         rejectRate,
	}
}

// Reset 重置令牌桶状态
func (tb *TokenBucket) Reset() {
	now := time.Now().UnixNano()
	
	// 重置令牌数量
	atomic.StoreInt64(&tb.tokens, tb.capacity)
	atomic.StoreInt64(&tb.lastUpdate, now)
	
	// 重置统计信息
	atomic.StoreInt64(&tb.totalRequests, 0)
	atomic.StoreInt64(&tb.allowedCount, 0)
	atomic.StoreInt64(&tb.rejectedCount, 0)
	atomic.StoreInt64(&tb.concurrencyRejects, 0)
	
	// 重置并发计数
	tb.concurrencyMutex.Lock()
	tb.currentConcurrency = 0
	tb.concurrencyMutex.Unlock()
}

// UpdateConfig 更新配置（动态调整）
func (tb *TokenBucket) UpdateConfig(config *TokenBucketConfig) error {
	if config == nil {
		return fmt.Errorf("配置不能为nil")
	}
	
	if err := config.Validate(); err != nil {
		return fmt.Errorf("无效的配置: %w", err)
	}
	
	// 更新配置
	tb.config = config
	tb.capacity = int64(config.Burst)
	tb.qps = int64(config.QPS)
	tb.interval = config.FillInterval.Nanoseconds()
	tb.maxConcurrency = config.MaxConcurrency
	
	// 如果当前令牌数超过新的容量，则截断
	for {
		currentTokens := atomic.LoadInt64(&tb.tokens)
		if currentTokens <= tb.capacity {
			break
		}
		if atomic.CompareAndSwapInt64(&tb.tokens, currentTokens, tb.capacity) {
			break
		}
	}
	
	return nil
}

// String 返回令牌桶的字符串表示
func (tb *TokenBucket) String() string {
	stats := tb.GetStats()
	return fmt.Sprintf("TokenBucket{qps: %d, burst: %d, tokens: %d, concurrency: %d/%d, allow_rate: %.2f%%}", 
		tb.config.QPS, tb.config.Burst, stats.CurrentTokens, 
		stats.CurrentConcurrency, tb.maxConcurrency, stats.AllowRate*100)
}