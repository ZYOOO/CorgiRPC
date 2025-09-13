// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 熔断器实现 - 基于滑动窗口统计的三状态熔断器
package breaker

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/observability"
)

// State 熔断器状态
type State int32

const (
	// StateClosed 关闭状态 - 正常工作
	StateClosed State = iota
	// StateOpen 打开状态 - 熔断器开启，拒绝所有请求
	StateOpen
	// StateHalfOpen 半开状态 - 允许少量探测请求
	StateHalfOpen
)

// String 返回状态的字符串表示
func (s State) String() string {
	switch s {
	case StateClosed:
		return "Closed"
	case StateOpen:
		return "Open"
	case StateHalfOpen:
		return "HalfOpen"
	default:
		return "Unknown"
	}
}

// BreakerConfig 熔断器配置
type BreakerConfig struct {
	// Name 熔断器名称
	Name string `json:"name"`
	
	// 触发熔断的条件
	ErrorThreshold float64 `json:"error_threshold"` // 错误率阈值 (0.0-1.0)
	SlowThreshold  float64 `json:"slow_threshold"`  // 慢请求率阈值 (0.0-1.0)
	MinRequests    int64   `json:"min_requests"`    // 触发熔断的最小请求数
	
	// 时间配置
	WindowConfig    *SlidingWindowConfig `json:"window_config"`     // 滑动窗口配置
	OpenTimeout     time.Duration        `json:"open_timeout"`      // 熔断器打开后的超时时间
	HalfOpenMaxRequests int64            `json:"halfopen_max_requests"` // 半开状态最大请求数
	
	// 其他配置
	SlowCallDuration time.Duration `json:"slow_call_duration"` // 慢调用阈值
	Enabled          bool          `json:"enabled"`            // 是否启用熔断器
	
	// 可观测性
	ObsManager *observability.Manager `json:"-"` // 可观测性管理器
}

// DefaultBreakerConfig 返回默认的熔断器配置
func DefaultBreakerConfig() *BreakerConfig {
	return &BreakerConfig{
		Name:                "default-breaker",
		ErrorThreshold:      0.5,                              // 50%错误率
		SlowThreshold:       0.5,                              // 50%慢请求率
		MinRequests:         20,                               // 最少20个请求
		WindowConfig:        DefaultSlidingWindowConfig(),     // 默认滑动窗口配置
		OpenTimeout:         30 * time.Second,                 // 30秒后尝试半开
		HalfOpenMaxRequests: 3,                                // 半开状态最多3个探测请求
		SlowCallDuration:    500 * time.Millisecond,           // 500ms慢调用阈值
		Enabled:             true,                             // 默认启用
		ObsManager:          observability.GetDefaultManager(), // 默认可观测性管理器
	}
}

// Validate 验证配置的有效性
func (config *BreakerConfig) Validate() error {
	if config.Name == "" {
		return fmt.Errorf("熔断器名称不能为空")
	}
	if config.ErrorThreshold < 0 || config.ErrorThreshold > 1 {
		return fmt.Errorf("错误率阈值必须在0-1之间")
	}
	if config.SlowThreshold < 0 || config.SlowThreshold > 1 {
		return fmt.Errorf("慢请求率阈值必须在0-1之间")
	}
	if config.MinRequests <= 0 {
		return fmt.Errorf("最小请求数必须大于0")
	}
	if config.OpenTimeout <= 0 {
		return fmt.Errorf("熔断器开启超时时间必须大于0")
	}
	if config.HalfOpenMaxRequests <= 0 {
		return fmt.Errorf("半开状态最大请求数必须大于0")
	}
	if config.SlowCallDuration <= 0 {
		return fmt.Errorf("慢调用阈值必须大于0")
	}
	
	// 验证滑动窗口配置
	if config.WindowConfig != nil {
		if err := config.WindowConfig.Validate(); err != nil {
			return fmt.Errorf("滑动窗口配置无效: %w", err)
		}
	}
	
	return nil
}

