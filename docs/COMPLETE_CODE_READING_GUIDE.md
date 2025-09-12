# CorgiRPC 完整代码阅读指南

## 📖 概述

本指南帮助你按照正确的顺序理解CorgiRPC的所有新功能实现。我们按照依赖关系和学习难度，将10个核心功能模块分成7个学习阶段，总学习时间约6-8小时。

## 🗂️ 功能模块总览

1. **Context穿透与元数据** - 分布式追踪和上下文传播
2. **请求超时与重试** - 客户端容错机制
3. **拦截器链(中间件)** - 横切关注点处理
4. **可观测性系统** - 监控、日志、性能分析
5. **优雅关闭** - 服务生命周期管理
6. **多路复用与连接池** - 连接管理优化
7. **EWMA负载均衡** - 智能请求分发
8. **熔断与限流** - 系统保护机制
9. **可插拔序列化与压缩(SPI)** - 数据编码优化
10. **注册中心与健康检查** - 服务发现和治理

## 🎯 学习路线图

```
第一阶段 (基础设施层, 1.5小时)
├── Context穿透与元数据 ──┐
├── 拦截器链(中间件) ────┤
└── 可观测性系统 ────────┘
                      │
第二阶段 (客户端层, 1小时)    │
├── 请求超时与重试 ────────┤
└── 多路复用与连接池 ──────┤
                      │
第三阶段 (服务端层, 1小时)    ├── 综合应用
├── 优雅关闭 ────────────┤
                      │
第四阶段 (负载均衡, 45分钟)    │
└── EWMA负载均衡 ──────────┤
                      │
第五阶段 (系统保护, 1小时)     │
├── 熔断与限流 ──────────┤
                      │
第六阶段 (数据层, 45分钟)      │
└── 可插拔序列化与压缩 ─────┤
                      │
第七阶段 (服务治理, 1小时)     │
└── 注册中心与健康检查 ─────┘
```

---

## 🏗️ 第一阶段：基础设施层 (1.5小时)

### 1.1 Context穿透与元数据 (45分钟)

这是整个系统的基础，所有其他功能都会用到。

#### 核心文件阅读顺序
📁 **`pkg/corgirpc/metadata.go`** (15分钟)
```go
// 重点理解的数据结构
type Metadata struct {
    data map[string][]string  // 为什么用[]string?
    mu   sync.RWMutex        // 读写锁的性能考虑
}

// 关键方法阅读顺序
1. New() → Set() → Get()     // 基本操作
2. Add() → Del() → Keys()    // 高级操作  
3. Clone() → ToMap()         // 转换操作
4. MetadataBuilder           // 构建器模式
5. MetadataHelper            // 助手工具
```

📁 **`pkg/corgirpc/context.go`** (20分钟)
```go
// ID生成算法 (重点理解)
func GenerateTraceID() string    // 雪花算法简化版
func GenerateSpanID() string     // 层级关系生成
func GenerateRequestID() string  // 请求唯一标识

// Context集成 (核心机制)
func WithMetadata(ctx context.Context, md Metadata) context.Context
func MetadataFrom(ctx context.Context) (Metadata, bool)

// 追踪上下文 (分布式追踪)
type TraceContext struct {
    TraceID   string    // 全局追踪ID
    SpanID    string    // 当前操作ID
    ParentID  string    // 父操作ID
    // ...
}
```

📁 **`pkg/corgirpc/context_logger.go`** (10分钟)
```go
// 结构化日志实现
type ContextLogger struct {
    logger *log.Logger
}

// 重点理解日志格式化逻辑
func (cl *ContextLogger) formatMessage(...) string {
    // 如何从Context提取追踪信息
    // 日志前缀的构建规则
    // 性能优化的考虑
}
```

**关键理解点**:
- Context.Value()的类型安全使用
- 并发安全的设计模式
- ID生成的唯一性保证
- 内存复制vs引用的权衡

### 1.2 拦截器链(中间件) (30分钟)

