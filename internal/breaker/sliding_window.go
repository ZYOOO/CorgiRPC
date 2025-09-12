// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 滑动窗口统计组件 - 用于熔断器统计错误率和响应时间
package breaker

import (
	"fmt"
	"sync"
	"time"
)

// MetricType 指标类型
type MetricType int

const (
	// MetricSuccess 成功请求
	MetricSuccess MetricType = iota
	// MetricFailure 失败请求
	MetricFailure
	// MetricTimeout 超时请求
	MetricTimeout
	// MetricReject 拒绝请求（熔断）
	MetricReject
)

// String 返回指标类型的字符串表示
func (m MetricType) String() string {
	switch m {
	case MetricSuccess:
		return "success"
	case MetricFailure:
		return "failure"
	case MetricTimeout:
		return "timeout"
	case MetricReject:
		return "reject"
	default:
		return "unknown"
	}
}

// MetricBucket 指标桶，存储一个时间桶内的统计数据
type MetricBucket struct {
	// 时间戳（桶的开始时间）
	Timestamp time.Time `json:"timestamp"`
	
	// 请求计数
	SuccessCount int64 `json:"success_count"` // 成功请求数
	FailureCount int64 `json:"failure_count"` // 失败请求数
	TimeoutCount int64 `json:"timeout_count"` // 超时请求数
	RejectCount  int64 `json:"reject_count"`  // 拒绝请求数
	
	// 响应时间统计
	TotalLatency time.Duration `json:"total_latency"` // 总响应时间
	MinLatency   time.Duration `json:"min_latency"`   // 最小响应时间
	MaxLatency   time.Duration `json:"max_latency"`   // 最大响应时间
	
	// 其他统计
	SlowCount int64 `json:"slow_count"` // 慢请求数（超过阈值的请求）
}

// NewMetricBucket 创建新的指标桶
func NewMetricBucket(timestamp time.Time) *MetricBucket {
	return &MetricBucket{
		Timestamp:    timestamp,
		SuccessCount: 0,
		FailureCount: 0,
		TimeoutCount: 0,
		RejectCount:  0,
		TotalLatency: 0,
		MinLatency:   time.Duration(0), // 初始值为0，第一次记录时设置
		MaxLatency:   0,
		SlowCount:    0,
	}
}

// Record 记录一次请求
func (mb *MetricBucket) Record(metricType MetricType, latency time.Duration, slowThreshold time.Duration) {
	switch metricType {
	case MetricSuccess:
		mb.SuccessCount++
	case MetricFailure:
		mb.FailureCount++
	case MetricTimeout:
		mb.TimeoutCount++
	case MetricReject:
		mb.RejectCount++
	}
	
	// 记录响应时间（拒绝请求不记录响应时间）
	if metricType != MetricReject && latency > 0 {
		mb.TotalLatency += latency
		
		// 更新最小响应时间
		if mb.MinLatency == 0 || latency < mb.MinLatency {
			mb.MinLatency = latency
		}
		
		// 更新最大响应时间
		if latency > mb.MaxLatency {
			mb.MaxLatency = latency
		}
		
		// 判断是否为慢请求
		if slowThreshold > 0 && latency > slowThreshold {
			mb.SlowCount++
		}
	}
}

// TotalRequests 获取总请求数
func (mb *MetricBucket) TotalRequests() int64 {
	return mb.SuccessCount + mb.FailureCount + mb.TimeoutCount + mb.RejectCount
}

// ErrorRequests 获取错误请求数（失败+超时）
func (mb *MetricBucket) ErrorRequests() int64 {
	return mb.FailureCount + mb.TimeoutCount
}

// AverageLatency 获取平均响应时间
func (mb *MetricBucket) AverageLatency() time.Duration {
	nonRejectRequests := mb.SuccessCount + mb.FailureCount + mb.TimeoutCount
	if nonRejectRequests == 0 {
		return 0
	}
	return time.Duration(int64(mb.TotalLatency) / nonRejectRequests)
}

// ErrorRate 获取错误率
func (mb *MetricBucket) ErrorRate() float64 {
	total := mb.TotalRequests()
	if total == 0 {
		return 0.0
	}
	return float64(mb.ErrorRequests()) / float64(total)
}

// SlowRate 获取慢请求率
func (mb *MetricBucket) SlowRate() float64 {
	nonRejectRequests := mb.SuccessCount + mb.FailureCount + mb.TimeoutCount
	if nonRejectRequests == 0 {
		return 0.0
	}
	return float64(mb.SlowCount) / float64(nonRejectRequests)
}

// SlidingWindowConfig 滑动窗口配置
type SlidingWindowConfig struct {
	// WindowSize 窗口总大小
	WindowSize time.Duration `json:"window_size"`
	
	// BucketSize 每个桶的大小
	BucketSize time.Duration `json:"bucket_size"`
	
	// SlowThreshold 慢请求阈值
	SlowThreshold time.Duration `json:"slow_threshold"`
}