// CircuitBreaker 熔断器结构
type CircuitBreaker struct {
	config *BreakerConfig
	
	// 状态管理
	state          int32     // 原子操作的状态
	stateChangedAt time.Time // 状态改变时间
	stateGeneration int64    // 状态代数，用于检测状态变化
	
	// 并发控制
	mutex sync.RWMutex
	
	// 滑动窗口统计
	slidingWindow *SlidingWindow
	
	// 半开状态统计
	halfOpenRequests int64 // 半开状态当前请求数
	halfOpenSuccess  int64 // 半开状态成功请求数
	halfOpenFailure  int64 // 半开状态失败请求数
	
	// 可观测性
	obsManager *observability.Manager
	
	// 生命周期管理
	started bool
	stopCh  chan struct{}
}

// NewCircuitBreaker 创建新的熔断器
func NewCircuitBreaker(config *BreakerConfig) (*CircuitBreaker, error) {
	if config == nil {
		config = DefaultBreakerConfig()
	}
	
	if err := config.Validate(); err != nil {
		return nil, err
	}
	
	// 创建滑动窗口
	slidingWindow, err := NewSlidingWindow(config.WindowConfig)
	if err != nil {
		return nil, fmt.Errorf("创建滑动窗口失败: %w", err)
	}
	
	// 更新滑动窗口的慢请求阈值
	if config.WindowConfig.SlowThreshold != config.SlowCallDuration {
		config.WindowConfig.SlowThreshold = config.SlowCallDuration
	}
	
	cb := &CircuitBreaker{
		config:          config,
		state:           int32(StateClosed), // 初始为关闭状态
		stateChangedAt:  time.Now(),
		stateGeneration: 1,
		slidingWindow:   slidingWindow,
		obsManager:      config.ObsManager,
		stopCh:          make(chan struct{}),
	}
	
	return cb, nil
}

// Start 启动熔断器
func (cb *CircuitBreaker) Start() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	
	if cb.started {
		return
	}
	
	cb.started = true
	
	// 启动状态检查goroutine
	go cb.stateCheckLoop()
}

// Stop 停止熔断器
func (cb *CircuitBreaker) Stop() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	
	if !cb.started {
		return
	}
	
	cb.started = false
	close(cb.stopCh)
}

// Call 执行带熔断保护的调用
func (cb *CircuitBreaker) Call(ctx context.Context, fn func() (interface{}, error)) (interface{}, error) {
	// 检查熔断器是否启用
	if !cb.config.Enabled {
		return fn()
	}
	
	generation := cb.getStateGeneration()
	
	// 检查是否允许请求
	if !cb.allowRequest() {
		// 记录拒绝指标
		cb.slidingWindow.Record(MetricReject, 0)
		cb.recordBreakerStateChange()
		return nil, fmt.Errorf("熔断器 %s 状态为 %s，拒绝请求", cb.config.Name, cb.getCurrentState().String())
	}
	
	// 如果是半开状态，增加半开请求计数
	if cb.getCurrentState() == StateHalfOpen {
		atomic.AddInt64(&cb.halfOpenRequests, 1)
	}
	
	// 执行实际调用
	startTime := time.Now()
	result, err := fn()
	latency := time.Since(startTime)
	
	// 记录调用结果
	cb.recordCallResult(err, latency, generation)
	
	return result, err
}

// allowRequest 判断是否允许请求
func (cb *CircuitBreaker) allowRequest() bool {
	state := cb.getCurrentState()
	
	switch state {
	case StateClosed:
		return true
	case StateOpen:
		// 检查是否到了半开时间
		cb.mutex.RLock()
		shouldTryHalfOpen := time.Since(cb.stateChangedAt) >= cb.config.OpenTimeout
		cb.mutex.RUnlock()
		
		if shouldTryHalfOpen {
			return cb.transitionToHalfOpen()
		}
		return false
	case StateHalfOpen:
		// 检查半开状态是否还能接受请求
		currentRequests := atomic.LoadInt64(&cb.halfOpenRequests)
		return currentRequests < cb.config.HalfOpenMaxRequests
	default:
		return false
	}
}

