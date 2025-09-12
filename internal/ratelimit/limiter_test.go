// Copyright 2024 CorgiRPC Authors. All rights reserved.
package ratelimit

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestLimiterConfig(t *testing.T) {
	// 测试默认配置
	config := DefaultLimiterConfig()
	if err := config.Validate(); err != nil {
		t.Errorf("默认配置应该有效，但验证失败: %v", err)
	}
	
	// 测试无效配置
	invalidConfigs := []*LimiterConfig{
		{MaxConcurrency: -1},                    // 负并发数
		{WaitTimeout: -1},                       // 负超时时间
		{DegradationRate: -0.1},                 // 负降级率
		{DegradationRate: 1.1},                  // 降级率>1
		{AdjustThreshold: -0.1},                 // 负调整阈值
		{AdjustThreshold: 1.1},                  // 调整阈值>1
		{Type: TypeTokenBucket, TokenBucket: nil}, // 令牌桶类型但配置为nil
	}
	
	for i, config := range invalidConfigs {
		if err := config.Validate(); err == nil {
			t.Errorf("无效配置 %d 应该验证失败，但验证通过", i)
		}
	}
}

func TestLimiterTypeString(t *testing.T) {
	tests := []struct {
		limiterType LimiterType
		expected    string
	}{
		{TypeTokenBucket, "token_bucket"},
		{TypeConcurrency, "concurrency"},
		{TypeCombined, "combined"},
		{LimiterType(999), "unknown"},
	}
	
	for _, test := range tests {
		if result := test.limiterType.String(); result != test.expected {
			t.Errorf("LimiterType %d String()应返回 %s，实际返回 %s", 
				test.limiterType, test.expected, result)
		}
	}
}

func TestLimiterTokenBucketType(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeTokenBucket,
		TokenBucket: &TokenBucketConfig{
			QPS:            10,
			Burst:          5,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    100 * time.Millisecond,
		},
		MaxConcurrency: 0,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 测试令牌桶限流
	successCount := 0
	for i := 0; i < 8; i++ { // 超过burst容量
		if limiter.Allow() {
			successCount++
			limiter.Done()
		}
	}
	
	if successCount != config.TokenBucket.Burst {
		t.Errorf("令牌桶类型应允许 %d 个请求，实际允许 %d 个", 
			config.TokenBucket.Burst, successCount)
	}
}

func TestLimiterConcurrencyType(t *testing.T) {
	config := &LimiterConfig{
		Type:           TypeConcurrency,
		MaxConcurrency: 3,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 测试并发数限流
	successCount := 0
	for i := 0; i < 5; i++ { // 超过并发限制
		if limiter.Allow() {
			successCount++
			// 不调用Done()，保持并发数
		}
	}
	
	if successCount != int(config.MaxConcurrency) {
		t.Errorf("并发类型应允许 %d 个请求，实际允许 %d 个", 
			config.MaxConcurrency, successCount)
	}
	
	// 释放并发后应该能继续处理
	limiter.DoneN(int64(successCount))
	
	if !limiter.Allow() {
		t.Error("释放并发后应该能处理新请求")
	}
}

func TestLimiterCombinedType(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeCombined,
		TokenBucket: &TokenBucketConfig{
			QPS:            10,
			Burst:          5,
			FillInterval:   time.Second,
			MaxConcurrency: 0, // 令牌桶不限制并发
			WaitTimeout:    100 * time.Millisecond,
		},
		MaxConcurrency: 3, // 限流器限制并发
		WaitTimeout:    100 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 组合类型受两种限制影响
	successCount := 0
	for i := 0; i < 8; i++ { // 超过并发限制和部分burst
		if limiter.Allow() {
			successCount++
			// 不调用Done()，保持并发数
		}
	}
	
	// 应该受并发数限制
	if successCount != int(config.MaxConcurrency) {
		t.Errorf("组合类型应受并发限制，允许 %d 个请求，实际允许 %d 个", 
			config.MaxConcurrency, successCount)
	}
}

func TestLimiterWait(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeTokenBucket,
		TokenBucket: &TokenBucketConfig{
			QPS:            5,
			Burst:          2,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    300 * time.Millisecond,
		},
		WaitTimeout: 300 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	ctx := context.Background()
	
	// 快速消耗令牌
	limiter.AllowN(int64(config.TokenBucket.Burst))
	
	// 等待新令牌
	start := time.Now()
	err = limiter.Wait(ctx)
	duration := time.Since(start)
	
	if err != nil {
		t.Errorf("Wait()应该成功，但返回错误: %v", err)
	}
	
	if duration < 10*time.Millisecond {
		t.Error("Wait()应该等待一段时间")
	}
}

func TestLimiterWaitTimeout(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeTokenBucket,
		TokenBucket: &TokenBucketConfig{
			QPS:            1, // 很低的QPS
			Burst:          1,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    50 * time.Millisecond, // 短超时
		},
		WaitTimeout: 50 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 消耗初始令牌
	limiter.Allow()
	
	ctx := context.Background()
	start := time.Now()
	err = limiter.Wait(ctx)
	duration := time.Since(start)
	
	if err == nil {
		t.Error("Wait()应该因超时而失败")
	}
	
	if duration < config.WaitTimeout {
		t.Errorf("等待时间 %v 应该接近超时时间 %v", duration, config.WaitTimeout)
	}
}

func TestLimiterConcurrencyLimit(t *testing.T) {
	config := &LimiterConfig{
		Type:           TypeConcurrency,
		MaxConcurrency: 3,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 并发测试
	var wg sync.WaitGroup
	var mu sync.Mutex
	var maxConcurrent, currentConcurrent int
	
	numGoroutines := 10
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			if limiter.Allow() {
				mu.Lock()
				currentConcurrent++
				if currentConcurrent > maxConcurrent {
					maxConcurrent = currentConcurrent
				}
				mu.Unlock()
				
				// 模拟处理时间
				time.Sleep(100 * time.Millisecond)
				
				mu.Lock()
				currentConcurrent--
				mu.Unlock()
				
				limiter.Done()
			}
		}()
	}
	
	wg.Wait()
	
	if maxConcurrent > int(config.MaxConcurrency) {
		t.Errorf("最大并发数不应超过 %d，实际为 %d", config.MaxConcurrency, maxConcurrent)
	}
}

