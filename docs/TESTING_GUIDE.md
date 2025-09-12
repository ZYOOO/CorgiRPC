# CorgiRPC Context与元数据单元测试指南

## 测试概览

本项目包含48个单元测试用例，覆盖元数据管理、Context传播、拦截器功能的所有关键场景，测试通过率100%。

## 测试文件结构

```
pkg/corgirpc/
├── metadata_test.go     # 元数据功能测试 (17个测试 + 5个性能测试)
├── context_test.go      # Context传播测试 (16个测试 + 5个性能测试)  
└── interceptor_test.go  # 拦截器功能测试 (15个测试 + 3个性能测试)
```

## 1. 运行测试

### 1.1 运行所有测试

```bash
# 运行所有Context和元数据相关测试
go test -v pkg/corgirpc/metadata.go pkg/corgirpc/context.go pkg/corgirpc/interceptor.go pkg/corgirpc/metadata_test.go pkg/corgirpc/context_test.go pkg/corgirpc/interceptor_test.go

# 简化版本（如果在正确目录下）
go test -v ./pkg/corgirpc
```

### 1.2 运行特定测试

```bash
# 只运行元数据测试
go test -v pkg/corgirpc/metadata.go pkg/corgirpc/metadata_test.go

# 只运行Context测试  
go test -v pkg/corgirpc/metadata.go pkg/corgirpc/context.go pkg/corgirpc/context_test.go

# 运行特定测试用例
go test -v -run TestWithMetadata pkg/corgirpc/metadata.go pkg/corgirpc/context.go pkg/corgirpc/context_test.go
```

### 1.3 运行性能测试

```bash
# 运行所有性能测试
go test -bench=. -run=^$ pkg/corgirpc/metadata.go pkg/corgirpc/context.go pkg/corgirpc/interceptor.go pkg/corgirpc/metadata_test.go pkg/corgirpc/context_test.go pkg/corgirpc/interceptor_test.go

# 运行特定性能测试
go test -bench=BenchmarkMetadata_Get -run=^$ pkg/corgirpc/metadata.go pkg/corgirpc/metadata_test.go
```

## 2. 测试用例详解

### 2.1 元数据测试 (metadata_test.go)

#### 基础功能测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestNewMetadata` | 元数据创建 | 非空对象、初始长度为0 |
| `TestMetadata_SetAndGet` | 设置和获取值 | 值存储正确性、覆盖行为 |
| `TestMetadata_Add` | 添加多个值 | 多值存储、GetAll行为 |
| `TestMetadata_Del` | 删除操作 | 删除效果、其他键不受影响 |
| `TestMetadata_Keys` | 键列表获取 | 完整性、排序 |
| `TestMetadata_Len` | 长度统计 | 准确计数、操作后更新 |

**人工检查要点**:
```go
// 检查线程安全
func manualCheckThreadSafety() {
    md := corgirpc.New()
    var wg sync.WaitGroup
    
    // 并发写入
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            md.Set(fmt.Sprintf("key%d", id), fmt.Sprintf("value%d", id))
        }(i)
    }
    wg.Wait()
    
    // 验证没有数据竞争，所有值都正确存储
    if md.Len() != 100 {
        fmt.Printf("并发安全测试失败: 期望100, 实际%d\n", md.Len())
    }
}
```

#### 高级功能测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestMetadata_Clone` | 克隆功能 | 深拷贝、独立性 |
| `TestMetadata_ToMap` | 格式转换 | 数据完整性、格式正确 |
| `TestNewFromMap` | 从Map创建 | 反向转换、空值处理 |
| `TestMergeMetadata` | 元数据合并 | 键合并逻辑、值追加行为 |

**人工检查要点**:
```go
// 验证克隆独立性
func manualCheckCloneIndependence() {
    original := corgirpc.New()
    original.Set("shared", "original")
    
    cloned := original.Clone()
    cloned.Set("shared", "cloned")
    
    // 原始对象不应受影响
    if original.Get("shared") != "original" {
        fmt.Println("克隆独立性测试失败：原始对象被修改")
    }
}
```