// recordCallResult 记录调用结果
func (cb *CircuitBreaker) recordCallResult(err error, latency time.Duration, generation int64) {
	var metricType MetricType
	
	if err != nil {
		// 简单判断：如果包含timeout，认为是超时
		if isTimeoutError(err) {
			metricType = MetricTimeout
		} else {
			metricType = MetricFailure
		}
	} else {
		metricType = MetricSuccess
	}
	
	// 记录到滑动窗口
	cb.slidingWindow.Record(metricType, latency)
	
	// 如果是半开状态，更新半开统计
	if cb.getCurrentState() == StateHalfOpen {
		if generation == cb.getStateGeneration() { // 确保状态没有变化
			if err != nil {
				atomic.AddInt64(&cb.halfOpenFailure, 1)
			} else {
				atomic.AddInt64(&cb.halfOpenSuccess, 1)
			}
			
			// 检查是否应该改变状态
			cb.checkHalfOpenState()
		}
	}
	
	// 检查是否应该触发熔断
	cb.checkAndUpdateState()
	
	// 记录指标
	cb.recordBreakerStateChange()
}

// getCurrentState 获取当前状态
func (cb *CircuitBreaker) getCurrentState() State {
	return State(atomic.LoadInt32(&cb.state))
}

// getStateGeneration 获取状态代数
func (cb *CircuitBreaker) getStateGeneration() int64 {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()
	return cb.stateGeneration
}

// setState 设置状态
func (cb *CircuitBreaker) setState(newState State) {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	
	oldState := State(atomic.LoadInt32(&cb.state))
	if oldState == newState {
		return
	}
	
	atomic.StoreInt32(&cb.state, int32(newState))
	cb.stateChangedAt = time.Now()
	cb.stateGeneration++
	
	// 状态转换时重置相关计数器
	switch newState {
	case StateHalfOpen:
		atomic.StoreInt64(&cb.halfOpenRequests, 0)
		atomic.StoreInt64(&cb.halfOpenSuccess, 0)
		atomic.StoreInt64(&cb.halfOpenFailure, 0)
	case StateClosed:
		// 转换到关闭状态时，可以选择重置统计窗口
		// cb.slidingWindow.Reset()
	}
	
	// 记录状态变化日志
	if cb.obsManager != nil {
		// 这里可以记录状态变化到日志或指标系统
		fmt.Printf("熔断器 %s 状态变化: %s -> %s\n", cb.config.Name, oldState.String(), newState.String())
	}
}

// transitionToHalfOpen 转换到半开状态
func (cb *CircuitBreaker) transitionToHalfOpen() bool {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	
	// 双重检查，确保还是Open状态
	if State(atomic.LoadInt32(&cb.state)) != StateOpen {
		return false
	}
	
	// 检查时间是否足够
	if time.Since(cb.stateChangedAt) < cb.config.OpenTimeout {
		return false
	}
	
	// 转换到半开状态
	atomic.StoreInt32(&cb.state, int32(StateHalfOpen))
	cb.stateChangedAt = time.Now()
	cb.stateGeneration++
	
	// 重置半开状态计数器
	atomic.StoreInt64(&cb.halfOpenRequests, 0)
	atomic.StoreInt64(&cb.halfOpenSuccess, 0)
	atomic.StoreInt64(&cb.halfOpenFailure, 0)
	
	return true
}

// checkHalfOpenState 检查半开状态是否应该转换
func (cb *CircuitBreaker) checkHalfOpenState() {
	if cb.getCurrentState() != StateHalfOpen {
		return
	}
	
	requests := atomic.LoadInt64(&cb.halfOpenRequests)
	success := atomic.LoadInt64(&cb.halfOpenSuccess)
	failure := atomic.LoadInt64(&cb.halfOpenFailure)
	
	// 如果达到了最大请求数或有足够的样本
	if requests >= cb.config.HalfOpenMaxRequests || (success+failure) >= cb.config.HalfOpenMaxRequests {
		totalProcessed := success + failure
		if totalProcessed > 0 {
			errorRate := float64(failure) / float64(totalProcessed)
			
			// 根据错误率决定状态转换
			if errorRate <= cb.config.ErrorThreshold {
				cb.setState(StateClosed) // 转换到关闭状态
			} else {
				cb.setState(StateOpen) // 重新打开熔断器
			}
		}
	}
}

// trySetState 尝试设置状态（CAS操作）
func (cb *CircuitBreaker) trySetState(from, to State) bool {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	
	if cb.getCurrentState() != from {
		return false
	}
	
	atomic.StoreInt32(&cb.state, int32(to))
	cb.stateChangedAt = time.Now()
	cb.stateGeneration++
	
	// 记录状态变化
	cb.recordBreakerStateChange()
	
	return true
}