func TestLimiterStats(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeCombined,
		TokenBucket: &TokenBucketConfig{
			QPS:            10,
			Burst:          5,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    100 * time.Millisecond,
		},
		MaxConcurrency:    3,
		WaitTimeout:       100 * time.Millisecond,
		EnableDegradation: false, // 关闭降级，简化测试
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 发起一些请求
	allowedCount := 0
	rejectedCount := 0
	
	for i := 0; i < 10; i++ {
		if limiter.Allow() {
			allowedCount++
			limiter.Done()
		} else {
			rejectedCount++
		}
	}
	
	stats := limiter.GetStats()
	
	if stats.Config != config {
		t.Error("统计信息应包含正确的配置")
	}
	
	if stats.TotalRequests != 10 {
		t.Errorf("总请求数应为10，实际为 %d", stats.TotalRequests)
	}
	
	if stats.AllowedRequests != int64(allowedCount) {
		t.Errorf("允许请求数应为 %d，实际为 %d", allowedCount, stats.AllowedRequests)
	}
	
	if stats.RejectedRequests != int64(rejectedCount) {
		t.Errorf("拒绝请求数应为 %d，实际为 %d", rejectedCount, stats.RejectedRequests)
	}
	
	// 应该有令牌桶统计信息
	if stats.TokenBucketStats == nil {
		t.Error("组合类型应包含令牌桶统计信息")
	}
}

func TestLimiterReset(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeTokenBucket,
		TokenBucket: &TokenBucketConfig{
			QPS:            10,
			Burst:          5,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    100 * time.Millisecond,
		},
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 生成一些统计数据
	for i := 0; i < 8; i++ {
		limiter.Allow()
	}
	
	// 检查有统计数据
	stats := limiter.GetStats()
	if stats.TotalRequests == 0 {
		t.Error("重置前应有请求统计")
	}
	
	// 重置
	limiter.Reset()
	
	// 检查统计数据被清零
	stats = limiter.GetStats()
	if stats.TotalRequests != 0 {
		t.Errorf("重置后总请求数应为0，实际为 %d", stats.TotalRequests)
	}
}

func TestLimiterUpdateConfig(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeCombined,
		TokenBucket: &TokenBucketConfig{
			QPS:            10,
			Burst:          5,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    100 * time.Millisecond,
		},
		MaxConcurrency: 3,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 更新配置
	newConfig := &LimiterConfig{
		Type: TypeCombined,
		TokenBucket: &TokenBucketConfig{
			QPS:            20, // 提高QPS
			Burst:          3,  // 降低Burst
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    200 * time.Millisecond,
		},
		MaxConcurrency: 5, // 提高并发限制
		WaitTimeout:    200 * time.Millisecond,
	}
	
	err = limiter.UpdateConfig(newConfig)
	if err != nil {
		t.Errorf("更新配置失败: %v", err)
	}
	
	// 测试新配置生效（这是一个简单的烟雾测试）
	if !limiter.Allow() {
		t.Error("更新配置后应该能处理请求")
	}
	
	// 测试无效配置更新
	invalidConfig := &LimiterConfig{
		MaxConcurrency: -1, // 无效
	}
	
	err = limiter.UpdateConfig(invalidConfig)
	if err == nil {
		t.Error("更新无效配置应该失败")
	}
	
	// 测试nil配置
	err = limiter.UpdateConfig(nil)
	if err == nil {
		t.Error("更新nil配置应该失败")
	}
}

