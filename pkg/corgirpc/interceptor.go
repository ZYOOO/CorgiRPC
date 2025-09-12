// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context拦截器 - 在拦截器中注入/提取元数据，deadline全链路传递并生效
package corgirpc

import (
	"context"
	"fmt"
	"log"
	"time"
)

// ContextInterceptorConfig Context拦截器配置
type ContextInterceptorConfig struct {
	// 是否启用trace ID自动生成
	EnableTraceGeneration bool
	
	// 是否启用deadline传播
	EnableDeadlinePropagation bool
	
	// 是否启用元数据过滤（过滤敏感信息）
	EnableMetadataFiltering bool
	
	// 是否启用Context验证
	EnableContextValidation bool
	
	// 默认超时时间（当没有设置deadline时）
	DefaultTimeout time.Duration
	
	// Deadline提前终止阈值
	DeadlineThreshold time.Duration
	
	// 日志器
	Logger *log.Logger
	
	// 服务名称（用于追踪）
	ServiceName string
	
	// 自定义元数据处理器
	MetadataProcessor func(ctx context.Context, md Metadata) Metadata
}

// DefaultContextInterceptorConfig 默认Context拦截器配置
func DefaultContextInterceptorConfig() *ContextInterceptorConfig {
	return &ContextInterceptorConfig{
		EnableTraceGeneration:     true,
		EnableDeadlinePropagation: true,
		EnableMetadataFiltering:   true,
		EnableContextValidation:   false, // 默认关闭，避免过于严格
		DefaultTimeout:            30 * time.Second,
		DeadlineThreshold:         100 * time.Millisecond,
		Logger:                    log.Default(),
		ServiceName:               "corgirpc-service",
	}
}

// ContextInterceptor Context拦截器
type ContextInterceptor struct {
	config *ContextInterceptorConfig
	helper *MetadataHelper
	logger *ContextLogger
	utils  *ContextUtils
}

// NewContextInterceptor 创建Context拦截器
func NewContextInterceptor(config *ContextInterceptorConfig) *ContextInterceptor {
	if config == nil {
		config = DefaultContextInterceptorConfig()
	}
	
	return &ContextInterceptor{
		config: config,
		helper: NewHelper(),
		logger: NewContextLogger(config.Logger),
		utils:  NewContextUtils(),
	}
}

// ServerInterceptor 服务端拦截器
func (ci *ContextInterceptor) ServerInterceptor(
	ctx context.Context,
	method string,
	handler func(context.Context) (interface{}, error),
) (interface{}, error) {
	// 开始时间
	startTime := time.Now()
	
	// 处理入站Context
	ctx = ci.processInboundContext(ctx, method)
	
	// 记录请求开始日志
	ci.logger.Info(ctx, fmt.Sprintf("RPC调用开始: method=%s", method))
	
	// 检查deadline是否即将到期
	if ci.config.EnableDeadlinePropagation && ci.utils.IsDeadlineApproaching(ctx, ci.config.DeadlineThreshold) {
		ci.logger.Warn(ctx, "Deadline即将到期，提前终止请求")
		return nil, fmt.Errorf("deadline approaching: remaining time less than %v", ci.config.DeadlineThreshold)
	}
	
	// 执行实际的处理逻辑
	result, err := handler(ctx)
	
	// 记录请求结束日志
	duration := time.Since(startTime)
	if err != nil {
		ci.logger.Error(ctx, fmt.Sprintf("RPC调用失败: method=%s duration=%v error=%v", method, duration, err))
	} else {
		ci.logger.Info(ctx, fmt.Sprintf("RPC调用成功: method=%s duration=%v", method, duration))
	}
	
	return result, err
}

// ClientInterceptor 客户端拦截器
func (ci *ContextInterceptor) ClientInterceptor(
	ctx context.Context,
	method string,
	request interface{},
	handler func(context.Context, interface{}) (interface{}, error),
) (interface{}, error) {
	// 开始时间
	startTime := time.Now()
	
	// 处理出站Context
	ctx = ci.processOutboundContext(ctx, method)
	
	// 记录请求开始日志
	ci.logger.Info(ctx, fmt.Sprintf("发起RPC调用: method=%s", method))
	
	// 检查deadline
	if ci.config.EnableDeadlinePropagation {
		remaining := ci.utils.GetRemainingTime(ctx)
		if remaining <= ci.config.DeadlineThreshold {
			ci.logger.Warn(ctx, "Deadline即将到期，取消RPC调用")
			return nil, fmt.Errorf("deadline approaching: remaining time %v less than threshold %v", remaining, ci.config.DeadlineThreshold)
		}
	}
	
	// 执行实际的调用
	result, err := handler(ctx, request)
	
	// 记录请求结束日志
	duration := time.Since(startTime)
	if err != nil {
		ci.logger.Error(ctx, fmt.Sprintf("RPC调用失败: method=%s duration=%v error=%v", method, duration, err))
	} else {
		ci.logger.Info(ctx, fmt.Sprintf("RPC调用成功: method=%s duration=%v", method, duration))
	}
	
	return result, err
}