// DefaultSlidingWindowConfig 返回默认的滑动窗口配置
func DefaultSlidingWindowConfig() *SlidingWindowConfig {
	return &SlidingWindowConfig{
		WindowSize:    60 * time.Second,  // 60秒窗口
		BucketSize:    5 * time.Second,   // 5秒一个桶
		SlowThreshold: 500 * time.Millisecond, // 500ms慢请求阈值
	}
}

// Validate 验证配置的有效性
func (config *SlidingWindowConfig) Validate() error {
	if config.WindowSize <= 0 {
		return fmt.Errorf("窗口大小必须大于0")
	}
	if config.BucketSize <= 0 {
		return fmt.Errorf("桶大小必须大于0")
	}
	if config.WindowSize < config.BucketSize {
		return fmt.Errorf("窗口大小必须大于等于桶大小")
	}
	if config.WindowSize%config.BucketSize != 0 {
		return fmt.Errorf("窗口大小必须是桶大小的整数倍")
	}
	return nil
}

// BucketCount 获取桶的数量
func (config *SlidingWindowConfig) BucketCount() int {
	return int(config.WindowSize / config.BucketSize)
}

// SlidingWindow 滑动窗口统计器
type SlidingWindow struct {
	config *SlidingWindowConfig
	
	// 并发控制
	mu sync.RWMutex
	
	// 存储桶的环形数组
	buckets []*MetricBucket
	
	// 当前桶索引
	currentBucketIndex int
	
	// 最后更新时间
	lastUpdateTime time.Time
}

// NewSlidingWindow 创建新的滑动窗口统计器
func NewSlidingWindow(config *SlidingWindowConfig) (*SlidingWindow, error) {
	if config == nil {
		config = DefaultSlidingWindowConfig()
	}
	
	if err := config.Validate(); err != nil {
		return nil, err
	}
	
	bucketCount := config.BucketCount()
	now := time.Now()
	
	// 初始化桶数组
	buckets := make([]*MetricBucket, bucketCount)
	for i := 0; i < bucketCount; i++ {
		// 每个桶对应一个时间段
		bucketTime := now.Add(-time.Duration(bucketCount-i-1) * config.BucketSize)
		buckets[i] = NewMetricBucket(bucketTime)
	}
	
	sw := &SlidingWindow{
		config:             config,
		buckets:            buckets,
		currentBucketIndex: bucketCount - 1, // 指向最新的桶
		lastUpdateTime:     now,
	}
	
	return sw, nil
}

// Record 记录一次请求指标
func (sw *SlidingWindow) Record(metricType MetricType, latency time.Duration) {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	
	now := time.Now()
	sw.updateBuckets(now)
	
	// 记录到当前桶
	currentBucket := sw.buckets[sw.currentBucketIndex]
	currentBucket.Record(metricType, latency, sw.config.SlowThreshold)
}

// GetSnapshot 获取窗口快照统计
func (sw *SlidingWindow) GetSnapshot() *WindowSnapshot {
	sw.mu.RLock()
	defer sw.mu.RUnlock()
	
	now := time.Now()
	snapshot := &WindowSnapshot{
		WindowStart:   now.Add(-sw.config.WindowSize),
		WindowEnd:     now,
		WindowSize:    sw.config.WindowSize,
		BucketSize:    sw.config.BucketSize,
		SlowThreshold: sw.config.SlowThreshold,
	}
	
	// 聚合所有有效桶的统计数据
	var totalLatency time.Duration
	var minLatency, maxLatency time.Duration
	nonRejectCount := int64(0)
	
	for _, bucket := range sw.buckets {
		if bucket == nil {
			continue
		}
		
		// 检查桶是否在窗口范围内
		if bucket.Timestamp.Before(snapshot.WindowStart) {
			continue
		}
		
		snapshot.SuccessCount += bucket.SuccessCount
		snapshot.FailureCount += bucket.FailureCount
		snapshot.TimeoutCount += bucket.TimeoutCount
		snapshot.RejectCount += bucket.RejectCount
		snapshot.SlowCount += bucket.SlowCount
		
		// 响应时间统计
		if bucket.TotalLatency > 0 {
			totalLatency += bucket.TotalLatency
			
			if bucket.MinLatency > 0 && (minLatency == 0 || bucket.MinLatency < minLatency) {
				minLatency = bucket.MinLatency
			}
			
			if bucket.MaxLatency > maxLatency {
				maxLatency = bucket.MaxLatency
			}
		}
		
		nonRejectCount += bucket.SuccessCount + bucket.FailureCount + bucket.TimeoutCount
	}
	
	// 计算聚合指标
	snapshot.TotalRequests = snapshot.SuccessCount + snapshot.FailureCount + 
							  snapshot.TimeoutCount + snapshot.RejectCount
	snapshot.ErrorRequests = snapshot.FailureCount + snapshot.TimeoutCount
	snapshot.MinLatency = minLatency
	snapshot.MaxLatency = maxLatency
	
	// 计算平均响应时间
	if nonRejectCount > 0 {
		snapshot.AverageLatency = time.Duration(int64(totalLatency) / nonRejectCount)
	}
	
	// 计算错误率
	if snapshot.TotalRequests > 0 {
		snapshot.ErrorRate = float64(snapshot.ErrorRequests) / float64(snapshot.TotalRequests)
	}
	
	// 计算慢请求率
	if nonRejectCount > 0 {
		snapshot.SlowRate = float64(snapshot.SlowCount) / float64(nonRejectCount)
	}
	
	return snapshot
}

