# CorgiRPC Context与元数据代码阅读指南

## 代码架构概览

```
pkg/corgirpc/
├── metadata.go      # 元数据管理核心实现
├── context.go       # Context传播与管理
├── interceptor.go   # 拦截器实现
├── metadata_test.go # 元数据单元测试
├── context_test.go  # Context单元测试
└── interceptor_test.go # 拦截器单元测试
```

## 1. metadata.go - 元数据管理核心

### 1.1 核心接口定义

```go
// 元数据接口 - 定义了所有元数据操作
type Metadata interface {
    Get(key string) string                    // 获取单个值
    GetAll(key string) []string              // 获取所有值
    Set(key, value string)                   // 设置值（覆盖）
    Add(key, value string)                   // 添加值（追加）
    Del(key string)                         // 删除键
    Keys() []string                         // 获取所有键
    Len() int                              // 获取键数量
    Clone() Metadata                       // 克隆元数据
    ToMap() map[string][]string           // 转换为Map
    String() string                        // 字符串表示
}
```

**设计要点**:
- 使用接口设计，便于测试和扩展
- 支持多值存储（一个键对应多个值）
- 提供完整的CRUD操作

### 1.2 内部实现

```go
type metadata struct {
    data map[string][]string  // 存储键值对
    mu   sync.RWMutex        // 读写锁保证线程安全
}
```

**关键实现细节**:
- 使用 `sync.RWMutex` 确保并发安全
- 键名自动转换为小写，保证大小写不敏感
- 内部使用 `[]string` 支持多值存储

### 1.3 ID生成系统

```go
// ID生成器状态
var (
    machineID  string        // 机器标识
    processID  string        // 进程标识  
    idCounter  uint64       // 全局计数器
    idMutex    sync.Mutex   // 计数器锁
)

// 生成TraceID: 时间戳(16位) + 机器ID + 进程ID + 计数器(8位)
func GenerateTraceID() string {
    timestamp := time.Now().UnixNano()
    return fmt.Sprintf("%016x%s%s%08x", timestamp, machineID, processID, counter)
}
```

**设计特点**:
- 全局唯一性保证
- 包含时间信息，便于排序和调试
- 机器+进程ID避免分布式冲突
- 计数器保证同一毫秒内的唯一性

### 1.4 元数据助手工具

```go
type MetadataHelper struct{}

func (h *MetadataHelper) EnsureTraceID(md Metadata) {
    if md.Get(TraceIDKey) == "" {
        md.Set(TraceIDKey, GenerateTraceID())
    }
}
```

**功能**:
- 确保追踪信息完整性
- 提供元数据验证
- 敏感信息过滤
- 便捷的信息提取

## 2. context.go - Context传播管理

### 2.1 Context键定义

```go
type contextKey int

const (
    metadataKey contextKey = iota      // 元数据键
    traceContextKey                    // 追踪上下文键  
    deadlineContextKey                 // 截止时间上下文键
)
```

**设计原理**:
- 使用自定义类型避免键冲突
- 枚举定义保证唯一性

### 2.2 核心函数实现

#### WithMetadata 函数

```go
func WithMetadata(ctx context.Context, md Metadata) context.Context {
    if ctx == nil {
        ctx = context.Background()    // 空Context保护
    }
    
    if md == nil {
        md = New()                   // 空元数据保护
    }
    
    // 自动补充追踪信息
    helper := NewHelper()
    helper.EnsureTraceID(md)         // 确保TraceID
    helper.EnsureSpanID(md)          // 确保SpanID  
    helper.EnsureRequestID(md)       // 确保RequestID
    
    // 自动添加时间戳
    if md.Get(TimestampKey) == "" {
        md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
    }
    
    return context.WithValue(ctx, metadataKey, md)
}
```

**核心逻辑**:
1. 输入验证和默认值处理
2. 自动生成缺失的追踪信息  
3. 添加时间戳
4. 将元数据附加到Context

#### MetadataFrom 函数

```go
func MetadataFrom(ctx context.Context) (Metadata, bool) {
    if ctx == nil {
        return nil, false           // 空Context检查
    }
    
    md, ok := ctx.Value(metadataKey).(Metadata)
    if !ok {
        return nil, false          // 类型断言失败
    }
    
    return md, true
}
```

**安全检查**:
- 空指针保护
- 类型断言验证
- 明确的成功/失败返回

### 2.3 追踪上下文管理

```go
type TraceContext struct {
    TraceID   string    // 追踪ID（跨服务不变）
    SpanID    string    // 当前跨度ID
    ParentID  string    // 父跨度ID
    RequestID string    // 请求ID
    UserID    string    // 用户ID
    TenantID  string    // 租户ID
}
```

#### 新Span创建

