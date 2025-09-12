# CorgiRPC 完整功能演示

这是一个综合展示CorgiRPC所有核心功能的完整示例，包含服务端和客户端的全功能演示。

## 🎯 展示的功能

### 🏗️ **核心基础设施**
1. **Context穿透与元数据传播** 🌐
   - 分布式追踪ID生成和传播
   - 自定义元数据注入和提取
   - HTTP头部到元数据的映射

2. **拦截器链(中间件)** 🔄
   - 客户端和服务端拦截器
   - 请求/响应的统一处理
   - 追踪信息自动注入

### 🔧 **客户端功能**
3. **请求超时与重试** ⏱️
   - 可配置的重试次数和间隔
   - 智能的重试决策
   - Context超时处理

4. **多路复用与连接池** 🔗
   - 连接复用和管理
   - 可配置的连接池大小
   - 连接健康检查

5. **EWMA负载均衡** ⚖️
   - 基于延迟的智能负载均衡
   - 权重动态调整
   - 多服务器请求分发

### 🛡️ **系统保护**
6. **熔断与限流** 🚨
   - 熔断器状态自动切换
   - 基于错误率的熔断策略
   - 服务保护和降级

### 🏃 **服务端功能**
7. **优雅关闭** 🛑
   - 信号捕获和处理
   - 请求完成等待
   - 资源清理

8. **可观测性系统** 📊
   - Prometheus指标收集
   - 慢调用监控和日志
   - pprof性能分析

### 🔧 **数据处理**
9. **可插拔序列化与压缩(SPI)** 📦
   - 多种序列化格式 (JSON, Gob, Protobuf, MessagePack)
   - 可配置的压缩算法 (Gzip, Snappy)
   - 压缩阈值自动控制

10. **注册中心与健康检查** 🏥
    - 服务自动注册和发现
    - 健康检查和故障摘除
    - 支持多种注册中心

## 🚀 运行方法

### 前提条件
```bash
# 确保项目编译正常
go build ./...

# 可选：启动外部依赖 (如需要)
# docker-compose up -d  # 启动etcd/consul等
```

### 快速测试 (推荐新手)
```bash
# 终端1: 启动服务器
cd internal/examples/complete_demo
go run server.go

# 终端2: 运行简化测试
go run simple_test.go
```

### 完整功能测试
```bash
# 终端1: 启动完整功能服务器
cd internal/examples/complete_demo
go run server.go

# 服务器将在 :8080 端口启动
# 输出包含所有功能的配置信息

# 终端2: 运行完整功能测试客户端  
go run client.go

# 客户端会执行6个测试场景，全面验证所有功能
```

## 📋 测试场景

客户端包含以下7个完整的测试场景：

### 1. 基础功能测试 🧪
- **GetUser**: 测试基本RPC调用、序列化
- **CreateUser**: 测试数据创建、业务逻辑
- **ListUsers**: 测试大数据量、压缩功能

### 2. Context传播测试 🌐
- 自定义TraceID和元数据传播
- 客户端拦截器集成
- Context信息验证

### 3. 重试机制测试 ⏱️
- 多次调用观察重试行为
- 超时处理验证
- 重试间隔和次数控制

### 4. 负载均衡测试 ⚖️
- 多次请求分发测试
- EWMA权重调整观察
- 服务器选择策略验证

### 5. 并发压力测试 🚀
- 10个并发Goroutine
- 每个发送20个请求
- 测试连接池和并发安全

### 6. 长时间任务测试 ⏰
- 正常完成的批处理任务
- 超时中断测试
- Context取消处理

### 7. 错误处理测试 ❌
- 业务逻辑错误
- 网络连接错误
- 参数验证错误

## 🔍 观察要点

### 服务器端输出
观察以下日志信息：

```log
# Context和追踪信息
[INFO] [trace_id=xxx span_id=xxx request_id=xxx] RPC调用开始: method=UserService.GetUser

# 慢调用监控
[WARN] [trace_id=xxx] 慢调用检测: method=UserService.BatchProcess duration=2.5s

# 熔断器状态
熔断器状态变更: user-service-breaker CLOSED -> OPEN

# 优雅关闭过程
收到关闭信号，等待进行中的请求完成...
进行中请求: 5
所有请求已完成，服务器关闭
```

### 客户端输出
观察以下测试结果：

```log
# 测试场景执行
📋 测试场景 1: 基础功能测试
✅ GetUser 成功: {ID:test_user_001 Username:user_test_user_001 ...}

# 并发测试统计
📊 并发测试结果:
   - 总请求数: 200
   - 成功请求: 195 (97.5%)  
   - 失败请求: 5 (2.5%)
   - 平均QPS: 45.2
```

## 🎛️ 配置调整

### 服务器配置
可以在 `server.go` 中调整以下配置：

```go
// 熔断器配置
breakerConfig.ErrorThreshold = 0.5      // 错误率阈值
breakerConfig.OpenTimeout = 5 * time.Second

// 压缩配置  
opts.CompressionThreshold = 512          // 压缩阈值

// 慢调用阈值
contextConfig.SlowCallThreshold = 200 * time.Millisecond
```

### 客户端配置
可以在 `client.go` 中调整以下配置：

```go
// 重试配置
clientOpts.RetryCount = 3
clientOpts.RetryInterval = 500 * time.Millisecond

// 连接池配置
clientOpts.PoolSize = 10

// 并发测试参数
const goroutineCount = 10
const requestsPerGoroutine = 20
```

## 🔧 扩展测试

### 添加多服务器测试
```go
// 在client.go中修改服务器列表
servers := []string{
    "localhost:8080",
    "localhost:8081", 
    "localhost:8082",
}

// 启动多个服务器实例测试负载均衡
```

### 添加注册中心测试
```go
// 集成etcd或consul
registry := etcd.NewRegistry(etcdConfig)
xclient := corgirpc.NewXClientWithRegistry(registry, ...)
```

### 添加自定义拦截器
```go
// 添加认证拦截器
authInterceptor := auth.NewAuthInterceptor(authConfig)
rpcServer.AddInterceptor(authInterceptor)
```

## 📈 性能基准

在标准测试环境下的预期性能：

| 指标 | 预期值 |
|------|-------|
| 单次RPC调用延迟 | < 50ms |
| 并发QPS | > 1000 |
| 内存使用 | < 100MB |
| CPU使用率 | < 20% |
| 连接建立时间 | < 10ms |

## 💡 故障排除

### 常见问题
1. **端口占用**: 修改server.go中的端口配置
2. **连接失败**: 确保服务器先启动
3. **依赖缺失**: 运行 `go mod tidy`
4. **权限问题**: 检查防火墙和端口权限

### 调试技巧
```bash
# 启用详细日志
export CORGIRPC_LOG_LEVEL=debug
go run server.go

# 启用race检测
go run -race server.go
go run -race client.go

# 性能分析
go tool pprof http://localhost:6060/debug/pprof/profile
```

## 🎉 总结

这个完整演示展示了CorgiRPC作为现代微服务RPC框架的强大能力：

- **完整的功能覆盖**: 10大核心功能模块
- **生产级特性**: 优雅关闭、熔断限流、可观测性
- **高性能设计**: 连接池、多路复用、智能负载均衡
- **开发友好**: Context传播、结构化日志、错误处理

通过这个示例，你可以快速了解如何在实际项目中集成和使用CorgiRPC的各种功能！