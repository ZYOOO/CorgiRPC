// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context拦截器 - 统一的Context和Metadata管理系统

package interceptor

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"time"
)

// ContextConfig Context拦截器配置
type ContextConfig struct {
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
	MetadataProcessor func(ctx context.Context, md map[string]string) map[string]string
}

// DefaultContextConfig 默认Context拦截器配置
func DefaultContextConfig() *ContextConfig {
	return &ContextConfig{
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
	config *ContextConfig
}

// NewContextInterceptor 创建Context拦截器
func NewContextInterceptor(config *ContextConfig) *ContextInterceptor {
	if config == nil {
		config = DefaultContextConfig()
	}
	
	return &ContextInterceptor{
		config: config,
	}
}

// ServerInterceptor 服务端拦截器
func (ci *ContextInterceptor) ServerInterceptor() UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		startTime := time.Now()
		
		// 处理入站Context
		ctx = ci.processInboundContext(ctx, info.Method)
		
		// 记录请求开始日志
		ci.logInfo(ctx, fmt.Sprintf("RPC调用开始: method=%s", info.Method))
		
		// 检查deadline是否即将到期
		if ci.config.EnableDeadlinePropagation && ci.isDeadlineApproaching(ctx) {
			ci.logWarn(ctx, "Deadline即将到期，提前终止请求")
			return nil, fmt.Errorf("deadline approaching: remaining time less than %v", ci.config.DeadlineThreshold)
		}
		
		// 执行实际的处理逻辑
		result, err := handler(ctx, req)
		
		// 记录请求结束日志
		duration := time.Since(startTime)
		if err != nil {
			ci.logError(ctx, fmt.Sprintf("RPC调用失败: method=%s duration=%v error=%v", info.Method, duration, err))
		} else {
			ci.logInfo(ctx, fmt.Sprintf("RPC调用成功: method=%s duration=%v", info.Method, duration))
		}
		
		return result, err
	}
}

// ClientInterceptor 客户端拦截器
func (ci *ContextInterceptor) ClientInterceptor() UnaryClientInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		startTime := time.Now()
		
		// 处理出站Context
		ctx = ci.processOutboundContext(ctx, info.Method)
		
		// 记录请求开始日志
		ci.logInfo(ctx, fmt.Sprintf("发起RPC调用: method=%s", info.Method))
		
		// 检查deadline
		if ci.config.EnableDeadlinePropagation {
			remaining := ci.getRemainingTime(ctx)
			if remaining <= ci.config.DeadlineThreshold {
				ci.logWarn(ctx, "Deadline即将到期，取消RPC调用")
				return nil, fmt.Errorf("deadline approaching: remaining time %v less than threshold %v", remaining, ci.config.DeadlineThreshold)
			}
		}
		
		// 执行实际的调用
		result, err := invoker(ctx, req)
		
		// 记录请求结束日志
		duration := time.Since(startTime)
		if err != nil {
			ci.logError(ctx, fmt.Sprintf("RPC调用失败: method=%s duration=%v error=%v", info.Method, duration, err))
		} else {
			ci.logInfo(ctx, fmt.Sprintf("RPC调用成功: method=%s duration=%v", info.Method, duration))
		}
		
		return result, err
	}
}

// processInboundContext 处理入站Context（服务端）
func (ci *ContextInterceptor) processInboundContext(ctx context.Context, method string) context.Context {
	// 获取或创建元数据
	md := ci.getMetadataFromContext(ctx)
	if md == nil {
		md = make(map[string]string)
	}
	
	// 确保trace ID存在
	if ci.config.EnableTraceGeneration {
		ci.ensureTraceID(md)
		ci.ensureSpanID(md)
		ci.ensureRequestID(md)
	}
	
	// 设置目标服务信息
	md["target-service"] = ci.config.ServiceName
	md["method"] = method
	
	// 如果没有时间戳，添加服务端接收时间戳
	if md["timestamp"] == "" {
		md["timestamp"] = time.Now().Format(time.RFC3339Nano)
	}
	
	// 处理deadline传播
	if ci.config.EnableDeadlinePropagation {
		ctx = ci.processInboundDeadline(ctx, md)
	}
	
	// 自定义元数据处理
	if ci.config.MetadataProcessor != nil {
		md = ci.config.MetadataProcessor(ctx, md)
	}
	
	// 更新Context - 这里需要实际的metadata库支持
	ctx = ci.withMetadata(ctx, md)
	
	// Context验证
	if ci.config.EnableContextValidation {
		if err := ci.validateContext(ctx); err != nil {
			ci.logWarn(ctx, fmt.Sprintf("Context验证失败: %v", err))
		}
	}
	
	return ctx
}

