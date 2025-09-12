# CorgiRPC 配置项说明

## 配置概览

CorgiRPC 支持丰富的配置选项，涵盖重试、连接池、监控、负载均衡、熔断器、限流、序列化、注册中心、传输等各个方面。

## 1. 重试配置 (Retry)

```yaml
retry:
  maxAttempts: 2        # 最大重试次数，默认2次
  base: 20ms           # 基础重试间隔，默认20毫秒
  cap: 200ms           # 重试间隔上限，默认200毫秒  
  jitter: 100ms        # 抖动时间，默认100毫秒
```

### 配置说明

- **maxAttempts**: 总尝试次数（包括初始请求），建议2-5次
- **base**: 第一次重试的基础等待时间，支持指数退避
- **cap**: 重试间隔的最大值，避免无限增长
- **jitter**: 随机抖动，避免惊群效应

### 使用示例

```go
retryConfig := &RetryConfig{
    MaxAttempts: 3,
    BaseDelay:   time.Millisecond * 50,
    MaxDelay:    time.Millisecond * 500,
    Jitter:      time.Millisecond * 100,
}
```

## 2. 连接池配置 (Connection Pool)

```yaml
pool:
  maxConnsPerHost: 4      # 每个主机最大连接数，默认4
  idleTTL: 60s           # 空闲连接存活时间，默认60秒
  maxInFlightPerConn: 64  # 每连接最大并发请求，默认64
  healthCheck: 10s        # 健康检查间隔，默认10秒
```

### 配置说明

- **maxConnsPerHost**: 限制对单个服务器的连接数，防止连接过多
- **idleTTL**: 空闲连接的生存时间，超时自动关闭
- **maxInFlightPerConn**: 单连接最大并发请求数，控制连接负载
- **healthCheck**: 定期检查连接健康状态的间隔

### 使用示例

```go
poolConfig := &PoolConfig{
    MaxConnsPerHost:    8,
    IdleConnTimeout:    time.Minute * 2,
    MaxInFlightPerConn: 128,
    HealthCheckInterval: time.Second * 15,
}
```

## 3. 监控配置 (Metrics & Profiling)

```yaml
metrics:
  addr: ":2112"           # Prometheus指标暴露地址，默认:2112

pprof:
  addr: ":6060"           # pprof性能分析地址，默认:6060

slowlog:
  threshold: 200ms        # 慢查询阈值，默认200毫秒
```

### 配置说明

- **metrics.addr**: Prometheus指标采集端点
- **pprof.addr**: Go程序性能分析端点  
- **slowlog.threshold**: 超过此时间的请求记录慢日志

### 使用示例

```go
monitorConfig := &MonitorConfig{
    MetricsAddr:     ":9090",
    PprofAddr:       ":6061", 
    SlowlogThreshold: time.Millisecond * 100,
}
```

## 4. 负载均衡配置 (Load Balancer)

```yaml
lb:
  strategy: "ewma"        # 负载均衡策略，默认ewma
  ewma:
    alpha: 0.7            # EWMA平滑因子，默认0.7
```

### 支持的策略

- **round_robin**: 轮询
- **random**: 随机选择
- **weighted_round_robin**: 加权轮询
- **least_connections**: 最少连接
- **ewma**: 指数加权移动平均（推荐）

### 配置说明

- **strategy**: 选择负载均衡算法
- **ewma.alpha**: EWMA算法的平滑因子，越大越敏感

### 使用示例

```go
lbConfig := &LoadBalancerConfig{
    Strategy: "ewma",
    EWMAAlpha: 0.8,
}
```

## 5. 熔断器配置 (Circuit Breaker)

```yaml
breaker:
  errorRate: 0.5          # 错误率阈值，默认50%
  minCalls: 20            # 最小调用次数，默认20次
  coolDown: 5s            # 冷却时间，默认5秒
  halfOpenProbes: 3       # 半开状态探测次数，默认3次
```

### 配置说明

- **errorRate**: 错误率超过此值触发熔断
- **minCalls**: 统计窗口内最小调用数，避免少量请求误判
- **coolDown**: 熔断后恢复尝试的等待时间
- **halfOpenProbes**: 半开状态下的探测请求数量

