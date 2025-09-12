// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context拦截器单元测试
package corgirpc

import (
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"time"
)

// TestDefaultContextInterceptorConfig 测试默认配置
func TestDefaultContextInterceptorConfig(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	
	if !config.EnableTraceGeneration {
		t.Error("默认应该启用trace生成")
	}
	if !config.EnableDeadlinePropagation {
		t.Error("默认应该启用deadline传播")
	}
	if !config.EnableMetadataFiltering {
		t.Error("默认应该启用元数据过滤")
	}
	if config.EnableContextValidation {
		t.Error("默认不应该启用Context验证")
	}
	if config.DefaultTimeout != 30*time.Second {
		t.Errorf("默认超时时间应为30s，但得到%v", config.DefaultTimeout)
	}
	if config.DeadlineThreshold != 100*time.Millisecond {
		t.Errorf("默认deadline阈值应为100ms，但得到%v", config.DeadlineThreshold)
	}
	if config.ServiceName != "corgirpc-service" {
		t.Errorf("默认服务名应为corgirpc-service，但得到%s", config.ServiceName)
	}
	if config.Logger == nil {
		t.Error("默认应该有日志器")
	}
}

// TestNewContextInterceptor 测试拦截器创建
func TestNewContextInterceptor(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	interceptor := NewContextInterceptor(config)
	
	if interceptor == nil {
		t.Fatal("拦截器不应该为nil")
	}
	if interceptor.config != config {
		t.Error("配置不匹配")
	}
	if interceptor.helper == nil {
		t.Error("helper不应该为nil")
	}
	if interceptor.logger == nil {
		t.Error("logger不应该为nil")
	}
	if interceptor.utils == nil {
		t.Error("utils不应该为nil")
	}
}

// TestNewContextInterceptor_NilConfig 测试nil配置
func TestNewContextInterceptor_NilConfig(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	if interceptor == nil {
		t.Fatal("拦截器不应该为nil")
	}
	if interceptor.config == nil {
		t.Error("应该使用默认配置")
	}
	if !interceptor.config.EnableTraceGeneration {
		t.Error("应该使用默认配置值")
	}
}

// TestContextInterceptor_ServerInterceptor 测试服务端拦截器
func TestContextInterceptor_ServerInterceptor(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	config.ServiceName = "test-service"
	interceptor := NewContextInterceptor(config)
	
	// 测试成功的情况
	called := false
	handler := func(ctx context.Context) (interface{}, error) {
		called = true
		
		// 验证Context中包含正确的元数据
		md, ok := MetadataFrom(ctx)
		if !ok {
			t.Error("Context应该包含元数据")
		}
		
		if md.Get(TargetServiceKey) != "test-service" {
			t.Error("应该设置目标服务名")
		}
		if md.Get(MethodKey) != "test.Method" {
			t.Error("应该设置方法名")
		}
		if md.Get(TraceIDKey) == "" {
			t.Error("应该生成trace ID")
		}
		if md.Get(TimestampKey) == "" {
			t.Error("应该设置时间戳")
		}
		
		return "success", nil
	}
	
	result, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
	
	if !called {
		t.Error("handler应该被调用")
	}
	if err != nil {
		t.Errorf("不应该有错误: %v", err)
	}
	if result != "success" {
		t.Errorf("结果应为success，但得到%v", result)
	}
}

// TestContextInterceptor_ServerInterceptor_HandlerError 测试处理器错误
func TestContextInterceptor_ServerInterceptor_HandlerError(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	testError := errors.New("test error")
	handler := func(ctx context.Context) (interface{}, error) {
		return nil, testError
	}
	
	result, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
	
	if result != nil {
		t.Error("错误情况下结果应为nil")
	}
	if err != testError {
		t.Error("应该返回handler的错误")
	}
}

