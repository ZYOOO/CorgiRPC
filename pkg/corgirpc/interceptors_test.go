// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 统一拦截器系统单元测试

package corgirpc

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestContextInterceptorUnified 测试统一的Context拦截器
func TestContextInterceptorUnified(t *testing.T) {
	config := DefaultInterceptorContextConfig()
	config.ServiceName = "test-service"
	config.EnableTraceGeneration = true
	config.EnableDeadlinePropagation = true

	interceptor := NewContextInterceptorUnified(config)
	if interceptor == nil {
		t.Fatal("NewContextInterceptorUnified returned nil")
	}

	// 测试服务端拦截器
	serverInterceptor := interceptor.ServerInterceptor()
	if serverInterceptor == nil {
		t.Fatal("ServerInterceptor returned nil")
	}

	// 测试客户端拦截器
	clientInterceptor := interceptor.ClientInterceptor()
	if clientInterceptor == nil {
		t.Fatal("ClientInterceptor returned nil")
	}
}

// TestServerContextInterceptor 测试服务端Context拦截器
func TestServerContextInterceptor(t *testing.T) {
	config := DefaultInterceptorContextConfig()
	config.ServiceName = "test-server"
	config.EnableTraceGeneration = true

	serverInterceptor := NewServerContextInterceptor(config)
	if serverInterceptor == nil {
		t.Fatal("NewServerContextInterceptor returned nil")
	}

	// 模拟调用
	ctx := context.Background()
	callInfo := &CallInfo{
		Method: "TestService.TestMethod",
		Peer:   "localhost:8080",
	}

	executed := false
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		executed = true
		return "test-response", nil
	}

	result, err := serverInterceptor(ctx, "test-request", callInfo, handler)
	if err != nil {
		t.Fatalf("ServerInterceptor failed: %v", err)
	}

	if !executed {
		t.Fatal("Handler was not executed")
	}

	if result != "test-response" {
		t.Fatalf("Expected 'test-response', got %v", result)
	}
}

// TestClientContextInterceptor 测试客户端Context拦截器
func TestClientContextInterceptor(t *testing.T) {
	config := DefaultInterceptorContextConfig()
	config.ServiceName = "test-client"
	config.EnableTraceGeneration = true

	clientInterceptor := NewClientContextInterceptor(config)
	if clientInterceptor == nil {
		t.Fatal("NewClientContextInterceptor returned nil")
	}

	// 模拟调用
	ctx := context.Background()
	callInfo := &CallInfo{
		Method: "TestService.TestMethod",
		Peer:   "localhost:8080",
	}

	executed := false
	invoker := func(ctx context.Context, req interface{}) (interface{}, error) {
		executed = true
		return "client-response", nil
	}

	result, err := clientInterceptor(ctx, "client-request", callInfo, invoker)
	if err != nil {
		t.Fatalf("ClientInterceptor failed: %v", err)
	}

	if !executed {
		t.Fatal("Invoker was not executed")
	}

	if result != "client-response" {
		t.Fatalf("Expected 'client-response', got %v", result)
	}
}

// TestLoggingInterceptor 测试日志拦截器
func TestLoggingInterceptor(t *testing.T) {
	config := &InterceptorLoggingConfig{}
	
	// 测试服务端日志拦截器
	serverLogging := NewServerLoggingInterceptor(config)
	if serverLogging == nil {
		t.Fatal("NewServerLoggingInterceptor returned nil")
	}

	// 测试客户端日志拦截器
	clientLogging := NewClientLoggingInterceptor(config)
	if clientLogging == nil {
		t.Fatal("NewClientLoggingInterceptor returned nil")
	}
}

// TestMetricsInterceptor 测试指标拦截器
func TestMetricsInterceptor(t *testing.T) {
	config := &InterceptorMetricsConfig{}
	
	// 测试服务端指标拦截器
	serverMetrics := NewServerMetricsInterceptor(config)
	if serverMetrics == nil {
		t.Fatal("NewServerMetricsInterceptor returned nil")
	}

	// 测试客户端指标拦截器
	clientMetrics := NewClientMetricsInterceptor(config)
	if clientMetrics == nil {
		t.Fatal("NewClientMetricsInterceptor returned nil")
	}
}

