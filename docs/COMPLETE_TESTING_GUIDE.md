# CorgiRPC 完整功能测试指南

## 📋 概述
本文档涵盖CorgiRPC项目所有新添加功能的测试方法，包括10个核心功能模块的单元测试和集成测试。

## 🧪 功能模块测试清单

### 1. 请求超时与重试 ⏱️

#### 单元测试
```bash
# 客户端重试配置测试
go test ./pkg/corgirpc -run TestClientOptions_RetryConfiguration -v
go test ./pkg/corgirpc -run TestClientOptions_Validation -v
go test ./pkg/corgirpc -run TestClientOptions_Clone -v

# 超时处理测试
go test ./pkg/corgirpc -run TestClient_dialTimeout -v
go test ./pkg/corgirpc -run TestContextUtils -v
```

#### 集成测试
```bash
# 编译重试示例
go build ./internal/examples/retry_client

# 测试重试功能
cd internal/examples/retry_client
go run main.go  # 会模拟连接失败和重试
```

#### 验证要点
- [ ] 重试次数配置生效
- [ ] 重试间隔符合预期
- [ ] 超时后正确中断
- [ ] 指数退避算法工作

### 2. 多路复用与连接池 🔗

#### 单元测试
```bash
# 连接池配置测试
go test ./pkg/corgirpc -run TestClientOptions.*Pool -v

# 连接管理测试
go test ./pkg/corgirpc -run TestClient_Call -v
```

#### 压力测试
```bash
# 创建并发连接测试
go test ./pkg/corgirpc -run TestConcurrent -v -count=10
```

#### 验证要点
- [ ] 连接池大小限制
- [ ] 连接复用机制
- [ ] 空闲连接清理
- [ ] 连接故障恢复

### 3. 可观测性系统 📊

#### Prometheus指标测试
```bash
# 指标收集测试
go test ./internal/observability -run TestMetrics -v
go test ./internal/observability -run TestPrometheus -v
```

#### 慢调用日志测试
```bash
# 慢调用检测
go test ./internal/observability -run TestSlowLog -v
go test ./pkg/corgirpc -run TestContextInterceptor.*SlowCall -v
```

#### pprof性能分析测试
```bash
# 启用pprof的服务器测试
go build ./internal/examples/observability
cd internal/examples/observability
go run main.go  # 访问 http://localhost:6060/debug/pprof/
```

#### 验证要点
- [ ] Prometheus指标正确暴露
- [ ] 慢调用阈值配置生效
- [ ] pprof端点可访问
- [ ] 指标数据准确性

### 4. 拦截器链(中间件) 🔄

#### 单元测试
```bash
# 拦截器配置测试
go test ./pkg/corgirpc -run TestContextInterceptor -v

# 拦截器链测试
go test ./pkg/corgirpc -run TestInterceptorChain -v
go test ./pkg/corgirpc -run TestServerInterceptor -v
go test ./pkg/corgirpc -run TestClientInterceptor -v
```

#### 集成测试
```bash
# 拦截器示例
go build ./internal/examples/interceptor
cd internal/examples/interceptor
go run main.go
```

#### 验证要点
- [ ] 拦截器执行顺序正确
- [ ] 请求和响应都被拦截
- [ ] 错误处理正确传播
- [ ] 性能开销可接受

### 5. 优雅关闭 🛑

#### 功能测试
```bash
# 优雅关闭配置测试
go test ./internal/server -run TestGracefulShutdown -v
```

#### 集成测试
```bash
# 终端1：启动优雅关闭服务器
cd internal/examples/graceful_shutdown
go run main.go

# 终端2：启动客户端发送持续请求  
cd internal/examples/graceful_client
go run main.go

# 终端1：发送 Ctrl+C 信号测试优雅关闭
# 观察：
# - 新请求被拒绝
# - 现有请求完成处理
# - 资源正确清理
```

#### 验证要点
- [ ] 接收到信号后停止接受新请求
- [ ] 等待现有请求完成
- [ ] 超时强制关闭机制
- [ ] 资源清理完整

### 6. EWMA负载均衡 ⚖️

#### 单元测试
```bash
# 负载均衡算法测试
go test ./internal/loadbalancer -run TestEWMA -v
go test ./internal/loadbalancer -run TestRoundRobin -v
go test ./internal/loadbalancer -run TestWeighted -v
```

