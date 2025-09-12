// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 元数据管理单元测试
package corgirpc

import (
	"strings"
	"testing"
)

// TestNewMetadata 测试元数据创建
func TestNewMetadata(t *testing.T) {
	md := New()
	if md == nil {
		t.Fatal("元数据不应该为nil")
	}

	if md.Len() != 0 {
		t.Errorf("新创建的元数据长度应为0，但得到%d", md.Len())
	}

	if len(md.Keys()) != 0 {
		t.Errorf("新创建的元数据键列表应为空，但得到%v", md.Keys())
	}
}

// TestMetadata_SetAndGet 测试设置和获取
func TestMetadata_SetAndGet(t *testing.T) {
	md := New()

	// 测试设置和获取
	md.Set("key1", "value1")
	if got := md.Get("key1"); got != "value1" {
		t.Errorf("Get(key1) = %q, 期望 %q", got, "value1")
	}

	// 测试覆盖
	md.Set("key1", "new_value")
	if got := md.Get("key1"); got != "new_value" {
		t.Errorf("覆盖后 Get(key1) = %q, 期望 %q", got, "new_value")
	}

	// 测试不存在的键
	if got := md.Get("nonexistent"); got != "" {
		t.Errorf("不存在的键应返回空字符串，但得到%q", got)
	}
}

// TestMetadata_Add 测试添加多个值
func TestMetadata_Add(t *testing.T) {
	md := New()

	// 添加多个值
	md.Add("header", "value1")
	md.Add("header", "value2")
	md.Add("header", "value3")

	// 测试GetAll
	values := md.GetAll("header")
	if len(values) != 3 {
		t.Errorf("GetAll(header) 长度应为3，但得到%d", len(values))
	}

	expectedValues := []string{"value1", "value2", "value3"}
	for i, expected := range expectedValues {
		if values[i] != expected {
			t.Errorf("values[%d] = %q, 期望 %q", i, values[i], expected)
		}
	}

	// 测试Get返回第一个值
	if got := md.Get("header"); got != "value1" {
		t.Errorf("Get(header) = %q, 期望 %q", got, "value1")
	}
}

// TestMetadata_Del 测试删除
func TestMetadata_Del(t *testing.T) {
	md := New()

	// 设置一些值
	md.Set("key1", "value1")
	md.Set("key2", "value2")
	md.Add("key3", "value3a")
	md.Add("key3", "value3b")

	// 删除key1
	md.Del("key1")
	if got := md.Get("key1"); got != "" {
		t.Errorf("删除后 Get(key1) = %q, 期望空字符串", got)
	}

	// 确保其他键仍然存在
	if got := md.Get("key2"); got != "value2" {
		t.Errorf("Get(key2) = %q, 期望 %q", got, "value2")
	}

	if values := md.GetAll("key3"); len(values) != 2 {
		t.Errorf("key3应该有2个值，但得到%d", len(values))
	}

	// 删除不存在的键
	md.Del("nonexistent")
	// 不应该引发panic
}

// TestMetadata_Keys 测试获取所有键
func TestMetadata_Keys(t *testing.T) {
	md := New()

	md.Set("key1", "value1")
	md.Set("key2", "value2")
	md.Set("key3", "value3")

	keys := md.Keys()
	if len(keys) != 3 {
		t.Errorf("Keys()长度应为3，但得到%d", len(keys))
	}

	expectedKeys := []string{"key1", "key2", "key3"}
	for _, expected := range expectedKeys {
		found := false
		for _, key := range keys {
			if key == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("键%q未找到", expected)
		}
	}
}