拦截器是所有横切功能的载体，理解它是理解整个系统的关键。

📁 **`pkg/corgirpc/interceptor.go`** (30分钟)

**阅读顺序**:
```go
// 1. 配置系统 (第1-100行)
type ContextInterceptorConfig struct {
    ServiceName            string           // 服务标识
    EnableTracing         bool             // 追踪开关
    EnableSlowCallLogging bool             // 慢调用开关
    SlowCallThreshold     time.Duration    // 慢调用阈值
    DeadlineWarningRatio  float64         // 超时预警比例
}

// 2. 服务端拦截器 (第100-300行) - 重点！
func (ci *ContextInterceptor) ServerInterceptor(...) {
    // Step 1: 元数据处理 (120-150行)
    // Step 2: 追踪信息生成 (150-180行)  
    // Step 3: Deadline检查 (180-220行)
    // Step 4: 业务逻辑执行 (220-250行)
    // Step 5: 响应处理 (250-280行)
}

// 3. 客户端拦截器 (第300-450行)
func (ci *ContextInterceptor) ClientInterceptor(...) {
    // 子Span创建逻辑
    // 出站元数据封装
    // 调用链追踪
}

// 4. HTTP网关集成 (第450-600行)
func InjectMetadataFromHeaders(...)     // HTTP → Metadata
func ExtractMetadataToHeaders(...)      // Metadata → HTTP
```

**深入理解的关键点**:
- 拦截器的执行顺序和异常处理
- Deadline传播和提前中断机制
- HTTP头部到Metadata的映射规则
- 敏感信息过滤的安全考虑

### 1.3 可观测性系统 (15分钟)

📁 **`internal/observability/`** 目录结构
```
observability/
├── config.go          # 配置定义
├── manager.go          # 统一管理器
├── metrics.go          # Prometheus指标
├── slowlog.go          # 慢调用日志
└── pprof.go           # 性能分析
```

**阅读重点**:
```go
// 配置统一管理
type Config struct {
    Enabled bool
    Metrics *MetricsConfig    // Prometheus配置
    SlowLog *SlowLogConfig    // 慢调用配置
    Pprof   *PprofConfig      // pprof配置
}

// 指标收集器
type MetricsCollector struct {
    requestsTotal     prometheus.CounterVec      // 请求总数
    requestDuration   prometheus.HistogramVec    // 请求耗时
    errorsTotal       prometheus.CounterVec      // 错误总数
    connectionsActive prometheus.Gauge           // 活跃连接
}
```

---

## 🔧 第二阶段：客户端层 (1小时)

### 2.1 请求超时与重试 (30分钟)

📁 **`pkg/corgirpc/options.go`** (15分钟)
```go
// 客户端专用配置
type ClientOptions struct {
    *Options                    // 基础配置继承
    
    // 重试相关配置
    RetryCount      int           // 最大重试次数
    RetryInterval   time.Duration // 重试间隔
    EnableRetry     bool          // 重试开关
    ForceRetry      bool          // 强制重试
    RetryToken      string        // 重试令牌
    
    // 超时配置
    ConnectTimeout  time.Duration // 连接超时
    ConnectionTimeout time.Duration // 连接超时
    ReadTimeout     time.Duration // 读超时
    WriteTimeout    time.Duration // 写超时
}
```

📁 **`pkg/corgirpc/client.go`** (15分钟)
```go
// 关键函数理解
func dialTimeout(...) (client *Client, err error) {
    // 超时控制的实现
    // 连接建立的重试逻辑
}

func (client *Client) Call(ctx context.Context, ...) error {
    // Context超时传播
    // 重试决策逻辑
    // 错误分类处理
}
```

**理解要点**:
- 超时在不同层级的传播机制
- 重试的指数退避算法
- 幂等性检查和重试安全性

### 2.2 多路复用与连接池 (30分钟)

