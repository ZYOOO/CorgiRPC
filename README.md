# CorgiRPC

高性能、企业级的Go RPC框架，支持上下文透传、元数据管理、负载均衡、熔断器、限流等丰富特性。

## 特性

- **上下文透传**: 自动传递请求上下文和元数据
- **分布式追踪**: 自动生成TraceID、SpanID、RequestID
- **高性能连接池**: 智能连接复用和健康检查
- **负载均衡**: 支持多种负载均衡策略（轮询、随机、EWMA等）
- **熔断器**: 自动故障检测和恢复
- **限流**: 基于QPS的流量控制
- **监控**: 内置Prometheus指标和pprof分析
- **安全**: 支持TLS加密和双向认证
- **压缩**: 支持多种压缩算法
- **注册中心**: 支持内存和etcd服务发现

## 快速开始

### 安装

```bash
go get -u corgirpc
```

### 基本用法

#### 服务端

```go
package main

import (
    "corgirpc/pkg/corgirpc"
    "log"
)

// 定义服务结构体
type HelloService struct{}

// 定义RPC方法
func (h *HelloService) SayHello(ctx context.Context, name string, reply *string) error {
    // 从上下文中获取元数据
    md := corgirpc.MetadataFrom(ctx)
    traceID := md.Get("trace-id")
    
    *reply = fmt.Sprintf("Hello, %s! TraceID: %s", name, traceID)
    return nil
}

func main() {
    // 创建服务器
    server := corgirpc.NewServer()
    
    // 注册服务
    server.Register(&HelloService{})
    
    // 启动服务器
    log.Fatal(server.ListenAndServe(":8080"))
}
```

#### 客户端

```go
package main

import (
    "context"
    "corgirpc/pkg/corgirpc"
    "log"
)

func main() {
    // 连接服务器
    client, err := corgirpc.Dial("tcp", "localhost:8080")
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()
    
    // 创建带有元数据的上下文
    md := corgirpc.NewMetadata()
    md.Set("user-id", "12345")
    ctx := corgirpc.WithMetadata(context.Background(), md)
    
    // 调用RPC方法
    var reply string
    err = client.Call(ctx, "HelloService.SayHello", "World", &reply)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Println("Reply:", reply)
}
```

## 配置说明

### 默认配置值

CorgiRPC提供了丰富的配置选项，以下是各个组件的默认值：

```yaml
# 重试配置
retry:
  maxAttempts: 2        # 最大重试次数
  base: 20ms           # 基础重试间隔
  cap: 200ms           # 重试间隔上限
  jitter: 100ms        # 抖动时间

# 连接池配置
pool:
  maxConnsPerHost: 4       # 每个主机最大连接数
  idleTTL: 60s            # 空闲连接存活时间
  maxInFlightPerConn: 64   # 每连接最大并发请求
  healthCheck: 10s         # 健康检查间隔

# 监控配置
metrics:
  addr: :2112             # Prometheus指标地址

pprof:
  addr: :6060             # pprof分析地址

slowlog:
  threshold: 200ms        # 慢查询阈值

# 负载均衡配置
lb:
  strategy: ewma          # 负载均衡策略
  ewma:
    alpha: 0.7           # EWMA平滑因子

# 熔断器配置
breaker:
  errorRate: 0.5          # 错误率阈值
  minCalls: 20            # 最小调用次数
  coolDown: 5s            # 冷却时间
  halfOpenProbes: 3       # 半开状态探测次数

# 限流配置
ratelimit:
  qps: 1000               # 每秒查询数限制
  burst: 200              # 突发容量

# 并发控制
concurrency:
  limit: 0                # 并发限制（0表示关闭）

# 序列化配置
serializer: json          # 序列化格式: json|protobuf|msgpack
compressor: none          # 压缩算法: none|gzip|snappy
compress:
  threshold: 1024         # 压缩阈值（字节）

# 注册中心配置
registry: memory          # 注册中心类型: memory|etcd
etcd:
  endpoints:              # etcd集群地址
    - localhost:2379

# 传输配置
transport:
  heartbeat: 15s          # 心跳间隔
  
# TLS配置
tls:
  enabled: false          # 是否启用TLS

# 认证配置
auth:
  token: ""               # 认证令牌（可选）
```