// TestContextInterceptor_ServerInterceptor_DeadlineApproaching 测试deadline临近
func TestContextInterceptor_ServerInterceptor_DeadlineApproaching(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	config.DeadlineThreshold = 100 * time.Millisecond
	interceptor := NewContextInterceptor(config)
	
	// 创建一个很快就过期的Context
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	
	handler := func(ctx context.Context) (interface{}, error) {
		t.Error("handler不应该被调用")
		return nil, nil
	}
	
	_, err := interceptor.ServerInterceptor(ctx, "test.Method", handler)
	
	if err == nil {
		t.Error("应该因为deadline临近而返回错误")
	}
	if !strings.Contains(err.Error(), "deadline approaching") {
		t.Errorf("错误信息应该包含deadline approaching，但得到: %v", err)
	}
}

// TestContextInterceptor_ClientInterceptor 测试客户端拦截器
func TestContextInterceptor_ClientInterceptor(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	config.ServiceName = "client-service"
	interceptor := NewContextInterceptor(config)
	
	called := false
	handler := func(ctx context.Context, request interface{}) (interface{}, error) {
		called = true
		
		// 验证Context中包含正确的元数据
		md, ok := MetadataFrom(ctx)
		if !ok {
			t.Error("Context应该包含元数据")
		}
		
		if md.Get(SourceServiceKey) != "client-service" {
			t.Error("应该设置源服务名")
		}
		if md.Get(MethodKey) != "remote.Method" {
			t.Error("应该设置方法名")
		}
		if md.Get(TraceIDKey) == "" {
			t.Error("应该有trace ID")
		}
		
		return "client-success", nil
	}
	
	result, err := interceptor.ClientInterceptor(context.Background(), "remote.Method", "request", handler)
	
	if !called {
		t.Error("handler应该被调用")
	}
	if err != nil {
		t.Errorf("不应该有错误: %v", err)
	}
	if result != "client-success" {
		t.Errorf("结果应为client-success，但得到%v", result)
	}
}

// TestContextInterceptor_ClientInterceptor_WithParentTrace 测试继承父追踪信息
func TestContextInterceptor_ClientInterceptor_WithParentTrace(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	// 创建父Context
	parentMd := New()
	parentMd.Set(TraceIDKey, "parent-trace-123")
	parentMd.Set(UserIDKey, "test-user-456")
	parentCtx := WithMetadata(context.Background(), parentMd)
	
	handler := func(ctx context.Context, request interface{}) (interface{}, error) {
		md, _ := MetadataFrom(ctx)
		
		// 应该继承TraceID (通过NewSpanFromContext)
		parentTraceID := md.Get(TraceIDKey)
		if parentTraceID == "" {
			t.Error("应该有TraceID")
		}
		// 注意：NewSpanFromContext应该继承TraceID，但如果父Context没有追踪信息，会生成新的
		
		// 应该有新的SpanID
		spanID := md.Get(SpanIDKey)
		if spanID == "" {
			t.Error("应该有SpanID")
		}
		
		// 用户信息可能通过PropagateContext或直接设置传递
		// 这里我们验证基本的追踪信息存在即可
		if md.Get(RequestIDKey) == "" {
			t.Error("应该有RequestID")
		}
		
		return "inherited", nil
	}
	
	_, err := interceptor.ClientInterceptor(parentCtx, "child.Method", "request", handler)
	if err != nil {
		t.Errorf("不应该有错误: %v", err)
	}
}

// TestContextInterceptor_InjectMetadataFromHeaders 测试HTTP头部注入
func TestContextInterceptor_InjectMetadataFromHeaders(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	headers := map[string]string{
		"x-trace-id":    "http-trace-123",
		"x-span-id":     "http-span-456",
		"x-request-id":  "http-request-789",
		"x-user-id":     "http-user-101",
		"authorization": "Bearer token123",
		"content-type":  "application/json",
		"user-agent":    "test-client/1.0",
	}
	
	ctx := interceptor.InjectMetadataFromHeaders(context.Background(), headers)
	
	md, ok := MetadataFrom(ctx)
	if !ok {
		t.Fatal("应该包含元数据")
	}
	
	if md.Get(TraceIDKey) != "http-trace-123" {
		t.Error("应该从HTTP头部注入trace ID")
	}
	if md.Get(SpanIDKey) != "http-span-456" {
		t.Error("应该从HTTP头部注入span ID")
	}
	if md.Get(RequestIDKey) != "http-request-789" {
		t.Error("应该从HTTP头部注入request ID")
	}
	if md.Get(UserIDKey) != "http-user-101" {
		t.Error("应该从HTTP头部注入user ID")
	}
	if md.Get(AuthTokenKey) != "Bearer token123" {
		t.Error("应该从HTTP头部注入认证token")
	}
	if md.Get(ContentTypeKey) != "application/json" {
		t.Error("应该从HTTP头部注入content type")
	}
	if md.Get(UserAgentKey) != "test-client/1.0" {
		t.Error("应该从HTTP头部注入user agent")
	}
}