📁 **`pkg/corgirpc/client.go`** (连接管理部分)
```go
type Client struct {
    cc       Codec              // 编解码器
    conn     net.Conn           // 底层连接
    mutex    sync.Mutex         // 并发保护
    seq      uint64             // 请求序号
    pending  map[uint64]*Call   // 待处理请求
    
    // 连接池相关
    poolSize     int             // 池大小
    connections  []*Connection   // 连接池
}

// 连接复用逻辑
func (client *Client) send(call *Call) {
    // 多路复用的请求分发
    // 序号生成和冲突避免
}
```

📁 **连接池实现** (查看相关工具函数)
```go
type ConnectionPool struct {
    mu          sync.RWMutex
    connections []*PooledConnection
    maxSize     int
    idleTimeout time.Duration
}

// 关键方法
func (p *ConnectionPool) Get() (*PooledConnection, error)  // 获取连接
func (p *ConnectionPool) Put(*PooledConnection)            // 归还连接
func (p *ConnectionPool) cleanup()                         // 清理过期连接
```

**理解要点**:
- 连接复用的并发安全
- 请求序号的唯一性保证
- 连接池的生命周期管理

---

## 🏃 第三阶段：服务端层 (1小时)

### 3.1 优雅关闭 (60分钟)

这是一个复杂的功能，涉及信号处理、并发控制、资源清理。

📁 **`internal/server/graceful.go`** (30分钟)
```go
// 配置结构
type GracefulShutdownConfig struct {
    ShutdownTimeout         time.Duration  // 关闭超时
    VerboseLogging          bool           // 详细日志
    PrintMetricsSnapshot    bool           // 打印指标
    MetricsSnapshotInterval time.Duration  // 指标间隔
}

// 核心管理器
type GracefulShutdownManager struct {
    server     *Server              // 服务器引用
    config     *GracefulShutdownConfig
    listener   net.Listener         // 监听器
    shutdown   chan os.Signal       // 关闭信号
    done       chan bool            // 完成信号
    
    // 请求追踪
    inflightRequests int64           // 进行中请求数
    requestWG        sync.WaitGroup  // 请求等待组
}
```

📁 **关键方法理解**:
```go
// 1. 信号处理 (重点理解)
func (gsm *GracefulShutdownManager) setupSignalHandlers() {
    // 注册信号处理器
    // 优雅关闭流程启动
}

// 2. 请求追踪 (并发控制)
func (gsm *GracefulShutdownManager) trackRequest() {
    atomic.AddInt64(&gsm.inflightRequests, 1)
    gsm.requestWG.Add(1)
}

func (gsm *GracefulShutdownManager) untrackRequest() {
    atomic.AddInt64(&gsm.inflightRequests, -1)
    gsm.requestWG.Done()
}

// 3. 关闭流程 (状态机)
func (gsm *GracefulShutdownManager) shutdown() {
    // Step 1: 停止接受新请求
    // Step 2: 等待现有请求完成
    // Step 3: 强制关闭 (超时)
    // Step 4: 资源清理
}
```

📁 **`pkg/corgirpc/server.go`** (30分钟)
```go
// 服务器集成优雅关闭
type Server struct {
    serviceMap map[string]*service
    
    // 优雅关闭相关
    gracefulManager *server.GracefulShutdownManager
    shuttingDown    int32  // 原子状态标记
}

// 服务器生命周期管理
func (server *Server) Accept(lis net.Listener) {
    // 在请求处理中集成追踪
    go func() {
        server.gracefulManager.trackRequest()
        defer server.gracefulManager.untrackRequest()
        // 处理请求...
    }()
}
```

**深入理解要点**:
- 信号处理的跨平台兼容性
- 原子操作vs锁的性能考虑  
- 超时强制关闭的实现策略
- 资源清理的完整性保证

---

## ⚖️ 第四阶段：EWMA负载均衡 (45分钟)

### 4.1 负载均衡算法 (45分钟)