// processInboundContext 处理入站Context（服务端）
func (ci *ContextInterceptor) processInboundContext(ctx context.Context, method string) context.Context {
	// 获取或创建元数据
	md := MetadataFromOrNew(ctx)
	
	// 确保trace ID存在
	if ci.config.EnableTraceGeneration {
		ci.helper.EnsureTraceID(md)
		ci.helper.EnsureSpanID(md)
		ci.helper.EnsureRequestID(md)
	}
	
	// 设置目标服务信息
	md.Set(TargetServiceKey, ci.config.ServiceName)
	md.Set(MethodKey, method)
	
	// 如果没有时间戳，添加服务端接收时间戳
	if md.Get(TimestampKey) == "" {
		md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
	}
	
	// 处理deadline传播
	if ci.config.EnableDeadlinePropagation {
		ctx = ci.processInboundDeadline(ctx, md)
	}
	
	// 自定义元数据处理
	if ci.config.MetadataProcessor != nil {
		md = ci.config.MetadataProcessor(ctx, md)
	}
	
	// 更新Context
	ctx = WithMetadata(ctx, md)
	
	// Context验证
	if ci.config.EnableContextValidation {
		if err := ci.utils.ValidateContext(ctx); err != nil {
			ci.logger.Warn(ctx, fmt.Sprintf("Context验证失败: %v", err))
		}
	}
	
	return ctx
}

// processOutboundContext 处理出站Context（客户端）
func (ci *ContextInterceptor) processOutboundContext(ctx context.Context, method string) context.Context {
	// 传播父Context或创建新Context
	if ctx == nil {
		ctx = context.Background()
	}
	
	// 创建新的Span用于客户端调用
	ctx, _ = NewSpanFromContext(ctx, method)
	
	// 获取元数据
	md := MetadataFromOrNew(ctx)
	
	// 设置源服务信息
	md.Set(SourceServiceKey, ci.config.ServiceName)
	md.Set(MethodKey, method)
	
	// 设置客户端调用时间戳
	md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
	
	// 处理deadline传播
	if ci.config.EnableDeadlinePropagation {
		ctx = ci.processOutboundDeadline(ctx, md)
	}
	
	// 过滤敏感信息（用于出站）
	if ci.config.EnableMetadataFiltering {
		// 注意：这里不过滤原始元数据，而是在日志记录时过滤
	}
	
	// 自定义元数据处理
	if ci.config.MetadataProcessor != nil {
		md = ci.config.MetadataProcessor(ctx, md)
	}
	
	// 更新Context
	ctx = WithMetadata(ctx, md)
	
	return ctx
}

// processInboundDeadline 处理入站deadline
func (ci *ContextInterceptor) processInboundDeadline(ctx context.Context, md Metadata) context.Context {
	// 从元数据中提取deadline信息
	if deadlineStr := md.Get(DeadlineKey); deadlineStr != "" {
		if deadline, err := time.Parse(time.RFC3339Nano, deadlineStr); err == nil {
			// 检查deadline是否仍然有效
			if time.Until(deadline) > 0 {
				ctx, _ = context.WithDeadline(ctx, deadline)
				
				// 添加deadline信息到Context
				info := &DeadlineInfo{
					Deadline: deadline,
					Timeout:  time.Until(deadline),
					Source:   "propagated_from_client",
				}
				ctx = WithDeadlineInfo(ctx, info)
			}
		}
	} else if timeoutStr := md.Get(TimeoutKey); timeoutStr != "" {
		// 从timeout推导deadline
		var timeoutMs int64
		if _, err := fmt.Sscanf(timeoutStr, "%d", &timeoutMs); err == nil {
			timeout := time.Duration(timeoutMs) * time.Millisecond
			deadline := time.Now().Add(timeout)
			
			ctx, _ = context.WithDeadline(ctx, deadline)
			
			info := &DeadlineInfo{
				Deadline: deadline,
				Timeout:  timeout,
				Source:   "derived_from_timeout",
			}
			ctx = WithDeadlineInfo(ctx, info)
		}
	} else if ci.config.DefaultTimeout > 0 {
		// 使用默认超时
		deadline := time.Now().Add(ci.config.DefaultTimeout)
		ctx, _ = context.WithDeadline(ctx, deadline)
		
		info := &DeadlineInfo{
			Deadline: deadline,
			Timeout:  ci.config.DefaultTimeout,
			Source:   "default_timeout",
		}
		ctx = WithDeadlineInfo(ctx, info)
	}
	
	return ctx
}

