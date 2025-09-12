// Copyright 2024 CorgiRPC Authors. All rights reserved.
package interceptor

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// 模拟的RPC请求和响应
type TestRequest struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}

type TestResponse struct {
	ID     int    `json:"id"`
	Result string `json:"result"`
}

// 模拟的handler
func mockHandler(ctx context.Context, req interface{}) (interface{}, error) {
	if testReq, ok := req.(*TestRequest); ok {
		return &TestResponse{
			ID:     testReq.ID,
			Result: fmt.Sprintf("processed: %s", testReq.Message),
		}, nil
	}
	return nil, fmt.Errorf("invalid request type")
}

// 模拟的invoker
func mockInvoker(ctx context.Context, req interface{}) (interface{}, error) {
	return mockHandler(ctx, req)
}

func TestRateLimitInterceptorBasic(t *testing.T) {
	config := &RateLimitConfig{
		Strategy:       TokenBucket,
		Enabled:        true,
		PerPeer:        false, // 简化测试，不启用per-peer
		Rate:           5,     // 5 QPS
		Burst:          3,     // 3个突发
		GlobalLimit:    10,    // 全局10 QPS
		MaxConcurrency: 0,     // 不限制并发
		WaitTimeout:    50 * time.Millisecond,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	// 创建调用信息
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "client-1",
	}
	
	// 测试允许的请求
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	for i := 0; i < config.Burst; i++ {
		resp, err := serverInterceptor(ctx, req, info, mockHandler)
		if err != nil {
			t.Errorf("请求 %d 应该被允许，但返回错误: %v", i, err)
		}
		if resp == nil {
			t.Errorf("请求 %d 应该返回响应", i)
		}
	}
	
	// 下一个请求应该被限流
	resp, err := serverInterceptor(ctx, req, info, mockHandler)
	if err == nil {
		t.Error("超过突发容量的请求应该被限流")
	}
	if resp != nil {
		t.Error("被限流的请求不应该返回正常响应")
	}
}

func TestRateLimitInterceptorDisabled(t *testing.T) {
	config := &RateLimitConfig{
		Enabled: false, // 禁用限流
		Rate:    1,     // 很低的限制
		Burst:   1,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "client-1",
	}
	
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	// 即使限制很低，禁用后应该都能通过
	for i := 0; i < 5; i++ {
		resp, err := serverInterceptor(ctx, req, info, mockHandler)
		if err != nil {
			t.Errorf("禁用限流时请求 %d 应该被允许，但返回错误: %v", i, err)
		}
		if resp == nil {
			t.Errorf("禁用限流时请求 %d 应该返回响应", i)
		}
	}
}

