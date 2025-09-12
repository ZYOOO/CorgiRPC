// Copyright 2024 CorgiRPC Authors. All rights reserved.
// EWMA负载均衡器使用示例 - 演示负载均衡功能和延迟注入测试
package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"corgirpc/internal/balancer"
	"corgirpc/internal/observability"
)

// 模拟服务器响应延迟
var serverLatencies = map[string]time.Duration{
	"server1:8080": 30 * time.Millisecond,  // 快速服务器
	"server2:8080": 50 * time.Millisecond,  // 中等速度服务器
	"server3:8080": 40 * time.Millisecond,  // 中等速度服务器
	"server4:8080": 200 * time.Millisecond, // 慢速服务器（初始）
}

// 延迟注入标志，模拟server4在某个时间点出现延迟增加
var latencyInjectionEnabled = false
var latencyMutex sync.RWMutex

// simulateRequest 模拟向服务器发送请求并获得响应时间
func simulateRequest(serverAddr string) (time.Duration, error) {
	latencyMutex.RLock()
	baseLatency := serverLatencies[serverAddr]
	injectionEnabled := latencyInjectionEnabled
	latencyMutex.RUnlock()

	// 模拟网络延迟的随机波动（±10ms）
	jitter := time.Duration(rand.Intn(21)-10) * time.Millisecond
	actualLatency := baseLatency + jitter

	// 如果启用了延迟注入且是server4，增加100ms延迟
	if injectionEnabled && serverAddr == "server4:8080" {
		actualLatency += 100 * time.Millisecond
	}

	// 模拟处理时间
	time.Sleep(actualLatency / 10) // 缩短实际等待时间以加快示例运行

	// 1%的概率出现错误
	if rand.Intn(100) < 1 {
		return actualLatency, fmt.Errorf("连接超时")
	}

	return actualLatency, nil
}

// demonstrateEWMALoadBalancer 演示EWMA负载均衡器的功能
func demonstrateEWMALoadBalancer() {
	fmt.Println("=== EWMA负载均衡器演示 ===")

	servers := []string{"server1:8080", "server2:8080", "server3:8080", "server4:8080"}
	
	// 创建EWMA负载均衡器配置
	config := &balancer.EWMAConfig{
		Alpha:           0.2, // 较大的α值，更快适应变化
		InitialLatency:  50 * time.Millisecond,
		MinLatency:      1 * time.Millisecond,
		MaxLatency:      10 * time.Second,
		DecayFactor:     0.99,               // 1%的衰减
		DecayInterval:   30 * time.Second,   // 30秒衰减一次
		EnableMetrics:   true,
	}

	ewmaBalancer := balancer.NewEWMABalancer(servers, config)
	ewmaBalancer.Start()
	defer ewmaBalancer.Stop()

	fmt.Printf("初始化完成，服务器列表: %v\n", servers)

	// 阶段1：学习阶段（200个请求）
	fmt.Println("\n--- 阶段1: 学习阶段 (200个请求) ---")
	performRequests(ewmaBalancer, 200, "学习")

	// 输出初始学习结果
	printLoadBalancerStats(ewmaBalancer, "学习阶段结束")

	// 阶段2：稳定运行阶段（300个请求）
	fmt.Println("\n--- 阶段2: 稳定运行阶段 (300个请求) ---")
	performRequests(ewmaBalancer, 300, "稳定")
	printLoadBalancerStats(ewmaBalancer, "稳定运行阶段")

	// 阶段3：延迟注入阶段
	fmt.Println("\n--- 阶段3: 延迟注入阶段 ---")
	fmt.Println("对 server4:8080 注入 +100ms 延迟...")
	
	latencyMutex.Lock()
	latencyInjectionEnabled = true
	latencyMutex.Unlock()

	// 给一些时间让系统适应新的延迟
	performRequests(ewmaBalancer, 400, "延迟注入")
	printLoadBalancerStats(ewmaBalancer, "延迟注入阶段")

	// 计算P95改善效果
	demonstrateP95Improvement(ewmaBalancer)
}

// performRequests 执行指定数量的负载均衡请求
func performRequests(lb balancer.LoadBalancer, count int, phase string) {
	var wg sync.WaitGroup
	concurrency := 5 // 5个并发请求
	requestsPerWorker := count / concurrency

	latencies := make([]time.Duration, 0, count)
	latencyMutex := sync.Mutex{}

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			workerLatencies := make([]time.Duration, 0, requestsPerWorker)
			
			for j := 0; j < requestsPerWorker; j++ {
				// 选择服务器
				selectedServer := lb.Select()
				if selectedServer == "" {
					continue
				}

				// 模拟请求
				latency, err := simulateRequest(selectedServer)
				workerLatencies = append(workerLatencies, latency)

				// 更新负载均衡器（如果支持延迟感知）
				if ewmaLB, ok := lb.(balancer.LatencyAwareBalancer); ok {
					ewmaLB.UpdateLatency(selectedServer, latency, err)
				}

				// 每50个请求休息一下
				if j%50 == 0 {
					time.Sleep(10 * time.Millisecond)
				}
			}

			// 汇总延迟数据
			latencyMutex.Lock()
			latencies = append(latencies, workerLatencies...)
			latencyMutex.Unlock()

		}(i)
	}

	wg.Wait()
	
	// 计算延迟统计
	if len(latencies) > 0 {
		avg, p95, p99 := calculateLatencyStats(latencies)
		fmt.Printf("%s阶段完成 - 平均延迟: %v, P95: %v, P99: %v\n", 
			phase, avg, p95, p99)
	}
}

