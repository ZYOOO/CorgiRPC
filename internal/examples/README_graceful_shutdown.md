# CorgiRPC 优雅关闭功能使用指南

## 功能概述

CorgiRPC 的优雅关闭功能提供了完整的服务器生命周期管理，包括：

- 🛑 **信号监听**: 自动捕获 `SIGINT` (Ctrl+C) 和 `SIGTERM` 系统信号
- 🚫 **停止新连接**: 收到关闭信号后立即停止接收新的连接请求
- ⏳ **等待完成**: 等待所有进行中的请求 (in-flight requests) 完成或超时
- 📊 **统计输出**: 关闭前打印详细的指标快照和慢调用摘要
- 🔄 **实时监控**: 运行期间定期输出服务器状态快照

## 快速开始

### 1. 基本使用

```go
import (
    "corgirpc/internal/server"
    "corgirpc/pkg/corgirpc"
)

// 创建支持优雅关闭的服务器
server := corgirpc.NewServerWithGracefulShutdown(nil) // 使用默认配置

// 注册服务
server.Register(yourService)

// 启动服务器（自动处理优雅关闭）
listener, _ := net.Listen("tcp", ":8080")
server.AcceptAndServe(listener) // 阻塞直到收到关闭信号
```

### 2. 自定义配置

```go
// 创建自定义优雅关闭配置
config := &server.GracefulShutdownConfig{
    ShutdownTimeout:         30 * time.Second,  // 关闭超时时间
    VerboseLogging:          true,              // 详细日志
    PrintMetricsSnapshot:    true,              // 打印指标快照
    PrintSlowCallSummary:    true,              // 打印慢调用摘要
    MetricsSnapshotInterval: 10 * time.Second,  // 运行时快照间隔
    ObservabilityManager:    obsManager,        // 可观测性管理器
}

server := corgirpc.NewServerWithGracefulShutdown(config)
```

## 配置选项说明

### GracefulShutdownConfig 结构体

| 字段 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `ShutdownTimeout` | `time.Duration` | 30秒 | 等待现有请求完成的最大时间 |
| `Signals` | `[]os.Signal` | `[SIGINT, SIGTERM]` | 监听的系统信号列表 |
| `VerboseLogging` | `bool` | `true` | 是否输出详细的关闭日志 |
| `PrintMetricsSnapshot` | `bool` | `true` | 关闭时是否打印指标快照 |
| `PrintSlowCallSummary` | `bool` | `true` | 关闭时是否打印慢调用摘要 |
| `MetricsSnapshotInterval` | `time.Duration` | 10秒 | 运行时指标快照输出间隔 |
| `ObservabilityManager` | `*observability.Manager` | 默认实例 | 可观测性管理器，用于获取指标数据 |

## 关键方法

### 服务器控制方法

```go
// 手动触发优雅关闭
server.Shutdown()

// 使用自定义上下文进行关闭
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
err := server.ShutdownWithContext(ctx)

// 等待关闭完成
server.Wait()

// 检查服务器状态
isShuttingDown := server.IsShuttingDown()
```

### 统计信息获取

```go
// 获取实时统计信息
stats := server.GetGracefulStats()
fmt.Printf("活跃连接数: %d\n", stats.ActiveConnections)
fmt.Printf("进行中请求数: %d\n", stats.InflightRequests)
fmt.Printf("运行时间: %v\n", stats.Uptime)
```

## 使用示例

### 运行服务器示例

```bash
# 运行优雅关闭服务器示例
go run examples/graceful_shutdown_example.go

# 输出示例：
# 🚀 CorgiRPC服务器启动成功
# 📍 监听地址: [::]:8080
# 📊 Prometheus指标: http://localhost:9091/metrics
# 💡 发送 SIGINT (Ctrl+C) 或 SIGTERM 信号进行优雅关闭
```

### 运行客户端测试

```bash
# 在另一个终端运行客户端测试
go run examples/graceful_client_example.go

# 该客户端会创建多个并发连接并持续发送请求
```

### 测试优雅关闭

1. 启动服务器：`go run examples/graceful_shutdown_example.go`
2. 启动客户端：`go run examples/graceful_client_example.go`
3. 在服务器终端按 `Ctrl+C`
4. 观察优雅关闭过程：
   - 停止接收新连接
   - 等待现有请求完成
   - 输出统计信息和摘要
   - 服务器正常退出