```go
func NewSpanFromContext(ctx context.Context, operationName string) (context.Context, *TraceContext) {
    parentTrace := TraceFromContextOrNew(ctx)
    
    // 创建子Span
    newTrace := &TraceContext{
        TraceID:   parentTrace.TraceID,    // 继承TraceID
        SpanID:    GenerateSpanID(),       // 新SpanID
        ParentID:  parentTrace.SpanID,     // 设置父ID
        RequestID: parentTrace.RequestID,   // 继承RequestID
        UserID:    parentTrace.UserID,      // 继承用户信息
        TenantID:  parentTrace.TenantID,    // 继承租户信息
    }
    
    // 同步更新元数据
    md := MetadataFromOrNew(ctx)
    md.Set(TraceIDKey, newTrace.TraceID)
    md.Set(SpanIDKey, newTrace.SpanID)
    // ... 更多字段同步
    
    return WithMetadata(WithTraceContext(ctx, newTrace), md), newTrace
}
```

**关键特性**:
- 继承父追踪信息
- 生成新的Span层级关系
- 保持元数据与追踪上下文同步

### 2.4 Deadline传播机制

```go
func PropagateContext(parent context.Context) context.Context {
    // ... 元数据传播逻辑 ...
    
    // Deadline传播（关键部分）
    if deadline, ok := parent.Deadline(); ok {
        remaining := time.Until(deadline)
        if remaining > 0 {
            // 预留缓冲时间（5%，最多50ms）
            buffer := remaining / 20
            if buffer > 50*time.Millisecond {
                buffer = 50 * time.Millisecond
            }
            
            downstreamDeadline := deadline.Add(-buffer)
            if time.Until(downstreamDeadline) > 0 {
                ctx, _ = context.WithDeadline(ctx, downstreamDeadline)
            }
        }
    }
    
    return ctx
}
```

**智能特性**:
- 自动计算缓冲时间
- 防止链路超时雪崩
- 保留足够的处理时间

## 3. interceptor.go - 拦截器实现

### 3.1 配置结构

```go
type ContextInterceptorConfig struct {
    EnableTraceGeneration     bool          // 是否自动生成追踪ID
    EnableDeadlinePropagation bool          // 是否启用deadline传播
    EnableMetadataFiltering   bool          // 是否过滤敏感信息
    EnableContextValidation   bool          // 是否启用Context验证
    DefaultTimeout           time.Duration  // 默认超时时间
    DeadlineThreshold        time.Duration  // Deadline预警阈值
    Logger                   *log.Logger    // 日志器
    ServiceName             string          // 服务名称
    MetadataProcessor       func(context.Context, Metadata) Metadata // 自定义处理器
}
```

**配置设计**:
- 功能开关，灵活控制
- 合理默认值
- 支持自定义扩展

### 3.2 服务端拦截器

```go
func (ci *ContextInterceptor) ServerInterceptor(
    ctx context.Context,
    method string,
    handler func(context.Context) (interface{}, error),
) (interface{}, error) {
    startTime := time.Now()
    
    // 1. 预处理：注入元数据
    ctx = ci.processInboundContext(ctx, method)
    
    // 2. 记录开始日志
    ci.logger.Info(ctx, fmt.Sprintf("RPC调用开始: method=%s", method))
    
    // 3. Deadline检查
    if ci.config.EnableDeadlinePropagation && 
       ci.utils.IsDeadlineApproaching(ctx, ci.config.DeadlineThreshold) {
        ci.logger.Warn(ctx, "Deadline即将到期，提前终止请求")
        return nil, fmt.Errorf("deadline approaching")
    }
    
    // 4. 执行业务逻辑
    result, err := handler(ctx)
    
    // 5. 记录结束日志
    duration := time.Since(startTime)
    if err != nil {
        ci.logger.Error(ctx, fmt.Sprintf("RPC调用失败: method=%s duration=%v error=%v", 
            method, duration, err))
    } else {
        ci.logger.Info(ctx, fmt.Sprintf("RPC调用成功: method=%s duration=%v", 
            method, duration))
    }
    
    return result, err
}
```

**处理流程**:
1. Context预处理和元数据注入
2. 日志记录开始
3. Deadline预检查
4. 业务逻辑执行
5. 结果记录和日志

### 3.3 客户端拦截器

```go
func (ci *ContextInterceptor) ClientInterceptor(
    ctx context.Context,
    method string, 
    request interface{},
    handler func(context.Context, interface{}) (interface{}, error),
) (interface{}, error) {
    // 1. 处理出站Context（创建新Span）
    ctx = ci.processOutboundContext(ctx, method)
    
    // 2. Deadline检查
    if ci.config.EnableDeadlinePropagation {
        remaining := ci.utils.GetRemainingTime(ctx)
        if remaining <= ci.config.DeadlineThreshold {
            return nil, fmt.Errorf("deadline approaching")
        }
    }
    
    // 3. 执行远程调用
    return handler(ctx, request)
}
```

**关键区别**:
- 客户端创建新Span
- 出站Context处理
- 传播上下文信息

### 3.4 HTTP网关集成