// TestRetryInterceptor 测试重试拦截器
func TestRetryInterceptor(t *testing.T) {
	policy := DefaultInterceptorRetryPolicy()
	policy.MaxAttempts = 2
	policy.BaseDelay = 10 * time.Millisecond

	retryInterceptor := NewRetryInterceptor(policy)
	if retryInterceptor == nil {
		t.Fatal("NewRetryInterceptor returned nil")
	}

	// 测试服务端重试拦截器
	serverRetry := NewServerRetryInterceptor(policy)
	if serverRetry == nil {
		t.Fatal("NewServerRetryInterceptor returned nil")
	}

	// 测试客户端重试拦截器
	clientRetry := NewClientRetryInterceptor(policy)
	if clientRetry == nil {
		t.Fatal("NewClientRetryInterceptor returned nil")
	}
}

// TestRateLimitInterceptor 测试限流拦截器
func TestRateLimitInterceptor(t *testing.T) {
	config := &InterceptorRateLimitConfig{}
	
	rateLimitInterceptor := NewRateLimitInterceptor(config)
	if rateLimitInterceptor == nil {
		t.Fatal("NewRateLimitInterceptor returned nil")
	}

	// 测试服务端限流拦截器
	serverRateLimit := NewServerRateLimitInterceptor(config)
	if serverRateLimit == nil {
		t.Fatal("NewServerRateLimitInterceptor returned nil")
	}

	// 测试客户端限流拦截器
	clientRateLimit := NewClientRateLimitInterceptor(config)
	if clientRateLimit == nil {
		t.Fatal("NewClientRateLimitInterceptor returned nil")
	}
}

// TestCircuitBreakerInterceptor 测试熔断器拦截器
func TestCircuitBreakerInterceptor(t *testing.T) {
	config := &InterceptorCircuitBreakerConfig{}
	
	breakerInterceptor, err := NewCircuitBreakerInterceptor(config)
	if err != nil {
		t.Fatalf("NewCircuitBreakerInterceptor failed: %v", err)
	}
	if breakerInterceptor == nil {
		t.Fatal("NewCircuitBreakerInterceptor returned nil")
	}

	// 测试服务端熔断器拦截器
	serverBreaker, err := NewServerCircuitBreakerInterceptor(config)
	if err != nil {
		t.Fatalf("NewServerCircuitBreakerInterceptor failed: %v", err)
	}
	if serverBreaker == nil {
		t.Fatal("NewServerCircuitBreakerInterceptor returned nil")
	}

	// 测试客户端熔断器拦截器
	clientBreaker, err := NewClientCircuitBreakerInterceptor(config)
	if err != nil {
		t.Fatalf("NewClientCircuitBreakerInterceptor failed: %v", err)
	}
	if clientBreaker == nil {
		t.Fatal("NewClientCircuitBreakerInterceptor returned nil")
	}
}

// TestAuthInterceptor 测试认证拦截器
func TestAuthInterceptor(t *testing.T) {
	config := DefaultInterceptorAuthConfig()
	config.SecretKey = []byte("test-secret-key")

	authInterceptor := NewAuthInterceptor(config)
	if authInterceptor == nil {
		t.Fatal("NewAuthInterceptor returned nil")
	}
}

// TestInterceptorChain 测试拦截器链
func TestInterceptorChain(t *testing.T) {
	// 创建多个拦截器
	contextConfig := DefaultInterceptorContextConfig()
	contextInterceptor := NewServerContextInterceptor(contextConfig)

	loggingConfig := &InterceptorLoggingConfig{}
	loggingInterceptor := NewServerLoggingInterceptor(loggingConfig)

	metricsConfig := &InterceptorMetricsConfig{}
	metricsInterceptor := NewServerMetricsInterceptor(metricsConfig)

	// 创建拦截器链 (需要实际的Interceptor实例)
	// chain := NewChain(contextInterceptor, loggingInterceptor, metricsInterceptor)
	// 注意：这里需要根据实际的Chain实现来调整

	// 验证拦截器不为nil
	if contextInterceptor == nil {
		t.Fatal("contextInterceptor is nil")
	}
	if loggingInterceptor == nil {
		t.Fatal("loggingInterceptor is nil")
	}
	if metricsInterceptor == nil {
		t.Fatal("metricsInterceptor is nil")
	}
}

