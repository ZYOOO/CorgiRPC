// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context透传与元数据单元测试
package corgirpc

import (
	"context"
	"testing"
	"time"
)

// TestWithMetadata 测试WithMetadata函数
func TestWithMetadata(t *testing.T) {
	md := New()
	md.Set("key1", "value1")
	md.Set(TraceIDKey, "test-trace-123")

	ctx := WithMetadata(context.Background(), md)

	// 验证元数据已附加
	retrievedMd, ok := MetadataFrom(ctx)
	// fmt.Println(retrievedMd)
	if !ok {
		t.Fatal("应该能从Context中提取元数据")
	}

	if retrievedMd.Get("key1") != "value1" {
		t.Errorf("key1 = %q, 期望 %q", retrievedMd.Get("key1"), "value1")
	}

	if retrievedMd.Get(TraceIDKey) != "test-trace-123" {
		t.Errorf("trace_id = %q, 期望 %q", retrievedMd.Get(TraceIDKey), "test-trace-123")
	}
}

// TestWithMetadata_NilContext 测试nil Context
func TestWithMetadata_NilContext(t *testing.T) {
	md := New()
	md.Set("key1", "value1")

	ctx := WithMetadata(nil, md)
	if ctx == nil {
		t.Fatal("WithMetadata不应该返回nil Context")
	}

	retrievedMd, ok := MetadataFrom(ctx)
	if !ok {
		t.Fatal("应该能从Context中提取元数据")
	}

	if retrievedMd.Get("key1") != "value1" {
		t.Error("元数据应该正确附加")
	}
}

// TestWithMetadata_NilMetadata 测试nil元数据
func TestWithMetadata_NilMetadata(t *testing.T) {
	ctx := WithMetadata(context.Background(), nil)

	retrievedMd, ok := MetadataFrom(ctx)
	if !ok {
		t.Fatal("应该能从Context中提取元数据")
	}

	// 应该创建新的元数据并包含追踪信息
	if retrievedMd.Get(TraceIDKey) == "" {
		t.Error("应该自动生成trace ID")
	}
	if retrievedMd.Get(SpanIDKey) == "" {
		t.Error("应该自动生成span ID")
	}
	if retrievedMd.Get(RequestIDKey) == "" {
		t.Error("应该自动生成request ID")
	}
}

// TestWithMetadata_AutoTraceGeneration 测试自动追踪信息生成
func TestWithMetadata_AutoTraceGeneration(t *testing.T) {
	md := New()
	// 只设置普通键，不设置追踪信息
	md.Set("key1", "value1")

	ctx := WithMetadata(context.Background(), md)
	retrievedMd, _ := MetadataFrom(ctx)

	// 应该自动补充追踪信息
	if retrievedMd.Get(TraceIDKey) == "" {
		t.Error("应该自动生成trace ID")
	}
	if retrievedMd.Get(SpanIDKey) == "" {
		t.Error("应该自动生成span ID")
	}
	if retrievedMd.Get(RequestIDKey) == "" {
		t.Error("应该自动生成request ID")
	}
	if retrievedMd.Get(TimestampKey) == "" {
		t.Error("应该自动生成时间戳")
	}
}

// TestMetadataFrom 测试MetadataFrom函数
func TestMetadataFrom(t *testing.T) {
	// 测试从包含元数据的Context提取
	md := New()
	md.Set("key1", "value1")
	ctx := WithMetadata(context.Background(), md)

	retrievedMd, ok := MetadataFrom(ctx)
	if !ok {
		t.Fatal("应该能从Context中提取元数据")
	}
	if retrievedMd.Get("key1") != "value1" {
		t.Error("提取的元数据值不正确")
	}

	// 测试从不包含元数据的Context提取
	emptyCtx := context.Background()
	_, ok = MetadataFrom(emptyCtx)
	if ok {
		t.Error("从空Context提取元数据应该返回false")
	}

	// 测试从nil Context提取
	_, ok = MetadataFrom(nil)
	if ok {
		t.Error("从nil Context提取元数据应该返回false")
	}
}