// TestMetadata_Len 测试长度统计
func TestMetadata_Len(t *testing.T) {
	md := New()

	if md.Len() != 0 {
		t.Errorf("初始长度应为0，但得到%d", md.Len())
	}

	md.Set("key1", "value1")
	if md.Len() != 1 {
		t.Errorf("设置一个键后长度应为1，但得到%d", md.Len())
	}

	md.Add("key1", "value2") // 同一个键添加值不增加长度
	if md.Len() != 1 {
		t.Errorf("同键添加值后长度仍应为1，但得到%d", md.Len())
	}

	md.Set("key2", "value3")
	if md.Len() != 2 {
		t.Errorf("设置第二个键后长度应为2，但得到%d", md.Len())
	}

	md.Del("key1")
	if md.Len() != 1 {
		t.Errorf("删除一个键后长度应为1，但得到%d", md.Len())
	}
}

// TestMetadata_Clone 测试克隆
func TestMetadata_Clone(t *testing.T) {
	md := New()
	md.Set("key1", "value1")
	md.Add("key2", "value2a")
	md.Add("key2", "value2b")

	cloned := md.Clone()

	// 验证克隆的内容相同
	if cloned.Get("key1") != "value1" {
		t.Error("克隆后key1值不匹配")
	}

	clonedValues := cloned.GetAll("key2")
	if len(clonedValues) != 2 {
		t.Errorf("克隆后key2应有2个值，但得到%d", len(clonedValues))
	}

	// 验证是独立的副本
	md.Set("key1", "new_value")
	if cloned.Get("key1") != "value1" {
		t.Error("修改原元数据不应影响克隆的元数据")
	}

	cloned.Set("key3", "value3")
	if md.Get("key3") != "" {
		t.Error("修改克隆的元数据不应影响原元数据")
	}
}

// TestMetadata_ToMap 测试转换为Map
func TestMetadata_ToMap(t *testing.T) {
	md := New()
	md.Set("key1", "value1")
	md.Add("key2", "value2a")
	md.Add("key2", "value2b")

	m := md.ToMap()

	if len(m) != 2 {
		t.Errorf("Map长度应为2，但得到%d", len(m))
	}

	if len(m["key1"]) != 1 || m["key1"][0] != "value1" {
		t.Errorf("key1值不正确: %v", m["key1"])
	}

	if len(m["key2"]) != 2 {
		t.Errorf("key2应有2个值，但得到%d", len(m["key2"]))
	}

	expectedValues := []string{"value2a", "value2b"}
	for i, expected := range expectedValues {
		if m["key2"][i] != expected {
			t.Errorf("key2[%d] = %q, 期望 %q", i, m["key2"][i], expected)
		}
	}
}

// TestMetadata_String 测试字符串表示
func TestMetadata_String(t *testing.T) {
	md := New()
	md.Set("key1", "value1")
	md.Set("key2", "value2")

	str := md.String()
	if str == "" {
		t.Error("String()不应该返回空字符串")
	}
	// 应该包含所有键值对
	if !strings.Contains(str, "key1") {
		t.Error("String()应该包含key1")
	}
	if !strings.Contains(str, "value1") {
		t.Error("String()应该包含value1")
	}
	if !strings.Contains(str, "key2") {
		t.Error("String()应该包含key2")
	}
	if !strings.Contains(str, "value2") {
		t.Error("String()应该包含value2")
	}
}

// TestNewFromMap 测试从Map创建
func TestNewFromMap(t *testing.T) {
	m := map[string][]string{
		"key1": {"value1"},
		"key2": {"value2a", "value2b"},
		"key3": {},
	}

	md := NewFromMap(m)

	if md.Get("key1") != "value1" {
		t.Errorf("key1值不正确: %q", md.Get("key1"))
	}

	values := md.GetAll("key2")
	if len(values) != 2 {
		t.Errorf("key2应有2个值，但得到%d", len(values))
	}

	if md.Get("key3") != "" {
		t.Errorf("空值数组的键应返回空字符串，但得到%q", md.Get("key3"))
	}
}