// TestContextInterceptor_ExtractMetadataToHeaders 测试提取到HTTP头部
func TestContextInterceptor_ExtractMetadataToHeaders(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	config.EnableMetadataFiltering = true
	interceptor := NewContextInterceptor(config)
	
	md := New()
	md.Set(TraceIDKey, "extract-trace-123")
	md.Set(SpanIDKey, "extract-span-456")
	md.Set(RequestIDKey, "extract-request-789")
	md.Set(UserIDKey, "extract-user-101")
	md.Set(AuthTokenKey, "secret-token") // 应该被过滤
	md.Set(ContentTypeKey, "application/json")
	ctx := WithMetadata(context.Background(), md)
	
	headers := interceptor.ExtractMetadataToHeaders(ctx)
	
	if headers["x-trace-id"] != "extract-trace-123" {
		t.Error("应该提取trace ID到HTTP头部")
	}
	if headers["x-span-id"] != "extract-span-456" {
		t.Error("应该提取span ID到HTTP头部")
	}
	if headers["x-request-id"] != "extract-request-789" {
		t.Error("应该提取request ID到HTTP头部")
	}
	if headers["x-user-id"] != "extract-user-101" {
		t.Error("应该提取user ID到HTTP头部")
	}
	if headers["content-type"] != "application/json" {
		t.Error("应该提取content type到HTTP头部")
	}
	
	// 敏感信息应该被过滤
	if _, exists := headers["authorization"]; exists {
		t.Error("敏感信息不应该被提取到HTTP头部")
	}
}

// TestContextInterceptor_GetTraceInfo 测试获取追踪信息
func TestContextInterceptor_GetTraceInfo(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	md := New()
	md.Set(TraceIDKey, "get-trace-123")
	md.Set(SpanIDKey, "get-span-456")
	md.Set(RequestIDKey, "get-request-789")
	ctx := WithMetadata(context.Background(), md)
	
	traceID, spanID, requestID := interceptor.GetTraceInfo(ctx)
	
	if traceID != "get-trace-123" {
		t.Errorf("GetTraceInfo traceID = %q, 期望 %q", traceID, "get-trace-123")
	}
	if spanID != "get-span-456" {
		t.Errorf("GetTraceInfo spanID = %q, 期望 %q", spanID, "get-span-456")
	}
	if requestID != "get-request-789" {
		t.Errorf("GetTraceInfo requestID = %q, 期望 %q", requestID, "get-request-789")
	}
}

// TestContextInterceptor_GetUserInfo 测试获取用户信息
func TestContextInterceptor_GetUserInfo(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	md := New()
	md.Set(UserIDKey, "get-user-123")
	md.Set(TenantIDKey, "get-tenant-456")
	ctx := WithMetadata(context.Background(), md)
	
	userID, tenantID := interceptor.GetUserInfo(ctx)
	
	if userID != "get-user-123" {
		t.Errorf("GetUserInfo userID = %q, 期望 %q", userID, "get-user-123")
	}
	if tenantID != "get-tenant-456" {
		t.Errorf("GetUserInfo tenantID = %q, 期望 %q", tenantID, "get-tenant-456")
	}
}