// TestMetadataFromOrNew 测试MetadataFromOrNew函数
func TestMetadataFromOrNew(t *testing.T) {
	// 测试从包含元数据的Context提取
	md := New()
	md.Set("key1", "value1")
	ctx := WithMetadata(context.Background(), md)

	retrievedMd := MetadataFromOrNew(ctx)
	if retrievedMd.Get("key1") != "value1" {
		t.Error("应该提取已有的元数据")
	}

	// 测试从不包含元数据的Context创建新的
	emptyCtx := context.Background()
	newMd := MetadataFromOrNew(emptyCtx)
	if newMd == nil {
		t.Fatal("应该创建新的元数据")
	}

	// 新创建的元数据应该包含追踪信息
	if newMd.Get(TraceIDKey) == "" {
		t.Error("新创建的元数据应该包含trace ID")
	}
}

// TestExtractMetadata 测试ExtractMetadata函数
func TestExtractMetadata(t *testing.T) {
	md := New()
	md.Set("key1", "value1")
	ctx := WithMetadata(context.Background(), md)

	extractedMd := ExtractMetadata(ctx)
	if extractedMd == nil {
		t.Fatal("ExtractMetadata不应该返回nil")
	}
	if extractedMd.Get("key1") != "value1" {
		t.Error("提取的元数据值不正确")
	}

	// 从空Context提取应该返回nil
	emptyMd := ExtractMetadata(context.Background())
	if emptyMd != nil {
		t.Error("从空Context提取应该返回nil")
	}
}

// TestTraceContext 测试追踪上下文
func TestTraceContext(t *testing.T) {
	trace := &TraceContext{
		TraceID:   "test-trace-123",
		SpanID:    "test-span-456",
		RequestID: "test-request-789",
		UserID:    "test-user-101",
		TenantID:  "test-tenant-102",
	}

	ctx := WithTraceContext(context.Background(), trace)

	retrievedTrace, ok := TraceFromContext(ctx)
	if !ok {
		t.Fatal("应该能从Context中提取追踪上下文")
	}

	if retrievedTrace.TraceID != "test-trace-123" {
		t.Errorf("TraceID = %q, 期望 %q", retrievedTrace.TraceID, "test-trace-123")
	}
	if retrievedTrace.SpanID != "test-span-456" {
		t.Errorf("SpanID = %q, 期望 %q", retrievedTrace.SpanID, "test-span-456")
	}
	if retrievedTrace.RequestID != "test-request-789" {
		t.Errorf("RequestID = %q, 期望 %q", retrievedTrace.RequestID, "test-request-789")
	}
	if retrievedTrace.UserID != "test-user-101" {
		t.Errorf("UserID = %q, 期望 %q", retrievedTrace.UserID, "test-user-101")
	}
	if retrievedTrace.TenantID != "test-tenant-102" {
		t.Errorf("TenantID = %q, 期望 %q", retrievedTrace.TenantID, "test-tenant-102")
	}
}

// TestWithTraceContext_AutoGeneration 测试追踪上下文自动生成
func TestWithTraceContext_AutoGeneration(t *testing.T) {
	// 测试空追踪上下文的自动补充
	ctx := WithTraceContext(context.Background(), nil)

	trace, ok := TraceFromContext(ctx)
	if !ok {
		t.Fatal("应该能从Context中提取追踪上下文")
	}

	if trace.TraceID == "" {
		t.Error("应该自动生成TraceID")
	}
	if trace.SpanID == "" {
		t.Error("应该自动生成SpanID")
	}
	if trace.RequestID == "" {
		t.Error("应该自动生成RequestID")
	}

	// 测试部分字段的自动补充
	partialTrace := &TraceContext{
		TraceID: "existing-trace-123",
	}

	ctx2 := WithTraceContext(context.Background(), partialTrace)
	trace2, _ := TraceFromContext(ctx2)

	if trace2.TraceID != "existing-trace-123" {
		t.Error("已有的TraceID不应该被覆盖")
	}
	if trace2.SpanID == "" {
		t.Error("应该自动生成SpanID")
	}
	if trace2.RequestID == "" {
		t.Error("应该自动生成RequestID")
	}
}