#### 集成测试
```bash
# 负载均衡示例
go build ./internal/examples/load_balancer
cd internal/examples/load_balancer
go run main.go
```

#### 验证要点
- [ ] EWMA算法正确计算权重
- [ ] 请求分发均匀
- [ ] 故障节点自动摘除
- [ ] 节点恢复自动加入

### 7. 熔断与限流 🚨

#### 熔断器测试
```bash
# 熔断器功能测试
go test ./internal/breaker -run TestBreaker -v
go test ./internal/breaker -run TestBreakerStateTransition -v
go test ./internal/breaker -run TestSlidingWindow -v
```

#### 限流器测试
```bash
# 限流功能测试
go test ./internal/ratelimit -run TestRateLimit -v
go test ./internal/ratelimit -run TestTokenBucket -v
```

#### 验证要点
- [ ] 熔断器状态转换正确
- [ ] 错误率阈值生效
- [ ] 限流速率控制准确
- [ ] 恢复机制正常

### 8. 可插拔序列化与压缩(SPI) 🔧

#### 序列化测试
```bash
# 序列化器测试
go test ./internal/serialization -run TestJSON -v
go test ./internal/serialization -run TestProtobuf -v
go test ./internal/serialization -run TestMsgpack -v
go test ./internal/serialization -run TestGob -v
```

#### 压缩测试
```bash
# 压缩器测试
go test ./internal/compression -run TestGzip -v
go test ./internal/compression -run TestSnappy -v
```

#### SPI机制测试
```bash
# 插件注册测试
go test ./pkg/corgirpc -run TestSerializerRegistry -v
go test ./pkg/corgirpc -run TestCompressorRegistry -v
```

#### 验证要点
- [ ] 多种序列化格式支持
- [ ] 压缩阈值配置生效
- [ ] 插件动态注册
- [ ] 性能对比测试

### 9. 注册中心与健康检查 🏥

#### 注册中心测试
```bash
# 服务注册测试
go test ./internal/registry -run TestRegistry -v
go test ./internal/registry -run TestEtcdRegistry -v
go test ./internal/registry -run TestConsulRegistry -v
```

#### 健康检查测试
```bash
# 健康检查功能
go test ./internal/health -run TestHealthCheck -v
go test ./internal/health -run TestHealthMonitor -v
```

#### 服务发现测试
```bash
# 服务发现
go test ./pkg/corgirpc -run TestDiscovery -v
go test ./pkg/corgirpc -run TestMultiServerDiscovery -v
```

#### 验证要点
- [ ] 服务自动注册
- [ ] 健康检查正常
- [ ] 故障服务自动摘除
- [ ] 服务发现实时更新

### 10. Context穿透与元数据 🌐

#### Context测试
```bash
# Context传播测试
go test ./pkg/corgirpc -run TestContext -v
go test ./pkg/corgirpc -run TestWithMetadata -v
go test ./pkg/corgirpc -run TestNewSpanFromContext -v
```

#### 元数据测试
```bash
# Metadata功能测试
go test ./pkg/corgirpc -run TestMetadata -v
go test ./pkg/corgirpc -run TestMetadataBuilder -v
go test ./pkg/corgirpc -run TestMetadataHelper -v
```

#### HTTP头部映射测试
```bash
# HTTP网关集成
go test ./pkg/corgirpc -run TestInjectMetadataFromHeaders -v
go test ./pkg/corgirpc -run TestExtractMetadataToHeaders -v
```

#### 验证要点
- [ ] Context信息跨服务传播
- [ ] 追踪ID全链路唯一
- [ ] 元数据自动注入提取
- [ ] HTTP头部正确映射

## 🔍 端到端集成测试

### 完整链路测试脚本
```bash
#!/bin/bash
echo "=== CorgiRPC 完整功能测试 ==="

# 1. 启动注册中心 (如果需要)
echo "启动注册中心..."
# start etcd or consul

# 2. 启动带全功能的服务器
echo "启动服务器..."
cd internal/examples/complete_server
go run main.go &
SERVER_PID=$!

# 3. 等待服务启动
sleep 3

# 4. 运行客户端测试
echo "运行客户端测试..."
cd ../complete_client
go run main.go

# 5. 清理
echo "清理进程..."
kill $SERVER_PID

echo "测试完成！"
```

