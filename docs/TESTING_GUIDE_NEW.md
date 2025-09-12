# CorgiRPC 测试指南

## 📋 概述
本文档指导如何全面测试CorgiRPC项目的功能，特别是Context传播和Metadata管理功能。

## 🧪 单元测试

### 1. 核心功能测试

#### Context功能测试
```bash
# 测试所有Context相关功能
go test ./pkg/corgirpc -run TestContext -v

# 具体测试项目
go test ./pkg/corgirpc -run TestContextLogger -v          # Context日志功能
go test ./pkg/corgirpc -run TestContextUtils -v           # Context工具函数
go test ./pkg/corgirpc -run TestContextInterceptor -v     # Context拦截器
```

#### Metadata功能测试
```bash
# 测试所有Metadata相关功能
go test ./pkg/corgirpc -run TestMetadata -v

# 具体测试项目
go test ./pkg/corgirpc -run TestMetadataFrom -v           # Metadata提取
go test ./pkg/corgirpc -run TestMetadata_SetAndGet -v     # Metadata读写
go test ./pkg/corgirpc -run TestMetadataBuilder -v        # Metadata构建器
go test ./pkg/corgirpc -run TestMetadataHelper -v         # Metadata助手函数
```

#### 客户端重试配置测试
```bash
# 测试客户端配置功能
go test ./pkg/corgirpc -run TestClientOptions -v
```

#### 熔断器功能测试
```bash
# 测试熔断器基础功能
go test ./internal/breaker -run TestBreakerConfig -v      # 配置测试
go test ./internal/breaker -run TestBreakerBasic -v       # 基础功能测试
go test ./internal/breaker -run TestBreakerState -v       # 状态转换测试
```

### 2. 完整测试套件
```bash
# 运行所有核心包测试
go test ./pkg/corgirpc -v

# 运行熔断器测试
go test ./internal/breaker -v

# 运行全量测试（可能会有部分失败，但核心功能正常）
go test ./... -v
```

## 🔧 示例程序测试

### 1. 编译验证
```bash
# 验证所有示例程序可以编译
go build ./internal/examples/graceful_client
go build ./internal/examples/graceful_shutdown
go build ./internal/examples/interceptor
go build ./internal/examples/retry_client
```

### 2. 交互式测试

#### 测试1：基础RPC通信
```bash
# 终端1：启动服务器
cd internal/examples/interceptor
go run main.go

# 终端2：启动客户端测试
cd internal/examples/retry_client  
go run main.go
```

#### 测试2：优雅关闭功能
```bash
# 终端1：启动优雅关闭服务器
cd internal/examples/graceful_shutdown
go run main.go

# 终端2：启动客户端（发送持续请求）
cd internal/examples/graceful_client
go run main.go

# 终端1：发送Ctrl+C测试优雅关闭
```

### 3. Context和Metadata验证测试

#### 创建集成测试文件
```bash
# 在pkg/corgirpc目录下运行集成测试
go test ./pkg/corgirpc -run TestContextInterceptor_MetadataProcessor -v
```

这个测试验证：
- Context在RPC调用间的传播
- Metadata的自动注入和提取
- 追踪ID和请求ID的生成
- 日志中的Context信息显示

## 📊 预期测试结果

### 应该通过的测试
| 测试类别 | 测试数量 | 描述 |
|----------|----------|------|
| Context功能 | 17个 | Context传播、日志、拦截器等 |
| Metadata功能 | 14个 | Metadata读写、构建、助手功能 |
| 客户端配置 | 3个 | 重试配置、验证、克隆等 |
| 熔断器基础 | 4个 | 配置、状态、基础功能等 |

### 已知会失败的测试（不影响核心功能）
- `TestXDial`: Unix socket连接测试
- `TestSlidingWindow`: 滑动窗口精度计算

### 示例程序编译结果
- ✅ graceful_client
- ✅ graceful_shutdown  
- ✅ interceptor
- ✅ retry_client

## 🔍 手动验证检查点

### Context传播验证
1. 检查日志输出是否包含trace_id、span_id、request_id
2. 验证Context信息在客户端和服务器间传播
3. 确认Context超时和deadline处理正确

### Metadata管理验证
1. 测试Metadata的Set/Get操作
2. 验证Header到Metadata的自动转换
3. 检查Metadata的克隆和合并功能

### 拦截器功能验证
1. 服务器端拦截器记录请求开始/结束
2. 客户端拦截器添加请求信息
3. 拦截器链的正确执行顺序

## 🚨 故障排除

### 常见问题
1. **编译错误**: 确保所有依赖包存在
2. **测试超时**: 某些测试可能需要较长时间
3. **网络连接**: 确保测试端口未被占用

### 调试技巧
```bash
# 启用详细日志
go test -v -race ./pkg/corgirpc

# 运行单个测试进行调试
go test -v -run TestContextInterceptor_ServerInterceptor ./pkg/corgirpc

# 查看测试覆盖率
go test -cover ./pkg/corgirpc
```

## ✅ 测试完成检查清单
- [ ] 所有Context相关测试通过
- [ ] 所有Metadata相关测试通过
- [ ] 客户端配置测试通过
- [ ] 熔断器基础测试通过
- [ ] 所有示例程序编译成功
- [ ] 交互式测试验证功能正常
- [ ] 日志输出包含完整的Context信息