📁 **`internal/loadbalancer/`** 目录结构
```
loadbalancer/
├── types.go           # 接口定义
├── round_robin.go     # 轮询算法
├── weighted.go        # 加权轮询
├── ewma.go           # EWMA算法 (重点)
└── selector.go        # 选择器
```

📁 **`internal/loadbalancer/ewma.go`** (25分钟)
```go
// EWMA负载均衡器
type EWMALoadBalancer struct {
    servers []ServerInfo
    weights []float64    // EWMA权重
    mutex   sync.RWMutex
    
    // EWMA参数
    alpha   float64      // 平滑因子
    beta    float64      // 响应时间因子
}

// 核心算法 (重点理解)
func (e *EWMALoadBalancer) updateWeight(serverIndex int, responseTime time.Duration, success bool) {
    // EWMA公式: 新权重 = α * 旧权重 + (1-α) * 当前性能
    // 性能指标 = f(响应时间, 成功率)
    
    oldWeight := e.weights[serverIndex]
    
    // 计算性能分数
    performanceScore := e.calculatePerformance(responseTime, success)
    
    // EWMA更新
    newWeight := e.alpha*oldWeight + (1-e.alpha)*performanceScore
    e.weights[serverIndex] = newWeight
}

// 服务器选择 (加权随机)
func (e *EWMALoadBalancer) Select() (ServerInfo, error) {
    // 基于权重的概率选择
    totalWeight := sum(e.weights)
    random := rand.Float64() * totalWeight
    
    // 轮盘赌算法
    cumulative := 0.0
    for i, weight := range e.weights {
        cumulative += weight
        if random <= cumulative {
            return e.servers[i], nil
        }
    }
}
```

📁 **`pkg/corgirpc/xclient.go`** (20分钟)
```go
// 客户端集成负载均衡
type XClient struct {
    d            Discovery        // 服务发现
    mode         SelectMode       // 选择模式
    loadBalancer LoadBalancer     // 负载均衡器
    clients      map[string]*Client // 客户端池
}

// 智能调用
func (xc *XClient) Call(ctx context.Context, ...) error {
    // 1. 获取可用服务器列表
    servers, err := xc.d.GetAll()
    
    // 2. 负载均衡选择
    server, err := xc.loadBalancer.Select()
    
    // 3. 执行调用并更新权重
    start := time.Now()
    err = client.Call(ctx, serviceMethod, args, reply)
    duration := time.Since(start)
    
    // 4. 反馈性能数据
    xc.loadBalancer.UpdateWeight(server, duration, err == nil)
}
```

**关键理解点**:
- EWMA算法的数学原理
- 响应时间和成功率的综合评估
- 权重更新的时机和频率
- 冷启动问题的处理

---

## 🛡️ 第五阶段：熔断与限流 (1小时)

### 5.1 熔断器实现 (30分钟)

📁 **`internal/breaker/breaker.go`**
```go
// 熔断器状态
type State int
const (
    StateClosed State = iota    // 关闭 (正常)
    StateOpen                   // 开启 (熔断)
    StateHalfOpen              // 半开 (试探)
)

// 熔断器结构
type CircuitBreaker struct {
    name      string
    config    *BreakerConfig
    state     State
    mutex     sync.RWMutex
    
    // 统计窗口
    window    *SlidingWindow
    
    // 状态转换时间
    lastStateChange time.Time
}

// 状态转换逻辑 (重点)
func (cb *CircuitBreaker) Allow() bool {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()
    
    switch cb.state {
    case StateClosed:
        return true
        
    case StateOpen:
        // 检查是否可以进入半开状态
        if time.Since(cb.lastStateChange) > cb.config.OpenTimeout {
            cb.setState(StateHalfOpen)
            return true
        }
        return false
        
    case StateHalfOpen:
        // 限制半开状态的请求数
        return cb.window.RequestCount() < cb.config.HalfOpenMaxRequests
    }
}

// 结果记录和状态更新
func (cb *CircuitBreaker) RecordResult(success bool, duration time.Duration) {
    cb.window.Add(success, duration)
    
    // 检查是否需要状态转换
    cb.checkStateTransition()
}
```