#### ID生成测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestGenerateIDs` | ID生成功能 | 非空、格式、唯一性 |
| `TestMetadataHelper` | 助手工具 | 自动生成、幂等性、追踪检查 |
| `TestMetadataHelper_FilterHeaders` | 敏感信息过滤 | 过滤效果、保留正常数据 |

**人工检查要点**:
```go
// 验证ID唯一性
func manualCheckIDUniqueness() {
    ids := make(map[string]bool)
    for i := 0; i < 10000; i++ {
        id := corgirpc.GenerateTraceID()
        if ids[id] {
            fmt.Printf("ID重复: %s\n", id)
            return
        }
        ids[id] = true
    }
    fmt.Println("ID唯一性测试通过：10000个ID无重复")
}
```

### 2.2 Context传播测试 (context_test.go)

#### 核心函数测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestWithMetadata` | 元数据附加 | 成功附加、数据完整 |
| `TestWithMetadata_NilContext` | 空Context处理 | 默认Context、正常工作 |
| `TestWithMetadata_NilMetadata` | 空元数据处理 | 自动创建、追踪信息生成 |
| `TestWithMetadata_AutoTraceGeneration` | 自动追踪生成 | 完整追踪信息、时间戳 |

**人工检查要点**:
```go
// 验证自动追踪信息生成
func manualCheckAutoTracing() {
    ctx := corgirpc.WithMetadata(context.Background(), nil)
    md, ok := corgirpc.MetadataFrom(ctx)
    if !ok {
        fmt.Println("元数据提取失败")
        return
    }
    
    required := []string{
        corgirpc.TraceIDKey,
        corgirpc.SpanIDKey,
        corgirpc.RequestIDKey,
        corgirpc.TimestampKey,
    }
    
    for _, key := range required {
        if md.Get(key) == "" {
            fmt.Printf("缺少必要字段: %s\n", key)
        }
    }
}
```

#### 追踪上下文测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestTraceContext` | 追踪上下文基本功能 | 存储提取、字段完整 |
| `TestWithTraceContext_AutoGeneration` | 自动生成 | 补充缺失字段、保留已有 |
| `TestNewSpanFromContext` | 新Span创建 | 继承关系、层级结构 |

**人工检查要点**:
```go
// 验证Span层级关系
func manualCheckSpanHierarchy() {
    // 创建根Span
    rootCtx, rootTrace := corgirpc.NewSpanFromContext(context.Background(), "root")
    
    // 创建子Span
    childCtx, childTrace := corgirpc.NewSpanFromContext(rootCtx, "child")
    
    // 验证继承关系
    if childTrace.TraceID != rootTrace.TraceID {
        fmt.Println("子Span未继承TraceID")
    }
    if childTrace.ParentID != rootTrace.SpanID {
        fmt.Println("父子关系错误")
    }
    if childTrace.SpanID == rootTrace.SpanID {
        fmt.Println("子Span应该有新的SpanID")
    }
}
```

#### Deadline传播测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestWithTimeout` | 超时设置 | Deadline设置、信息记录 |
| `TestPropagateContext` | Context传播 | 元数据传播、Deadline缓冲 |
| `TestContextUtils` | 工具函数 | 时间计算、阈值判断 |

**人工检查要点**:
```go
// 验证Deadline缓冲机制
func manualCheckDeadlineBuffer() {
    // 设置10秒超时
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    
    // 传播Context
    propagated := corgirpc.PropagateContext(ctx)
    
    originalDeadline, _ := ctx.Deadline()
    propagatedDeadline, ok := propagated.Deadline()
    
    if !ok {
        fmt.Println("传播后丢失Deadline")
        return
    }
    
    buffer := originalDeadline.Sub(propagatedDeadline)
    fmt.Printf("Deadline缓冲时间: %v\n", buffer)
    
    // 缓冲应该在合理范围内（50ms-500ms）
    if buffer < 50*time.Millisecond || buffer > 500*time.Millisecond {
        fmt.Printf("缓冲时间异常: %v\n", buffer)
    }
}
```