### 压力测试脚本
```bash
#!/bin/bash
echo "=== 压力测试 ==="

# 并发客户端数量
CLIENTS=50
# 每客户端请求数
REQUESTS=1000

for i in $(seq 1 $CLIENTS); do
    go run stress_client.go -requests=$REQUESTS &
done

wait
echo "压力测试完成！"
```

## 📊 性能基准测试

### 运行基准测试
```bash
# 所有性能测试
go test -bench=. -run=^$ ./...

# 特定模块性能测试
go test -bench=BenchmarkMetadata ./pkg/corgirpc
go test -bench=BenchmarkSerialization ./internal/serialization
go test -bench=BenchmarkCompression ./internal/compression
go test -bench=BenchmarkLoadBalancer ./internal/loadbalancer
```

### 性能指标预期
| 功能模块 | 操作 | 预期性能 |
|---------|------|---------|
| Metadata | Get/Set | <100ns/op |
| 序列化 | JSON | ~1-5μs/op |
| 压缩 | Gzip | ~10-50μs/op |
| 负载均衡 | 选择节点 | <1μs/op |
| 熔断器 | 状态检查 | <100ns/op |

## 🚨 故障注入测试

### 网络故障模拟
```bash
# 模拟网络延迟
tc qdisc add dev lo root netem delay 100ms

# 模拟包丢失
tc qdisc add dev lo root netem loss 10%

# 模拟网络中断
iptables -A INPUT -p tcp --dport 8080 -j DROP
```

### 服务故障模拟
```bash
# 模拟服务过载
stress --cpu 4 --vm 2 --vm-bytes 1G --timeout 60s

# 模拟内存不足
stress --vm 1 --vm-bytes 2G --timeout 30s

# 模拟磁盘IO过高
stress --io 4 --timeout 30s
```

## 📈 监控指标验证

### Prometheus指标检查
访问 `http://localhost:9090/metrics` 验证以下指标：

```
# 请求总数
corgirpc_requests_total

# 请求延迟
corgirpc_request_duration_seconds

# 错误率
corgirpc_errors_total

# 活跃连接数
corgirpc_connections_active

# 熔断器状态
corgirpc_circuit_breaker_state
```

### 日志格式检查
确认日志包含以下信息：
```
2024/XX/XX XX:XX:XX [INFO] [trace_id=xxx span_id=xxx request_id=xxx] RPC调用开始: method=XXX
2024/XX/XX XX:XX:XX [WARN] [trace_id=xxx span_id=xxx request_id=xxx] 慢调用检测: method=XXX duration=XXX
```

## ✅ 测试完成验收标准

### 功能验收
- [ ] 所有单元测试通过率 ≥ 95%
- [ ] 所有集成测试场景验证通过
- [ ] 性能测试满足基准要求
- [ ] 故障注入测试恢复正常

### 质量验收  
- [ ] 代码覆盖率 ≥ 90%
- [ ] 无内存泄漏
- [ ] 无数据竞争
- [ ] 无死锁风险

### 文档验收
- [ ] 每个功能有使用示例
- [ ] 配置参数有清晰说明
- [ ] 故障排除指南完整
- [ ] API文档准确

## 🔧 常见问题排查

### 1. 测试失败排查
```bash
# 检查依赖
go mod tidy
go mod verify

# 竞争检测
go test -race ./...

# 详细输出
go test -v -x ./...
```

### 2. 性能问题排查
```bash
# CPU分析
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof

# 内存分析  
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof

# 阻塞分析
go test -blockprofile=block.prof -bench=.
go tool pprof block.prof
```

### 3. 连接问题排查
```bash
# 检查端口占用
netstat -tulpn | grep :8080

# 检查防火墙
iptables -L

# 检查系统资源
ulimit -n  # 文件描述符限制
```

## 📋 测试报告模板

### 测试执行记录
```markdown
## 测试执行报告

### 测试环境
- 操作系统: 
- Go版本:
- 硬件配置:

### 测试结果
| 功能模块 | 单元测试 | 集成测试 | 性能测试 | 状态 |
|---------|---------|----------|----------|------|
| 请求超时与重试 | ✅ | ✅ | ✅ | 通过 |
| 多路复用与连接池 | ✅ | ✅ | ✅ | 通过 |
| ... | ... | ... | ... | ... |

### 性能数据
- QPS峰值:
- 平均延迟:
- P99延迟:
- 内存使用:

### 问题记录
1. 
2. 

### 建议
1.
2.
```

通过这个完整的测试指南，你可以系统地验证CorgiRPC的所有新功能！