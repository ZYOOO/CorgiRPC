# CorgiRPC Context与元数据使用指南

## 概述

CorgiRPC 提供了强大的 Context 透传与元数据管理功能，支持分布式追踪、deadline全链路传递、自动ID生成等特性。

## 快速开始

### 1. 基础元数据操作

```go
package main

import (
    "context"
    "fmt"
    "corgirpc/pkg/corgirpc"
)

func main() {
    // 创建元数据
    md := corgirpc.New()
    md.Set("user-id", "123456")
    md.Set("service", "user-service")
    md.Add("permissions", "read")
    md.Add("permissions", "write")
    
    // 将元数据附加到Context
    ctx := corgirpc.WithMetadata(context.Background(), md)
    
    // 从Context中提取元数据
    if retrievedMd, ok := corgirpc.MetadataFrom(ctx); ok {
        fmt.Printf("用户ID: %s\n", retrievedMd.Get("user-id"))
        fmt.Printf("权限: %v\n", retrievedMd.GetAll("permissions"))
    }
}
```

### 2. 自动追踪ID生成

```go
func handleRequest() {
    // 创建带追踪信息的Context
    ctx := corgirpc.WithMetadata(context.Background(), nil)
    
    // 自动生成trace-id、span-id、request-id
    md, _ := corgirpc.MetadataFrom(ctx)
    fmt.Printf("Trace ID: %s\n", md.Get(corgirpc.TraceIDKey))
    fmt.Printf("Span ID: %s\n", md.Get(corgirpc.SpanIDKey))
    fmt.Printf("Request ID: %s\n", md.Get(corgirpc.RequestIDKey))
}
```

### 3. Deadline全链路传递

```go
func clientRequest() {
    // 客户端设置超时
    ctx, cancel := corgirpc.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    // 传播到下游服务
    downstreamCtx := corgirpc.PropagateContext(ctx)
    
    // 下游服务会收到带缓冲的deadline
    callDownstreamService(downstreamCtx)
}

func callDownstreamService(ctx context.Context) {
    // 检查剩余时间
    utils := corgirpc.NewContextUtils()
    remaining := utils.GetRemainingTime(ctx)
    fmt.Printf("剩余时间: %v\n", remaining)
    
    // 检查是否即将超时
    if utils.IsDeadlineApproaching(ctx, 100*time.Millisecond) {
        fmt.Println("Deadline即将到期，建议终止操作")
        return
    }
}
```

### 4. 使用拦截器

#### 服务端拦截器

```go
func setupServer() {
    // 创建拦截器配置
    config := corgirpc.DefaultContextInterceptorConfig()
    config.ServiceName = "user-service"
    config.EnableTraceGeneration = true
    config.EnableDeadlinePropagation = true
    
    // 创建拦截器
    interceptor := corgirpc.NewContextInterceptor(config)
    
    // 业务处理函数
    handler := func(ctx context.Context) (interface{}, error) {
        // 从Context中获取追踪信息
        traceID, spanID, requestID := interceptor.GetTraceInfo(ctx)
        fmt.Printf("处理请求 - TraceID: %s, SpanID: %s, RequestID: %s\n", 
            traceID, spanID, requestID)
        
        // 获取用户信息
        userID, tenantID := interceptor.GetUserInfo(ctx)
        fmt.Printf("用户信息 - UserID: %s, TenantID: %s\n", userID, tenantID)
        
        return "success", nil
    }
    
    // 使用拦截器包装
    result, err := interceptor.ServerInterceptor(ctx, "getUserInfo", handler)
    if err != nil {
        fmt.Printf("处理失败: %v\n", err)
    } else {
        fmt.Printf("处理结果: %v\n", result)
    }
}
```

#### 客户端拦截器

```go
func makeClientCall() {
    config := corgirpc.DefaultContextInterceptorConfig()
    config.ServiceName = "client-service"
    interceptor := corgirpc.NewContextInterceptor(config)
    
    // 客户端调用函数
    handler := func(ctx context.Context, request interface{}) (interface{}, error) {
        // 这里会是实际的RPC调用
        fmt.Printf("发起调用: %v\n", request)
        return "response", nil
    }
    
    // 使用拦截器包装
    ctx := context.Background()
    result, err := interceptor.ClientInterceptor(ctx, "remoteService.method", 
        "request", handler)
    
    fmt.Printf("调用结果: %v, 错误: %v\n", result, err)
}
```

### 5. HTTP网关集成