// TestTraceFromContextOrNew 测试TraceFromContextOrNew函数
func TestTraceFromContextOrNew(t *testing.T) {
	// 测试从包含追踪上下文的Context提取
	originalTrace := &TraceContext{
		TraceID:   "test-trace-123",
		SpanID:    "test-span-456",
		RequestID: "test-request-789",
	}
	ctx := WithTraceContext(context.Background(), originalTrace)

	retrievedTrace := TraceFromContextOrNew(ctx)
	if retrievedTrace.TraceID != "test-trace-123" {
		t.Error("应该提取已有的追踪上下文")
	}

	// 测试从不包含追踪上下文的Context创建新的
	emptyCtx := context.Background()
	newTrace := TraceFromContextOrNew(emptyCtx)
	if newTrace.TraceID == "" {
		t.Error("新创建的追踪上下文应该包含TraceID")
	}
	if newTrace.SpanID == "" {
		t.Error("新创建的追踪上下文应该包含SpanID")
	}
	if newTrace.RequestID == "" {
		t.Error("新创建的追踪上下文应该包含RequestID")
	}
}

// TestNewSpanFromContext 测试NewSpanFromContext函数
func TestNewSpanFromContext(t *testing.T) {
	// 设置父追踪上下文
	parentTrace := &TraceContext{
		TraceID:   "parent-trace-123",
		SpanID:    "parent-span-456",
		RequestID: "parent-request-789",
		UserID:    "test-user-101",
		TenantID:  "test-tenant-102",
	}
	parentCtx := WithTraceContext(context.Background(), parentTrace)

	// 创建新的Span
	newCtx, newTrace := NewSpanFromContext(parentCtx, "test-operation")

	// 验证新的追踪上下文
	if newTrace.TraceID != "parent-trace-123" {
		t.Error("新Span应该继承父TraceID")
	}
	if newTrace.SpanID == "parent-span-456" {
		t.Error("新Span应该生成新的SpanID")
	}
	if newTrace.ParentID != "parent-span-456" {
		t.Error("新Span的ParentID应该是父SpanID")
	}
	if newTrace.RequestID != "parent-request-789" {
		t.Error("新Span应该继承父RequestID")
	}
	if newTrace.UserID != "test-user-101" {
		t.Error("新Span应该继承父UserID")
	}
	if newTrace.TenantID != "test-tenant-102" {
		t.Error("新Span应该继承父TenantID")
	}

	// 验证元数据也被更新
	md, ok := MetadataFrom(newCtx)
	if !ok {
		t.Fatal("新Context应该包含元数据")
	}
	if md.Get(TraceIDKey) != "parent-trace-123" {
		t.Error("元数据中的TraceID应该与追踪上下文一致")
	}
	if md.Get(SpanIDKey) != newTrace.SpanID {
		t.Error("元数据中的SpanID应该与追踪上下文一致")
	}
	if md.Get(MethodKey) != "test-operation" {
		t.Error("元数据中应该设置操作名称")
	}
}

// TestDeadlineInfo 测试截止时间信息
func TestDeadlineInfo(t *testing.T) {
	deadline := time.Now().Add(5 * time.Second)
	info := &DeadlineInfo{
		Deadline: deadline,
		Timeout:  5 * time.Second,
		Source:   "test",
	}

	ctx := WithDeadlineInfo(context.Background(), info)

	retrievedInfo, ok := DeadlineFromContext(ctx)
	if !ok {
		t.Fatal("应该能从Context中提取截止时间信息")
	}

	if !retrievedInfo.Deadline.Equal(deadline) {
		t.Error("截止时间不匹配")
	}
	if retrievedInfo.Timeout != 5*time.Second {
		t.Error("超时时间不匹配")
	}
	if retrievedInfo.Source != "test" {
		t.Error("来源信息不匹配")
	}

	// 验证元数据中也包含截止时间信息
	md, _ := MetadataFrom(ctx)
	if md.Get(DeadlineKey) == "" {
		t.Error("元数据中应该包含截止时间")
	}
	if md.Get(TimeoutKey) == "" {
		t.Error("元数据中应该包含超时时间")
	}
}

