// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 元数据管理 - 提供请求元数据的创建、操作和传递功能
package corgirpc

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// 预定义的元数据键
const (
	// TraceIDKey 链路跟踪ID
	TraceIDKey = "x-trace-id"
	
	// SpanIDKey 跨度ID
	SpanIDKey = "x-span-id"
	
	// RequestIDKey 请求ID
	RequestIDKey = "x-request-id"
	
	// UserIDKey 用户ID
	UserIDKey = "x-user-id"
	
	// TenantIDKey 租户ID
	TenantIDKey = "x-tenant-id"
	
	// SourceServiceKey 源服务名
	SourceServiceKey = "x-source-service"
	
	// TargetServiceKey 目标服务名
	TargetServiceKey = "x-target-service"
	
	// MethodKey RPC方法名
	MethodKey = "x-method"
	
	// TimestampKey 时间戳
	TimestampKey = "x-timestamp"
	
	// DeadlineKey 截止时间
	DeadlineKey = "x-deadline"
	
	// TimeoutKey 超时时间（毫秒）
	TimeoutKey = "x-timeout"
	
	// RetryCountKey 重试次数
	RetryCountKey = "x-retry-count"
	
	// CompressionKey 压缩算法
	CompressionKey = "x-compression"
	
	// SerializerKey 序列化器类型
	SerializerKey = "x-serializer"
	
	// AuthTokenKey 认证令牌
	AuthTokenKey = "authorization"
	
	// ContentTypeKey 内容类型
	ContentTypeKey = "content-type"
	
	// ContentLengthKey 内容长度
	ContentLengthKey = "content-length"
	
	// UserAgentKey 用户代理
	UserAgentKey = "user-agent"
	
	// AcceptKey 接受的内容类型
	AcceptKey = "accept"
)

// Metadata 元数据接口
type Metadata interface {
	// Get 获取指定键的值
	Get(key string) string
	
	// GetAll 获取指定键的所有值
	GetAll(key string) []string
	
	// Set 设置键值对
	Set(key, value string)
	
	// Add 添加键值对（不覆盖已存在的值）
	Add(key, value string)
	
	// Del 删除指定键
	Del(key string)
	
	// Keys 获取所有键
	Keys() []string
	
	// Len 获取键值对数量
	Len() int
	
	// Clone 克隆元数据
	Clone() Metadata
	
	// ToMap 转换为map
	ToMap() map[string][]string
	
	// String 字符串表示
	String() string
}

// metadata 元数据实现
type metadata struct {
	mu   sync.RWMutex
	data map[string][]string
}

// New 创建新的元数据
func New() Metadata {
	return &metadata{
		data: make(map[string][]string),
	}
}

// NewFromMap 从map创建元数据
func NewFromMap(m map[string][]string) Metadata {
	md := &metadata{
		data: make(map[string][]string),
	}
	
	for k, v := range m {
		md.data[strings.ToLower(k)] = append([]string(nil), v...)
	}
	
	return md
}

// NewFromPairs 从键值对创建元数据
func NewFromPairs(pairs ...string) Metadata {
	if len(pairs)%2 != 0 {
		panic("NewFromPairs: pairs must be even")
	}
	
	md := &metadata{
		data: make(map[string][]string),
	}
	
	for i := 0; i < len(pairs); i += 2 {
		key := strings.ToLower(pairs[i])
		value := pairs[i+1]
		md.data[key] = append(md.data[key], value)
	}
	
	return md
}

// Get 获取指定键的第一个值
func (m *metadata) Get(key string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	key = strings.ToLower(key)
	if values, ok := m.data[key]; ok && len(values) > 0 {
		return values[0]
	}
	return ""
}

// GetAll 获取指定键的所有值
func (m *metadata) GetAll(key string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	key = strings.ToLower(key)
	if values, ok := m.data[key]; ok {
		// 返回副本以避免并发修改
		result := make([]string, len(values))
		copy(result, values)
		return result
	}
	return nil
}

// Set 设置键值对（覆盖已存在的值）
func (m *metadata) Set(key, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	key = strings.ToLower(key)
	m.data[key] = []string{value}
}

// Add 添加键值对（不覆盖已存在的值）
func (m *metadata) Add(key, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	key = strings.ToLower(key)
	m.data[key] = append(m.data[key], value)
}

