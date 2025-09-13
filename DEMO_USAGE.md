# CorgiRPC 完整演示使用指南

## 🎯 演示概述

我为你的 CorgiRPC 项目创建了两套完整的演示案例：

### 1. 本地演示 (`examples/complete_demo/`)
- **用途**: 本地开发和测试
- **特点**: 使用相对路径引用，适合在项目内直接运行
- **导包**: `import "github.com/ZYOOO/CorgiRPC/pkg/corgirpc"`

### 2. GitHub演示 (`examples/github_demo/`)  
- **用途**: 作为GitHub仓库的示例代码
- **特点**: 使用GitHub模块路径，适合其他人克隆使用
- **导包**: `import "github.com/ZYOOO/CorgiRPC/pkg/corgirpc"`

## 🚀 运行方式

### 本地演示
```bash
# 在项目根目录
cd examples/complete_demo

# 启动服务器
go run server/main.go

# 新终端运行客户端
go run client/main.go
```

### GitHub演示
```bash
# 首先需要发布到GitHub，然后：
cd examples/github_demo

# 更新go.mod中的模块路径为你的实际GitHub地址
# 例如：github.com/yourname/corgirpc

# 启动服务器
go run server/main.go

# 新终端运行客户端  
go run client/main.go
```

## 🔧 功能展示

两套演示都完整展示了以下功能：

### 统一拦截器系统
✅ **Context拦截器** - TraceID生成、Context传播、Deadline处理
```go
contextConfig := corgirpc.DefaultInterceptorContextConfig()
contextInterceptor := corgirpc.NewServerContextInterceptor(contextConfig)
```

✅ **日志拦截器** - 结构化请求/响应日志
```go
loggingConfig := &corgirpc.InterceptorLoggingConfig{...}
loggingInterceptor := corgirpc.NewServerLoggingInterceptor(loggingConfig)
```

✅ **指标拦截器** - 延迟、吞吐量、错误率监控
```go
metricsConfig := &corgirpc.InterceptorMetricsConfig{...}
metricsInterceptor := corgirpc.NewServerMetricsInterceptor(metricsConfig)
```

✅ **重试拦截器** - 智能重试策略（客户端）
```go
retryPolicy := corgirpc.DefaultInterceptorRetryPolicy()
retryInterceptor := corgirpc.NewClientRetryInterceptor(retryPolicy)
```

✅ **限流拦截器** - QPS控制和突发保护
```go
rateLimitConfig := &corgirpc.InterceptorRateLimitConfig{QPS: 1000, Burst: 2000}
rateLimitInterceptor := corgirpc.NewServerRateLimitInterceptor(rateLimitConfig)
```

✅ **熔断器拦截器** - 故障隔离和快速恢复
```go
breakerConfig := &corgirpc.InterceptorCircuitBreakerConfig{...}
breakerInterceptor := corgirpc.NewServerCircuitBreakerInterceptor(breakerConfig)
```

### 核心RPC功能
- 服务注册与发现
- 负载均衡（随机选择、轮询等）
- 连接池和多路复用
- 优雅关闭
- 超时控制
- 错误处理

### 测试场景
- 基础RPC调用测试
- Context传播验证
- 重试机制测试
- 并发压力测试（10个worker × 20个请求）
- 长时间任务处理
- 各种错误情况处理

## 📊 预期输出

### 服务器端日志
```
=== CorgiRPC 完整功能演示服务器 ===
🔧 配置统一拦截器系统...
✅ 拦截器配置完成:
   - Context拦截器: 启用追踪和Deadline传播
   - 日志拦截器: 启用结构化日志
   - 指标拦截器: 启用性能监控
   - 限流拦截器: QPS=1000, Burst=2000

🚀 服务器信息:
   - 监听地址: :8080
   - 服务名称: user-service
   - 可用方法: UserService.{GetUser,CreateUser,ListUsers,BatchProcess}

🚀 服务器启动，监听地址: :8080
✅ GetUser processed: test_user_001 (latency: 156ms)
✅ CreateUser processed: github_user_1234567890 -> u_12345 (latency: 87ms)
...
```

### 客户端日志
```
=== CorgiRPC 完整功能演示客户端 ===
🔧 配置客户端拦截器...
✅ 客户端配置完成:
   - 服务器: [localhost:8080]
   - Context拦截器: 启用追踪
   - 重试拦截器: 最大3次重试
   - 指标拦截器: 启用监控

==================================================
📋 测试场景 1: 基础功能测试
📝 描述: 测试基本的RPC调用、序列化
--------------------------------------------------
🧪 执行基础功能测试...
✅ GetUser 成功: {ID:test_user_001 Username:user_test_user_001 Email:test_user_001@example.com CreateAt:2023-11-15 10:30:45}
✅ CreateUser 成功: {ID:u_12345 Username:test_user_1234567890 Email:test@example.com CreateAt:2024-01-15 14:25:30}
✅ ListUsers 成功: 返回 10 个用户
✅ 测试完成，耗时: 445ms
...

🎉 所有测试场景执行完成！
```

## 📦 上传到GitHub

为了让其他人能够使用你的演示：

1. **模块路径已配置**：
   ```bash
   # examples/github_demo/go.mod 已经配置为：
   # require github.com/ZYOOO/CorgiRPC v0.1.0
   ```

2. **发布到GitHub**：
   ```bash
   git add .
   git commit -m "Add complete CorgiRPC demo with unified interceptor system"
   git push origin main
   ```

3. **创建release**（可选）：
   ```bash
   git tag v0.1.0
   git push origin v0.1.0
   ```

## 🎯 最佳实践演示

这些演示展示了CorgiRPC的最佳实践：

1. **只使用公共API** - 所有功能都通过 `corgirpc` 包使用，不直接导入内部包
2. **统一拦截器设计** - 展示如何配置和使用所有类型的拦截器
3. **错误处理** - 完整的错误处理和超时控制示例
4. **并发安全** - 多Goroutine并发调用演示
5. **资源管理** - 正确的连接管理和优雅关闭

## 🔍 代码结构

```
examples/
├── complete_demo/           # 本地开发演示
│   ├── README.md           # 演示说明
│   ├── go.mod              # 本地模块配置
│   ├── server/main.go      # 服务器实现
│   ├── client/main.go      # 客户端实现
│   └── shared/types.go     # 共享数据结构
└── github_demo/            # GitHub发布演示
    ├── README.md           # GitHub演示说明
    ├── go.mod              # GitHub模块配置
    ├── server/main.go      # 服务器实现（GitHub版）
    ├── client/main.go      # 客户端实现（GitHub版）
    └── shared/types.go     # 共享数据结构
```

这些演示代码已经可以直接作为你项目的示例使用！🎉