# CorgiRPC 重试机制

CorgiRPC 提供了完善的重试机制，支持配置化的重试策略、智能的错误识别和幂等性检测。

## 特性

- ✅ **智能重试策略**: 仅对幂等方法默认启用重试
- ✅ **指数退避算法**: 使用 Exponential Backoff + Full Jitter
- ✅ **上下文感知**: 尊重 `context.WithTimeout` 的 deadline
- ✅ **错误分类**: 自动识别可重试的错误类型
- ✅ **灵活配置**: 支持自定义重试参数
- ✅ **性能优化**: 成功调用的开销极低 (~49 ns/op)

## 快速开始

### 使用默认重试策略

```go
import "corgirpc/pkg/corgirpc"

// 创建带重试功能的客户端选项
clientOpts := corgirpc.DefaultClientOptions() // 默认启用重试

// 使用选项创建客户端
client, err := corgirpc.DialWithClientOptions("tcp", "localhost:8080", clientOpts)
```

### 自定义重试策略

```go
import (
    "corgirpc/pkg/corgirpc"
    "corgirpc/internal/interceptor"
)

// 创建自定义重试策略
retryPolicy := &interceptor.RetryPolicy{
    MaxAttempts:       5,                    // 最大重试次数
    BaseDelay:         100 * time.Millisecond, // 基础延迟
    MaxDelay:          30 * time.Second,     // 最大延迟
    Multiplier:        2.0,                  // 退避倍数
    Jitter:            true,                 // 启用抖动
    RetryableStatuses: []string{"TIMEOUT", "UNAVAILABLE"},
    OnlyIdempotent:    true,                 // 仅对幂等方法重试
}

// 配置客户端选项
clientOpts := corgirpc.DefaultClientOptions().
    WithRetryPolicy(retryPolicy).
    WithRetryEnabled(true)
```

## 配置参数

### RetryPolicy 配置

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `MaxAttempts` | `int` | `3` | 最大重试次数（包含首次调用） |
| `BaseDelay` | `time.Duration` | `100ms` | 基础延迟时间 |
| `MaxDelay` | `time.Duration` | `30s` | 最大延迟时间 |
| `Multiplier` | `float64` | `2.0` | 退避倍数 |
| `Jitter` | `bool` | `true` | 是否启用抖动 |
| `RetryableStatuses` | `[]string` | `["TIMEOUT", "UNAVAILABLE", "INTERNAL"]` | 可重试的错误状态 |
| `OnlyIdempotent` | `bool` | `true` | 是否仅对幂等方法重试 |

### ClientOptions 配置

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `EnableRetry` | `bool` | `true` | 是否启用重试 |
| `RetryPolicy` | `*RetryPolicy` | `DefaultRetryPolicy()` | 重试策略配置 |
| `ForceRetry` | `bool` | `false` | 强制重试（包括非幂等方法） |
| `RetryToken` | `string` | `""` | 去重token，用于非幂等方法重试 |

## 重试行为

### 幂等方法自动重试

```go
// 这些方法会自动重试（如果启用了重试）
client.Call(ctx, "GetUser", &req, &reply)      // ✅ 重试
client.Call(ctx, "QueryOrders", &req, &reply)  // ✅ 重试  
client.Call(ctx, "SearchProducts", &req, &reply) // ✅ 重试
```

### 非幂等方法默认不重试

```go
// 这些方法默认不会重试
client.Call(ctx, "CreateUser", &req, &reply)   // ❌ 不重试
client.Call(ctx, "UpdateOrder", &req, &reply)  // ❌ 不重试
client.Call(ctx, "DeleteItem", &req, &reply)   // ❌ 不重试
```

### 强制重试非幂等方法

```go
// 方法1: 全局启用强制重试
clientOpts := clientOpts.WithForceRetry(true)

// 方法2: 使用去重token
clientOpts := clientOpts.WithRetryToken("unique-request-id-12345")
```

## 可重试错误类型

系统自动识别以下类型的错误为可重试：