📁 **`internal/breaker/sliding_window.go`**
```go
// 滑动窗口实现
type SlidingWindow struct {
    buckets    []*MetricBucket
    bucketSize time.Duration    // 桶的时间跨度
    windowSize time.Duration    // 窗口总时间
    
    mutex      sync.RWMutex
    lastUpdate time.Time
}

// 指标桶
type MetricBucket struct {
    timestamp    time.Time
    requestCount int64
    errorCount   int64
    totalTime    time.Duration
}
```

### 5.2 限流器实现 (30分钟)

📁 **`internal/ratelimit/`** 目录结构
```
ratelimit/
├── token_bucket.go    # 令牌桶算法
├── leaky_bucket.go    # 漏桶算法
└── sliding_window.go  # 滑动窗口限流
```

📁 **`internal/ratelimit/token_bucket.go`**
```go
// 令牌桶限流器
type TokenBucket struct {
    capacity    int64         // 桶容量
    tokens      int64         // 当前令牌数
    fillRate    float64       // 填充速率 (令牌/秒)
    lastRefill  time.Time     // 上次填充时间
    mutex       sync.Mutex
}

// 获取令牌
func (tb *TokenBucket) Allow() bool {
    tb.mutex.Lock()
    defer tb.mutex.Unlock()
    
    // 计算应该添加的令牌数
    now := time.Now()
    elapsed := now.Sub(tb.lastRefill).Seconds()
    tokensToAdd := int64(elapsed * tb.fillRate)
    
    // 填充令牌 (不超过容量)
    tb.tokens = min(tb.capacity, tb.tokens+tokensToAdd)
    tb.lastRefill = now
    
    // 尝试消费令牌
    if tb.tokens > 0 {
        tb.tokens--
        return true
    }
    
    return false
}
```

**集成到拦截器**:
```go
// 在服务端拦截器中集成
func (ci *ContextInterceptor) ServerInterceptor(...) {
    // 1. 限流检查
    if !ci.rateLimiter.Allow() {
        return nil, errors.New("rate limit exceeded")
    }
    
    // 2. 熔断检查
    if !ci.circuitBreaker.Allow() {
        return nil, errors.New("circuit breaker open")
    }
    
    // 3. 执行业务逻辑
    start := time.Now()
    result, err := handler(ctx)
    duration := time.Since(start)
    
    // 4. 记录结果
    ci.circuitBreaker.RecordResult(err == nil, duration)
    
    return result, err
}
```

---

## 📦 第六阶段：可插拔序列化与压缩(SPI) (45分钟)

### 6.1 SPI架构设计 (20分钟)

📁 **`internal/serialization/registry.go`**
```go
// 序列化器接口
type Serializer interface {
    Marshal(v interface{}) ([]byte, error)
    Unmarshal(data []byte, v interface{}) error
    Name() string
}

// 序列化器注册表
type Registry struct {
    serializers map[string]Serializer
    mutex       sync.RWMutex
}

// 插件注册机制
func (r *Registry) Register(serializer Serializer) {
    r.mutex.Lock()
    defer r.mutex.Unlock()
    r.serializers[serializer.Name()] = serializer
}

func (r *Registry) Get(name string) (Serializer, bool) {
    r.mutex.RLock()
    defer r.mutex.RUnlock()
    serializer, exists := r.serializers[name]
    return serializer, exists
}
```

### 6.2 具体实现 (25分钟)

📁 **`internal/serialization/json.go`**
```go
// JSON序列化器
type JSONSerializer struct{}

func (j *JSONSerializer) Marshal(v interface{}) ([]byte, error) {
    return json.Marshal(v)
}

func (j *JSONSerializer) Unmarshal(data []byte, v interface{}) error {
    return json.Unmarshal(data, v)
}

func (j *JSONSerializer) Name() string {
    return "json"
}
```