// TestMergeMetadata 测试合并元数据
func TestMergeMetadata(t *testing.T) {
	md1 := New()
	md1.Set("key1", "value1")
	md1.Add("key2", "value2a")

	md2 := New()
	md2.Set("key1", "new_value1") // 覆盖
	md2.Add("key2", "value2b")    // 追加
	md2.Set("key3", "value3")     // 新键

	merged := MergeMetadata(md1, md2)

	// key1应该包含两个值（Add行为是追加）
	key1Values := merged.GetAll("key1")
	if len(key1Values) != 2 {
		t.Errorf("合并后key1应有2个值，但得到%d", len(key1Values))
	}
	if key1Values[0] != "value1" || key1Values[1] != "new_value1" {
		t.Errorf("合并后key1值不正确: %v", key1Values)
	}

	// key2应该包含所有值
	values := merged.GetAll("key2")
	if len(values) != 2 {
		t.Errorf("合并后key2应有2个值，但得到%d", len(values))
	}

	// key3应该存在
	if merged.Get("key3") != "value3" {
		t.Errorf("合并后key3 = %q, 期望 %q", merged.Get("key3"), "value3")
	}

	// 原元数据不应该被修改
	if md1.Get("key1") != "value1" {
		t.Error("合并操作不应该修改原元数据")
	}
}

// TestMergeMetadata_EmptySlice 测试合并空切片
func TestMergeMetadata_EmptySlice(t *testing.T) {
	merged := MergeMetadata()
	if merged == nil {
		t.Error("空切片合并应返回空元数据而不是nil")
	}
	if merged.Len() != 0 {
		t.Error("空切片合并应返回空元数据")
	}
}

// TestMetadataBuilder 测试元数据构建器
func TestMetadataBuilder(t *testing.T) {
	md := NewBuilder().
		WithCustom("key1", "value1").
		WithCustom("key2", "value2a").
		WithTraceID("trace123").
		WithSpanID("span456").
		WithUserID("user789").
		Build()

	if md.Get("key1") != "value1" {
		t.Errorf("key1 = %q, 期望 %q", md.Get("key1"), "value1")
	}

	// Note: WithCustom只能设置单个值，所以这里测试单个key2
	if md.Get("key2") != "value2a" {
		t.Errorf("key2 = %q, 期望 %q", md.Get("key2"), "value2a")
	}

	if md.Get(TraceIDKey) != "trace123" {
		t.Errorf("trace_id = %q, 期望 %q", md.Get(TraceIDKey), "trace123")
	}

	if md.Get(SpanIDKey) != "span456" {
		t.Errorf("span_id = %q, 期望 %q", md.Get(SpanIDKey), "span456")
	}

	if md.Get(UserIDKey) != "user789" {
		t.Errorf("user_id = %q, 期望 %q", md.Get(UserIDKey), "user789")
	}
}

// TestMetadataHelper 测试元数据助手
func TestMetadataHelper(t *testing.T) {
	helper := NewHelper()
	md := New()

	// 测试EnsureTraceID
	helper.EnsureTraceID(md)
	traceID := md.Get(TraceIDKey)
	if traceID == "" {
		t.Error("EnsureTraceID应该生成trace ID")
	}

	// 再次调用不应该覆盖
	helper.EnsureTraceID(md)
	if md.Get(TraceIDKey) != traceID {
		t.Error("EnsureTraceID不应该覆盖已有的trace ID")
	}

	// 测试其他ID生成
	helper.EnsureSpanID(md)
	helper.EnsureRequestID(md)

	if md.Get(SpanIDKey) == "" {
		t.Error("应该生成span ID")
	}
	if md.Get(RequestIDKey) == "" {
		t.Error("应该生成request ID")
	}

	// 测试IsTraced
	if !helper.IsTraced(md) {
		t.Error("包含trace信息的元数据应该被识别为已追踪")
	}

	emptyMd := New()
	if helper.IsTraced(emptyMd) {
		t.Error("空元数据应该被识别为未追踪")
	}
}