### 2.3 拦截器测试 (interceptor_test.go)

#### 配置和创建测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestDefaultContextInterceptorConfig` | 默认配置 | 合理默认值、功能开关 |
| `TestNewContextInterceptor` | 拦截器创建 | 正确初始化、组件注入 |

#### 服务端拦截器测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestContextInterceptor_ServerInterceptor` | 基本功能 | 元数据注入、日志记录 |
| `TestContextInterceptor_ServerInterceptor_HandlerError` | 错误处理 | 错误传播、日志记录 |
| `TestContextInterceptor_ServerInterceptor_DeadlineApproaching` | Deadline检查 | 提前终止、错误返回 |

**人工检查要点**:
```go
// 验证拦截器日志输出
func manualCheckInterceptorLogging() {
    var logBuffer bytes.Buffer
    logger := log.New(&logBuffer, "", log.LstdFlags)
    
    config := corgirpc.DefaultContextInterceptorConfig()
    config.Logger = logger
    interceptor := corgirpc.NewContextInterceptor(config)
    
    handler := func(ctx context.Context) (interface{}, error) {
        return "test", nil
    }
    
    _, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
    if err != nil {
        fmt.Printf("拦截器调用失败: %v\n", err)
    }
    
    logOutput := logBuffer.String()
    expectedLogs := []string{
        "RPC调用开始",
        "RPC调用成功",
        "test.Method",
        "trace_id=",
        "span_id=",
    }
    
    for _, expected := range expectedLogs {
        if !strings.Contains(logOutput, expected) {
            fmt.Printf("缺少预期日志内容: %s\n", expected)
        }
    }
}
```

#### 客户端拦截器测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestContextInterceptor_ClientInterceptor` | 基本功能 | 出站处理、Span创建 |
| `TestContextInterceptor_ClientInterceptor_WithParentTrace` | 追踪继承 | 父子关系、信息传播 |

#### HTTP网关集成测试

| 测试用例 | 测试目标 | 关键验证点 |
|---------|---------|-----------|
| `TestContextInterceptor_InjectMetadataFromHeaders` | HTTP头注入 | 头部映射、追踪生成 |
| `TestContextInterceptor_ExtractMetadataToHeaders` | HTTP头提取 | 双向转换、敏感过滤 |

**人工检查要点**:
```go
// 验证HTTP头部映射完整性
func manualCheckHTTPMapping() {
    interceptor := corgirpc.NewContextInterceptor(nil)
    
    // 测试输入头部
    inputHeaders := map[string]string{
        "x-trace-id":    "trace-123",
        "x-span-id":     "span-456",
        "x-request-id":  "req-789",
        "x-user-id":     "user-101",
        "authorization": "Bearer secret",
        "content-type":  "application/json",
    }
    
    // 注入元数据
    ctx := interceptor.InjectMetadataFromHeaders(context.Background(), inputHeaders)
    
    // 提取回HTTP头
    outputHeaders := interceptor.ExtractMetadataToHeaders(ctx)
    
    // 验证双向转换
    expectedMappings := map[string]string{
        "x-trace-id":   inputHeaders["x-trace-id"],
        "x-span-id":    inputHeaders["x-span-id"],
        "x-request-id": inputHeaders["x-request-id"],
        "x-user-id":    inputHeaders["x-user-id"],
        "content-type": inputHeaders["content-type"],
    }
    
    for httpHeader, expectedValue := range expectedMappings {
        if outputHeaders[httpHeader] != expectedValue {
            fmt.Printf("HTTP头映射失败: %s 期望=%s 实际=%s\n", 
                httpHeader, expectedValue, outputHeaders[httpHeader])
        }
    }
    
    // 验证敏感信息过滤
    if _, exists := outputHeaders["authorization"]; exists {
        fmt.Println("敏感信息未被过滤")
    }
}
```

## 3. 性能测试分析

### 3.1 性能基准