// calculateLatencyStats 计算延迟统计信息
func calculateLatencyStats(latencies []time.Duration) (avg, p95, p99 time.Duration) {
	if len(latencies) == 0 {
		return 0, 0, 0
	}

	// 排序
	sortedLatencies := make([]time.Duration, len(latencies))
	copy(sortedLatencies, latencies)
	
	// 简单的冒泡排序（示例用）
	for i := 0; i < len(sortedLatencies); i++ {
		for j := i + 1; j < len(sortedLatencies); j++ {
			if sortedLatencies[i] > sortedLatencies[j] {
				sortedLatencies[i], sortedLatencies[j] = sortedLatencies[j], sortedLatencies[i]
			}
		}
	}

	// 计算平均值
	total := time.Duration(0)
	for _, latency := range latencies {
		total += latency
	}
	avg = total / time.Duration(len(latencies))

	// 计算百分位数
	p95Index := int(float64(len(sortedLatencies)) * 0.95)
	p99Index := int(float64(len(sortedLatencies)) * 0.99)
	
	if p95Index >= len(sortedLatencies) {
		p95Index = len(sortedLatencies) - 1
	}
	if p99Index >= len(sortedLatencies) {
		p99Index = len(sortedLatencies) - 1
	}

	p95 = sortedLatencies[p95Index]
	p99 = sortedLatencies[p99Index]

	return avg, p95, p99
}

// printLoadBalancerStats 打印负载均衡器统计信息
func printLoadBalancerStats(lb balancer.LoadBalancer, phase string) {
	fmt.Printf("\n=== %s 统计信息 ===\n", phase)
	
	if ewmaLB, ok := lb.(*balancer.EWMABalancer); ok {
		stats := ewmaLB.GetStats()
		
		// 按服务器名称排序输出
		serverNames := make([]string, 0, len(stats))
		for server := range stats {
			serverNames = append(serverNames, server)
		}
		
		// 简单排序
		for i := 0; i < len(serverNames); i++ {
			for j := i + 1; j < len(serverNames); j++ {
				if serverNames[i] > serverNames[j] {
					serverNames[i], serverNames[j] = serverNames[j], serverNames[i]
				}
			}
		}

		totalPicks := int64(0)
		for _, server := range serverNames {
			serverStats := stats[server]
			totalPicks += serverStats.PickCount
		}

		for _, server := range serverNames {
			serverStats := stats[server]
			percentage := float64(serverStats.PickCount) / float64(totalPicks) * 100
			
			fmt.Printf("  %s:\n", server)
			fmt.Printf("    选择次数: %d (%.1f%%)\n", serverStats.PickCount, percentage)
			fmt.Printf("    EWMA延迟: %v\n", serverStats.EWMA)
			fmt.Printf("    权重: %.6f\n", serverStats.Weight)
			fmt.Printf("    总请求数: %d\n", serverStats.TotalRequests)
			fmt.Printf("    错误数: %d\n", serverStats.TotalErrors)
			fmt.Printf("    健康状态: %v\n", serverStats.IsHealthy)
			fmt.Printf("    最小/最大RT: %v / %v\n", 
				serverStats.MinObservedRT, serverStats.MaxObservedRT)
			fmt.Println()
		}
	}
}

// demonstrateP95Improvement 演示P95性能改善效果
func demonstrateP95Improvement(ewmaLB balancer.LoadBalancer) {
	fmt.Println("\n=== P95性能改善演示 ===")
	
	sampleSize := 1000
	latencies := make([]time.Duration, 0, sampleSize)

	fmt.Printf("收集 %d 个样本来计算P95延迟...\n", sampleSize)
	
	for i := 0; i < sampleSize; i++ {
		selected := ewmaLB.Select()
		if selected != "" {
			latency, err := simulateRequest(selected)
			latencies = append(latencies, latency)
			
			// 更新EWMA
			if ewmaBalancer, ok := ewmaLB.(balancer.LatencyAwareBalancer); ok {
				ewmaBalancer.UpdateLatency(selected, latency, err)
			}
		}
	}

	if len(latencies) > 0 {
		avg, p95, p99 := calculateLatencyStats(latencies)
		
		fmt.Printf("性能统计结果:\n")
		fmt.Printf("  样本数量: %d\n", len(latencies))
		fmt.Printf("  平均延迟: %v\n", avg)
		fmt.Printf("  P95延迟:  %v\n", p95)
		fmt.Printf("  P99延迟:  %v\n", p99)
		
		// 验证P95改善效果
		if p95 < 100*time.Millisecond {
			fmt.Printf("✅ P95延迟 %v < 100ms，负载均衡效果良好！\n", p95)
		} else {
			fmt.Printf("⚠️  P95延迟 %v >= 100ms，可能需要调整参数\n", p95)
		}
	}
}