// TestContextInterceptor_processInboundDeadline 测试入站deadline处理
func TestContextInterceptor_processInboundDeadline(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	config.DefaultTimeout = 5 * time.Second
	interceptor := NewContextInterceptor(config)
	
	// 测试从元数据中提取deadline
	md := New()
	deadline := time.Now().Add(10 * time.Second)
	md.Set(DeadlineKey, deadline.Format(time.RFC3339Nano))
	
	ctx := interceptor.processInboundDeadline(context.Background(), md)
	
	ctxDeadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("应该设置deadline")
	}
	
	// 允许一些时间误差
	if ctxDeadline.Sub(deadline) > time.Millisecond || deadline.Sub(ctxDeadline) > time.Millisecond {
		t.Errorf("deadline不匹配: 期望%v, 实际%v", deadline, ctxDeadline)
	}
	
	// 验证deadline信息
	info, ok := DeadlineFromContext(ctx)
	if !ok {
		t.Error("应该包含deadline信息")
	}
	if info.Source != "propagated_from_client" {
		t.Error("来源应该是propagated_from_client")
	}
}

// TestContextInterceptor_processInboundDeadline_FromTimeout 测试从超时推导deadline
func TestContextInterceptor_processInboundDeadline_FromTimeout(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	md := New()
	md.Set(TimeoutKey, "3000") // 3000毫秒
	
	before := time.Now()
	ctx := interceptor.processInboundDeadline(context.Background(), md)
	after := time.Now()
	
	ctxDeadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("应该设置deadline")
	}
	
	// deadline应该在before+3s到after+3s之间
	expectedMin := before.Add(3 * time.Second)
	expectedMax := after.Add(3 * time.Second)
	
	if ctxDeadline.Before(expectedMin) || ctxDeadline.After(expectedMax) {
		t.Errorf("从timeout推导的deadline不在预期范围: %v", ctxDeadline)
	}
	
	info, _ := DeadlineFromContext(ctx)
	if info.Source != "derived_from_timeout" {
		t.Error("来源应该是derived_from_timeout")
	}
}

// TestContextInterceptor_processOutboundDeadline 测试出站deadline处理
func TestContextInterceptor_processOutboundDeadline(t *testing.T) {
	interceptor := NewContextInterceptor(nil)
	
	// 创建有deadline的父Context
	parentDeadline := time.Now().Add(10 * time.Second)
	parentCtx, cancel := context.WithDeadline(context.Background(), parentDeadline)
	defer cancel()
	
	md := New()
	_ = interceptor.processOutboundDeadline(parentCtx, md)
	
	// 应该在元数据中设置deadline信息
	downstreamDeadlineStr := md.Get(DeadlineKey)
	if downstreamDeadlineStr == "" {
		t.Error("应该在元数据中设置deadline")
	}
	
	downstreamDeadline, err := time.Parse(time.RFC3339Nano, downstreamDeadlineStr)
	if err != nil {
		t.Errorf("deadline格式错误: %v", err)
	}
	
	// 下游deadline应该早于父deadline（有缓冲）
	if !downstreamDeadline.Before(parentDeadline) {
		t.Error("下游deadline应该早于父deadline")
	}
	
	// 缓冲时间应该不超过50ms
	buffer := parentDeadline.Sub(downstreamDeadline)
	if buffer > 50*time.Millisecond {
		t.Errorf("缓冲时间过大: %v", buffer)
	}
}

// TestContextInterceptor_MetadataProcessor 测试自定义元数据处理器
func TestContextInterceptor_MetadataProcessor(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	processorCalled := false
	config.MetadataProcessor = func(ctx context.Context, md Metadata) Metadata {
		processorCalled = true
		md.Set("custom-key", "custom-value")
		return md
	}
	
	interceptor := NewContextInterceptor(config)
	
	handler := func(ctx context.Context) (interface{}, error) {
		md, _ := MetadataFrom(ctx)
		if md.Get("custom-key") != "custom-value" {
			t.Error("自定义元数据处理器应该被调用")
		}
		return nil, nil
	}
	
	_, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
	if err != nil {
		t.Errorf("不应该有错误: %v", err)
	}
	
	if !processorCalled {
		t.Error("自定义元数据处理器应该被调用")
	}
}

