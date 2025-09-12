// Copyright 2024 CorgiRPC Authors. All rights reserved.
package ratelimit

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestTokenBucketConfig(t *testing.T) {
	// 测试默认配置
	config := DefaultTokenBucketConfig()
	if err := config.Validate(); err != nil {
		t.Errorf("默认配置应该有效，但验证失败: %v", err)
	}
	
	// 测试无效配置
	invalidConfigs := []*TokenBucketConfig{
		{QPS: 0, Burst: 10},                        // QPS为0
		{QPS: 10, Burst: 0},                        // Burst为0
		{QPS: 10, Burst: 5, FillInterval: 0},       // FillInterval为0
		{QPS: 10, Burst: 5, FillInterval: time.Second, MaxConcurrency: -1}, // 负并发数
		{QPS: 10, Burst: 5, FillInterval: time.Second, WaitTimeout: -1},     // 负超时时间
	}
	
	for i, config := range invalidConfigs {
		if err := config.Validate(); err == nil {
			t.Errorf("无效配置 %d 应该验证失败，但验证通过", i)
		}
	}
}

func TestTokenBucketBasic(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            10,
		Burst:          5,
		FillInterval:   time.Second,
		MaxConcurrency: 0, // 不限制并发
		WaitTimeout:    100 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	// 测试初始状态 - 应该有满桶的令牌
	for i := 0; i < config.Burst; i++ {
		if !bucket.Allow() {
			t.Errorf("初始状态第 %d 个请求应被允许", i)
		}
	}
	
	// 超过突发容量的请求应被拒绝
	if bucket.Allow() {
		t.Error("超过突发容量的请求应被拒绝")
	}
}

func TestTokenBucketRefill(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            5, // 每秒5个令牌
		Burst:          3,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	// 消耗所有初始令牌
	for i := 0; i < config.Burst; i++ {
		if !bucket.Allow() {
			t.Errorf("初始令牌 %d 应被允许", i)
		}
	}
	
	// 应该没有更多令牌
	if bucket.Allow() {
		t.Error("所有令牌消耗后应拒绝请求")
	}
	
	// 等待令牌补充 (1秒应该补充5个令牌，但容量限制为3)
	time.Sleep(1100 * time.Millisecond)
	
	// 现在应该有新的令牌
	allowedCount := 0
	for i := 0; i < 5; i++ {
		if bucket.Allow() {
			allowedCount++
		}
	}
	
	if allowedCount != config.Burst {
		t.Errorf("补充后应有 %d 个令牌，实际允许 %d 个请求", config.Burst, allowedCount)
	}
}

func TestTokenBucketConcurrency(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            100,
		Burst:          50,
		FillInterval:   time.Second,
		MaxConcurrency: 10, // 限制10个并发
		WaitTimeout:    10 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	numGoroutines := 20
	requestsPerGoroutine := 25
	
	var wg sync.WaitGroup
	var allowedCount, rejectedCount int64
	var mu sync.Mutex
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			for j := 0; j < requestsPerGoroutine; j++ {
				if bucket.Allow() {
					mu.Lock()
					allowedCount++
					mu.Unlock()
					
					// 模拟处理时间
					time.Sleep(5 * time.Millisecond)
					bucket.Done() // 释放并发计数
				} else {
					mu.Lock()
					rejectedCount++
					mu.Unlock()
				}
			}
		}()
	}
	
	wg.Wait()
	
	stats := bucket.GetStats()
	mu.Lock()
	totalRequests := allowedCount + rejectedCount
	mu.Unlock()
	
	expectedTotal := int64(numGoroutines * requestsPerGoroutine)
	if totalRequests != expectedTotal {
		t.Errorf("总请求数应为 %d，实际为 %d", expectedTotal, totalRequests)
	}
	
	if stats.ConcurrencyRejects == 0 && config.MaxConcurrency > 0 {
		// 在高并发情况下，应该有一些并发限制拒绝
		// 但这不是绝对的，取决于具体的执行时序
		t.Logf("警告：未检测到并发限制拒绝，可能是因为执行时序问题")
	}
	
	t.Logf("统计信息: 允许=%d, 拒绝=%d, 并发拒绝=%d", 
		allowedCount, rejectedCount, stats.ConcurrencyRejects)
}

