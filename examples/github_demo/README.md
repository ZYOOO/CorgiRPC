# CorgiRPC GitHub 演示

这是一个完全独立的 CorgiRPC 演示，可以直接在 GitHub 上运行。

## 快速开始

1. 克隆仓库：
```bash
git clone https://github.com/ZYOOO/CorgiRPC.git
cd CorgiRPC/examples/github_demo
```

2. 启动服务器：
```bash
go run server/main.go
```

3. 在新终端运行客户端：
```bash
go run client/main.go
```

## 特性展示

此演示完整展示了 CorgiRPC 的所有核心功能：

### 🔧 统一拦截器系统
- **Context拦截器** - TraceID生成、Context传播
- **日志拦截器** - 结构化请求/响应日志
- **指标拦截器** - 延迟、吞吐量、错误率监控
- **重试拦截器** - 智能重试策略（客户端）
- **限流拦截器** - QPS控制和突发保护
- **熔断器拦截器** - 故障隔离和快速恢复

### 🚀 核心功能
- 服务注册与发现
- 负载均衡（随机选择、轮询等）
- 连接池和多路复用
- 压缩和序列化
- 优雅关闭
- 超时控制

### 📊 测试场景
- 基础RPC调用
- Context传播验证
- 重试机制测试
- 并发压力测试
- 长时间任务处理
- 错误处理验证

## API 设计

所有功能都通过公共API使用，无需直接导入内部包：

```go
import "github.com/ZYOOO/CorgiRPC/pkg/corgirpc"

// 创建统一拦截器
contextInterceptor := corgirpc.NewServerContextInterceptor(config)
loggingInterceptor := corgirpc.NewServerLoggingInterceptor(config)
retryInterceptor := corgirpc.NewClientRetryInterceptor(policy)
```

## 文件结构

```
examples/github_demo/
├── README.md          # 本说明文档
├── go.mod            # Go模块配置
├── server/
│   └── main.go       # 服务器实现
├── client/
│   └── main.go       # 客户端实现  
└── shared/
    └── types.go      # 共享数据结构
```

## 运行要求

- Go 1.21+
- 无外部依赖（除标准库）

## 许可证

MIT License - 详见项目根目录的 LICENSE 文件