## 输出信息解读

### 运行时快照

```
[优雅关闭] === 运行时快照 ===
[优雅关闭] 运行时间: 1m30s
[优雅关闭] 总连接数: 45
[优雅关闭] 活跃连接: 3
[优雅关闭] 进行中请求: 2
[优雅关闭] 指标收集状态: {Enabled:true Started:true ...}
```

### 优雅关闭日志

```
[优雅关闭] 收到关闭信号: interrupt，开始优雅关闭流程
[优雅关闭] 监听器已关闭，不再接收新连接
[优雅关闭] 等待 3 个活跃连接完成...
[优雅关闭] 所有连接已完成
```

### 最终统计信息

```
[优雅关闭] ========== 最终统计信息 ==========
[优雅关闭] 服务器总运行时间: 2m15s
[优雅关闭] 优雅关闭耗时: 3.2s
[优雅关闭] 总处理连接数: 67
[优雅关闭] 关闭期间拒绝连接数: 2
[优雅关闭] 最终活跃连接数: 0
[优雅关闭] 最终进行中请求数: 0
```

## 集成指南

### 与可观测性系统集成

```go
// 1. 创建可观测性管理器
obsManager, err := observability.NewManager(obsConfig)
if err != nil {
    log.Fatal(err)
}

// 2. 启动可观测性服务
obsManager.Start()
defer obsManager.Stop()

// 3. 将可观测性管理器传给优雅关闭配置
gracefulConfig := &server.GracefulShutdownConfig{
    ObservabilityManager: obsManager,
    PrintMetricsSnapshot: true,
    PrintSlowCallSummary: true,
}

server := corgirpc.NewServerWithGracefulShutdown(gracefulConfig)
```

### 与拦截器链集成

```go
// 优雅关闭与拦截器链可以同时使用
server := corgirpc.NewServerWithGracefulShutdown(gracefulConfig)

// 服务器会自动跟踪通过拦截器链的请求
// 进行中的请求会被正确统计和等待
```

## 最佳实践

### 1. 超时时间设置

```go
config := &server.GracefulShutdownConfig{
    // 根据业务场景设置合适的超时时间
    ShutdownTimeout: 30 * time.Second, // 大部分场景30s足够
    // 对于有长时间任务的服务可以设置更长时间
    // ShutdownTimeout: 2 * time.Minute,
}
```

### 2. 长时间任务处理

```go
func (s *Service) LongTask(args *Args, reply *Reply) error {
    // 长时间任务应该支持上下文取消
    ctx := context.Background() // 在实际使用中从请求中获取context
    
    for i := 0; i < 100; i++ {
        select {
        case <-ctx.Done():
            return ctx.Err() // 服务器关闭时快速返回
        default:
            // 执行任务步骤
            time.Sleep(100 * time.Millisecond)
        }
    }
    
    return nil
}
```

### 3. 监控和告警

```go
// 定期检查服务器状态
go func() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        stats := server.GetGracefulStats()
        
        // 如果进行中请求过多，可能需要告警
        if stats.InflightRequests > 1000 {
            log.Printf("⚠️  进行中请求数量较高: %d", stats.InflightRequests)
        }
        
        // 如果活跃连接过多，可能需要扩容
        if stats.ActiveConnections > 500 {
            log.Printf("⚠️  活跃连接数量较高: %d", stats.ActiveConnections)
        }
    }
}()
```

## 故障排除

### 常见问题

1. **关闭超时**: 增加 `ShutdownTimeout` 或优化长时间运行的请求
2. **连接泄漏**: 检查客户端是否正确关闭连接
3. **请求积压**: 检查是否有死锁或无限循环的请求处理逻辑

### 调试技巧

```go
// 启用详细日志
config := &server.GracefulShutdownConfig{
    VerboseLogging: true,
}

// 使用实时统计信息进行调试
stats := server.GetGracefulStats()
log.Printf("调试信息: %+v", stats)
```

## 性能考虑

- 优雅关闭功能对性能影响极小（< 1% CPU开销）
- 统计计数器使用原子操作，高并发安全
- 定期快照输出频率可根据需要调整
- 可选择性禁用详细日志以减少I/O开销

## 兼容性

- 支持 Go 1.16+
- 与现有 CorgiRPC 功能完全兼容
- 可与拦截器链、可观测性系统无缝集成
- 支持 Linux、macOS、Windows 平台