### 使用示例

```go
breakerConfig := &CircuitBreakerConfig{
    ErrorThreshold:     0.6,
    MinRequestThreshold: 30,
    CooldownPeriod:     time.Second * 10,
    HalfOpenProbes:     5,
}
```

## 6. 限流配置 (Rate Limiting)

```yaml
ratelimit:
  qps: 1000              # 每秒查询数限制，默认1000
  burst: 200             # 突发容量，默认200

concurrency:
  limit: 0               # 并发限制，0表示关闭，默认关闭
```

### 配置说明

- **qps**: 令牌桶算法的QPS限制
- **burst**: 令牌桶的最大容量，允许短期突发
- **concurrency.limit**: 最大并发请求数，0表示不限制

### 使用示例

```go
rateLimitConfig := &RateLimitConfig{
    QPS:         2000,
    Burst:       500,
    ConcurrencyLimit: 100,
}
```

## 7. 序列化配置 (Serialization)

```yaml
serializer: "json"        # 序列化格式，默认json
compressor: "none"        # 压缩算法，默认不压缩
compress:
  threshold: 1024         # 压缩阈值，默认1024字节
```

### 支持的序列化格式

- **json**: JSON格式（默认）
- **protobuf**: Protocol Buffers
- **msgpack**: MessagePack

### 支持的压缩算法

- **none**: 不压缩（默认）
- **gzip**: GZIP压缩
- **snappy**: Snappy压缩

### 使用示例

```go
serializationConfig := &SerializationConfig{
    Serializer:         "protobuf",
    Compressor:         "gzip", 
    CompressionThreshold: 2048,
}
```

## 8. 注册中心配置 (Service Registry)

```yaml
registry: "memory"        # 注册中心类型，默认内存
etcd:
  endpoints:              # etcd集群地址
    - "localhost:2379"
    - "localhost:2380"
```

### 支持的注册中心

- **memory**: 内存注册中心（默认，适合开发测试）
- **etcd**: etcd注册中心（推荐生产使用）

### 使用示例

```go
registryConfig := &RegistryConfig{
    Type: "etcd",
    Etcd: &EtcdConfig{
        Endpoints: []string{
            "etcd1.example.com:2379",
            "etcd2.example.com:2379", 
            "etcd3.example.com:2379",
        },
        DialTimeout: time.Second * 5,
    },
}
```

## 9. 传输配置 (Transport)

```yaml
transport:
  heartbeat: 15s          # 心跳间隔，默认15秒

tls:
  enabled: false          # 是否启用TLS，默认关闭

auth:
  token: ""               # 认证令牌，可选
```

### 配置说明

- **heartbeat**: TCP连接心跳检测间隔
- **tls.enabled**: 是否启用TLS加密传输
- **auth.token**: API访问令牌

### 使用示例

```go
transportConfig := &TransportConfig{
    HeartbeatInterval: time.Second * 30,
    TLS: &TLSConfig{
        Enabled:  true,
        CertFile: "/path/to/cert.pem",
        KeyFile:  "/path/to/key.pem",
    },
    Auth: &AuthConfig{
        Token: "your-api-token",
    },
}
```

## 10. 完整配置示例

### 10.1 YAML配置文件

```yaml
# config.yaml
server:
  addr: ":8080"
  name: "user-service"

retry:
  maxAttempts: 3
  base: 50ms
  cap: 500ms
  jitter: 100ms

pool:
  maxConnsPerHost: 8
  idleTTL: 120s
  maxInFlightPerConn: 128
  healthCheck: 15s

metrics:
  addr: ":2112"
  
pprof:
  addr: ":6060"
  
slowlog:
  threshold: 100ms

lb:
  strategy: "ewma" 
  ewma:
    alpha: 0.8

breaker:
  errorRate: 0.6
  minCalls: 30
  coolDown: 10s
  halfOpenProbes: 5

ratelimit:
  qps: 2000
  burst: 500

concurrency:
  limit: 200

serializer: "protobuf"
compressor: "gzip"
compress:
  threshold: 2048

registry: "etcd"
etcd:
  endpoints:
    - "etcd1:2379"
    - "etcd2:2379" 
    - "etcd3:2379"

transport:
  heartbeat: 30s
  
tls:
  enabled: true
  certFile: "/etc/ssl/certs/server.crt"
  keyFile: "/etc/ssl/private/server.key"

auth:
  token: "${API_TOKEN}"
```