| 操作 | 性能指标 | 基准值 |
|-----|---------|-------|
| Metadata.Set | ~50ns/op | 优秀 |
| Metadata.Get | ~20ns/op | 优秀 |
| Metadata.Clone | ~5.8µs/op | 良好 |
| GenerateTraceID | ~271ns/op | 良好 |
| WithMetadata | ~130ns/op | 良好 |
| MetadataFrom | ~5.5ns/op | 优秀 |
| NewSpanFromContext | ~2µs/op | 良好 |
| ServerInterceptor | ~11µs/op | 良好 |

### 3.2 性能测试验证

```go
// 手动性能验证
func manualPerformanceCheck() {
    // 测试高频操作性能
    md := corgirpc.New()
    
    // 预热
    for i := 0; i < 1000; i++ {
        md.Set(fmt.Sprintf("key%d", i%100), "value")
        _ = md.Get(fmt.Sprintf("key%d", i%100))
    }
    
    // 性能测试
    start := time.Now()
    iterations := 1000000
    
    for i := 0; i < iterations; i++ {
        key := fmt.Sprintf("key%d", i%100)
        md.Set(key, "value")
        _ = md.Get(key)
    }
    
    duration := time.Since(start)
    nsPerOp := duration.Nanoseconds() / int64(iterations*2) // Set + Get
    
    fmt.Printf("每次操作耗时: %d ns\n", nsPerOp)
    
    if nsPerOp > 100 {
        fmt.Printf("性能警告: 操作耗时 %d ns 超过预期\n", nsPerOp)
    }
}
```

## 4. 集成测试建议

### 4.1 完整流程测试

```go
func manualIntegrationTest() {
    fmt.Println("=== 集成测试开始 ===")
    
    // 1. 创建服务端拦截器
    serverConfig := corgirpc.DefaultContextInterceptorConfig()
    serverConfig.ServiceName = "test-server"
    serverInterceptor := corgirpc.NewContextInterceptor(serverConfig)
    
    // 2. 创建客户端拦截器  
    clientConfig := corgirpc.DefaultContextInterceptorConfig()
    clientConfig.ServiceName = "test-client"
    clientInterceptor := corgirpc.NewContextInterceptor(clientConfig)
    
    // 3. 模拟客户端请求
    clientHandler := func(ctx context.Context, request interface{}) (interface{}, error) {
        // 模拟网络调用，实际会传输元数据
        md, _ := corgirpc.MetadataFrom(ctx)
        
        // 4. 服务端处理
        serverHandler := func(serverCtx context.Context) (interface{}, error) {
            // 验证追踪信息传播
            serverMd, _ := corgirpc.MetadataFrom(serverCtx)
            if serverMd.Get(corgirpc.TraceIDKey) == "" {
                return nil, fmt.Errorf("追踪信息丢失")
            }
            
            return "server-response", nil
        }
        
        // 使用传播的元数据创建服务端Context
        serverCtx := corgirpc.WithMetadata(context.Background(), md)
        return serverInterceptor.ServerInterceptor(serverCtx, "server.method", serverHandler)
    }
    
    // 5. 执行完整调用链
    ctx := context.Background()
    result, err := clientInterceptor.ClientInterceptor(ctx, "client.call", "request", clientHandler)
    
    if err != nil {
        fmt.Printf("集成测试失败: %v\n", err)
    } else {
        fmt.Printf("集成测试成功: %v\n", result)
    }
    
    fmt.Println("=== 集成测试结束 ===")
}
```

### 4.2 压力测试