func TestLimiterString(t *testing.T) {
	config := &LimiterConfig{
		Type:           TypeCombined,
		MaxConcurrency: 5,
		TokenBucket: &TokenBucketConfig{
			QPS:            10,
			Burst:          5,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    100 * time.Millisecond,
		},
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	str := limiter.String()
	if str == "" {
		t.Error("String()不应返回空字符串")
	}
	
	// 检查是否包含关键信息
	expectedSubstrings := []string{
		"combined",
		"5", // MaxConcurrency
	}
	
	for _, expected := range expectedSubstrings {
		if !containsString(str, expected) {
			t.Errorf("String()输出应包含 '%s'，实际输出: %s", expected, str)
		}
	}
}

// 压力测试
func TestLimiterStress(t *testing.T) {
	config := &LimiterConfig{
		Type: TypeCombined,
		TokenBucket: &TokenBucketConfig{
			QPS:            100,
			Burst:          50,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    10 * time.Millisecond,
		},
		MaxConcurrency: 10,
		WaitTimeout:    10 * time.Millisecond,
	}
	
	limiter, err := NewLimiter(config)
	if err != nil {
		t.Fatalf("创建限流器失败: %v", err)
	}
	defer limiter.Stop()
	
	limiter.Start()
	
	// 高并发压力测试
	numGoroutines := 50
	requestsPerGoroutine := 100
	
	var wg sync.WaitGroup
	var mu sync.Mutex
	var totalAllowed, totalRejected int64
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			allowed := 0
			rejected := 0
			
			for j := 0; j < requestsPerGoroutine; j++ {
				if limiter.Allow() {
					allowed++
					// 模拟短暂处理
					time.Sleep(time.Microsecond)
					limiter.Done()
				} else {
					rejected++
				}
			}
			
			mu.Lock()
			totalAllowed += int64(allowed)
			totalRejected += int64(rejected)
			mu.Unlock()
		}()
	}
	
	wg.Wait()
	
	expectedTotal := int64(numGoroutines * requestsPerGoroutine)
	actualTotal := totalAllowed + totalRejected
	
	if actualTotal != expectedTotal {
		t.Errorf("总请求数应为 %d，实际为 %d", expectedTotal, actualTotal)
	}
	
	// 验证统计信息一致性
	stats := limiter.GetStats()
	if stats.AllowedRequests != totalAllowed {
		t.Errorf("统计的允许请求数 %d 与实际 %d 不匹配", 
			stats.AllowedRequests, totalAllowed)
	}
	if stats.RejectedRequests != totalRejected {
		t.Errorf("统计的拒绝请求数 %d 与实际 %d 不匹配", 
			stats.RejectedRequests, totalRejected)
	}
	
	t.Logf("压力测试结果: 允许=%d, 拒绝=%d, 总计=%d", 
		totalAllowed, totalRejected, actualTotal)
}

// 基准测试
func BenchmarkLimiterAllow(b *testing.B) {
	config := &LimiterConfig{
		Type: TypeTokenBucket,
		TokenBucket: &TokenBucketConfig{
			QPS:            100000,
			Burst:          10000,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    1 * time.Millisecond,
		},
	}
	
	limiter, _ := NewLimiter(config)
	limiter.Start()
	defer limiter.Stop()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			limiter.Allow()
		}
	})
}

func BenchmarkLimiterCombined(b *testing.B) {
	config := &LimiterConfig{
		Type: TypeCombined,
		TokenBucket: &TokenBucketConfig{
			QPS:            100000,
			Burst:          10000,
			FillInterval:   time.Second,
			MaxConcurrency: 0,
			WaitTimeout:    1 * time.Millisecond,
		},
		MaxConcurrency: 1000,
	}
	
	limiter, _ := NewLimiter(config)
	limiter.Start()
	defer limiter.Stop()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if limiter.Allow() {
				limiter.Done()
			}
		}
	})
}

// 辅助函数
func containsString(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}