### 10.2 Go代码配置

```go
package main

import (
    "time"
    "corgirpc/pkg/corgirpc"
)

func main() {
    // 创建完整配置
    config := &corgirpc.Config{
        Server: &corgirpc.ServerConfig{
            Addr: ":8080",
            Name: "user-service",
        },
        
        Retry: &corgirpc.RetryConfig{
            MaxAttempts: 3,
            BaseDelay:   time.Millisecond * 50,
            MaxDelay:    time.Millisecond * 500,
            Jitter:      time.Millisecond * 100,
        },
        
        Pool: &corgirpc.PoolConfig{
            MaxConnsPerHost:    8,
            IdleConnTimeout:    time.Second * 120,
            MaxInFlightPerConn: 128,
            HealthCheckInterval: time.Second * 15,
        },
        
        Monitor: &corgirpc.MonitorConfig{
            MetricsAddr:     ":2112",
            PprofAddr:       ":6060",
            SlowlogThreshold: time.Millisecond * 100,
        },
        
        LoadBalancer: &corgirpc.LoadBalancerConfig{
            Strategy:  "ewma",
            EWMAAlpha: 0.8,
        },
        
        CircuitBreaker: &corgirpc.CircuitBreakerConfig{
            ErrorThreshold:     0.6,
            MinRequestThreshold: 30,
            CooldownPeriod:     time.Second * 10,
            HalfOpenProbes:     5,
        },
        
        RateLimit: &corgirpc.RateLimitConfig{
            QPS:              2000,
            Burst:            500,
            ConcurrencyLimit: 200,
        },
        
        Serialization: &corgirpc.SerializationConfig{
            Serializer:           "protobuf",
            Compressor:           "gzip",
            CompressionThreshold: 2048,
        },
        
        Registry: &corgirpc.RegistryConfig{
            Type: "etcd",
            Etcd: &corgirpc.EtcdConfig{
                Endpoints:   []string{"etcd1:2379", "etcd2:2379", "etcd3:2379"},
                DialTimeout: time.Second * 5,
            },
        },
        
        Transport: &corgirpc.TransportConfig{
            HeartbeatInterval: time.Second * 30,
            TLS: &corgirpc.TLSConfig{
                Enabled:  true,
                CertFile: "/etc/ssl/certs/server.crt", 
                KeyFile:  "/etc/ssl/private/server.key",
            },
            Auth: &corgirpc.AuthConfig{
                Token: getEnvOrDefault("API_TOKEN", ""),
            },
        },
    }
    
    // 创建服务器
    server := corgirpc.NewServer(config)
    
    // 启动服务
    if err := server.Start(); err != nil {
        panic(err)
    }
}

func getEnvOrDefault(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
```

## 11. 环境变量支持

支持通过环境变量覆盖配置：