func TestRateLimitInterceptorPerPeer(t *testing.T) {
	config := &RateLimitConfig{
		Strategy:    TokenBucket,
		Enabled:     true,
		PerPeer:     true, // 启用per-peer限流
		Rate:        5,
		Burst:       2,    // 每个peer 2个突发
		PeerLimit:   3,    // 每个peer 3 QPS
		GlobalLimit: 20,   // 全局限制较高，不影响测试
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	// 测试不同的peer
	peers := []string{"client-1", "client-2", "client-3"}
	
	// 每个peer应该有独立的限流配额
	for _, peer := range peers {
		info := &CallInfo{
			Method: "TestService.Process",
			Peer:   peer,
		}
		
		// 每个peer都应该能处理burst数量的请求
		successCount := 0
		for i := 0; i < 5; i++ {
			resp, err := serverInterceptor(ctx, req, info, mockHandler)
			if err == nil && resp != nil {
				successCount++
			}
		}
		
		// 每个peer至少应该能处理2个请求（burst容量）
		if successCount < config.Burst {
			t.Errorf("Peer %s 应该至少能处理 %d 个请求，实际处理 %d 个", 
				peer, config.Burst, successCount)
		}
	}
}

func TestRateLimitInterceptorClientInterceptor(t *testing.T) {
	config := &RateLimitConfig{
		Strategy:    TokenBucket,
		Enabled:     true,
		Rate:        3,
		Burst:       2,
		GlobalLimit: 5,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	clientInterceptor := interceptor.ClientInterceptor()
	
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "server-1",
	}
	
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	// 测试客户端限流
	successCount := 0
	rejectedCount := 0
	
	for i := 0; i < 5; i++ {
		resp, err := clientInterceptor(ctx, req, info, mockInvoker)
		if err != nil {
			rejectedCount++
		} else if resp != nil {
			successCount++
		}
	}
	
	if successCount != config.Burst {
		t.Errorf("客户端应该允许 %d 个请求，实际允许 %d 个", 
			config.Burst, successCount)
	}
	
	if rejectedCount == 0 {
		t.Error("应该有一些请求被客户端限流拒绝")
	}
}

func TestRateLimitInterceptorDegradation(t *testing.T) {
	config := &RateLimitConfig{
		Strategy:          Combined,
		Enabled:           true,
		Rate:              2,
		Burst:             1,
		GlobalLimit:       3,
		EnableDegradation: true,
		DegradationRate:   0.5, // 50%降级率
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "client-1",
	}
	
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	degradationCount := 0
	errorCount := 0
	
	// 发起大量请求，观察降级响应
	for i := 0; i < 20; i++ {
		resp, err := serverInterceptor(ctx, req, info, mockHandler)
		if err != nil {
			errorCount++
		} else if resp != nil {
			// 检查是否为降级响应
			if degradedResp, ok := resp.(*DegradedResponse); ok {
				degradationCount++
				if degradedResp.Message == "" {
					t.Error("降级响应应该包含消息")
				}
			}
		}
		
		// 短暂延迟
		time.Sleep(10 * time.Millisecond)
	}
	
	// 应该有一些降级响应或错误
	if degradationCount == 0 && errorCount == 0 {
		t.Error("高负载下应该有降级响应或限流错误")
	}
	
	t.Logf("降级响应: %d, 错误响应: %d", degradationCount, errorCount)
}

func TestRateLimitInterceptorStats(t *testing.T) {
	config := &RateLimitConfig{
		Strategy:    TokenBucket,
		Enabled:     true,
		PerPeer:     true,
		Rate:        10,
		Burst:       5,
		PeerLimit:   8,
		GlobalLimit: 30,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	// 发起一些请求，生成统计数据
	peers := []string{"client-1", "client-2"}
	for _, peer := range peers {
		info := &CallInfo{
			Method: "TestService.Process",
			Peer:   peer,
		}
		
		for i := 0; i < 8; i++ {
			serverInterceptor(ctx, req, info, mockHandler)
		}
	}
	
	// 获取统计信息
	stats := interceptor.GetStats()
	if stats == nil {
		t.Fatal("GetStats()不应返回nil")
	}
	
	// 应该有全局统计
	if _, exists := stats["global"]; !exists {
		t.Error("应该有全局限流器统计信息")
	}
	
	// 应该有peer统计
	if peerStats, exists := stats["peers"]; exists {
		if peerStatsMap, ok := peerStats.(map[string]interface{}); ok {
			for _, peer := range peers {
				if _, exists := peerStatsMap[peer]; !exists {
					t.Errorf("应该有peer %s 的统计信息", peer)
				}
			}
		}
	} else {
		t.Error("应该有peer限流器统计信息")
	}
}

func TestRateLimitInterceptorReset(t *testing.T) {
	config := &RateLimitConfig{
		Strategy: TokenBucket,
		Enabled:  true,
		Rate:     5,
		Burst:    3,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "client-1",
	}
	
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	// 消耗一些配额
	for i := 0; i < 5; i++ {
		serverInterceptor(ctx, req, info, mockHandler)
	}
	
	// 重置
	interceptor.Reset()
	
	// 重置后应该能重新处理请求
	successCount := 0
	for i := 0; i < config.Burst+1; i++ {
		resp, err := serverInterceptor(ctx, req, info, mockHandler)
		if err == nil && resp != nil {
			successCount++
		}
	}
	
	if successCount < config.Burst {
		t.Errorf("重置后应该能处理至少 %d 个请求，实际处理 %d 个", 
			config.Burst, successCount)
	}
}

func TestRateLimitInterceptorConcurrency(t *testing.T) {
	config := &RateLimitConfig{
		Strategy:       Combined,
		Enabled:        true,
		Rate:           100,
		Burst:          50,
		MaxConcurrency: 5, // 限制5个并发
		GlobalLimit:    200,
		PerPeer:        false,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "client-1",
	}
	
	// 并发测试
	var wg sync.WaitGroup
	var mu sync.Mutex
	var successCount, rejectCount int
	var maxConcurrent, currentConcurrent int
	
	numGoroutines := 15 // 超过并发限制
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			ctx := context.Background()
			req := &TestRequest{ID: 1, Message: "test"}
			
			resp, err := serverInterceptor(ctx, req, info, func(ctx context.Context, req interface{}) (interface{}, error) {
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
				
				return mockHandler(ctx, req)
			})
			
			mu.Lock()
			if err != nil {
				rejectCount++
			} else if resp != nil {
				successCount++
			}
			mu.Unlock()
		}()
	}
	
	wg.Wait()
	
	if maxConcurrent > int(config.MaxConcurrency) {
		t.Errorf("最大并发数不应超过 %d，实际为 %d", config.MaxConcurrency, maxConcurrent)
	}
	
	if rejectCount == 0 {
		t.Error("并发限制应该导致一些请求被拒绝")
	}
	
	t.Logf("并发测试结果: 成功=%d, 拒绝=%d, 最大并发=%d", 
		successCount, rejectCount, maxConcurrent)
}