```go
func httpGatewayHandler(w http.ResponseWriter, r *http.Request) {
    interceptor := corgirpc.NewContextInterceptor(nil)
    
    // 从HTTP头部注入元数据
    headers := map[string]string{
        "x-trace-id":    r.Header.Get("x-trace-id"),
        "x-user-id":     r.Header.Get("x-user-id"),
        "authorization": r.Header.Get("authorization"),
    }
    
    ctx := interceptor.InjectMetadataFromHeaders(context.Background(), headers)
    
    // 处理请求...
    processRequest(ctx)
    
    // 提取元数据到响应头部
    responseHeaders := interceptor.ExtractMetadataToHeaders(ctx)
    for key, value := range responseHeaders {
        w.Header().Set(key, value)
    }
}
```

### 6. 创建新的Span

```go
func serviceMethod(ctx context.Context) {
    // 创建新的Span用于追踪子操作
    newCtx, trace := corgirpc.NewSpanFromContext(ctx, "database_query")
    
    fmt.Printf("新Span - TraceID: %s, SpanID: %s, ParentID: %s\n",
        trace.TraceID, trace.SpanID, trace.ParentID)
    
    // 执行数据库查询
    queryDatabase(newCtx)
}
```

### 7. 元数据构建器

```go
func buildComplexMetadata() {
    // 使用构建器模式创建复杂元数据
    md := corgirpc.NewBuilder().
        WithTraceID("custom-trace-123").
        WithUserID("user-456").
        WithTenantID("tenant-789").
        WithMethod("getUserProfile").
        WithCurrentTimestamp().
        WithTimeout(5 * time.Second).
        WithCustom("department", "engineering").
        WithCustom("region", "us-west").
        Build()
    
    ctx := corgirpc.WithMetadata(context.Background(), md)
    
    // 使用构建的Context
    handleRequest(ctx)
}
```

### 8. Context日志记录

```go
func logWithContext(ctx context.Context) {
    // 创建Context感知的日志器
    logger := corgirpc.NewContextLogger(nil)
    
    // 日志会自动包含追踪信息
    logger.Info(ctx, "用户登录成功")
    logger.Warn(ctx, "检测到可疑活动")
    logger.Error(ctx, "数据库连接失败")
    logger.Debug(ctx, "详细调试信息")
    
    // 输出示例:
    // [INFO] [trace_id=abc123 span_id=def456 request_id=ghi789] 用户登录成功
}
```

### 9. Context验证

```go
func validateRequest(ctx context.Context) error {
    utils := corgirpc.NewContextUtils()
    
    // 验证Context完整性
    if err := utils.ValidateContext(ctx); err != nil {
        return fmt.Errorf("Context验证失败: %v", err)
    }
    
    // 检查必要的用户信息
    userID, tenantID := utils.ExtractUserInfo(ctx)
    if userID == "" {
        return fmt.Errorf("缺少用户ID")
    }
    
    // 检查追踪信息
    traceID, spanID, requestID := utils.ExtractRequestInfo(ctx)
    if traceID == "" || spanID == "" || requestID == "" {
        return fmt.Errorf("缺少完整的追踪信息")
    }
    
    return nil
}
```

### 10. 自定义元数据处理

```go
func customMetadataProcessor() {
    config := corgirpc.DefaultContextInterceptorConfig()
    
    // 设置自定义元数据处理器
    config.MetadataProcessor = func(ctx context.Context, md corgirpc.Metadata) corgirpc.Metadata {
        // 添加服务版本信息
        md.Set("service-version", "v1.2.3")
        
        // 添加环境标识
        md.Set("environment", "production")
        
        // 记录请求时间
        md.Set("request-time", time.Now().Format(time.RFC3339))
        
        return md
    }
    
    interceptor := corgirpc.NewContextInterceptor(config)
    
    // 使用配置了自定义处理器的拦截器...
}
```

## 高级用法

### 合并多个Context的元数据

```go
func mergeContexts() {
    // 创建多个Context
    ctx1 := corgirpc.WithMetadata(context.Background(), 
        corgirpc.New().Set("source", "service-a"))
    ctx2 := corgirpc.WithMetadata(context.Background(), 
        corgirpc.New().Set("user-id", "123"))
    
    // 合并元数据
    mergedCtx := corgirpc.MergeContextMetadata(ctx1, ctx2)
    
    // 结果包含两个Context的所有元数据
    md, _ := corgirpc.MetadataFrom(mergedCtx)
    fmt.Printf("合并后: source=%s, user-id=%s\n", 
        md.Get("source"), md.Get("user-id"))
}
```