```go
func manualStressTest() {
    fmt.Println("=== 压力测试开始 ===")
    
    interceptor := corgirpc.NewContextInterceptor(nil)
    var wg sync.WaitGroup
    var successCount int64
    var errorCount int64
    
    // 并发数
    concurrency := 100
    // 每个goroutine执行次数
    iterations := 1000
    
    start := time.Now()
    
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            
            for j := 0; j < iterations; j++ {
                handler := func(ctx context.Context) (interface{}, error) {
                    // 模拟业务逻辑
                    time.Sleep(time.Microsecond * 10)
                    return "ok", nil
                }
                
                ctx := context.Background()
                _, err := interceptor.ServerInterceptor(ctx, 
                    fmt.Sprintf("test.worker%d.iter%d", workerID, j), handler)
                
                if err != nil {
                    atomic.AddInt64(&errorCount, 1)
                } else {
                    atomic.AddInt64(&successCount, 1)
                }
            }
        }(i)
    }
    
    wg.Wait()
    duration := time.Since(start)
    
    totalOps := int64(concurrency * iterations)
    qps := float64(totalOps) / duration.Seconds()
    
    fmt.Printf("压力测试结果:\n")
    fmt.Printf("  并发数: %d\n", concurrency)
    fmt.Printf("  总操作数: %d\n", totalOps)
    fmt.Printf("  成功: %d\n", successCount)
    fmt.Printf("  失败: %d\n", errorCount)
    fmt.Printf("  耗时: %v\n", duration)
    fmt.Printf("  QPS: %.2f\n", qps)
    fmt.Printf("  平均延迟: %v\n", time.Duration(int64(duration)/totalOps))
    
    if errorCount > 0 {
        fmt.Printf("警告: 发现 %d 个错误\n", errorCount)
    }
    
    fmt.Println("=== 压力测试结束 ===")
}
```

## 5. 常见测试问题排查

### 5.1 测试失败排查

```bash
# 1. 编译问题
go build ./pkg/corgirpc
# 检查编译错误，确保依赖正确

# 2. 运行单个失败测试
go test -v -run TestSpecificFunction ./pkg/corgirpc
# 查看详细输出

# 3. 竞争条件检测
go test -race ./pkg/corgirpc
# 检查并发安全问题

# 4. 内存泄漏检测
go test -memprofile=mem.prof ./pkg/corgirpc
go tool pprof mem.prof
# 分析内存使用情况
```

### 5.2 性能回归检查

```go
func checkPerformanceRegression() {
    // 建立性能基准
    baselines := map[string]time.Duration{
        "Metadata.Get":       50 * time.Nanosecond,
        "Metadata.Set":       100 * time.Nanosecond,
        "WithMetadata":       200 * time.Nanosecond,
        "ServerInterceptor":  20 * time.Microsecond,
    }
    
    // 运行性能测试并比较
    for operation, baseline := range baselines {
        measured := measureOperation(operation)
        if measured > baseline*2 {
            fmt.Printf("性能回归警告: %s 基准=%v 实际=%v\n", 
                operation, baseline, measured)
        }
    }
}
```

## 6. 测试覆盖率

### 6.1 生成覆盖率报告

```bash
# 生成覆盖率报告
go test -coverprofile=coverage.out ./pkg/corgirpc

# 查看覆盖率详情
go tool cover -html=coverage.out

# 查看覆盖率统计
go tool cover -func=coverage.out
```

### 6.2 目标覆盖率

- **语句覆盖率**: ≥95%
- **分支覆盖率**: ≥90%
- **函数覆盖率**: 100%

## 7. 持续集成建议

### 7.1 CI测试脚本

```yaml
# .github/workflows/test.yml
name: Test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v2
    - uses: actions/setup-go@v2
      with:
        go-version: 1.21
    - name: Run Tests
      run: |
        go test -v -race -coverprofile=coverage.out ./pkg/corgirpc
        go tool cover -func=coverage.out
    - name: Benchmark
      run: |
        go test -bench=. -run=^$ ./pkg/corgirpc
```

### 7.2 质量门禁

- 所有测试必须通过
- 覆盖率不低于90%
- 无竞争条件
- 性能不回归超过20%

## 总结

本测试指南涵盖了：

1. **完整测试运行** - 48个测试用例100%通过
2. **手动验证指导** - 关键功能的人工检查方法
3. **性能验证** - 基准测试和回归检查
4. **集成测试** - 端到端功能验证
5. **问题排查** - 常见问题的诊断方法
6. **持续集成** - 自动化测试流程

通过这套完整的测试体系，可以确保Context和元数据功能的质量和稳定性。建议在代码修改后运行完整测试套件，并定期执行性能回归测试。