### 网络错误
- 连接超时 (`net.Error` with `Timeout()` == true)
- 连接重置 (`ECONNRESET`)
- 连接被拒绝 (`ECONNREFUSED`)
- 连接中断 (`ECONNABORTED`)

### 超时错误
- 上下文超时 (`context.DeadlineExceeded`)
- 各种超时错误消息

### 服务端错误
- EOF 错误
- 服务繁忙相关错误
- 速率限制错误
- 资源耗尽错误

### 自定义错误状态
根据 `RetryableStatuses` 配置匹配错误消息中的关键词。

## 幂等方法识别

系统使用启发式规则自动识别幂等方法：

### 幂等方法前缀
- `GET`, `QUERY`, `SEARCH`, `LIST`, `FIND`, `READ`, `FETCH`
- `DESCRIBE`, `SHOW`, `VIEW`, `CHECK`, `VALIDATE`, `PING`
- `STATUS`, `HEALTH`, `INFO`

### 非幂等方法前缀  
- `CREATE`, `INSERT`, `ADD`, `POST`, `SUBMIT`, `SEND`
- `UPDATE`, `MODIFY`, `EDIT`, `CHANGE`, `SET`
- `DELETE`, `REMOVE`, `DROP`, `CLEAR`, `RESET`
- `INCREMENT`, `DECREMENT`, `APPEND`, `PUSH`, `PUBLISH`

### 默认行为
未识别的方法默认被视为非幂等（安全策略）。

## 退避算法

使用 **Exponential Backoff + Full Jitter** 算法：

```
delay = random(0, min(maxDelay, baseDelay * multiplier^(attempt-1)))
```

### 示例延迟序列（基础延迟100ms，倍数2.0）
- 第1次重试: 0-100ms 随机
- 第2次重试: 0-200ms 随机  
- 第3次重试: 0-400ms 随机
- 第4次重试: 0-800ms 随机

## 性能基准

```
BenchmarkRetryInterceptor_SuccessfulCall-12    22739560    48.84 ns/op
BenchmarkRetryInterceptor_WithRetries-12            558  2137547 ns/op
```

- 成功调用的开销极低（~49 ns）
- 重试调用的开销主要来自延迟等待

## 使用示例

### 基本使用

```go
// 创建客户端
client, err := corgirpc.DialWithClientOptions("tcp", "localhost:8080", 
    corgirpc.DefaultClientOptions())

// 幂等方法会自动重试
err = client.Call(ctx, "GetUser", &getUserReq, &getUserReply)
```

### 高级配置

```go
// 自定义重试策略
policy := &interceptor.RetryPolicy{
    MaxAttempts: 5,
    BaseDelay:   50 * time.Millisecond,
    MaxDelay:    10 * time.Second,
    Multiplier:  1.5,
    Jitter:      true,
    OnlyIdempotent: false, // 允许所有方法重试
}

clientOpts := corgirpc.DefaultClientOptions().
    WithRetryPolicy(policy).
    WithRetryToken("my-idempotency-key")

client, err := corgirpc.DialWithClientOptions("tcp", "localhost:8080", clientOpts)
```

### 上下文控制

```go
// 设置总体超时
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// 重试会在上下文超时时停止
err := client.Call(ctx, "GetUser", &req, &reply)
```

## 最佳实践

1. **保持默认配置**: 对于大多数场景，默认的重试策略已经足够
2. **谨慎使用强制重试**: 仅在确保操作幂等性或有去重机制时使用
3. **设置合理的超时**: 避免重试时间过长影响用户体验
4. **监控重试指标**: 关注重试率和成功率，及时发现系统问题
5. **错误处理**: 重试失败后应有合适的错误处理和降级策略

## 运行示例

```bash
# 查看重试功能演示
go run examples/retry_example.go

# 运行测试
go test ./internal/interceptor/ -v
go test ./pkg/corgirpc/ -run "TestRetryInterceptor" -v
```

## 注意事项

- 重试功能不会改变 RPC 调用的语义，只是在失败时自动重试
- 上下文取消或超时会立即停止重试过程
- 重试仅针对临时性错误，永久性错误（如参数错误）不会重试
- 使用强制重试时需要确保操作的幂等性或提供去重机制