// checkAndUpdateState 检查并更新状态（从Closed到Open的转换）
func (cb *CircuitBreaker) checkAndUpdateState() {
	if cb.getCurrentState() != StateClosed {
		return
	}
	
	snapshot := cb.slidingWindow.GetSnapshot()
	
	// 检查是否有足够的请求样本
	if snapshot.TotalRequests < cb.config.MinRequests {
		return
	}
	
	// 检查是否触发熔断条件
	shouldOpen := false
	
	// 错误率检查
	if snapshot.ErrorRate > cb.config.ErrorThreshold {
		shouldOpen = true
	}
	
	// 慢请求率检查
	if snapshot.SlowRate > cb.config.SlowThreshold {
		shouldOpen = true
	}
	
	if shouldOpen {
		cb.setState(StateOpen)
	}
}

// stateCheckLoop 状态检查循环
func (cb *CircuitBreaker) stateCheckLoop() {
	ticker := time.NewTicker(time.Second) // 每秒检查一次
	defer ticker.Stop()
	
	for {
		select {
		case <-cb.stopCh:
			return
		case <-ticker.C:
			cb.checkAndUpdateState()
		}
	}
}

// recordBreakerStateChange 记录熔断器状态变化指标
func (cb *CircuitBreaker) recordBreakerStateChange() {
	if cb.obsManager == nil {
		return
	}
	
	_ = cb.getCurrentState().String()
	// 记录指标：breaker_state{peer}
	// 这里可以扩展为具体的指标记录逻辑
	if metrics := cb.obsManager.GetMetrics(); metrics != nil {
		// 记录熔断器状态指标
		// metrics.RecordBreakerState(cb.config.Name, state)
	}
}

// GetState 获取当前状态
func (cb *CircuitBreaker) GetState() State {
	return cb.getCurrentState()
}

// Allow 检查是否允许请求通过
func (cb *CircuitBreaker) Allow() bool {
	state := cb.getCurrentState()
	
	switch state {
	case StateClosed:
		return true
	case StateOpen:
		// 检查是否超时可以转为半开状态
		cb.mutex.RLock()
		stateChangedAt := cb.stateChangedAt
		cb.mutex.RUnlock()
		
		if time.Since(stateChangedAt) > cb.config.OpenTimeout {
			// 尝试转换到半开状态
			if cb.trySetState(StateOpen, StateHalfOpen) {
				return true
			}
		}
		return false
	case StateHalfOpen:
		// 半开状态限制并发请求数
		current := atomic.LoadInt64(&cb.halfOpenRequests)
		if current >= cb.config.HalfOpenMaxRequests {
			return false
		}
		// 使用CAS操作原子递增
		return atomic.CompareAndSwapInt64(&cb.halfOpenRequests, current, current+1)
	default:
		return false
	}
}

// RecordSuccess 记录成功请求
func (cb *CircuitBreaker) RecordSuccess(latency time.Duration) {
	cb.slidingWindow.Record(MetricSuccess, latency)
	
	state := cb.getCurrentState()
	if state == StateHalfOpen {
		// 半开状态记录成功
		atomic.AddInt64(&cb.halfOpenSuccess, 1)
		
		// 检查是否可以关闭熔断器
		success := atomic.LoadInt64(&cb.halfOpenSuccess)
		if success >= cb.config.HalfOpenMaxRequests/2 { // 一半以上成功就关闭
			if cb.trySetState(StateHalfOpen, StateClosed) {
				// 重置半开状态计数器
				atomic.StoreInt64(&cb.halfOpenRequests, 0)
				atomic.StoreInt64(&cb.halfOpenSuccess, 0)
				atomic.StoreInt64(&cb.halfOpenFailure, 0)
			}
		}
	}
}