// updateBuckets 更新桶，移动滑动窗口
func (sw *SlidingWindow) updateBuckets(now time.Time) {
	// 计算需要移动的桶数
	elapsed := now.Sub(sw.lastUpdateTime)
	bucketsToMove := int(elapsed / sw.config.BucketSize)
	
	if bucketsToMove <= 0 {
		return // 不需要移动
	}
	
	// 限制移动数量，最多移动整个窗口
	if bucketsToMove > len(sw.buckets) {
		bucketsToMove = len(sw.buckets)
	}
	
	// 移动桶
	for i := 0; i < bucketsToMove; i++ {
		sw.currentBucketIndex = (sw.currentBucketIndex + 1) % len(sw.buckets)
		
		// 重置新的当前桶
		bucketTime := sw.lastUpdateTime.Add(time.Duration(i+1) * sw.config.BucketSize)
		sw.buckets[sw.currentBucketIndex] = NewMetricBucket(bucketTime)
	}
	
	sw.lastUpdateTime = sw.lastUpdateTime.Add(time.Duration(bucketsToMove) * sw.config.BucketSize)
}

// WindowSnapshot 窗口快照统计
type WindowSnapshot struct {
	// 窗口信息
	WindowStart   time.Time     `json:"window_start"`   // 窗口开始时间
	WindowEnd     time.Time     `json:"window_end"`     // 窗口结束时间
	WindowSize    time.Duration `json:"window_size"`    // 窗口大小
	BucketSize    time.Duration `json:"bucket_size"`    // 桶大小
	SlowThreshold time.Duration `json:"slow_threshold"` // 慢请求阈值
	
	// 聚合统计
	TotalRequests int64 `json:"total_requests"` // 总请求数
	SuccessCount  int64 `json:"success_count"`  // 成功请求数
	FailureCount  int64 `json:"failure_count"`  // 失败请求数
	TimeoutCount  int64 `json:"timeout_count"`  // 超时请求数
	RejectCount   int64 `json:"reject_count"`   // 拒绝请求数
	ErrorRequests int64 `json:"error_requests"` // 错误请求数（失败+超时）
	SlowCount     int64 `json:"slow_count"`     // 慢请求数
	
	// 响应时间统计
	AverageLatency time.Duration `json:"average_latency"` // 平均响应时间
	MinLatency     time.Duration `json:"min_latency"`     // 最小响应时间
	MaxLatency     time.Duration `json:"max_latency"`     // 最大响应时间
	
	// 比率统计
	ErrorRate float64 `json:"error_rate"` // 错误率
	SlowRate  float64 `json:"slow_rate"`  // 慢请求率
}

// IsHealthy 判断窗口内的请求是否健康
func (ws *WindowSnapshot) IsHealthy(errorThreshold float64, slowThreshold float64) bool {
	// 如果没有请求，认为是健康的
	if ws.TotalRequests == 0 {
		return true
	}
	
	// 检查错误率
	if ws.ErrorRate > errorThreshold {
		return false
	}
	
	// 检查慢请求率
	if ws.SlowRate > slowThreshold {
		return false
	}
	
	return true
}

// String 返回快照的字符串表示
func (ws *WindowSnapshot) String() string {
	return fmt.Sprintf("WindowSnapshot{total: %d, success: %d, error: %d, reject: %d, error_rate: %.2f%%, slow_rate: %.2f%%, avg_latency: %v}",
		ws.TotalRequests, ws.SuccessCount, ws.ErrorRequests, ws.RejectCount,
		ws.ErrorRate*100, ws.SlowRate*100, ws.AverageLatency)
}

// Reset 重置滑动窗口
func (sw *SlidingWindow) Reset() {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	
	now := time.Now()
	bucketCount := len(sw.buckets)
	
	// 重新初始化所有桶
	for i := 0; i < bucketCount; i++ {
		bucketTime := now.Add(-time.Duration(bucketCount-i-1) * sw.config.BucketSize)
		sw.buckets[i] = NewMetricBucket(bucketTime)
	}
	
	sw.currentBucketIndex = bucketCount - 1
	sw.lastUpdateTime = now
}

// GetBuckets 获取所有桶的快照（用于调试和测试）
func (sw *SlidingWindow) GetBuckets() []*MetricBucket {
	sw.mu.RLock()
	defer sw.mu.RUnlock()
	
	// 创建桶的副本
	buckets := make([]*MetricBucket, len(sw.buckets))
	for i, bucket := range sw.buckets {
		if bucket != nil {
			bucketCopy := *bucket
			buckets[i] = &bucketCopy
		}
	}
	
	return buckets
}

// GetConfig 获取配置信息
func (sw *SlidingWindow) GetConfig() *SlidingWindowConfig {
	configCopy := *sw.config
	return &configCopy
}