```go
func (ci *ContextInterceptor) InjectMetadataFromHeaders(
    ctx context.Context, 
    headers map[string]string) context.Context {
    
    md := MetadataFromOrNew(ctx)
    
    // HTTP头部映射
    headerMappings := map[string]string{
        "x-trace-id":       TraceIDKey,
        "x-span-id":        SpanIDKey,
        "x-request-id":     RequestIDKey,
        "x-user-id":        UserIDKey,
        "authorization":    AuthTokenKey,
        // ... 更多映射
    }
    
    // 批量注入
    for httpHeader, mdKey := range headerMappings {
        if value, ok := headers[httpHeader]; ok && value != "" {
            md.Set(mdKey, value)
        }
    }
    
    // 确保追踪信息完整
    if ci.config.EnableTraceGeneration {
        ci.helper.EnsureTraceID(md)
        ci.helper.EnsureSpanID(md)
        ci.helper.EnsureRequestID(md)
    }
    
    return WithMetadata(ctx, md)
}
```

**网关特性**:
- 标准HTTP头部映射
- 自动追踪信息生成
- 双向转换支持

## 4. 关键设计模式

### 4.1 Builder模式

```go
type MetadataBuilder struct {
    metadata Metadata
}

func (b *MetadataBuilder) WithTraceID(traceID string) *MetadataBuilder {
    b.metadata.Set(TraceIDKey, traceID)
    return b  // 链式调用
}

func (b *MetadataBuilder) Build() Metadata {
    return b.metadata.Clone()  // 返回副本
}
```

**优势**:
- 链式调用，API友好
- 参数验证集中
- 不可变对象保证

### 4.2 Helper模式

```go
type MetadataHelper struct{}

func (h *MetadataHelper) IsTraced(md Metadata) bool {
    return md.Get(TraceIDKey) != "" && md.Get(SpanIDKey) != ""
}

func (h *MetadataHelper) FilterHeaders(md Metadata) Metadata {
    // 敏感信息过滤逻辑
    filtered := md.Clone()
    sensitiveKeys := []string{"authorization", "x-api-key", "password"}
    for _, key := range sensitiveKeys {
        filtered.Del(key)
    }
    return filtered
}
```

**作用**:
- 封装常用操作
- 提供便捷工具
- 保证操作一致性

### 4.3 拦截器模式

```go
// 拦截器接口（概念性）
type Interceptor interface {
    ServerInterceptor(ctx, method, handler) (result, error)
    ClientInterceptor(ctx, method, request, handler) (result, error) 
}
```

**优势**:
- 横切关注点分离
- 统一处理逻辑
- 易于测试和维护

## 5. 性能优化要点

### 5.1 内存管理

```go
// 对象池模式（概念性）
var metadataPool = sync.Pool{
    New: func() interface{} {
        return &metadata{
            data: make(map[string][]string),
        }
    },
}
```

### 5.2 字符串处理优化

```go
// 避免不必要的字符串转换
func (m *metadata) Get(key string) string {
    m.mu.RLock()
    defer m.mu.RUnlock()
    
    key = strings.ToLower(key)  // 一次转换
    if values, ok := m.data[key]; ok && len(values) > 0 {
        return values[0]
    }
    return ""
}
```

### 5.3 锁优化

```go
// 读多写少场景使用读写锁
type metadata struct {
    data map[string][]string
    mu   sync.RWMutex  // 读写分离
}

func (m *metadata) Get(key string) string {
    m.mu.RLock()    // 读锁
    defer m.mu.RUnlock()
    // ... 读取逻辑
}
```

## 6. 错误处理策略

### 6.1 防御式编程

```go
func MetadataFrom(ctx context.Context) (Metadata, bool) {
    if ctx == nil {
        return nil, false  // 空指针检查
    }
    
    md, ok := ctx.Value(metadataKey).(Metadata)
    if !ok {
        return nil, false  // 类型断言检查
    }
    
    return md, true
}
```

### 6.2 优雅降级

```go
func MetadataFromOrNew(ctx context.Context) Metadata {
    if md, ok := MetadataFrom(ctx); ok {
        return md  // 正常路径
    }
    
    // 降级路径：创建新元数据
    md := New()
    helper := NewHelper()
    helper.EnsureTraceID(md)
    return md
}
```

## 7. 测试设计

### 7.1 单元测试结构

```
TestFunction_Scenario_ExpectedBehavior
├── TestWithMetadata_NilContext_ShouldReturnValidContext
├── TestMetadata_SetAndGet_ShouldStoreAndRetrieveValues  
└── TestInterceptor_ServerError_ShouldLogError
```

### 7.2 性能测试

```go
func BenchmarkMetadata_Get(b *testing.B) {
    md := New()
    md.Set("test-key", "test-value")
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = md.Get("test-key")
    }
}
```

## 总结

这套代码的设计体现了以下优秀实践：

1. **接口设计** - 面向接口编程，易于扩展和测试
2. **并发安全** - 全面的线程安全保护  
3. **性能优化** - 读写锁、对象复用等优化
4. **错误处理** - 防御式编程和优雅降级
5. **可测试性** - 完整的单元测试和性能测试
6. **可扩展性** - 拦截器、构建器等扩展点
7. **可观测性** - 内置日志和追踪支持

阅读代码时建议按照：接口定义 → 核心实现 → 辅助工具 → 拦截器 → 测试用例 的顺序，可以更好地理解整体架构和设计思路。