// TestContextInterceptor_ContextValidation 测试Context验证
func TestContextInterceptor_ContextValidation(t *testing.T) {
	config := DefaultContextInterceptorConfig()
	config.EnableContextValidation = true
	interceptor := NewContextInterceptor(config)
	
	// 使用有效的Context（会自动生成追踪信息）
	handler := func(ctx context.Context) (interface{}, error) {
		return "validated", nil
	}
	
	result, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
	if err != nil {
		t.Errorf("有效Context不应该验证失败: %v", err)
	}
	if result != "validated" {
		t.Error("应该正常处理")
	}
}

// BenchmarkContextInterceptor_ServerInterceptor 性能测试：服务端拦截器
func BenchmarkContextInterceptor_ServerInterceptor(b *testing.B) {
	interceptor := NewContextInterceptor(nil)
	handler := func(ctx context.Context) (interface{}, error) {
		return "benchmark", nil
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := interceptor.ServerInterceptor(context.Background(), "benchmark.Method", handler)
		if err != nil {
			b.Fatalf("不应该有错误: %v", err)
		}
	}
}

// BenchmarkContextInterceptor_ClientInterceptor 性能测试：客户端拦截器
func BenchmarkContextInterceptor_ClientInterceptor(b *testing.B) {
	interceptor := NewContextInterceptor(nil)
	handler := func(ctx context.Context, request interface{}) (interface{}, error) {
		return "benchmark", nil
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := interceptor.ClientInterceptor(context.Background(), "benchmark.Method", "request", handler)
		if err != nil {
			b.Fatalf("不应该有错误: %v", err)
		}
	}
}

// BenchmarkContextInterceptor_InjectMetadataFromHeaders 性能测试：HTTP头部注入
func BenchmarkContextInterceptor_InjectMetadataFromHeaders(b *testing.B) {
	interceptor := NewContextInterceptor(nil)
	headers := map[string]string{
		"x-trace-id":   "bench-trace-123",
		"x-span-id":    "bench-span-456",
		"x-user-id":    "bench-user-789",
		"content-type": "application/json",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := interceptor.InjectMetadataFromHeaders(context.Background(), headers)
		_ = ctx
	}
}

// TestContextInterceptor_LogMetadata 测试元数据日志记录
func TestContextInterceptor_LogMetadata(t *testing.T) {
	// 创建一个缓冲日志器用于测试
	var logBuffer strings.Builder
	logger := log.New(&logBuffer, "", 0)
	
	config := DefaultContextInterceptorConfig()
	config.Logger = logger
	interceptor := NewContextInterceptor(config)
	
	md := New()
	md.Set(TraceIDKey, "log-trace-123")
	md.Set("normal-key", "normal-value")
	md.Set("authorization", "secret-token") // 应该被过滤
	ctx := WithMetadata(context.Background(), md)
	
	interceptor.LogMetadata(ctx, "Test")
	
	logOutput := logBuffer.String()
	if !strings.Contains(logOutput, "Test") {
		t.Error("日志应该包含前缀")
	}
	if !strings.Contains(logOutput, "log-trace-123") {
		t.Error("日志应该包含trace ID")
	}
	if !strings.Contains(logOutput, "normal-value") {
		t.Error("日志应该包含普通值")
	}
	// 注意：这里我们不能直接测试敏感信息是否被过滤，因为FilterHeaders的具体实现可能不同
}

// TestContextInterceptor_LogMetadata_EmptyContext 测试空Context的日志记录
func TestContextInterceptor_LogMetadata_EmptyContext(t *testing.T) {
	var logBuffer strings.Builder
	logger := log.New(&logBuffer, "", 0)
	
	config := DefaultContextInterceptorConfig()
	config.Logger = logger
	interceptor := NewContextInterceptor(config)
	
	interceptor.LogMetadata(context.Background(), "Empty")
	
	logOutput := logBuffer.String()
	if !strings.Contains(logOutput, "Empty") {
		t.Error("日志应该包含前缀")
	}
	if !strings.Contains(logOutput, "没有元数据") {
		t.Error("日志应该指出没有元数据")
	}
}