### 代码配置示例

```go
// 使用默认配置
config := corgirpc.DefaultConfig()

// 或者自定义配置
config := corgirpc.NewConfig(
    corgirpc.WithRetryConfig(3, 50*time.Millisecond, 500*time.Millisecond, 100*time.Millisecond),
    corgirpc.WithPoolConfig(8, 128, 120*time.Second, 15*time.Second),
    corgirpc.WithLoadBalancerConfig("ewma", 0.8),
    corgirpc.WithCircuitBreakerConfig(0.6, 30, 10*time.Second, 5),
    corgirpc.WithRateLimitConfig(2000, 500),
    corgirpc.WithEtcdRegistry([]string{"localhost:2379"}, 5*time.Second, "", ""),
    corgirpc.WithTLSConfig(true, "/path/to/cert.pem", "/path/to/key.pem"),
    corgirpc.WithAuthToken("your-auth-token"),
)

// 创建服务器使用配置
server := corgirpc.NewServerWithConfig(config)
```

### 预定义配置模板

```go
// 开发环境配置
config := corgirpc.DevelopmentConfig()

// 生产环境配置
config := corgirpc.ProductionConfig()

// 高吞吐量配置
config := corgirpc.HighThroughputConfig()

// 低延迟配置
config := corgirpc.LowLatencyConfig()
```

## 核心功能

### 上下文透传与元数据

CorgiRPC提供了强大的上下文透传功能，自动在客户端和服务端之间传递元数据。

#### 基本用法

```go
// 创建元数据
md := corgirpc.NewMetadata()
md.Set("user-id", "12345")
md.Set("session-id", "abcdef")

// 将元数据附加到上下文
ctx := corgirpc.WithMetadata(context.Background(), md)

// 在服务端获取元数据
func (s *Service) Method(ctx context.Context, req *Request, resp *Response) error {
    md := corgirpc.MetadataFrom(ctx)
    userID := md.Get("user-id")
    
    // 自动生成的追踪信息
    traceID := md.Get("trace-id")
    spanID := md.Get("span-id")
    requestID := md.Get("request-id")
    
    return nil
}
```

#### 自动追踪

框架自动生成分布式追踪信息：

- **TraceID**: 全链路追踪标识
- **SpanID**: 当前服务调用标识  
- **RequestID**: 单次请求标识

```go
// 获取追踪信息
func handleRequest(ctx context.Context) {
    md := corgirpc.MetadataFrom(ctx)
    
    traceID := md.Get("trace-id")     // 全链路ID
    spanID := md.Get("span-id")       // 当前跨度ID
    requestID := md.Get("request-id") // 请求ID
    
    log.Printf("处理请求 - TraceID: %s, SpanID: %s, RequestID: %s", 
        traceID, spanID, requestID)
}
```

#### 超时传播

框架自动传播和管理超时：

```go
// 客户端设置超时
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// 超时会自动传播到下游服务，并预留5%的时间缓冲
err := client.Call(ctx, "Service.Method", req, resp)
```

### 元数据操作

```go
// 创建空元数据
md := corgirpc.NewMetadata()

// 从map创建
md := corgirpc.NewMetadataFromMap(map[string]string{
    "user-id": "12345",
    "role": "admin",
})

// 基本操作
md.Set("key", "value")      // 设置
value := md.Get("key")      // 获取
md.Add("tags", "tag1")      // 添加
md.Add("tags", "tag2")      // 添加多个值
md.Del("key")               // 删除

// 批量操作
md.SetMulti(map[string]string{
    "region": "us-east-1",
    "zone": "zone-a",
})

// 合并元数据
other := corgirpc.NewMetadata()
other.Set("new-key", "new-value")
merged := md.Merge(other)

// 克隆
clone := md.Clone()

// 转换
httpHeaders := md.ToHTTPHeaders()
```