📁 **`internal/compression/gzip.go`**
```go
// Gzip压缩器
type GzipCompressor struct {
    level int  // 压缩级别
}

func (g *GzipCompressor) Compress(data []byte) ([]byte, error) {
    var buf bytes.Buffer
    writer, err := gzip.NewWriterLevel(&buf, g.level)
    if err != nil {
        return nil, err
    }
    
    _, err = writer.Write(data)
    writer.Close()
    return buf.Bytes(), err
}
```

**性能对比测试**:
```go
// 不同序列化器的性能测试
func BenchmarkSerializers(b *testing.B) {
    testData := createTestData()
    
    serializers := []Serializer{
        &JSONSerializer{},
        &GobSerializer{},
        &ProtobufSerializer{},
        &MsgpackSerializer{},
    }
    
    for _, s := range serializers {
        b.Run(s.Name(), func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                data, _ := s.Marshal(testData)
                s.Unmarshal(data, &testData)
            }
        })
    }
}
```

---

## 🏥 第七阶段：注册中心与健康检查 (1小时)

### 7.1 服务注册接口 (20分钟)

📁 **`internal/registry/registry.go`**
```go
// 服务注册接口
type Registry interface {
    Register(ctx context.Context, service *ServiceInfo) error
    Unregister(ctx context.Context, service *ServiceInfo) error
    Discover(ctx context.Context, serviceName string) ([]*ServiceInfo, error)
    Watch(ctx context.Context, serviceName string) (<-chan []*ServiceInfo, error)
}

// 服务信息
type ServiceInfo struct {
    Name     string            `json:"name"`
    Version  string            `json:"version"`
    Address  string            `json:"address"`
    Port     int               `json:"port"`
    Metadata map[string]string `json:"metadata"`
    
    // 健康检查
    HealthCheckURL string        `json:"health_check_url"`
    TTL           time.Duration  `json:"ttl"`
}
```

### 7.2 Etcd实现 (20分钟)

📁 **`internal/registry/etcd.go`**
```go
// Etcd注册中心实现
type EtcdRegistry struct {
    client    *clientv3.Client
    keyPrefix string
    ttl       int64
}

// 服务注册
func (e *EtcdRegistry) Register(ctx context.Context, service *ServiceInfo) error {
    key := e.buildServiceKey(service)
    value, err := json.Marshal(service)
    if err != nil {
        return err
    }
    
    // 创建租约
    lease, err := e.client.Grant(ctx, e.ttl)
    if err != nil {
        return err
    }
    
    // 注册服务
    _, err = e.client.Put(ctx, key, string(value), clientv3.WithLease(lease.ID))
    if err != nil {
        return err
    }
    
    // 续约
    ch, kaerr := e.client.KeepAlive(ctx, lease.ID)
    if kaerr != nil {
        return kaerr
    }
    
    // 处理续约响应
    go func() {
        for ka := range ch {
            // 处理续约响应
            _ = ka
        }
    }()
    
    return nil
}

// 服务发现
func (e *EtcdRegistry) Discover(ctx context.Context, serviceName string) ([]*ServiceInfo, error) {
    prefix := e.buildServicePrefix(serviceName)
    resp, err := e.client.Get(ctx, prefix, clientv3.WithPrefix())
    if err != nil {
        return nil, err
    }
    
    var services []*ServiceInfo
    for _, kv := range resp.Kvs {
        var service ServiceInfo
        if err := json.Unmarshal(kv.Value, &service); err != nil {
            continue
        }
        services = append(services, &service)
    }
    
    return services, nil
}
```

### 7.3 健康检查 (20分钟)