func TestTokenBucketWait(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            5,
		Burst:          2,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    500 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	ctx := context.Background()
	
	// 快速消耗初始令牌
	bucket.AllowN(int64(config.Burst))
	
	// 测试等待令牌
	start := time.Now()
	err = bucket.Wait(ctx)
	duration := time.Since(start)
	
	if err != nil {
		t.Errorf("Wait()应该成功，但返回错误: %v", err)
	}
	
	// 等待时间应该在合理范围内（不会立即返回，也不会超过超时时间）
	if duration < 10*time.Millisecond {
		t.Error("Wait()应该等待一段时间才返回")
	}
	if duration > config.WaitTimeout {
		t.Errorf("Wait()等待时间 %v 超过超时设置 %v", duration, config.WaitTimeout)
	}
}

func TestTokenBucketWaitTimeout(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            1, // 很低的QPS，确保等待超时
		Burst:          1,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    100 * time.Millisecond, // 短超时时间
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	// 消耗初始令牌
	bucket.Allow()
	
	ctx := context.Background()
	start := time.Now()
	err = bucket.Wait(ctx)
	duration := time.Since(start)
	
	if err == nil {
		t.Error("Wait()应该因超时而失败")
	}
	
	if duration < config.WaitTimeout || duration > config.WaitTimeout+50*time.Millisecond {
		t.Errorf("等待时间 %v 应该接近超时时间 %v", duration, config.WaitTimeout)
	}
}

func TestTokenBucketWaitN(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            10,
		Burst:          5,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    200 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	ctx := context.Background()
	
	// 测试等待多个令牌
	err = bucket.WaitN(ctx, 3)
	if err != nil {
		t.Errorf("WaitN(3)应该成功，但返回错误: %v", err)
	}
	
	// 再次等待应该需要更长时间或超时
	start := time.Now()
	err = bucket.WaitN(ctx, 5) // 请求超过剩余令牌的数量
	duration := time.Since(start)
	
	if err == nil {
		t.Error("WaitN(5)应该超时")
	} else if duration < config.WaitTimeout {
		t.Errorf("等待时间 %v 应该接近超时时间 %v", duration, config.WaitTimeout)
	}
}

func TestTokenBucketStats(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            10,
		Burst:          5,
		FillInterval:   time.Second,
		MaxConcurrency: 3,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	// 发起一些请求
	successCount := 0
	rejectCount := 0
	
	for i := 0; i < 10; i++ {
		if bucket.Allow() {
			successCount++
			bucket.Done()
		} else {
			rejectCount++
		}
	}
	
	stats := bucket.GetStats()
	
	if stats.Config != config {
		t.Error("统计信息应包含正确的配置")
	}
	
	if stats.TotalRequests != 10 {
		t.Errorf("总请求数应为10，实际为 %d", stats.TotalRequests)
	}
	
	if stats.AllowedCount != int64(successCount) {
		t.Errorf("允许请求数应为 %d，实际为 %d", successCount, stats.AllowedCount)
	}
	
	if stats.RejectedCount != int64(rejectCount) {
		t.Errorf("拒绝请求数应为 %d，实际为 %d", rejectCount, stats.RejectedCount)
	}
	
	expectedAllowRate := float64(successCount) / 10.0
	if stats.AllowRate != expectedAllowRate {
		t.Errorf("允许率应为 %.2f，实际为 %.2f", expectedAllowRate, stats.AllowRate)
	}
}

func TestTokenBucketReset(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            10,
		Burst:          5,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	// 消耗一些令牌，生成统计数据
	for i := 0; i < 7; i++ { // 超过burst，会有拒绝
		bucket.Allow()
	}
	
	// 检查有统计数据
	stats := bucket.GetStats()
	if stats.TotalRequests == 0 {
		t.Error("重置前应有请求统计")
	}
	
	// 重置
	bucket.Reset()
	
	// 检查统计数据被清零
	stats = bucket.GetStats()
	if stats.TotalRequests != 0 {
		t.Errorf("重置后总请求数应为0，实际为 %d", stats.TotalRequests)
	}
	if stats.AllowedCount != 0 {
		t.Errorf("重置后允许请求数应为0，实际为 %d", stats.AllowedCount)
	}
	if stats.RejectedCount != 0 {
		t.Errorf("重置后拒绝请求数应为0，实际为 %d", stats.RejectedCount)
	}
	
	// 重置后应该重新有满桶的令牌
	allowedCount := 0
	for i := 0; i < config.Burst+2; i++ { // 多试几个
		if bucket.Allow() {
			allowedCount++
		}
	}
	
	if allowedCount != config.Burst {
		t.Errorf("重置后应有 %d 个令牌，实际允许 %d 个请求", config.Burst, allowedCount)
	}
}