### 拦截器

框架内置了强大的拦截器系统：

```go
// 服务端拦截器
server := corgirpc.NewServer(
    corgirpc.WithServerInterceptor(corgirpc.NewContextInterceptor()),
)

// 自定义拦截器
func authInterceptor(ctx context.Context, req interface{}, info *corgirpc.UnaryServerInfo, handler corgirpc.UnaryHandler) (interface{}, error) {
    md := corgirpc.MetadataFrom(ctx)
    token := md.Get("auth-token")
    
    if !isValidToken(token) {
        return nil, errors.New("unauthorized")
    }
    
    return handler(ctx, req)
}
```

## 高级特性

### 负载均衡

支持多种负载均衡策略：

```go
// 轮询
client := corgirpc.NewClient(
    corgirpc.WithLoadBalancer("round_robin"),
)

// 随机
client := corgirpc.NewClient(
    corgirpc.WithLoadBalancer("random"),
)

// 最少连接
client := corgirpc.NewClient(
    corgirpc.WithLoadBalancer("least_connections"),
)

// EWMA加权
client := corgirpc.NewClient(
    corgirpc.WithLoadBalancer("ewma"),
    corgirpc.WithEWMAAlpha(0.7),
)
```

### 熔断器

自动故障检测和恢复：

```go
config := corgirpc.WithCircuitBreakerConfig(
    0.5,                    // 50%错误率阈值
    20,                     // 最少20次调用
    5*time.Second,          // 5秒冷却时间
    3,                      // 半开状态3次探测
)
```

### 限流

基于令牌桶的限流：

```go
config := corgirpc.WithRateLimitConfig(
    1000,    // 每秒1000次请求
    200,     // 突发容量200
)
```

### TLS安全

支持多种TLS模式：

```go
// 基本TLS
config := corgirpc.WithTLSConfig(true, "cert.pem", "key.pem")

// 双向认证
config := corgirpc.WithMutualTLS("cert.pem", "key.pem", "ca.pem")

// 测试环境（跳过验证）
config := corgirpc.WithTLSInsecure()
```

### 服务注册与发现

#### 内存注册中心

```go
// 使用内存注册中心（默认）
server := corgirpc.NewServer(
    corgirpc.WithRegistry("memory"),
)
```

#### etcd注册中心

```go
// 使用etcd注册中心
config := corgirpc.WithEtcdRegistry(
    []string{"localhost:2379", "localhost:2380", "localhost:2381"},
    5*time.Second,  // 连接超时
    "",            // 用户名
    "",            // 密码
)
```

### 监控和观测

#### Prometheus指标

框架自动暴露Prometheus指标：

```bash
# 访问指标端点
curl http://localhost:2112/metrics
```

主要指标：
- `corgirpc_requests_total`: 请求总数
- `corgirpc_request_duration_seconds`: 请求耗时
- `corgirpc_errors_total`: 错误总数
- `corgirpc_active_connections`: 活跃连接数

#### pprof性能分析

```bash
# CPU性能分析
go tool pprof http://localhost:6060/debug/pprof/profile

# 内存分析
go tool pprof http://localhost:6060/debug/pprof/heap

# goroutine分析
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

#### 慢查询日志

框架自动记录超过阈值的慢查询：

```go
config := corgirpc.WithSlowlogThreshold(200*time.Millisecond)
```

## 最佳实践

### 1. 错误处理

```go
func (s *Service) Method(ctx context.Context, req *Request, resp *Response) error {
    // 检查上下文是否已取消
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }
    
    // 业务逻辑
    if err := s.doSomething(req); err != nil {
        return fmt.Errorf("业务处理失败: %w", err)
    }
    
    return nil
}
```

### 2. 超时管理

```go
// 客户端设置合理的超时
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