📁 **`internal/health/checker.go`**
```go
// 健康检查器
type HealthChecker struct {
    registry Registry
    services map[string]*ServiceInfo
    interval time.Duration
    timeout  time.Duration
    
    stopCh chan struct{}
    mutex  sync.RWMutex
}

// 开始健康检查
func (hc *HealthChecker) Start() {
    ticker := time.NewTicker(hc.interval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            hc.checkAllServices()
        case <-hc.stopCh:
            return
        }
    }
}

// 检查单个服务
func (hc *HealthChecker) checkService(service *ServiceInfo) bool {
    if service.HealthCheckURL == "" {
        return true  // 没有健康检查URL，认为健康
    }
    
    client := &http.Client{Timeout: hc.timeout}
    resp, err := client.Get(service.HealthCheckURL)
    if err != nil {
        return false
    }
    defer resp.Body.Close()
    
    return resp.StatusCode >= 200 && resp.StatusCode < 300
}
```

**集成到服务器**:
```go
// 服务器启动时自动注册
func (server *Server) ServeWithRegistry(lis net.Listener, registry Registry) error {
    // 1. 注册服务
    serviceInfo := &ServiceInfo{
        Name:    server.serviceName,
        Address: getLocalIP(),
        Port:    getPort(lis),
    }
    
    ctx := context.Background()
    if err := registry.Register(ctx, serviceInfo); err != nil {
        return err
    }
    
    // 2. 启动健康检查
    healthChecker := &HealthChecker{
        registry: registry,
        interval: 30 * time.Second,
    }
    go healthChecker.Start()
    
    // 3. 优雅关闭时注销服务
    defer func() {
        registry.Unregister(ctx, serviceInfo)
        healthChecker.Stop()
    }()
    
    // 4. 启动服务
    return server.Accept(lis)
}
```

---

## 🎯 综合应用理解

### 完整调用链路追踪

```go
// 一个完整的RPC调用会经过以下组件:

1. 客户端XClient
   ├── 服务发现 (Registry)
   ├── 负载均衡 (EWMA)
   ├── 连接池 (ConnectionPool)
   └── 客户端拦截器
       ├── Context传播
       ├── 超时设置
       ├── 重试逻辑
       └── 序列化/压缩

2. 网络传输
   ├── 多路复用
   └── 协议编码

3. 服务端Server
   └── 服务端拦截器
       ├── 限流检查 (RateLimiter)
       ├── 熔断检查 (CircuitBreaker)
       ├── Context注入
       ├── 追踪记录
       ├── 慢调用监控
       └── 反序列化/解压

4. 业务逻辑处理

5. 响应返回 (逆向经过上述组件)
```

### 性能优化要点

```go
// 各组件的性能考虑:
1. Metadata: 读写锁 + 内存复制策略
2. 连接池: 预创建 + 懒清理
3. 序列化: 插件化 + 基准测试
4. 负载均衡: EWMA算法 + 权重缓存
5. 熔断器: 原子操作 + 滑动窗口
6. 限流器: 令牌桶 + 时间轮
```

### 可扩展性设计

```go
// 扩展点识别:
1. SPI接口: Serializer, Compressor
2. 策略模式: LoadBalancer, Discovery
3. 拦截器链: ServerInterceptor, ClientInterceptor
4. 配置驱动: 所有Config结构体
5. 插件注册: Registry机制
```

## 📚 学习建议

### 阅读顺序总结
1. **先读接口定义** - 理解设计意图
2. **再看默认实现** - 学习标准做法  
3. **最后读测试用例** - 理解边界情况
4. **结合示例程序** - 掌握使用方法

### 实践验证
1. **运行单元测试** - 验证理解正确性
2. **修改配置参数** - 观察行为变化
3. **添加调试日志** - 跟踪执行路径
4. **编写性能测试** - 评估优化效果

### 深入研究
1. **并发安全分析** - 识别竞争条件
2. **内存使用优化** - 减少GC压力
3. **网络效率提升** - 批量操作优化
4. **故障恢复机制** - 提高系统韧性

通过这个7阶段的学习路径，你将全面掌握CorgiRPC的所有核心功能！每个阶段都可以独立学习，也可以结合实际项目需求有选择地深入研究。