// Del 删除指定键
func (m *metadata) Del(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	key = strings.ToLower(key)
	delete(m.data, key)
}

// Keys 获取所有键
func (m *metadata) Keys() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	keys := make([]string, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	
	sort.Strings(keys)
	return keys
}

// Len 获取键值对数量
func (m *metadata) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.data)
}

// Clone 克隆元数据
func (m *metadata) Clone() Metadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	clone := &metadata{
		data: make(map[string][]string, len(m.data)),
	}
	
	for k, v := range m.data {
		clone.data[k] = append([]string(nil), v...)
	}
	
	return clone
}

// ToMap 转换为map
func (m *metadata) ToMap() map[string][]string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	result := make(map[string][]string, len(m.data))
	for k, v := range m.data {
		result[k] = append([]string(nil), v...)
	}
	
	return result
}

// String 字符串表示
func (m *metadata) String() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	if len(m.data) == 0 {
		return "metadata{}"
	}
	
	var parts []string
	keys := make([]string, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	
	for _, k := range keys {
		values := m.data[k]
		if len(values) == 1 {
			parts = append(parts, fmt.Sprintf("%s=%s", k, values[0]))
		} else {
			parts = append(parts, fmt.Sprintf("%s=%v", k, values))
		}
	}
	
	return fmt.Sprintf("metadata{%s}", strings.Join(parts, ", "))
}

// MetadataBuilder 元数据构建器
type MetadataBuilder struct {
	md Metadata
}

// NewBuilder 创建元数据构建器
func NewBuilder() *MetadataBuilder {
	return &MetadataBuilder{md: New()}
}

// WithTraceID 设置链路跟踪ID
func (b *MetadataBuilder) WithTraceID(traceID string) *MetadataBuilder {
	if traceID == "" {
		traceID = GenerateTraceID()
	}
	b.md.Set(TraceIDKey, traceID)
	return b
}

// WithSpanID 设置跨度ID
func (b *MetadataBuilder) WithSpanID(spanID string) *MetadataBuilder {
	if spanID == "" {
		spanID = GenerateSpanID()
	}
	b.md.Set(SpanIDKey, spanID)
	return b
}

// WithRequestID 设置请求ID
func (b *MetadataBuilder) WithRequestID(requestID string) *MetadataBuilder {
	if requestID == "" {
		requestID = GenerateRequestID()
	}
	b.md.Set(RequestIDKey, requestID)
	return b
}

// WithUserID 设置用户ID
func (b *MetadataBuilder) WithUserID(userID string) *MetadataBuilder {
	b.md.Set(UserIDKey, userID)
	return b
}

// WithTenantID 设置租户ID
func (b *MetadataBuilder) WithTenantID(tenantID string) *MetadataBuilder {
	b.md.Set(TenantIDKey, tenantID)
	return b
}

// WithSourceService 设置源服务名
func (b *MetadataBuilder) WithSourceService(service string) *MetadataBuilder {
	b.md.Set(SourceServiceKey, service)
	return b
}

// WithTargetService 设置目标服务名
func (b *MetadataBuilder) WithTargetService(service string) *MetadataBuilder {
	b.md.Set(TargetServiceKey, service)
	return b
}

// WithMethod 设置RPC方法名
func (b *MetadataBuilder) WithMethod(method string) *MetadataBuilder {
	b.md.Set(MethodKey, method)
	return b
}

// WithTimestamp 设置时间戳
func (b *MetadataBuilder) WithTimestamp(timestamp time.Time) *MetadataBuilder {
	b.md.Set(TimestampKey, timestamp.Format(time.RFC3339Nano))
	return b
}

// WithCurrentTimestamp 设置当前时间戳
func (b *MetadataBuilder) WithCurrentTimestamp() *MetadataBuilder {
	return b.WithTimestamp(time.Now())
}

// WithDeadline 设置截止时间
func (b *MetadataBuilder) WithDeadline(deadline time.Time) *MetadataBuilder {
	b.md.Set(DeadlineKey, deadline.Format(time.RFC3339Nano))
	return b
}