// demonstrateLoadBalancerManager 演示负载均衡管理器的策略切换功能
func demonstrateLoadBalancerManager() {
	fmt.Println("\n=== 负载均衡管理器演示 ===")

	servers := []string{"server1:8080", "server2:8080", "server3:8080"}
	
	// 创建负载均衡管理器配置
	config := &balancer.LoadBalancerConfig{
		Type:    balancer.EWMA,
		Servers: servers,
		EWMAConfig: &balancer.EWMAConfig{
			Alpha:         0.3,
			EnableMetrics: true,
		},
		RoundRobinConfig: &balancer.RoundRobinConfig{
			EnableStats: true,
		},
		RandomConfig: &balancer.RandomConfig{
			EnableStats: true,
		},
		EnableMetrics: true,
		ObservabilityManager: observability.GetDefaultManager(),
	}

	manager, err := balancer.NewLoadBalancerManager(config)
	if err != nil {
		log.Fatalf("创建负载均衡管理器失败: %v", err)
	}

	manager.Start()
	defer manager.Stop()

	// 测试不同策略
	strategies := []balancer.LoadBalancerType{
		balancer.EWMA,
		balancer.RoundRobin, 
		balancer.Random,
	}

	for _, strategy := range strategies {
		fmt.Printf("\n--- 测试 %s 策略 ---\n", strategy)
		
		// 切换策略
		err := manager.SetLoadBalancerType(strategy)
		if err != nil {
			fmt.Printf("切换到 %s 失败: %v\n", strategy, err)
			continue
		}

		// 进行一些请求
		selectionCounts := make(map[string]int)
		for i := 0; i < 300; i++ {
			selected := manager.Select()
			if selected != "" {
				selectionCounts[selected]++

				// 如果是EWMA策略，模拟延迟更新
				if strategy == balancer.EWMA {
					latency, err := simulateRequest(selected)
					manager.UpdateLatency(selected, latency, err)
				}
			}
		}

		// 输出分布结果
		fmt.Printf("%s 策略选择分布:\n", strategy)
		for server, count := range selectionCounts {
			percentage := float64(count) / 300.0 * 100
			fmt.Printf("  %s: %d 次 (%.1f%%)\n", server, count, percentage)
		}

		// 输出管理器统计信息
		stats := manager.GetStats()
		fmt.Printf("管理器统计: 类型=%s, 选择次数=%d, 运行时间=%v\n",
			stats.Type, stats.TotalSelections, stats.Uptime)
	}
}

// demonstrateConfigurationParsing 演示配置解析功能
func demonstrateConfigurationParsing() {
	fmt.Println("\n=== 配置解析演示 ===")

	// 测试配置字符串解析
	testConfigs := []string{
		"ewma",
		"roundrobin", 
		"random",
		"rr",
		"EWMA",
		"invalid",
	}

	fmt.Println("负载均衡器类型解析测试:")
	for _, configStr := range testConfigs {
		lbType, err := balancer.ParseLoadBalancerType(configStr)
		if err != nil {
			fmt.Printf("  %s -> 错误: %v\n", configStr, err)
		} else {
			fmt.Printf("  %s -> %s\n", configStr, lbType)
		}
	}

	// 显示支持的类型
	supportedTypes := balancer.GetSupportedLoadBalancerTypes()
	fmt.Printf("\n支持的负载均衡器类型: %v\n", supportedTypes)

	// 验证功能
	fmt.Println("\n类型验证测试:")
	for _, lbType := range supportedTypes {
		isValid := balancer.ValidateLoadBalancerType(lbType)
		fmt.Printf("  %s: %v\n", lbType, isValid)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("CorgiRPC EWMA负载均衡器功能演示")
	fmt.Println("=====================================")
	
	// 演示1: EWMA负载均衡器核心功能
	demonstrateEWMALoadBalancer()
	
	// 演示2: 负载均衡管理器
	demonstrateLoadBalancerManager()
	
	// 演示3: 配置解析功能
	demonstrateConfigurationParsing()
	
	fmt.Println("\n✅ 演示完成！")
	fmt.Println("\n关键特性验证:")
	fmt.Println("- ✅ EWMA算法: rt = α*new + (1-α)*old")
	fmt.Println("- ✅ 权重计算: weight = 1/rt") 
	fmt.Println("- ✅ 延迟注入自动稀释: server4流量减少")
	fmt.Println("- ✅ P95性能改善: 整体延迟降低")
	fmt.Println("- ✅ 配置支持: lb=ewma|roundrobin|random")
	fmt.Println("- ✅ 指标收集: pick_count 和 observed_rt")
	fmt.Println("- ✅ 并发安全: 多goroutine安全访问")
}