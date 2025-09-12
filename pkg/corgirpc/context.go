// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context透传与元数据 - WithMetadata(ctx, md)、MetadataFrom(ctx)；如无trace-id则生成；deadline全链路传递
package corgirpc

import (
	"context"
	"fmt"
	"log"
	"time"
)

// 元数据在Context中的键
type contextKey int

const (
	// metadataKey 元数据在Context中的键
	metadataKey contextKey = iota
	
	// traceContextKey 追踪上下文键
	traceContextKey
	
	// deadlineContextKey 截止时间上下文键
	deadlineContextKey
)

// WithMetadata 将元数据附加到Context中
func WithMetadata(ctx context.Context, md Metadata) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	
	if md == nil {
		md = New()
	}
	
	// 确保包含追踪信息
	helper := NewHelper()
	helper.EnsureTraceID(md)
	helper.EnsureSpanID(md)
	helper.EnsureRequestID(md)
	
	// 如果没有设置时间戳，添加当前时间戳
	if md.Get(TimestampKey) == "" {
		md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
	}
	
	return context.WithValue(ctx, metadataKey, md)
}

// MetadataFrom 从Context中提取元数据
func MetadataFrom(ctx context.Context) (Metadata, bool) {
	if ctx == nil {
		return nil, false
	}
	
	md, ok := ctx.Value(metadataKey).(Metadata)
	if !ok {
		return nil, false
	}
	
	return md, true
}

// MetadataFromOrNew 从Context中提取元数据，如果不存在则创建新的
func MetadataFromOrNew(ctx context.Context) Metadata {
	if md, ok := MetadataFrom(ctx); ok {
		return md
	}
	
	// 创建新的元数据并确保包含追踪信息
	md := New()
	helper := NewHelper()
	helper.EnsureTraceID(md)
	helper.EnsureSpanID(md)
	helper.EnsureRequestID(md)
	
	return md
}

// ExtractMetadata 提取元数据的便利函数
func ExtractMetadata(ctx context.Context) Metadata {
	md, _ := MetadataFrom(ctx)
	return md
}

// TraceContext 追踪上下文
type TraceContext struct {
	TraceID   string
	SpanID    string
	ParentID  string
	RequestID string
	UserID    string
	TenantID  string
}

// WithTraceContext 将追踪上下文附加到Context中
func WithTraceContext(ctx context.Context, trace *TraceContext) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	
	if trace == nil {
		trace = &TraceContext{}
	}
	
	// 确保TraceID存在
	if trace.TraceID == "" {
		trace.TraceID = GenerateTraceID()
	}
	
	// 确保SpanID存在
	if trace.SpanID == "" {
		trace.SpanID = GenerateSpanID()
	}
	
	// 确保RequestID存在
	if trace.RequestID == "" {
		trace.RequestID = GenerateRequestID()
	}
	
	return context.WithValue(ctx, traceContextKey, trace)
}

// TraceFromContext 从Context中提取追踪上下文
func TraceFromContext(ctx context.Context) (*TraceContext, bool) {
	if ctx == nil {
		return nil, false
	}
	
	trace, ok := ctx.Value(traceContextKey).(*TraceContext)
	return trace, ok
}

// TraceFromContextOrNew 从Context中提取追踪上下文，如果不存在则创建新的
func TraceFromContextOrNew(ctx context.Context) *TraceContext {
	if trace, ok := TraceFromContext(ctx); ok {
		return trace
	}
	
	return &TraceContext{
		TraceID:   GenerateTraceID(),
		SpanID:    GenerateSpanID(),
		RequestID: GenerateRequestID(),
	}
}

// NewSpanFromContext 从Context创建新的Span
func NewSpanFromContext(ctx context.Context, operationName string) (context.Context, *TraceContext) {
	parentTrace := TraceFromContextOrNew(ctx)
	
	// 创建新的Span
	newTrace := &TraceContext{
		TraceID:   parentTrace.TraceID, // 继承TraceID
		SpanID:    GenerateSpanID(),    // 生成新的SpanID
		ParentID:  parentTrace.SpanID,  // 父SpanID
		RequestID: parentTrace.RequestID, // 继承RequestID
		UserID:    parentTrace.UserID,    // 继承UserID
		TenantID:  parentTrace.TenantID,  // 继承TenantID
	}
	
	// 将追踪信息同时更新到元数据中
	md := MetadataFromOrNew(ctx)
	md.Set(TraceIDKey, newTrace.TraceID)
	md.Set(SpanIDKey, newTrace.SpanID)
	md.Set(RequestIDKey, newTrace.RequestID)
	if newTrace.UserID != "" {
		md.Set(UserIDKey, newTrace.UserID)
	}
	if newTrace.TenantID != "" {
		md.Set(TenantIDKey, newTrace.TenantID)
	}
	
	// 设置操作名称
	if operationName != "" {
		md.Set(MethodKey, operationName)
	}
	
	newCtx := WithTraceContext(ctx, newTrace)
	newCtx = WithMetadata(newCtx, md)
	
	return newCtx, newTrace
}