// processOutboundContext 处理出站Context（客户端）
func (ci *ContextInterceptor) processOutboundContext(ctx context.Context, method string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	
	// 获取或创建元数据
	md := ci.getMetadataFromContext(ctx)
	if md == nil {
		md = make(map[string]string)
	}
	
	// 确保trace信息存在
	if ci.config.EnableTraceGeneration {
		ci.ensureTraceID(md)
		ci.ensureSpanID(md)
		ci.ensureRequestID(md)
	}
	
	// 设置客户端信息
	md["client-service"] = ci.config.ServiceName
	md["method"] = method
	md["timestamp"] = time.Now().Format(time.RFC3339Nano)
	
	// 处理deadline传播
	if ci.config.EnableDeadlinePropagation {
		ctx = ci.processOutboundDeadline(ctx, md)
	}
	
	// 自定义元数据处理
	if ci.config.MetadataProcessor != nil {
		md = ci.config.MetadataProcessor(ctx, md)
	}
	
	// 更新Context
	ctx = ci.withMetadata(ctx, md)
	
	return ctx
}

// 辅助方法
func (ci *ContextInterceptor) ensureTraceID(md map[string]string) {
	if md["trace-id"] == "" {
		md["trace-id"] = ci.generateID()
	}
}

func (ci *ContextInterceptor) ensureSpanID(md map[string]string) {
	if md["span-id"] == "" {
		md["span-id"] = ci.generateID()
	}
}

func (ci *ContextInterceptor) ensureRequestID(md map[string]string) {
	if md["request-id"] == "" {
		md["request-id"] = ci.generateID()
	}
}

func (ci *ContextInterceptor) generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func (ci *ContextInterceptor) isDeadlineApproaching(ctx context.Context) bool {
	deadline, ok := ctx.Deadline()
	if !ok {
		return false
	}
	
	remaining := time.Until(deadline)
	return remaining <= ci.config.DeadlineThreshold
}

func (ci *ContextInterceptor) getRemainingTime(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return ci.config.DefaultTimeout
	}
	
	return time.Until(deadline)
}

func (ci *ContextInterceptor) processInboundDeadline(ctx context.Context, md map[string]string) context.Context {
	// 如果有deadline信息，应用它
	if deadlineStr := md["deadline"]; deadlineStr != "" {
		if deadline, err := time.Parse(time.RFC3339Nano, deadlineStr); err == nil {
			ctx, _ = context.WithDeadline(ctx, deadline)
		}
	}
	return ctx
}

func (ci *ContextInterceptor) processOutboundDeadline(ctx context.Context, md map[string]string) context.Context {
	// 传播deadline到下游
	if deadline, ok := ctx.Deadline(); ok {
		md["deadline"] = deadline.Format(time.RFC3339Nano)
	} else if ci.config.DefaultTimeout > 0 {
		// 如果没有deadline，使用默认超时
		deadline := time.Now().Add(ci.config.DefaultTimeout)
		md["deadline"] = deadline.Format(time.RFC3339Nano)
		ctx, _ = context.WithDeadline(ctx, deadline)
	}
	return ctx
}

func (ci *ContextInterceptor) validateContext(ctx context.Context) error {
	// 基本的Context验证逻辑
	if ctx == nil {
		return fmt.Errorf("context is nil")
	}
	
	// 检查是否有必要的trace信息
	md := ci.getMetadataFromContext(ctx)
	if md != nil {
		if md["trace-id"] == "" {
			return fmt.Errorf("missing trace-id in context")
		}
	}
	
	return nil
}

// 元数据处理方法 (需要根据实际的metadata实现来调整)
func (ci *ContextInterceptor) getMetadataFromContext(ctx context.Context) map[string]string {
	// 这里需要根据实际的metadata实现来获取
	// 暂时返回空map，实际使用时需要对接metadata系统
	return make(map[string]string)
}

func (ci *ContextInterceptor) withMetadata(ctx context.Context, md map[string]string) context.Context {
	// 这里需要根据实际的metadata实现来设置
	// 暂时返回原context，实际使用时需要对接metadata系统
	return ctx
}

// 日志方法
func (ci *ContextInterceptor) logInfo(ctx context.Context, msg string) {
	if ci.config.Logger != nil {
		ci.config.Logger.Printf("[INFO] %s", msg)
	}
}

func (ci *ContextInterceptor) logWarn(ctx context.Context, msg string) {
	if ci.config.Logger != nil {
		ci.config.Logger.Printf("[WARN] %s", msg)
	}
}

func (ci *ContextInterceptor) logError(ctx context.Context, msg string) {
	if ci.config.Logger != nil {
		ci.config.Logger.Printf("[ERROR] %s", msg)
	}
}