// processOutboundDeadline 处理出站deadline
func (ci *ContextInterceptor) processOutboundDeadline(ctx context.Context, md Metadata) context.Context {
	// 如果Context已经有deadline，传播它
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining > 0 {
			// 为下游调用预留一些缓冲时间
			buffer := remaining / 20 // 5%的缓冲时间
			if buffer > 50*time.Millisecond {
				buffer = 50 * time.Millisecond
			}
			
			downstreamDeadline := deadline.Add(-buffer)
			if time.Until(downstreamDeadline) > 0 {
				// 更新元数据中的deadline信息
				md.Set(DeadlineKey, downstreamDeadline.Format(time.RFC3339Nano))
				md.Set(TimeoutKey, fmt.Sprintf("%d", time.Until(downstreamDeadline).Milliseconds()))
			}
		}
	} else if ci.config.DefaultTimeout > 0 {
		// 如果没有deadline，使用默认超时
		deadline := time.Now().Add(ci.config.DefaultTimeout)
		ctx, _ = context.WithDeadline(ctx, deadline)
		
		md.Set(DeadlineKey, deadline.Format(time.RFC3339Nano))
		md.Set(TimeoutKey, fmt.Sprintf("%d", ci.config.DefaultTimeout.Milliseconds()))
		
		info := &DeadlineInfo{
			Deadline: deadline,
			Timeout:  ci.config.DefaultTimeout,
			Source:   "client_default",
		}
		ctx = WithDeadlineInfo(ctx, info)
	}
	
	return ctx
}

// InjectMetadataFromHeaders 从HTTP头部注入元数据（用于HTTP网关）
func (ci *ContextInterceptor) InjectMetadataFromHeaders(ctx context.Context, headers map[string]string) context.Context {
	md := MetadataFromOrNew(ctx)
	
	// 映射HTTP头部到元数据
	headerMappings := map[string]string{
		"x-trace-id":       TraceIDKey,
		"x-span-id":        SpanIDKey,
		"x-request-id":     RequestIDKey,
		"x-user-id":        UserIDKey,
		"x-tenant-id":      TenantIDKey,
		"authorization":    AuthTokenKey,
		"content-type":     ContentTypeKey,
		"user-agent":       UserAgentKey,
		"x-forwarded-for":  "x-forwarded-for",
		"x-real-ip":        "x-real-ip",
	}
	
	for httpHeader, mdKey := range headerMappings {
		if value, ok := headers[httpHeader]; ok && value != "" {
			md.Set(mdKey, value)
		}
	}
	
	// 确保必要的追踪信息
	if ci.config.EnableTraceGeneration {
		ci.helper.EnsureTraceID(md)
		ci.helper.EnsureSpanID(md)
		ci.helper.EnsureRequestID(md)
	}
	
	return WithMetadata(ctx, md)
}

// ExtractMetadataToHeaders 提取元数据到HTTP头部（用于HTTP网关）
func (ci *ContextInterceptor) ExtractMetadataToHeaders(ctx context.Context) map[string]string {
	headers := make(map[string]string)
	
	md, ok := MetadataFrom(ctx)
	if !ok {
		return headers
	}
	
	// 过滤后的元数据（移除敏感信息）
	if ci.config.EnableMetadataFiltering {
		md = ci.helper.FilterHeaders(md)
	}
	
	// 映射元数据到HTTP头部
	headerMappings := map[string]string{
		TraceIDKey:       "x-trace-id",
		SpanIDKey:        "x-span-id",
		RequestIDKey:     "x-request-id",
		UserIDKey:        "x-user-id",
		TenantIDKey:      "x-tenant-id",
		ContentTypeKey:   "content-type",
		UserAgentKey:     "user-agent",
		"x-forwarded-for": "x-forwarded-for",
		"x-real-ip":      "x-real-ip",
	}
	
	for mdKey, httpHeader := range headerMappings {
		if value := md.Get(mdKey); value != "" {
			headers[httpHeader] = value
		}
	}
	
	return headers
}

// GetTraceInfo 获取追踪信息（便利方法）
func (ci *ContextInterceptor) GetTraceInfo(ctx context.Context) (traceID, spanID, requestID string) {
	return ci.utils.ExtractRequestInfo(ctx)
}

// GetUserInfo 获取用户信息（便利方法）
func (ci *ContextInterceptor) GetUserInfo(ctx context.Context) (userID, tenantID string) {
	return ci.utils.ExtractUserInfo(ctx)
}

// LogMetadata 记录元数据信息（用于调试）
func (ci *ContextInterceptor) LogMetadata(ctx context.Context, prefix string) {
	md, ok := MetadataFrom(ctx)
	if !ok {
		ci.logger.Debug(ctx, fmt.Sprintf("%s: 没有元数据", prefix))
		return
	}
	
	// 过滤敏感信息用于日志记录
	filtered := ci.helper.FilterHeaders(md)
	ci.logger.Debug(ctx, fmt.Sprintf("%s: metadata=%s", prefix, filtered.String()))
}