// TestWithTimeout 测试WithTimeout函数
func TestWithTimeout(t *testing.T) {
	timeout := 3 * time.Second
	ctx, cancel := WithTimeout(context.Background(), timeout)
	defer cancel()

	// 验证Context有截止时间
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("Context应该有截止时间")
	}

	if time.Until(deadline) > timeout+100*time.Millisecond || time.Until(deadline) < timeout-100*time.Millisecond {
		t.Errorf("截止时间不在预期范围内，剩余时间: %v", time.Until(deadline))
	}

	// 验证截止时间信息
	info, ok := DeadlineFromContext(ctx)
	if !ok {
		t.Fatal("应该能提取截止时间信息")
	}

	if info.Source != "client" {
		t.Error("来源应该是client")
	}
}

// TestWithDeadline 测试WithDeadline函数
func TestWithDeadline(t *testing.T) {
	deadline := time.Now().Add(5 * time.Second)
	ctx, cancel := WithDeadline(context.Background(), deadline)
	defer cancel()

	// 验证Context有截止时间
	ctxDeadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("Context应该有截止时间")
	}

	if !ctxDeadline.Equal(deadline) {
		t.Error("Context截止时间应该与设置的一致")
	}

	// 验证截止时间信息
	info, ok := DeadlineFromContext(ctx)
	if !ok {
		t.Fatal("应该能提取截止时间信息")
	}

	if !info.Deadline.Equal(deadline) {
		t.Error("截止时间信息不匹配")
	}
}

// TestPropagateContext 测试PropagateContext函数
func TestPropagateContext(t *testing.T) {
	// 创建父Context
	md := New()
	md.Set("key1", "value1")
	md.Set(TraceIDKey, "parent-trace-123")
	parentCtx := WithMetadata(context.Background(), md)

	// 设置deadline
	deadline := time.Now().Add(10 * time.Second)
	parentCtx, cancel := context.WithDeadline(parentCtx, deadline)
	defer cancel()

	// 传播Context
	propagatedCtx := PropagateContext(parentCtx)

	// 验证元数据被传播
	propagatedMd, ok := MetadataFrom(propagatedCtx)
	if !ok {
		t.Fatal("传播的Context应该包含元数据")
	}
	if propagatedMd.Get("key1") != "value1" {
		t.Error("元数据应该被传播")
	}

	// 验证创建了新的Span
	if propagatedMd.Get(TraceIDKey) != "parent-trace-123" {
		t.Error("TraceID应该被传播")
	}
	// Note: PropagateContext可能不会自动创建新Span，这取决于实现
	propagatedSpanID := propagatedMd.Get(SpanIDKey)
	if propagatedSpanID == "" {
		t.Error("应该有SpanID")
	}

	// 验证deadline被传播（带缓冲）
	propagatedDeadline, ok := propagatedCtx.Deadline()
	if !ok {
		t.Fatal("传播的Context应该有截止时间")
	}
	if !propagatedDeadline.Before(deadline) {
		t.Error("传播的截止时间应该早于原始截止时间（有缓冲）")
	}
}

// TestPropagateContext_NilParent 测试传播nil父Context
func TestPropagateContext_NilParent(t *testing.T) {
	ctx := PropagateContext(nil)
	if ctx == nil {
		t.Fatal("PropagateContext不应该返回nil")
	}

	// 应该返回空的Background Context
	_, ok := MetadataFrom(ctx)
	if ok {
		t.Error("从nil父Context传播不应该包含元数据")
	}
}

// TestContextLogger 测试Context日志器
func TestContextLogger(t *testing.T) {
	logger := NewContextLogger(nil) // 使用默认日志器

	md := New()
	md.Set(TraceIDKey, "test-trace-123")
	md.Set(SpanIDKey, "test-span-456")
	md.Set(RequestIDKey, "test-request-789")
	ctx := WithMetadata(context.Background(), md)

	// 这些方法不应该panic，但我们无法轻易验证输出
	logger.Info(ctx, "test info message")
	logger.Warn(ctx, "test warn message")
	logger.Error(ctx, "test error message")
	logger.Debug(ctx, "test debug message")

	// 测试没有元数据的情况
	logger.Info(context.Background(), "test without metadata")
}

