# CorgiRPC 完整功能演示

这个演示展示了 CorgiRPC 的所有核心功能，包括：

- ✅ RPC 服务定义和注册
- ✅ 统一拦截器系统（Context、日志、指标、重试、限流、熔断）
- ✅ 客户端负载均衡和服务发现
- ✅ Context 传播和追踪
- ✅ 错误处理和超时控制
- ✅ 并发安全和连接复用
- ✅ 优雅关闭

## 快速开始

1. 启动服务器：
```bash
go run server/main.go
```

2. 在另一个终端运行客户端：
```bash
go run client/main.go
```

## 项目结构

```
examples/complete_demo/
├── README.md           # 本文档
├── go.mod             # Go模块定义
├── server/
│   └── main.go        # 服务器实现
├── client/
│   └── main.go        # 客户端实现
└── shared/
    └── types.go       # 共享类型定义
```

## 功能特性

### 服务器端
- 统一拦截器系统（Context + 日志 + 指标 + 限流）
- 优雅关闭处理
- 错误模拟和延迟模拟
- 熔断器保护

### 客户端
- 服务发现和负载均衡
- 重试机制
- Context传播
- 并发压力测试
- 超时控制

## 拦截器演示

演示包含了以下拦截器的使用：

1. **Context拦截器** - 自动生成TraceID，传播Context和Deadline
2. **日志拦截器** - 结构化日志记录请求/响应
3. **指标拦截器** - 收集延迟、吞吐量等性能指标
4. **重试拦截器** - 智能重试策略（仅客户端）
5. **限流拦截器** - QPS限制和突发控制
6. **熔断器拦截器** - 故障隔离和快速失败

## API设计

所有功能都通过 `corgirpc` 包的公共API使用，不直接依赖内部包：

```go
import "github.com/yourorg/corgirpc/pkg/corgirpc"

// 创建拦截器
contextInterceptor := corgirpc.NewServerContextInterceptor(config)
loggingInterceptor := corgirpc.NewServerLoggingInterceptor(config)
// ...
```