// DeadlineInfo 截止时间信息
type DeadlineInfo struct {
	Deadline time.Time
	Timeout  time.Duration
	Source   string // 来源：client、server、interceptor等
}

// WithDeadlineInfo 将截止时间信息附加到Context中
func WithDeadlineInfo(ctx context.Context, info *DeadlineInfo) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	
	if info == nil {
		return ctx
	}
	
	// 将截止时间信息也添加到元数据中
	md := MetadataFromOrNew(ctx)
	md.Set(DeadlineKey, info.Deadline.Format(time.RFC3339Nano))
	if info.Timeout > 0 {
		md.Set(TimeoutKey, fmt.Sprintf("%d", info.Timeout.Milliseconds()))
	}
	
	ctx = WithMetadata(ctx, md)
	return context.WithValue(ctx, deadlineContextKey, info)
}

// DeadlineFromContext 从Context中提取截止时间信息
func DeadlineFromContext(ctx context.Context) (*DeadlineInfo, bool) {
	if ctx == nil {
		return nil, false
	}
	
	info, ok := ctx.Value(deadlineContextKey).(*DeadlineInfo)
	return info, ok
}

// WithTimeout 为Context设置超时时间
func WithTimeout(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	
	deadline := time.Now().Add(timeout)
	
	// 创建带超时的Context
	ctx, cancel := context.WithDeadline(parent, deadline)
	
	// 添加截止时间信息
	info := &DeadlineInfo{
		Deadline: deadline,
		Timeout:  timeout,
		Source:   "client",
	}
	
	ctx = WithDeadlineInfo(ctx, info)
	
	return ctx, cancel
}

// WithDeadline 为Context设置截止时间
func WithDeadline(parent context.Context, deadline time.Time) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	
	timeout := time.Until(deadline)
	
	// 创建带截止时间的Context
	ctx, cancel := context.WithDeadline(parent, deadline)
	
	// 添加截止时间信息
	info := &DeadlineInfo{
		Deadline: deadline,
		Timeout:  timeout,
		Source:   "client",
	}
	
	ctx = WithDeadlineInfo(ctx, info)
	
	return ctx, cancel
}

// PropagateContext 传播Context（用于服务间调用）
func PropagateContext(parent context.Context) context.Context {
	if parent == nil {
		return context.Background()
	}
	
	// 创建新的Context
	ctx := context.Background()
	
	// 传播元数据
	if md, ok := MetadataFrom(parent); ok {
		ctx = WithMetadata(ctx, md.Clone())
	}
	
	// 传播追踪上下文
	if _, ok := TraceFromContext(parent); ok {
		// 创建新的Span用于下游调用
		ctx, _ = NewSpanFromContext(ctx, "downstream_call")
	}
	
	// 传播截止时间（如果还有剩余时间）
	if deadline, ok := parent.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining > 0 {
			// 为下游调用保留一些时间缓冲
			buffer := remaining / 10
			if buffer > 100*time.Millisecond {
				buffer = 100 * time.Millisecond
			}
			
			downstreamDeadline := deadline.Add(-buffer)
			if time.Until(downstreamDeadline) > 0 {
				ctx, _ = context.WithDeadline(ctx, downstreamDeadline)
				
				info := &DeadlineInfo{
					Deadline: downstreamDeadline,
					Timeout:  time.Until(downstreamDeadline),
					Source:   "propagated",
				}
				ctx = WithDeadlineInfo(ctx, info)
			}
		}
	}
	
	return ctx
}

// ContextLogger Context感知的日志器
type ContextLogger struct {
	logger *log.Logger
}

// NewContextLogger 创建Context感知的日志器
func NewContextLogger(logger *log.Logger) *ContextLogger {
	if logger == nil {
		logger = log.Default()
	}
	
	return &ContextLogger{logger: logger}
}

// LogWithContext 使用Context信息记录日志
func (cl *ContextLogger) LogWithContext(ctx context.Context, level string, msg string) {
	var traceInfo string
	
	// 从元数据中提取追踪信息
	if md, ok := MetadataFrom(ctx); ok {
		helper := NewHelper()
		traceID := helper.ExtractTraceID(md)
		spanID := helper.ExtractSpanID(md)
		requestID := helper.ExtractRequestID(md)
		
		traceInfo = fmt.Sprintf("[trace_id=%s span_id=%s request_id=%s]", 
			traceID, spanID, requestID)
	} else {
		traceInfo = "[no_trace]"
	}
	
	cl.logger.Printf("[%s] %s %s", level, traceInfo, msg)
}

// Info 记录Info级别日志
func (cl *ContextLogger) Info(ctx context.Context, msg string) {
	cl.LogWithContext(ctx, "INFO", msg)
}