// TestMetadataHelper_ExtractIDs 测试ID提取
func TestMetadataHelper_ExtractIDs(t *testing.T) {
	helper := NewHelper()
	md := New()
	md.Set(TraceIDKey, "test-trace-123")
	md.Set(SpanIDKey, "test-span-456")
	md.Set(RequestIDKey, "test-request-789")
	md.Set(UserIDKey, "test-user-101")
	md.Set(TenantIDKey, "test-tenant-102")

	if traceID := helper.ExtractTraceID(md); traceID != "test-trace-123" {
		t.Errorf("ExtractTraceID() = %q, 期望 %q", traceID, "test-trace-123")
	}

	if spanID := helper.ExtractSpanID(md); spanID != "test-span-456" {
		t.Errorf("ExtractSpanID() = %q, 期望 %q", spanID, "test-span-456")
	}

	if requestID := helper.ExtractRequestID(md); requestID != "test-request-789" {
		t.Errorf("ExtractRequestID() = %q, 期望 %q", requestID, "test-request-789")
	}

	if userID := helper.ExtractUserID(md); userID != "test-user-101" {
		t.Errorf("ExtractUserID() = %q, 期望 %q", userID, "test-user-101")
	}

	if tenantID := helper.ExtractTenantID(md); tenantID != "test-tenant-102" {
		t.Errorf("ExtractTenantID() = %q, 期望 %q", tenantID, "test-tenant-102")
	}
}

// TestMetadataHelper_FilterHeaders 测试头部过滤
func TestMetadataHelper_FilterHeaders(t *testing.T) {
	helper := NewHelper()
	md := New()
	md.Set("authorization", "Bearer secret-token")
	md.Set("x-api-key", "secret-key")
	md.Set(TraceIDKey, "trace-123")
	md.Set("normal-header", "normal-value")

	filtered := helper.FilterHeaders(md)

	// 敏感头部应该被过滤
	if filtered.Get("authorization") != "" {
		t.Error("authorization头部应该被过滤")
	}
	if filtered.Get("x-api-key") != "" {
		t.Error("x-api-key头部应该被过滤")
	}

	// 非敏感头部应该保留
	if filtered.Get(TraceIDKey) != "trace-123" {
		t.Error("trace_id头部应该保留")
	}
	if filtered.Get("normal-header") != "normal-value" {
		t.Error("普通头部应该保留")
	}
}

// TestGenerateIDs 测试ID生成
func TestGenerateIDs(t *testing.T) {
	// 测试生成的ID不为空且格式正确
	traceID := GenerateTraceID()
	if traceID == "" {
		t.Error("生成的trace ID不应该为空")
	}
	if len(traceID) < 16 {
		t.Errorf("trace ID长度不正确: %s", traceID)
	}

	spanID := GenerateSpanID()
	if spanID == "" {
		t.Error("生成的span ID不应该为空")
	}

	requestID := GenerateRequestID()
	if requestID == "" {
		t.Error("生成的request ID不应该为空")
	}

	// 测试多次生成的ID不同
	traceID2 := GenerateTraceID()
	if traceID == traceID2 {
		t.Error("多次生成的trace ID应该不同")
	}
}

// BenchmarkMetadata_Set 性能测试：设置值
func BenchmarkMetadata_Set(b *testing.B) {
	md := New()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		md.Set("test-key", "test-value")
	}
}

// BenchmarkMetadata_Get 性能测试：获取值
func BenchmarkMetadata_Get(b *testing.B) {
	md := New()
	md.Set("test-key", "test-value")
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = md.Get("test-key")
	}
}

// BenchmarkMetadata_Clone 性能测试：克隆
func BenchmarkMetadata_Clone(b *testing.B) {
	md := New()
	for i := 0; i < 100; i++ {
		md.Set(GenerateSpanID(), "value")
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = md.Clone()
	}
}

// BenchmarkGenerateTraceID 性能测试：生成trace ID
func BenchmarkGenerateTraceID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = GenerateTraceID()
	}
}

// BenchmarkMetadataHelper_EnsureTraceID 性能测试：确保trace ID
func BenchmarkMetadataHelper_EnsureTraceID(b *testing.B) {
	helper := NewHelper()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		md := New()
		helper.EnsureTraceID(md)
	}
}