// TestInterceptorCompatibility 测试新的统一API
func TestInterceptorCompatibility(t *testing.T) {
	// 测试统一API
	config := DefaultInterceptorContextConfig()
	config.ServiceName = "compat-test"

	unifiedInterceptor := NewContextInterceptorUnified(config)
	if unifiedInterceptor == nil {
		t.Fatal("NewContextInterceptorUnified returned nil")
	}

	// 测试服务端拦截器
	serverInterceptor := unifiedInterceptor.ServerInterceptor()
	if serverInterceptor == nil {
		t.Fatal("ServerInterceptor returned nil")
	}

	ctx := context.Background()
	callInfo := &CallInfo{Method: "TestMethod", Peer: "localhost:8080"}
	executed := false
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		executed = true
		return "compat-response", nil
	}

	result, err := serverInterceptor(ctx, "request", callInfo, handler)
	if err != nil {
		t.Fatalf("Unified ServerInterceptor failed: %v", err)
	}

	if !executed {
		t.Fatal("Handler was not executed")
	}

	if result != "compat-response" {
		t.Fatalf("Expected 'compat-response', got %v", result)
	}
}

// TestDefaultConfigs 测试默认配置
func TestDefaultConfigs(t *testing.T) {
	// 测试Context配置
	contextConfig := DefaultInterceptorContextConfig()
	if contextConfig == nil {
		t.Fatal("DefaultInterceptorContextConfig returned nil")
	}
	if !contextConfig.EnableTraceGeneration {
		t.Error("Expected EnableTraceGeneration to be true by default")
	}

	// 测试认证配置
	authConfig := DefaultInterceptorAuthConfig()
	if authConfig == nil {
		t.Fatal("DefaultInterceptorAuthConfig returned nil")
	}

	// 测试重试配置
	retryPolicy := DefaultInterceptorRetryPolicy()
	if retryPolicy == nil {
		t.Fatal("DefaultInterceptorRetryPolicy returned nil")
	}
	if retryPolicy.MaxAttempts <= 0 {
		t.Error("Expected MaxAttempts to be greater than 0")
	}
}

// BenchmarkContextInterceptor Context拦截器性能测试
func BenchmarkContextInterceptor(b *testing.B) {
	config := DefaultInterceptorContextConfig()
	interceptor := NewServerContextInterceptor(config)
	
	ctx := context.Background()
	callInfo := &CallInfo{Method: "BenchmarkMethod"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "benchmark", nil
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := interceptor(ctx, "request", callInfo, handler)
		if err != nil {
			b.Fatalf("Interceptor failed: %v", err)
		}
	}
}

// BenchmarkInterceptorChain 拦截器链性能测试
func BenchmarkInterceptorChain(b *testing.B) {
	// 创建多个拦截器
	contextInterceptor := NewServerContextInterceptor(DefaultInterceptorContextConfig())
	loggingInterceptor := NewServerLoggingInterceptor(&InterceptorLoggingConfig{})
	metricsInterceptor := NewServerMetricsInterceptor(&InterceptorMetricsConfig{})
	
	ctx := context.Background()
	callInfo := &CallInfo{Method: "BenchmarkChain"}
	
	// 模拟拦截器链的执行
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "chain-benchmark", nil
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 依次执行拦截器 (实际应该使用Chain)
		result, err := contextInterceptor(ctx, "request", callInfo, func(ctx context.Context, req interface{}) (interface{}, error) {
			return loggingInterceptor(ctx, req, callInfo, func(ctx context.Context, req interface{}) (interface{}, error) {
				return metricsInterceptor(ctx, req, callInfo, handler)
			})
		})
		
		if err != nil {
			b.Fatalf("Interceptor chain failed: %v", err)
		}
		if result == nil {
			b.Fatal("Interceptor chain returned nil result")
		}
	}
}

// TestInterceptorError 测试拦截器错误处理
func TestInterceptorError(t *testing.T) {
	config := DefaultInterceptorContextConfig()
	interceptor := NewServerContextInterceptor(config)
	
	ctx := context.Background()
	callInfo := &CallInfo{Method: "ErrorMethod"}
	
	// 测试handler返回错误的情况
	expectedError := fmt.Errorf("test error")
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, expectedError
	}

	result, err := interceptor(ctx, "request", callInfo, handler)
	if err == nil {
		t.Fatal("Expected error but got none")
	}
	if err != expectedError {
		t.Fatalf("Expected error %v, got %v", expectedError, err)
	}
	if result != nil {
		t.Fatalf("Expected nil result but got %v", result)
	}
}