```bash
# 服务配置
export CORGIRPC_SERVER_ADDR=":8080"
export CORGIRPC_SERVER_NAME="user-service"

# 重试配置
export CORGIRPC_RETRY_MAX_ATTEMPTS=3
export CORGIRPC_RETRY_BASE_DELAY=50ms
export CORGIRPC_RETRY_MAX_DELAY=500ms

# 连接池配置  
export CORGIRPC_POOL_MAX_CONNS_PER_HOST=8
export CORGIRPC_POOL_IDLE_TTL=120s
export CORGIRPC_POOL_MAX_INFLIGHT_PER_CONN=128

# 监控配置
export CORGIRPC_METRICS_ADDR=":2112"
export CORGIRPC_PPROF_ADDR=":6060"
export CORGIRPC_SLOWLOG_THRESHOLD=100ms

# 负载均衡配置
export CORGIRPC_LB_STRATEGY="ewma"
export CORGIRPC_LB_EWMA_ALPHA=0.8

# 熔断器配置
export CORGIRPC_BREAKER_ERROR_RATE=0.6
export CORGIRPC_BREAKER_MIN_CALLS=30
export CORGIRPC_BREAKER_COOLDOWN=10s

# 限流配置
export CORGIRPC_RATELIMIT_QPS=2000
export CORGIRPC_RATELIMIT_BURST=500
export CORGIRPC_CONCURRENCY_LIMIT=200

# 序列化配置
export CORGIRPC_SERIALIZER="protobuf"
export CORGIRPC_COMPRESSOR="gzip"
export CORGIRPC_COMPRESS_THRESHOLD=2048

# 注册中心配置
export CORGIRPC_REGISTRY="etcd"
export CORGIRPC_ETCD_ENDPOINTS="etcd1:2379,etcd2:2379,etcd3:2379"

# 传输配置
export CORGIRPC_TRANSPORT_HEARTBEAT=30s
export CORGIRPC_TLS_ENABLED=true
export CORGIRPC_TLS_CERT_FILE="/etc/ssl/certs/server.crt"
export CORGIRPC_TLS_KEY_FILE="/etc/ssl/private/server.key"

# 认证配置
export CORGIRPC_AUTH_TOKEN="your-api-token"
```

## 12. 配置验证

```go
func validateConfig(config *corgirpc.Config) error {
    // 服务器配置验证
    if config.Server.Addr == "" {
        return fmt.Errorf("server address cannot be empty")
    }
    
    // 重试配置验证
    if config.Retry.MaxAttempts < 1 || config.Retry.MaxAttempts > 10 {
        return fmt.Errorf("retry max attempts should be between 1 and 10")
    }
    
    // 连接池配置验证
    if config.Pool.MaxConnsPerHost < 1 {
        return fmt.Errorf("max connections per host should be at least 1")
    }
    
    // 熔断器配置验证
    if config.CircuitBreaker.ErrorThreshold <= 0 || config.CircuitBreaker.ErrorThreshold >= 1 {
        return fmt.Errorf("circuit breaker error threshold should be between 0 and 1")
    }
    
    // 限流配置验证
    if config.RateLimit.QPS <= 0 {
        return fmt.Errorf("rate limit QPS should be greater than 0")
    }
    
    return nil
}
```

## 13. 性能调优建议

### 13.1 高并发场景

```yaml
pool:
  maxConnsPerHost: 16     # 增加连接数
  maxInFlightPerConn: 256 # 增加每连接并发

ratelimit:
  qps: 5000              # 提高QPS限制
  burst: 1000            # 增加突发容量

concurrency:
  limit: 500             # 设置合理并发限制
```

### 13.2 低延迟场景

```yaml
retry:
  maxAttempts: 2         # 减少重试次数
  base: 10ms            # 减少重试间隔

pool:
  healthCheck: 5s       # 频繁健康检查

lb:
  strategy: "least_connections"  # 使用最少连接算法
```

### 13.3 高可用场景

```yaml
retry:
  maxAttempts: 5        # 增加重试次数
  cap: 1s              # 允许更长重试间隔

breaker:
  errorRate: 0.3       # 更敏感的熔断
  coolDown: 30s        # 更长的冷却时间

registry: "etcd"       # 使用可靠的注册中心
```

## 总结

CorgiRPC提供了全面的配置系统，支持：

- 🔄 **重试机制**: 指数退避、抖动避免惊群
- 🔗 **连接管理**: 连接池、健康检查、生命周期管理  
- 📊 **可观测性**: 指标监控、性能分析、慢日志
- ⚖️ **负载均衡**: 多种策略、智能选择
- 🛡️ **容错机制**: 熔断器、限流、并发控制
- 🔧 **序列化**: 多格式支持、压缩优化
- 🌐 **服务发现**: 多种注册中心支持
- 🔐 **安全传输**: TLS加密、认证授权

通过合理配置这些选项，可以构建高性能、高可用的分布式RPC系统。建议根据实际场景选择合适的配置值，并在生产环境中进行充分测试。