// 测试工厂函数
func TestRateLimitInterceptorFactory(t *testing.T) {
	config := &RateLimitConfig{
		Strategy: TokenBucket,
		Enabled:  true,
		Rate:     5,
		Burst:    3,
	}
	
	// 测试服务端拦截器工厂
	serverInterceptor := NewServerRateLimitInterceptor(config)
	if serverInterceptor == nil {
		t.Fatal("NewServerRateLimitInterceptor()不应返回nil")
	}
	
	// 测试客户端拦截器工厂
	clientInterceptor := NewClientRateLimitInterceptor(config)
	if clientInterceptor == nil {
		t.Fatal("NewClientRateLimitInterceptor()不应返回nil")
	}
	
	// 简单测试工厂创建的拦截器是否工作
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	info := &CallInfo{Method: "TestService.Process", Peer: "client-1"}
	
	resp, err := serverInterceptor(ctx, req, info, mockHandler)
	if err != nil {
		t.Errorf("工厂创建的服务端拦截器应该工作，但返回错误: %v", err)
	}
	if resp == nil {
		t.Error("工厂创建的服务端拦截器应该返回响应")
	}
	
	resp, err = clientInterceptor(ctx, req, info, mockInvoker)
	if err != nil {
		t.Errorf("工厂创建的客户端拦截器应该工作，但返回错误: %v", err)
	}
	if resp == nil {
		t.Error("工厂创建的客户端拦截器应该返回响应")
	}
}

func TestRateLimitInterceptorType(t *testing.T) {
	config := DefaultRateLimitConfig()
	interceptor := NewRateLimitInterceptor(config)
	
	if interceptor.Type() != TypeRateLimit {
		t.Errorf("拦截器类型应为TypeRateLimit，实际为 %v", interceptor.Type())
	}
	
	if interceptor.Name() != "ratelimit" {
		t.Errorf("拦截器名称应为'ratelimit'，实际为 %s", interceptor.Name())
	}
	
	if interceptor.Priority() != 300 {
		t.Errorf("拦截器优先级应为300，实际为 %d", interceptor.Priority())
	}
}

// 性能测试
func TestRateLimitInterceptorPerformance(t *testing.T) {
	config := &RateLimitConfig{
		Strategy:    TokenBucket,
		Enabled:     true,
		Rate:        10000, // 高QPS
		Burst:       1000,  // 高突发
		GlobalLimit: 50000,
		PerPeer:     false, // 简化测试
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "client-1",
	}
	
	ctx := context.Background()
	req := &TestRequest{ID: 1, Message: "test"}
	
	// 预热
	for i := 0; i < 100; i++ {
		serverInterceptor(ctx, req, info, mockHandler)
	}
	
	// 性能测试
	numRequests := 10000
	start := time.Now()
	
	successCount := 0
	for i := 0; i < numRequests; i++ {
		resp, err := serverInterceptor(ctx, req, info, mockHandler)
		if err == nil && resp != nil {
			successCount++
		}
	}
	
	duration := time.Since(start)
	
	// 计算QPS
	qps := float64(successCount) / duration.Seconds()
	
	t.Logf("性能测试结果: 处理 %d 请求耗时 %v，QPS: %.2f", 
		successCount, duration, qps)
	
	// 性能应该合理（这个阈值可以根据实际情况调整）
	if qps < 1000 {
		t.Errorf("限流拦截器性能较低，QPS: %.2f", qps)
	}
}

// 基准测试
func BenchmarkRateLimitInterceptor(b *testing.B) {
	config := &RateLimitConfig{
		Strategy:    TokenBucket,
		Enabled:     true,
		Rate:        100000,
		Burst:       10000,
		GlobalLimit: 500000,
		PerPeer:     false,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	info := &CallInfo{
		Method: "TestService.Process",
		Peer:   "client-1",
	}
	
	req := &TestRequest{ID: 1, Message: "test"}
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		ctx := context.Background()
		for pb.Next() {
			serverInterceptor(ctx, req, info, mockHandler)
		}
	})
}

func BenchmarkRateLimitInterceptorPerPeer(b *testing.B) {
	config := &RateLimitConfig{
		Strategy:    TokenBucket,
		Enabled:     true,
		PerPeer:     true,
		Rate:        100000,
		Burst:       10000,
		PeerLimit:   50000,
		GlobalLimit: 500000,
	}
	
	interceptor := NewRateLimitInterceptor(config)
	defer interceptor.Stop()
	
	serverInterceptor := interceptor.ServerInterceptor()
	
	req := &TestRequest{ID: 1, Message: "test"}
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		ctx := context.Background()
		// 使用不同的peer模拟真实场景
		peerID := "client-" + fmt.Sprintf("%d", b.N%100)
		info := &CallInfo{
			Method: "TestService.Process",
			Peer:   peerID,
		}
		
		for pb.Next() {
			serverInterceptor(ctx, req, info, mockHandler)
		}
	})
}