// RecordError 记录错误请求
func (cb *CircuitBreaker) RecordError(err error, latency time.Duration) {
	// 根据错误类型选择记录类型
	var metricType MetricType
	if isTimeoutError(err) {
		metricType = MetricTimeout
	} else {
		metricType = MetricFailure
	}
	
	cb.slidingWindow.Record(metricType, latency)
	
	state := cb.getCurrentState()
	if state == StateHalfOpen {
		// 半开状态记录失败
		atomic.AddInt64(&cb.halfOpenFailure, 1)
		
		// 失败立即重新打开熔断器
		if cb.trySetState(StateHalfOpen, StateOpen) {
			// 重置半开状态计数器
			atomic.StoreInt64(&cb.halfOpenRequests, 0)
			atomic.StoreInt64(&cb.halfOpenSuccess, 0)
			atomic.StoreInt64(&cb.halfOpenFailure, 0)
		}
	}
}

// State 获取当前状态（公开方法）
func (cb *CircuitBreaker) State() State {
	return cb.getCurrentState()
}

// UpdateConfig 更新配置
func (cb *CircuitBreaker) UpdateConfig(config *BreakerConfig) error {
	if config == nil {
		return fmt.Errorf("配置不能为nil")
	}
	
	if err := config.Validate(); err != nil {
		return fmt.Errorf("配置验证失败: %w", err)
	}
	
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	
	// 更新配置
	cb.config = config
	
	// 如果滑动窗口配置变化，可能需要重新创建滑动窗口
	// 这里简化处理，实际项目中可能需要更复杂的逻辑
	
	return nil
}

// GetStats 获取统计信息
func (cb *CircuitBreaker) GetStats() *BreakerStats {
	snapshot := cb.slidingWindow.GetSnapshot()
	
	cb.mutex.RLock()
	state := cb.getCurrentState()
	stateChangedAt := cb.stateChangedAt
	generation := cb.stateGeneration
	cb.mutex.RUnlock()
	
	stats := &BreakerStats{
		Name:               cb.config.Name,
		State:              state,
		StateChangedAt:     stateChangedAt,
		Generation:         generation,
		WindowSnapshot:     snapshot,
		HalfOpenRequests:   atomic.LoadInt64(&cb.halfOpenRequests),
		HalfOpenSuccess:    atomic.LoadInt64(&cb.halfOpenSuccess),
		HalfOpenFailure:    atomic.LoadInt64(&cb.halfOpenFailure),
		Config:             cb.config,
	}
	
	return stats
}

// Reset 重置熔断器
func (cb *CircuitBreaker) Reset() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	
	// 重置状态
	atomic.StoreInt32(&cb.state, int32(StateClosed))
	cb.stateChangedAt = time.Now()
	cb.stateGeneration++
	
	// 重置统计
	cb.slidingWindow.Reset()
	atomic.StoreInt64(&cb.halfOpenRequests, 0)
	atomic.StoreInt64(&cb.halfOpenSuccess, 0)
	atomic.StoreInt64(&cb.halfOpenFailure, 0)
}

// IsOpen 判断熔断器是否开启
func (cb *CircuitBreaker) IsOpen() bool {
	return cb.getCurrentState() == StateOpen
}

// BreakerStats 熔断器统计信息
type BreakerStats struct {
	Name               string          `json:"name"`
	State              State           `json:"state"`
	StateChangedAt     time.Time       `json:"state_changed_at"`
	Generation         int64           `json:"generation"`
	WindowSnapshot     *WindowSnapshot `json:"window_snapshot"`
	HalfOpenRequests   int64           `json:"halfopen_requests"`
	HalfOpenSuccess    int64           `json:"halfopen_success"`
	HalfOpenFailure    int64           `json:"halfopen_failure"`
	Config             *BreakerConfig  `json:"config"`
}

// String 返回熔断器的字符串表示
func (cb *CircuitBreaker) String() string {
	stats := cb.GetStats()
	return fmt.Sprintf("CircuitBreaker{name: %s, state: %s, generation: %d, window: %s}",
		stats.Name, stats.State.String(), stats.Generation, stats.WindowSnapshot.String())
}

// 辅助函数

// isTimeoutError 判断是否为超时错误
func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	
	// 检查错误消息中是否包含timeout关键字
	errMsg := err.Error()
	return breakerContains(errMsg, "timeout") || breakerContains(errMsg, "Timeout") || 
		   breakerContains(errMsg, "TIMEOUT") || breakerContains(errMsg, "超时")
}

// breakerContains 检查字符串是否包含子字符串（避免与sliding_window.go的contains冲突）
func breakerContains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && findSubstring(s, substr)))
}

// findSubstring 查找子字符串
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}