// Warn 记录Warn级别日志
func (cl *ContextLogger) Warn(ctx context.Context, msg string) {
	cl.LogWithContext(ctx, "WARN", msg)
}

// Error 记录Error级别日志
func (cl *ContextLogger) Error(ctx context.Context, msg string) {
	cl.LogWithContext(ctx, "ERROR", msg)
}

// Debug 记录Debug级别日志
func (cl *ContextLogger) Debug(ctx context.Context, msg string) {
	cl.LogWithContext(ctx, "DEBUG", msg)
}

// ContextUtils Context工具函数
type ContextUtils struct{}

// NewContextUtils 创建Context工具实例
func NewContextUtils() *ContextUtils {
	return &ContextUtils{}
}

// IsDeadlineApproaching 检查截止时间是否临近
func (cu *ContextUtils) IsDeadlineApproaching(ctx context.Context, threshold time.Duration) bool {
	if ctx == nil {
		return false
	}
	
	deadline, ok := ctx.Deadline()
	if !ok {
		return false
	}
	
	remaining := time.Until(deadline)
	return remaining <= threshold
}

// GetRemainingTime 获取剩余时间
func (cu *ContextUtils) GetRemainingTime(ctx context.Context) time.Duration {
	if ctx == nil {
		return 0
	}
	
	deadline, ok := ctx.Deadline()
	if !ok {
		return time.Hour * 24 // 返回一个很大的值表示没有限制
	}
	
	remaining := time.Until(deadline)
	if remaining < 0 {
		return 0
	}
	
	return remaining
}

// ExtractUserInfo 从Context中提取用户信息
func (cu *ContextUtils) ExtractUserInfo(ctx context.Context) (userID, tenantID string) {
	md, ok := MetadataFrom(ctx)
	if !ok {
		return "", ""
	}
	
	helper := NewHelper()
	userID = helper.ExtractUserID(md)
	tenantID = helper.ExtractTenantID(md)
	
	return userID, tenantID
}

// ExtractRequestInfo 从Context中提取请求信息
func (cu *ContextUtils) ExtractRequestInfo(ctx context.Context) (traceID, spanID, requestID string) {
	md, ok := MetadataFrom(ctx)
	if !ok {
		return "", "", ""
	}
	
	helper := NewHelper()
	traceID = helper.ExtractTraceID(md)
	spanID = helper.ExtractSpanID(md)
	requestID = helper.ExtractRequestID(md)
	
	return traceID, spanID, requestID
}

// ValidateContext 验证Context的完整性
func (cu *ContextUtils) ValidateContext(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("context is nil")
	}
	
	md, ok := MetadataFrom(ctx)
	if !ok {
		return fmt.Errorf("metadata not found in context")
	}
	
	helper := NewHelper()
	
	// 检查必要的追踪信息
	if !helper.IsTraced(md) {
		return fmt.Errorf("trace information missing")
	}
	
	traceID := helper.ExtractTraceID(md)
	if traceID == "" {
		return fmt.Errorf("trace_id is empty")
	}
	
	spanID := helper.ExtractSpanID(md)
	if spanID == "" {
		return fmt.Errorf("span_id is empty")
	}
	
	return nil
}

// CloneContextWithNewSpan 克隆Context并创建新的Span
func (cu *ContextUtils) CloneContextWithNewSpan(ctx context.Context, operation string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	
	// 创建新的Span
	newCtx, _ := NewSpanFromContext(ctx, operation)
	
	return newCtx
}

// MergeContextMetadata 合并多个Context的元数据
func MergeContextMetadata(ctxs ...context.Context) context.Context {
	var mds []Metadata
	
	for _, ctx := range ctxs {
		if ctx == nil {
			continue
		}
		
		if md, ok := MetadataFrom(ctx); ok {
			mds = append(mds, md)
		}
	}
	
	if len(mds) == 0 {
		return context.Background()
	}
	
	// 合并元数据
	merged := MergeMetadata(mds...)
	
	// 使用第一个有效的Context作为基础
	var baseCtx context.Context = context.Background()
	for _, ctx := range ctxs {
		if ctx != nil {
			baseCtx = ctx
			break
		}
	}
	
	return WithMetadata(baseCtx, merged)
}

// CreateRequestContext 创建请求Context（用于新的RPC调用）
func CreateRequestContext(parentCtx context.Context, method string, timeout time.Duration) context.Context {
	ctx := context.Background()
	
	// 如果有父Context，传播其信息
	if parentCtx != nil {
		ctx = PropagateContext(parentCtx)
	}
	
	// 添加方法信息
	md := MetadataFromOrNew(ctx)
	md.Set(MethodKey, method)
	md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
	
	ctx = WithMetadata(ctx, md)
	
	// 设置超时
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = WithTimeout(ctx, timeout)
		
		// 注意：这里我们不能直接返回cancel，实际使用时需要调用者管理
		_ = cancel
	}
	
	return ctx
}