err := client.Call(ctx, "Service.Method", req, resp)
if err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        log.Println("请求超时")
    }
}
```

### 3. 元数据传递

```go
// 传递用户信息
md := corgirpc.NewMetadata()
md.Set("user-id", userID)
md.Set("request-id", requestID)
ctx := corgirpc.WithMetadata(ctx, md)

// 在下游服务中获取
func (s *Service) Method(ctx context.Context, req *Request, resp *Response) error {
    md := corgirpc.MetadataFrom(ctx)
    userID := md.Get("user-id")
    
    // 记录日志时包含追踪信息
    log.Printf("[%s] 用户 %s 执行操作", md.Get("trace-id"), userID)
    
    return nil
}
```

### 4. 配置管理

```go
// 根据环境使用不同配置
var config *corgirpc.Config

switch os.Getenv("ENV") {
case "development":
    config = corgirpc.DevelopmentConfig()
case "production":
    config = corgirpc.ProductionConfig()
default:
    config = corgirpc.DefaultConfig()
}

// 根据需要调整配置
if os.Getenv("ENABLE_TLS") == "true" {
    config = corgirpc.NewConfig(
        corgirpc.WithTLSConfig(true, "cert.pem", "key.pem"),
    )
}
```

## 性能调优

### 连接池优化

```go
config := corgirpc.WithPoolConfig(
    16,                 // 每主机最大连接数
    256,               // 每连接最大并发
    300*time.Second,   // 空闲超时
    30*time.Second,    // 健康检查间隔
)
```

### 序列化优化

```go
// 对于高性能场景，使用protobuf
config := corgirpc.WithSerializer("protobuf")

// 启用压缩（适合大消息）
config := corgirpc.WithCompression(true, 1024)
```

### 监控调优

```go
// 调整指标收集频率
config := corgirpc.WithMetricsInterval(30*time.Second)

// 调整慢查询阈值
config := corgirpc.WithSlowlogThreshold(100*time.Millisecond)
```

## 故障排查

### 常见问题

1. **连接超时**
   ```bash
   # 检查网络连通性
   telnet hostname port
   
   # 调整超时配置
   config.Pool.IdleConnTimeout = 120 * time.Second
   ```

2. **内存泄漏**
   ```bash
   # 使用pprof分析内存
   go tool pprof http://localhost:6060/debug/pprof/heap
   ```

3. **性能问题**
   ```bash
   # CPU性能分析
   go tool pprof http://localhost:6060/debug/pprof/profile
   
   # 查看慢查询日志
   grep "slow query" /var/log/corgirpc.log
   ```

### 调试技巧

```go
// 启用调试模式
config := corgirpc.WithDebug(true)

// 设置详细日志
config := corgirpc.WithLogLevel("debug")

// 使用追踪ID关联日志
func (s *Service) Method(ctx context.Context, req *Request, resp *Response) error {
    md := corgirpc.MetadataFrom(ctx)
    traceID := md.Get("trace-id")
    
    log.Printf("[%s] 开始处理请求: %+v", traceID, req)
    defer log.Printf("[%s] 请求处理完成", traceID)
    
    return nil
}
```

## 社区和支持

- **GitHub**: https://github.com/your-org/corgirpc
- **文档**: https://corgirpc.dev/docs
- **讨论区**: https://github.com/your-org/corgirpc/discussions
- **问题反馈**: https://github.com/your-org/corgirpc/issues

## 许可证

CorgiRPC 使用 MIT 许可证。详见 [LICENSE](LICENSE) 文件。

## 贡献指南

欢迎贡献代码！请查看 [CONTRIBUTING.md](CONTRIBUTING.md) 了解详细信息。

### 开发环境搭建

```bash
# 克隆代码
git clone https://github.com/your-org/corgirpc.git
cd corgirpc

# 安装依赖
go mod tidy

# 运行测试
go test ./...

# 运行基准测试
go test -bench=. ./...
```

### 提交代码

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request