// WithTimeout 设置超时时间
func (b *MetadataBuilder) WithTimeout(timeout time.Duration) *MetadataBuilder {
	b.md.Set(TimeoutKey, fmt.Sprintf("%d", timeout.Milliseconds()))
	return b
}

// WithRetryCount 设置重试次数
func (b *MetadataBuilder) WithRetryCount(count int) *MetadataBuilder {
	b.md.Set(RetryCountKey, fmt.Sprintf("%d", count))
	return b
}

// WithCompression 设置压缩算法
func (b *MetadataBuilder) WithCompression(compression string) *MetadataBuilder {
	b.md.Set(CompressionKey, compression)
	return b
}

// WithSerializer 设置序列化器类型
func (b *MetadataBuilder) WithSerializer(serializer string) *MetadataBuilder {
	b.md.Set(SerializerKey, serializer)
	return b
}

// WithAuthToken 设置认证令牌
func (b *MetadataBuilder) WithAuthToken(token string) *MetadataBuilder {
	b.md.Set(AuthTokenKey, fmt.Sprintf("Bearer %s", token))
	return b
}

// WithContentType 设置内容类型
func (b *MetadataBuilder) WithContentType(contentType string) *MetadataBuilder {
	b.md.Set(ContentTypeKey, contentType)
	return b
}

// WithUserAgent 设置用户代理
func (b *MetadataBuilder) WithUserAgent(userAgent string) *MetadataBuilder {
	b.md.Set(UserAgentKey, userAgent)
	return b
}

// WithCustom 设置自定义键值对
func (b *MetadataBuilder) WithCustom(key, value string) *MetadataBuilder {
	b.md.Set(key, value)
	return b
}

// Build 构建元数据
func (b *MetadataBuilder) Build() Metadata {
	return b.md.Clone()
}

// ID生成器
var (
	idMutex     sync.Mutex
	idCounter   uint64
	machineID   string
	processID   string
)

func init() {
	// 生成机器ID（简化版本，实际应用中可以使用MAC地址等）
	machineBytes := make([]byte, 3)
	rand.Read(machineBytes)
	machineID = hex.EncodeToString(machineBytes)
	
	// 生成进程ID
	processBytes := make([]byte, 2)
	rand.Read(processBytes)
	processID = hex.EncodeToString(processBytes)
}

// GenerateTraceID 生成链路跟踪ID
func GenerateTraceID() string {
	// 使用时间戳 + 机器ID + 进程ID + 计数器的格式
	idMutex.Lock()
	idCounter++
	counter := idCounter
	idMutex.Unlock()
	
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%016x%s%s%08x", timestamp, machineID, processID, counter)
}

// GenerateSpanID 生成跨度ID
func GenerateSpanID() string {
	idMutex.Lock()
	idCounter++
	counter := idCounter
	idMutex.Unlock()
	
	return fmt.Sprintf("%s%s%08x", machineID, processID, counter)
}

// GenerateRequestID 生成请求ID
func GenerateRequestID() string {
	return GenerateSpanID() // 复用SpanID的生成逻辑
}

// MetadataHelper 元数据辅助工具
type MetadataHelper struct{}

// NewHelper 创建元数据辅助工具
func NewHelper() *MetadataHelper {
	return &MetadataHelper{}
}

// ExtractTraceID 提取链路跟踪ID
func (h *MetadataHelper) ExtractTraceID(md Metadata) string {
	return md.Get(TraceIDKey)
}

// ExtractSpanID 提取跨度ID
func (h *MetadataHelper) ExtractSpanID(md Metadata) string {
	return md.Get(SpanIDKey)
}

// ExtractRequestID 提取请求ID
func (h *MetadataHelper) ExtractRequestID(md Metadata) string {
	return md.Get(RequestIDKey)
}

// ExtractUserID 提取用户ID
func (h *MetadataHelper) ExtractUserID(md Metadata) string {
	return md.Get(UserIDKey)
}

// ExtractTenantID 提取租户ID
func (h *MetadataHelper) ExtractTenantID(md Metadata) string {
	return md.Get(TenantIDKey)
}

