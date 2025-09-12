package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	corgirpcLog "corgirpc/internal/log"
	"corgirpc/internal/metrics"
	"corgirpc/internal/observability"
)

func main() {
	// 1. 创建自定义可观测性配置
	config := &observability.Config{
		Metrics: &metrics.MetricsConfig{
			Enabled:   true,
			Port:      9090,
			Endpoint:  "/metrics",
			Namespace: "corgirpc",
		},
		SlowLog: &corgirpcLog.SlowLogConfig{
			Enabled:       true,
			Threshold:     100 * time.Millisecond, // 100ms慢调用阈值
			LogLevel:      corgirpcLog.LogLevelInfo,
			EnableTraceID: true,
		},
		Pprof: &observability.PprofConfig{
			Enabled:   true,
			Port:      6060,
			LocalOnly: true, // 仅本地访问
		},
		Enabled: true,
	}

	// 2. 初始化可观测性管理器
	manager, err := observability.InitDefaultManager(config)
	if err != nil {
		log.Fatalf("初始化可观测性管理器失败: %v", err)
	}

	// 3. 启动可观测性服务
	if err := manager.Start(); err != nil {
		log.Fatalf("启动可观测性服务失败: %v", err)
	}
	defer manager.Stop()

	fmt.Println("可观测性服务已启动:")
	fmt.Println("- Prometheus指标: http://localhost:9090/metrics")
	fmt.Println("- pprof性能分析: http://localhost:6060/debug/pprof/")
	fmt.Println("- 慢调用日志: stdout")

	// 4. 创建可观测性中间件
	middleware := observability.NewDefaultMiddleware()

	// 5. 模拟RPC调用
	simulateRPCCalls(middleware)

	// 6. 输出统计信息
	stats := manager.GetStats()
	fmt.Printf("\n可观测性统计信息: %+v\n", stats)

	// 7. 保持运行一段时间以便查看指标
	fmt.Println("\n服务运行中，按 Ctrl+C 退出...")
	time.Sleep(60 * time.Second)
}

// simulateRPCCalls 模拟RPC调用以生成可观测性数据
func simulateRPCCalls(middleware *observability.Middleware) {
	methods := []string{"GetUser", "CreateUser", "UpdateUser", "DeleteUser", "ListUsers"}
	peers := []string{"server1:8080", "server2:8080", "server3:8080"}

	fmt.Println("\n开始模拟RPC调用...")

	// 启动多个goroutine模拟并发调用
	for i := 0; i < 10; i++ {
		go func(workerID int) {
			for j := 0; j < 50; j++ {
				// 随机选择方法和服务器
				method := methods[rand.Intn(len(methods))]
				peer := peers[rand.Intn(len(peers))]

				// 创建带有trace ID的上下文
				ctx := corgirpcLog.SetTraceID(context.Background(), 
					fmt.Sprintf("trace-%d-%d-%d", workerID, j, time.Now().UnixNano()))

				// 模拟可能的重试
				retries := 0
				if rand.Float32() < 0.1 { // 10%概率重试
					retries = rand.Intn(3) + 1
					ctx = corgirpcLog.SetRetries(ctx, retries)
				}

				// 使用中间件包装RPC调用
				err := middleware.WrapRPCCall(ctx, method, peer, func() error {
					// 模拟RPC调用
					delay := time.Duration(rand.Intn(500)) * time.Millisecond
					
					// 模拟慢调用
					if rand.Float32() < 0.2 { // 20%概率慢调用
						delay += time.Duration(rand.Intn(200)) * time.Millisecond
					}
					
					time.Sleep(delay)

					// 模拟错误
					if rand.Float32() < 0.05 { // 5%概率出错
						return fmt.Errorf("模拟的RPC错误")
					}

					return nil
				})

				if err != nil {
					fmt.Printf("RPC调用失败: %s -> %s: %v\n", method, peer, err)
				}

				// 随机间隔
				time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			}
		}(i)
	}

	// 同时模拟一些基础设施指标
	go simulateInfrastructureMetrics()

	// 等待调用完成
	time.Sleep(10 * time.Second)
	fmt.Println("RPC调用模拟完成")
}

// simulateInfrastructureMetrics 模拟基础设施指标
func simulateInfrastructureMetrics() {
	manager := observability.GetDefaultManager()
	addresses := []string{"server1:8080", "server2:8080", "server3:8080"}

	for i := 0; i < 100; i++ {
		// 模拟连接池状态变化
		for _, addr := range addresses {
			active := rand.Intn(50) + 10
			idle := rand.Intn(20) + 5
			manager.RecordConnectionPool(addr, active, idle)
		}

		// 模拟心跳
		for _, peer := range addresses {
			if rand.Float32() < 0.9 { // 90%成功率
				manager.RecordHeartbeat(peer, true)  // 发送
				manager.RecordHeartbeat(peer, false) // 接收
			}
		}

		// 模拟熔断器状态变化
		for _, peer := range addresses {
			state := 0 // 大部分时间是关闭状态
			if rand.Float32() < 0.05 { // 5%概率半开
				state = 1
			} else if rand.Float32() < 0.02 { // 2%概率开启
				state = 2
			}
			manager.RecordBreakerState("user-service", peer, state)
		}

		// 模拟负载均衡选择
		peer := addresses[rand.Intn(len(addresses))]
		manager.RecordLBPick("round_robin", peer)

		time.Sleep(100 * time.Millisecond)
	}
}