### 创建请求Context

```go
func createRequestContext() {
    // 为新的RPC调用创建Context
    parentCtx := getParentContext()
    
    requestCtx := corgirpc.CreateRequestContext(
        parentCtx,           // 父Context (可以为nil)
        "userService.GetProfile", // 方法名
        3 * time.Second,     // 超时时间
    )
    
    // requestCtx 包含:
    // - 传播的父Context信息
    // - 新的追踪Span
    // - 设置的方法名和时间戳
    // - 配置的超时时间
}
```

## 最佳实践

### 1. 错误处理

```go
func safeMetadataAccess(ctx context.Context) {
    // 安全地提取元数据
    md := corgirpc.ExtractMetadata(ctx) // 返回nil如果不存在
    if md != nil {
        userID := md.Get("user-id")
        if userID != "" {
            // 处理用户逻辑
        }
    }
    
    // 或使用MetadataFromOrNew确保总有元数据
    md = corgirpc.MetadataFromOrNew(ctx)
    // md 永远不会为nil，会自动生成追踪信息
}
```

### 2. 性能优化

```go
func optimizedUsage() {
    // 避免频繁的元数据操作
    md := corgirpc.New()
    md.Set("key1", "value1")
    md.Set("key2", "value2")
    md.Set("key3", "value3")
    ctx := corgirpc.WithMetadata(context.Background(), md)
    
    // 一次提取，多次使用
    if retrievedMd, ok := corgirpc.MetadataFrom(ctx); ok {
        val1 := retrievedMd.Get("key1")
        val2 := retrievedMd.Get("key2")
        val3 := retrievedMd.Get("key3")
        // 使用提取的值...
    }
}
```

### 3. 线程安全

```go
func concurrentSafeUsage() {
    md := corgirpc.New()
    
    // 元数据操作是线程安全的
    go func() {
        md.Set("goroutine1", "value1")
    }()
    
    go func() {
        md.Set("goroutine2", "value2")
    }()
    
    // 克隆用于传递给其他goroutine
    cloned := md.Clone()
    go func(metadata corgirpc.Metadata) {
        // 安全地修改克隆的元数据
        metadata.Set("modified", "true")
    }(cloned)
}
```

## 故障排查

### 常见问题

1. **追踪信息丢失**
```go
// 错误：没有传播Context
func badExample() {
    ctx := getContextWithTrace()
    // 调用下游服务时使用了新的Context
    callDownstream(context.Background()) // 追踪信息丢失
}

// 正确：传播Context
func goodExample() {
    ctx := getContextWithTrace()
    // 使用原始Context或传播的Context
    callDownstream(corgirpc.PropagateContext(ctx))
}
```

2. **Deadline传播问题**
```go
// 检查deadline状态
func checkDeadline(ctx context.Context) {
    utils := corgirpc.NewContextUtils()
    
    if deadline, ok := ctx.Deadline(); ok {
        remaining := utils.GetRemainingTime(ctx)
        fmt.Printf("Deadline: %v, 剩余: %v\n", deadline, remaining)
        
        if utils.IsDeadlineApproaching(ctx, 100*time.Millisecond) {
            fmt.Println("警告：Deadline即将到期")
        }
    } else {
        fmt.Println("没有设置deadline")
    }
}
```

3. **元数据大小限制**
```go
func checkMetadataSize(md corgirpc.Metadata) {
    // 监控元数据大小
    size := len(md.String())
    if size > 8192 { // 8KB限制示例
        fmt.Printf("警告：元数据过大 (%d bytes)\n", size)
        
        // 清理不必要的元数据
        for _, key := range md.Keys() {
            if strings.HasPrefix(key, "temp-") {
                md.Del(key)
            }
        }
    }
}
```

## 总结

CorgiRPC 的 Context 与元数据功能提供了：

- 🔄 **自动追踪**: trace-id、span-id、request-id 自动生成
- ⏱️ **智能超时**: deadline全链路传递，自动时间缓冲
- 🛡️ **线程安全**: 所有元数据操作都是并发安全的
- 🔍 **可观测性**: 内置日志记录和追踪支持
- 🌐 **网关友好**: HTTP头部映射，便于网关集成
- 🎯 **高性能**: 优化的实现，最小化性能开销
- 🧪 **易测试**: 完整的单元测试覆盖和测试工具

通过合理使用这些功能，可以构建高可用、可观测的分布式系统。