// ExtractTimeout 提取超时时间
func (h *MetadataHelper) ExtractTimeout(md Metadata) (time.Duration, error) {
	timeoutStr := md.Get(TimeoutKey)
	if timeoutStr == "" {
		return 0, fmt.Errorf("timeout not found in metadata")
	}
	
	var timeoutMs int64
	if _, err := fmt.Sscanf(timeoutStr, "%d", &timeoutMs); err != nil {
		return 0, fmt.Errorf("invalid timeout format: %v", err)
	}
	
	return time.Duration(timeoutMs) * time.Millisecond, nil
}

// ExtractDeadline 提取截止时间
func (h *MetadataHelper) ExtractDeadline(md Metadata) (time.Time, error) {
	deadlineStr := md.Get(DeadlineKey)
	if deadlineStr == "" {
		return time.Time{}, fmt.Errorf("deadline not found in metadata")
	}
	
	deadline, err := time.Parse(time.RFC3339Nano, deadlineStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid deadline format: %v", err)
	}
	
	return deadline, nil
}

// ExtractTimestamp 提取时间戳
func (h *MetadataHelper) ExtractTimestamp(md Metadata) (time.Time, error) {
	timestampStr := md.Get(TimestampKey)
	if timestampStr == "" {
		return time.Time{}, fmt.Errorf("timestamp not found in metadata")
	}
	
	timestamp, err := time.Parse(time.RFC3339Nano, timestampStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid timestamp format: %v", err)
	}
	
	return timestamp, nil
}

// ExtractRetryCount 提取重试次数
func (h *MetadataHelper) ExtractRetryCount(md Metadata) (int, error) {
	retryStr := md.Get(RetryCountKey)
	if retryStr == "" {
		return 0, nil // 默认为0
	}
	
	var retryCount int
	if _, err := fmt.Sscanf(retryStr, "%d", &retryCount); err != nil {
		return 0, fmt.Errorf("invalid retry count format: %v", err)
	}
	
	return retryCount, nil
}

// IsTraced 检查是否包含追踪信息
func (h *MetadataHelper) IsTraced(md Metadata) bool {
	return md.Get(TraceIDKey) != ""
}

// EnsureTraceID 确保元数据包含链路跟踪ID
func (h *MetadataHelper) EnsureTraceID(md Metadata) string {
	traceID := md.Get(TraceIDKey)
	if traceID == "" {
		traceID = GenerateTraceID()
		md.Set(TraceIDKey, traceID)
	}
	return traceID
}

// EnsureSpanID 确保元数据包含跨度ID
func (h *MetadataHelper) EnsureSpanID(md Metadata) string {
	spanID := md.Get(SpanIDKey)
	if spanID == "" {
		spanID = GenerateSpanID()
		md.Set(SpanIDKey, spanID)
	}
	return spanID
}

// EnsureRequestID 确保元数据包含请求ID
func (h *MetadataHelper) EnsureRequestID(md Metadata) string {
	requestID := md.Get(RequestIDKey)
	if requestID == "" {
		requestID = GenerateRequestID()
		md.Set(RequestIDKey, requestID)
	}
	return requestID
}

// FilterHeaders 过滤敏感头部信息（用于日志记录）
func (h *MetadataHelper) FilterHeaders(md Metadata) Metadata {
	filtered := md.Clone()
	
	// 移除敏感信息
	sensitiveKeys := []string{
		AuthTokenKey,
		"x-api-key",
		"x-secret",
		"password",
		"authorization",
		"cookie",
		"x-auth-token",
	}
	
	for _, key := range sensitiveKeys {
		filtered.Del(key)
	}
	
	return filtered
}

// CopyTracingHeaders 复制追踪相关的头部信息
func (h *MetadataHelper) CopyTracingHeaders(from, to Metadata) {
	tracingKeys := []string{
		TraceIDKey,
		SpanIDKey,
		RequestIDKey,
		UserIDKey,
		TenantIDKey,
	}
	
	for _, key := range tracingKeys {
		if value := from.Get(key); value != "" {
			to.Set(key, value)
		}
	}
}

// MergeMetadata 合并多个元数据
func MergeMetadata(mds ...Metadata) Metadata {
	result := New()
	
	for _, md := range mds {
		if md == nil {
			continue
		}
		
		for _, key := range md.Keys() {
			values := md.GetAll(key)
			for _, value := range values {
				result.Add(key, value)
			}
		}
	}
	
	return result
}