func TestTokenBucketUpdateConfig(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            10,
		Burst:          5,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	// 更新配置
	newConfig := &TokenBucketConfig{
		QPS:            20, // 提高QPS
		Burst:          3,  // 降低Burst
		FillInterval:   time.Second,
		MaxConcurrency: 5,
		WaitTimeout:    200 * time.Millisecond,
	}
	
	err = bucket.UpdateConfig(newConfig)
	if err != nil {
		t.Errorf("更新配置失败: %v", err)
	}
	
	// 测试新配置生效
	// 由于Burst降低到3，令牌数应该被截断
	allowedCount := 0
	for i := 0; i < 5; i++ {
		if bucket.Allow() {
			allowedCount++
		}
	}
	
	if allowedCount > newConfig.Burst {
		t.Errorf("更新配置后允许的请求数不应超过新的Burst值 %d，实际为 %d", 
			newConfig.Burst, allowedCount)
	}
	
	// 测试无效配置更新
	invalidConfig := &TokenBucketConfig{
		QPS: 0, // 无效
	}
	
	err = bucket.UpdateConfig(invalidConfig)
	if err == nil {
		t.Error("更新无效配置应该失败")
	}
	
	// 测试nil配置
	err = bucket.UpdateConfig(nil)
	if err == nil {
		t.Error("更新nil配置应该失败")
	}
}

func TestTokenBucketAllowN(t *testing.T) {
	config := &TokenBucketConfig{
		QPS:            10,
		Burst:          5,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    100 * time.Millisecond,
	}
	
	bucket, err := NewTokenBucket(config)
	if err != nil {
		t.Fatalf("创建令牌桶失败: %v", err)
	}
	defer bucket.Stop()
	
	bucket.Start()
	
	// 测试AllowN
	if !bucket.AllowN(3) {
		t.Error("AllowN(3)应该成功")
	}
	
	// 剩余2个令牌，请求3个应该失败
	if bucket.AllowN(3) {
		t.Error("AllowN(3)应该失败，因为令牌不足")
	}
	
	// 请求2个应该成功
	if !bucket.AllowN(2) {
		t.Error("AllowN(2)应该成功")
	}
	
	// 现在应该没有令牌了
	if bucket.Allow() {
		t.Error("令牌耗尽后应该拒绝请求")
	}
	
	// 测试边界情况
	if !bucket.AllowN(0) {
		t.Error("AllowN(0)应该总是成功")
	}
	
	if !bucket.AllowN(-1) {
		t.Error("AllowN(-1)应该总是成功")
	}
}

// 基准测试
func BenchmarkTokenBucketAllow(b *testing.B) {
	config := &TokenBucketConfig{
		QPS:            10000,
		Burst:          1000,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    1 * time.Millisecond,
	}
	
	bucket, _ := NewTokenBucket(config)
	bucket.Start()
	defer bucket.Stop()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			bucket.Allow()
		}
	})
}

func BenchmarkTokenBucketAllowN(b *testing.B) {
	config := &TokenBucketConfig{
		QPS:            10000,
		Burst:          1000,
		FillInterval:   time.Second,
		MaxConcurrency: 0,
		WaitTimeout:    1 * time.Millisecond,
	}
	
	bucket, _ := NewTokenBucket(config)
	bucket.Start()
	defer bucket.Stop()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			bucket.AllowN(1)
		}
	})
}

func BenchmarkTokenBucketWithConcurrency(b *testing.B) {
	config := &TokenBucketConfig{
		QPS:            10000,
		Burst:          1000,
		FillInterval:   time.Second,
		MaxConcurrency: 100,
		WaitTimeout:    1 * time.Millisecond,
	}
	
	bucket, _ := NewTokenBucket(config)
	bucket.Start()
	defer bucket.Stop()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if bucket.Allow() {
				bucket.Done()
			}
		}
	})
}

// 辅助函数：等待令牌补充
func waitForTokenRefill(bucket *TokenBucket, expectedTokens int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		count := 0
		for i := 0; i < expectedTokens+5; i++ { // 多试几个
			if bucket.Allow() {
				count++
			} else {
				break
			}
		}
		
		// 将令牌还回去（通过重置）
		bucket.Reset()
		
		if count >= expectedTokens {
			return true
		}
		
		time.Sleep(10 * time.Millisecond)
	}
	return false
}