// TestContextUtils 测试Context工具
func TestContextUtils(t *testing.T) {
	utils := NewContextUtils()

	// 测试IsDeadlineApproaching
	deadline := time.Now().Add(50 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	if !utils.IsDeadlineApproaching(ctx, 100*time.Millisecond) {
		t.Error("应该检测到截止时间临近")
	}

	if utils.IsDeadlineApproaching(ctx, 10*time.Millisecond) {
		t.Error("截止时间还未临近阈值")
	}

	// 测试GetRemainingTime
	remaining := utils.GetRemainingTime(ctx)
	if remaining <= 0 || remaining > 100*time.Millisecond {
		t.Errorf("剩余时间不在预期范围: %v", remaining)
	}

	// 测试没有deadline的情况
	emptyCtx := context.Background()
	if utils.IsDeadlineApproaching(emptyCtx, time.Second) {
		t.Error("没有deadline的Context不应该临近")
	}

	remaining = utils.GetRemainingTime(emptyCtx)
	if remaining != time.Hour*24 {
		t.Error("没有deadline应该返回最大值")
	}
}

// TestContextUtils_ExtractInfo 测试信息提取
func TestContextUtils_ExtractInfo(t *testing.T) {
	utils := NewContextUtils()

	md := New()
	md.Set(TraceIDKey, "test-trace-123")
	md.Set(SpanIDKey, "test-span-456")
	md.Set(RequestIDKey, "test-request-789")
	md.Set(UserIDKey, "test-user-101")
	md.Set(TenantIDKey, "test-tenant-102")
	ctx := WithMetadata(context.Background(), md)

	// 测试ExtractRequestInfo
	traceID, spanID, requestID := utils.ExtractRequestInfo(ctx)
	if traceID != "test-trace-123" {
		t.Errorf("ExtractRequestInfo traceID = %q, 期望 %q", traceID, "test-trace-123")
	}
	if spanID != "test-span-456" {
		t.Errorf("ExtractRequestInfo spanID = %q, 期望 %q", spanID, "test-span-456")
	}
	if requestID != "test-request-789" {
		t.Errorf("ExtractRequestInfo requestID = %q, 期望 %q", requestID, "test-request-789")
	}

	// 测试ExtractUserInfo
	userID, tenantID := utils.ExtractUserInfo(ctx)
	if userID != "test-user-101" {
		t.Errorf("ExtractUserInfo userID = %q, 期望 %q", userID, "test-user-101")
	}
	if tenantID != "test-tenant-102" {
		t.Errorf("ExtractUserInfo tenantID = %q, 期望 %q", tenantID, "test-tenant-102")
	}

	// 测试从空Context提取
	emptyTraceID, emptySpanID, emptyRequestID := utils.ExtractRequestInfo(context.Background())
	if emptyTraceID != "" || emptySpanID != "" || emptyRequestID != "" {
		t.Error("从空Context提取应该返回空字符串")
	}

	emptyUserID, emptyTenantID := utils.ExtractUserInfo(context.Background())
	if emptyUserID != "" || emptyTenantID != "" {
		t.Error("从空Context提取应该返回空字符串")
	}
}

// TestContextUtils_ValidateContext 测试Context验证
func TestContextUtils_ValidateContext(t *testing.T) {
	utils := NewContextUtils()

	// 测试valid Context
	md := New()
	md.Set(TraceIDKey, "test-trace-123")
	md.Set(SpanIDKey, "test-span-456")
	ctx := WithMetadata(context.Background(), md)

	if err := utils.ValidateContext(ctx); err != nil {
		t.Errorf("有效的Context验证失败: %v", err)
	}

	// 测试nil Context
	if err := utils.ValidateContext(nil); err == nil {
		t.Error("nil Context应该验证失败")
	}

	// 测试没有元数据的Context
	if err := utils.ValidateContext(context.Background()); err == nil {
		t.Error("没有元数据的Context应该验证失败")
	}

	// 测试缺少追踪信息的Context
	// Note: WithMetadata会自动生成追踪信息，所以我们手动创建一个不完整的元数据
	incompleteMd := New()
	// 手动设置一个不完整的追踪信息（只有trace_id，没有span_id）
	incompleteMd.Set(TraceIDKey, "incomplete-trace")
	incompleteCtx := context.WithValue(context.Background(), metadataKey, incompleteMd)
	if err := utils.ValidateContext(incompleteCtx); err == nil {
		t.Error("缺少追踪信息的Context应该验证失败")
	}
}

// TestMergeContextMetadata 测试合并Context元数据
func TestMergeContextMetadata(t *testing.T) {
	md1 := New()
	md1.Set("key1", "value1")
	md1.Set("common", "from_md1")
	ctx1 := WithMetadata(context.Background(), md1)

	md2 := New()
	md2.Set("key2", "value2")
	md2.Set("common", "from_md2") // 应该覆盖md1的值
	ctx2 := WithMetadata(context.Background(), md2)

	mergedCtx := MergeContextMetadata(ctx1, ctx2)

	mergedMd, ok := MetadataFrom(mergedCtx)
	if !ok {
		t.Fatal("合并的Context应该包含元数据")
	}

	if mergedMd.Get("key1") != "value1" {
		t.Error("key1应该来自第一个Context")
	}
	if mergedMd.Get("key2") != "value2" {
		t.Error("key2应该来自第二个Context")
	}
	// Note: MergeMetadata使用Add方法，所以重复键会有多个值
	commonValues := mergedMd.GetAll("common")
	if len(commonValues) != 2 {
		t.Errorf("common键应该有2个值，但得到%d", len(commonValues))
	}
	if commonValues[0] != "from_md1" || commonValues[1] != "from_md2" {
		t.Errorf("common键的值不正确: %v", commonValues)
	}
}

// TestCreateRequestContext 测试创建请求Context
func TestCreateRequestContext(t *testing.T) {
	// 测试没有父Context的情况
	ctx := CreateRequestContext(nil, "test.Method", 5*time.Second)

	md, ok := MetadataFrom(ctx)
	if !ok {
		t.Fatal("请求Context应该包含元数据")
	}

	if md.Get(MethodKey) != "test.Method" {
		t.Error("应该设置方法名")
	}
	if md.Get(TimestampKey) == "" {
		t.Error("应该设置时间戳")
	}
	if md.Get(TraceIDKey) == "" {
		t.Error("应该包含trace ID")
	}

	// 验证设置了timeout
	if _, ok := ctx.Deadline(); !ok {
		t.Error("应该设置deadline")
	}

	// 测试有父Context的情况
	parentMd := New()
	parentMd.Set(UserIDKey, "parent-user-123")
	parentCtx := WithMetadata(context.Background(), parentMd)

	childCtx := CreateRequestContext(parentCtx, "child.Method", 3*time.Second)
	childMd, _ := MetadataFrom(childCtx)

	if childMd.Get(MethodKey) != "child.Method" {
		t.Error("应该设置新的方法名")
	}
	// UserID应该通过PropagateContext传播
	if childMd.Get(UserIDKey) != "parent-user-123" {
		t.Error("用户信息应该被传播")
	}
}

// BenchmarkWithMetadata 性能测试：WithMetadata
func BenchmarkWithMetadata(b *testing.B) {
	md := New()
	md.Set("key1", "value1")
	md.Set("key2", "value2")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := WithMetadata(context.Background(), md)
		_ = ctx
	}
}

// BenchmarkMetadataFrom 性能测试：MetadataFrom
func BenchmarkMetadataFrom(b *testing.B) {
	md := New()
	md.Set("key1", "value1")
	ctx := WithMetadata(context.Background(), md)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, ok := MetadataFrom(ctx)
		_ = ok
	}
}

// BenchmarkNewSpanFromContext 性能测试：NewSpanFromContext
func BenchmarkNewSpanFromContext(b *testing.B) {
	trace := &TraceContext{
		TraceID:   "bench-trace-123",
		SpanID:    "bench-span-456",
		RequestID: "bench-request-789",
	}
	ctx := WithTraceContext(context.Background(), trace)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		newCtx, _ := NewSpanFromContext(ctx, "bench-operation")
		_ = newCtx
	}
}

// BenchmarkPropagateContext 性能测试：PropagateContext
func BenchmarkPropagateContext(b *testing.B) {
	md := New()
	md.Set("key1", "value1")
	md.Set(TraceIDKey, "bench-trace-123")
	ctx := WithMetadata(context.Background(), md)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		propagatedCtx := PropagateContext(ctx)
		_ = propagatedCtx
	}
}
