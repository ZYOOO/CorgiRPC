// Copyright 2024 CorgiRPC Authors. All rights reserved.
// EWMA负载均衡器单元测试 - 验证EWMA算法和负载均衡逻辑
package balancer

import (
	"math"
	"sync"
	"testing"
	"time"
)

// TestNewEWMABalancer 测试EWMA负载均衡器的创建和初始化
func TestNewEWMABalancer(t *testing.T) {
	// 测试用例：验证基本创建功能
	t.Run("基本创建功能", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewEWMABalancer(servers, nil)
		
		if balancer == nil {
			t.Fatal("负载均衡器创建失败")
		}
		
		// 验证服务器数量
		if balancer.GetServerCount() != len(servers) {
			t.Errorf("期望服务器数量 %d, 实际 %d", len(servers), balancer.GetServerCount())
		}
		
		// 验证健康服务器数量
		if balancer.GetHealthyServerCount() != len(servers) {
			t.Errorf("期望健康服务器数量 %d, 实际 %d", len(servers), balancer.GetHealthyServerCount())
		}
	})
	
	// 测试用例：使用自定义配置创建
	t.Run("自定义配置创建", func(t *testing.T) {
		config := &EWMAConfig{
			Alpha:          0.2,
			InitialLatency: 100 * time.Millisecond,
			MinLatency:     5 * time.Millisecond,
			MaxLatency:     5 * time.Second,
			EnableMetrics:  true,
		}
		
		servers := []string{"server1:8080"}
		balancer := NewEWMABalancer(servers, config)
		
		if balancer.config.Alpha != 0.2 {
			t.Errorf("期望Alpha值 0.2, 实际 %f", balancer.config.Alpha)
		}
		
		// 验证初始统计信息
		stats := balancer.GetStats()
		if len(stats) != 1 {
			t.Errorf("期望统计信息数量 1, 实际 %d", len(stats))
		}
		
		serverStats := stats["server1:8080"]
		if serverStats == nil {
			t.Fatal("服务器统计信息不存在")
		}
		
		if serverStats.EWMA != config.InitialLatency {
			t.Errorf("期望初始EWMA延迟 %v, 实际 %v", config.InitialLatency, serverStats.EWMA)
		}
	})
	
	// 测试用例：空服务器列表
	t.Run("空服务器列表", func(t *testing.T) {
		balancer := NewEWMABalancer([]string{}, nil)
		
		if balancer.GetServerCount() != 0 {
			t.Errorf("期望服务器数量 0, 实际 %d", balancer.GetServerCount())
		}
		
		selected := balancer.Select()
		if selected != "" {
			t.Errorf("空服务器列表应该返回空字符串, 实际 %s", selected)
		}
	})
}

// TestEWMAAlgorithm 测试EWMA算法的核心逻辑
func TestEWMAAlgorithm(t *testing.T) {
	// 测试用例：EWMA计算公式验证 rt = α*new + (1-α)*old
	t.Run("EWMA计算公式验证", func(t *testing.T) {
		config := &EWMAConfig{
			Alpha:          0.3, // 使用0.3的α值便于计算验证
			InitialLatency: 100 * time.Millisecond,
			MinLatency:     1 * time.Millisecond,
			MaxLatency:     10 * time.Second,
			EnableMetrics:  true,
		}
		
		servers := []string{"test-server:8080"}
		balancer := NewEWMABalancer(servers, config)
		
		// 第一次更新：应该直接使用新值
		firstLatency := 50 * time.Millisecond
		balancer.UpdateLatency("test-server:8080", firstLatency, nil)
		
		stats := balancer.GetStats()
		serverStats := stats["test-server:8080"]
		
		if serverStats.EWMA != firstLatency {
			t.Errorf("第一次更新：期望EWMA %v, 实际 %v", firstLatency, serverStats.EWMA)
		}
		
		// 第二次更新：应用EWMA公式
		secondLatency := 200 * time.Millisecond
		balancer.UpdateLatency("test-server:8080", secondLatency, nil)
		
		stats = balancer.GetStats()
		serverStats = stats["test-server:8080"]
		
		// 计算期望值：rt = α*new + (1-α)*old = 0.3*200 + 0.7*50 = 60 + 35 = 95ms
		expectedEWMA := time.Duration(0.3*float64(secondLatency) + 0.7*float64(firstLatency))
		
		// 允许1ms的误差
		diff := math.Abs(float64(serverStats.EWMA - expectedEWMA))
		if diff > float64(1*time.Millisecond) {
			t.Errorf("EWMA计算错误：期望 %v, 实际 %v, 差异 %v", 
				expectedEWMA, serverStats.EWMA, time.Duration(diff))
		}
	})
	
	// 测试用例：权重计算验证 weight = 1/rt
	t.Run("权重计算验证", func(t *testing.T) {
		servers := []string{"fast-server:8080", "slow-server:8080"}
		balancer := NewEWMABalancer(servers, nil)
		
		// 模拟快服务器：50ms响应时间
		fastLatency := 50 * time.Millisecond
		balancer.UpdateLatency("fast-server:8080", fastLatency, nil)
		
		// 模拟慢服务器：200ms响应时间
		slowLatency := 200 * time.Millisecond
		balancer.UpdateLatency("slow-server:8080", slowLatency, nil)
		
		stats := balancer.GetStats()
		fastStats := stats["fast-server:8080"]
		slowStats := stats["slow-server:8080"]
		
		// 验证权重计算：weight = 1 / 响应时间(秒)
		expectedFastWeight := 1.0 / fastLatency.Seconds()
		expectedSlowWeight := 1.0 / slowLatency.Seconds()
		
		if math.Abs(fastStats.Weight-expectedFastWeight) > 0.001 {
			t.Errorf("快服务器权重计算错误：期望 %f, 实际 %f", 
				expectedFastWeight, fastStats.Weight)
		}
		
		if math.Abs(slowStats.Weight-expectedSlowWeight) > 0.001 {
			t.Errorf("慢服务器权重计算错误：期望 %f, 实际 %f", 
				expectedSlowWeight, slowStats.Weight)
		}
		
		// 验证快服务器权重应该大于慢服务器
		if fastStats.Weight <= slowStats.Weight {
			t.Errorf("快服务器权重 %f 应该大于慢服务器权重 %f", 
				fastStats.Weight, slowStats.Weight)
		}
	})
}

// TestLatencyInjectionScenario 测试延迟注入场景：某节点+100ms时请求自动稀释
func TestLatencyInjectionScenario(t *testing.T) {
	// 测试用例：单节点延迟注入，验证请求分布变化
	t.Run("延迟注入影响请求分布", func(t *testing.T) {
		servers := []string{"normal1:8080", "normal2:8080", "victim:8080"}
		config := &EWMAConfig{
			Alpha:          0.5, // 使用较大的α值，更快响应变化
			InitialLatency: 50 * time.Millisecond,
			MinLatency:     1 * time.Millisecond,
			MaxLatency:     10 * time.Second,
			EnableMetrics:  true,
		}
		
		balancer := NewEWMABalancer(servers, config)
		
		// 阶段1：所有节点都是正常延迟（50ms）
		normalLatency := 50 * time.Millisecond
		for i := 0; i < 50; i++ {
			for _, server := range servers {
				balancer.UpdateLatency(server, normalLatency, nil)
			}
		}
		
		// 记录注入前的选择分布
		preInjectionCounts := make(map[string]int)
		selectionCount := 1000
		
		for i := 0; i < selectionCount; i++ {
			selected := balancer.Select()
			if selected != "" {
				preInjectionCounts[selected]++
			}
		}
		
		// 验证初始分布应该相对均匀（每个节点大约33.3%）
		for server, count := range preInjectionCounts {
			percentage := float64(count) / float64(selectionCount) * 100
			t.Logf("注入前 %s 被选中 %d 次 (%.1f%%)", server, count, percentage)
			
			// 每个节点应该在25%-40%范围内（允许一定的随机波动）
			if percentage < 20 || percentage > 45 {
				t.Errorf("注入前分布异常：%s 占比 %.1f%%，期望在20%%-45%%之间", server, percentage)
			}
		}
		
		// 阶段2：对victim节点注入+100ms延迟
		injectedLatency := 150 * time.Millisecond // 50ms + 100ms
		
		// 模拟延迟注入后的多次请求响应
		for i := 0; i < 50; i++ {
			// victim节点响应时间增加到150ms
			balancer.UpdateLatency("victim:8080", injectedLatency, nil)
			// 其他节点保持50ms
			balancer.UpdateLatency("normal1:8080", normalLatency, nil)
			balancer.UpdateLatency("normal2:8080", normalLatency, nil)
		}
		
		// 记录注入后的选择分布
		postInjectionCounts := make(map[string]int)
		
		for i := 0; i < selectionCount; i++ {
			selected := balancer.Select()
			if selected != "" {
				postInjectionCounts[selected]++
			}
		}
		
		// 验证延迟注入后的分布变化
		victimPreCount := preInjectionCounts["victim:8080"]
		victimPostCount := postInjectionCounts["victim:8080"]
		
		victimPrePercentage := float64(victimPreCount) / float64(selectionCount) * 100
		victimPostPercentage := float64(victimPostCount) / float64(selectionCount) * 100
		
		t.Logf("victim节点：注入前 %d 次 (%.1f%%) -> 注入后 %d 次 (%.1f%%)", 
			victimPreCount, victimPrePercentage, victimPostCount, victimPostPercentage)
		
		// 验证victim节点的请求应该显著减少（自动稀释效果）
		reductionPercentage := victimPrePercentage - victimPostPercentage
		if reductionPercentage < 5 { // 至少减少5%
			t.Errorf("延迟注入后请求稀释效果不明显：减少了 %.1f%%，期望至少减少5%%", reductionPercentage)
		}
		
		// 验证正常节点的请求应该增加
		for _, server := range []string{"normal1:8080", "normal2:8080"} {
			preCount := preInjectionCounts[server]
			postCount := postInjectionCounts[server]
			prePercentage := float64(preCount) / float64(selectionCount) * 100
			postPercentage := float64(postCount) / float64(selectionCount) * 100
			
			t.Logf("%s：注入前 %d 次 (%.1f%%) -> 注入后 %d 次 (%.1f%%)", 
				server, preCount, prePercentage, postCount, postPercentage)
		}
		
		// 验证EWMA和权重的更新
		stats := balancer.GetStats()
		victimStats := stats["victim:8080"]
		normal1Stats := stats["normal1:8080"]
		
		t.Logf("victim节点 EWMA: %v, 权重: %.6f", victimStats.EWMA, victimStats.Weight)
		t.Logf("normal1节点 EWMA: %v, 权重: %.6f", normal1Stats.EWMA, normal1Stats.Weight)
		
		// victim节点的权重应该明显小于正常节点
		if victimStats.Weight >= normal1Stats.Weight {
			t.Errorf("延迟注入后victim节点权重 %.6f 应该小于正常节点权重 %.6f", 
				victimStats.Weight, normal1Stats.Weight)
		}
	})
}

// TestP95Improvement 测试P95性能改善效果
func TestP95Improvement(t *testing.T) {
	// 测试用例：验证整体P95性能在延迟注入后确实改善
	t.Run("P95性能改善验证", func(t *testing.T) {
		servers := []string{"fast1:8080", "fast2:8080", "slow:8080"}
		config := &EWMAConfig{
			Alpha:          0.3,
			InitialLatency: 50 * time.Millisecond,
			EnableMetrics:  true,
		}
		
		balancer := NewEWMABalancer(servers, config)
		
		// 模拟性能测试函数：根据服务器返回模拟响应时间
		getSimulatedLatency := func(server string) time.Duration {
			switch server {
			case "fast1:8080", "fast2:8080":
				return 30 * time.Millisecond // 快速节点
			case "slow:8080":
				return 200 * time.Millisecond // 慢节点（注入延迟）
			default:
				return 50 * time.Millisecond
			}
		}
		
		// 进行多轮选择和延迟更新，让EWMA算法学习
		learningRounds := 100
		for round := 0; round < learningRounds; round++ {
			for i := 0; i < 10; i++ {
				selected := balancer.Select()
				if selected != "" {
					simulatedLatency := getSimulatedLatency(selected)
					balancer.UpdateLatency(selected, simulatedLatency, nil)
				}
			}
		}
		
		// 收集大量样本来计算P95
		sampleSize := 10000
		latencySamples := make([]time.Duration, 0, sampleSize)
		
		for i := 0; i < sampleSize; i++ {
			selected := balancer.Select()
			if selected != "" {
				latency := getSimulatedLatency(selected)
				latencySamples = append(latencySamples, latency)
				// 继续更新EWMA
				balancer.UpdateLatency(selected, latency, nil)
			}
		}
		
		// 计算P95延迟
		if len(latencySamples) < sampleSize/2 {
			t.Fatalf("样本数量不足，只收集到 %d 个样本", len(latencySamples))
		}
		
		// 简单排序计算P95
		sortedSamples := make([]time.Duration, len(latencySamples))
		copy(sortedSamples, latencySamples)
		
		// 简单的冒泡排序（测试用，生产环境应使用更高效的排序）
		for i := 0; i < len(sortedSamples); i++ {
			for j := i + 1; j < len(sortedSamples); j++ {
				if sortedSamples[i] > sortedSamples[j] {
					sortedSamples[i], sortedSamples[j] = sortedSamples[j], sortedSamples[i]
				}
			}
		}
		
		p95Index := int(float64(len(sortedSamples)) * 0.95)
		if p95Index >= len(sortedSamples) {
			p95Index = len(sortedSamples) - 1
		}
		p95Latency := sortedSamples[p95Index]
		
		t.Logf("P95延迟: %v", p95Latency)
		
		// 验证P95延迟应该接近快速节点的响应时间（说明慢节点被稀释）
		// 如果没有负载均衡，P95应该接近200ms（慢节点的延迟）
		// 有了EWMA负载均衡后，P95应该显著改善
		maxAcceptableP95 := 100 * time.Millisecond
		
		if p95Latency > maxAcceptableP95 {
			t.Errorf("P95延迟 %v 超过可接受阈值 %v，EWMA负载均衡效果不佳", 
				p95Latency, maxAcceptableP95)
		}
		
		// 验证最终的请求分布
		stats := balancer.GetStats()
		totalFastPicks := int64(0)
		slowPicks := int64(0)
		
		for server, serverStats := range stats {
			percentage := float64(serverStats.PickCount) / float64(sampleSize) * 100
			t.Logf("服务器 %s: 被选中 %d 次 (%.1f%%), EWMA: %v, 权重: %.6f", 
				server, serverStats.PickCount, percentage, 
				serverStats.EWMA, serverStats.Weight)
			
			if server == "slow:8080" {
				slowPicks = serverStats.PickCount
			} else {
				totalFastPicks += serverStats.PickCount
			}
		}
		
		// 验证快速节点总体获得更多流量
		if totalFastPicks <= slowPicks {
			t.Errorf("快速节点总选择次数 %d 应该大于慢节点 %d", totalFastPicks, slowPicks)
		}
		
		// 验证慢节点流量占比较低（应该小于40%）
		slowPercentage := float64(slowPicks) / float64(sampleSize) * 100
		if slowPercentage > 40 {
			t.Errorf("慢节点流量占比 %.1f%% 应该小于40%%", slowPercentage)
		}
	})
}

// TestEWMAConcurrentAccess 测试并发访问的线程安全性
func TestEWMAConcurrentAccess(t *testing.T) {
	// 测试用例：多goroutine并发选择和更新延迟
	t.Run("并发选择和延迟更新", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewEWMABalancer(servers, nil)
		
		concurrency := 10
		iterationsPerGoroutine := 1000
		
		var wg sync.WaitGroup
		wg.Add(concurrency * 2) // 选择器和更新器各有concurrency个
		
		// 启动选择器goroutines
		for i := 0; i < concurrency; i++ {
			go func(id int) {
				defer wg.Done()
				for j := 0; j < iterationsPerGoroutine; j++ {
					selected := balancer.Select()
					if selected == "" {
						t.Errorf("选择器 %d: 第 %d 次选择返回空", id, j)
						return
					}
				}
			}(i)
		}
		
		// 启动延迟更新器goroutines
		for i := 0; i < concurrency; i++ {
			go func(id int) {
				defer wg.Done()
				for j := 0; j < iterationsPerGoroutine; j++ {
					serverIndex := j % len(servers)
					server := servers[serverIndex]
					// 模拟不同的延迟时间
					latency := time.Duration(50+id*10) * time.Millisecond
					balancer.UpdateLatency(server, latency, nil)
				}
			}(i)
		}
		
		// 等待所有goroutine完成
		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()
		
		// 设置超时防止死锁
		select {
		case <-done:
			t.Logf("并发测试成功完成")
		case <-time.After(10 * time.Second):
			t.Fatal("并发测试超时，可能存在死锁")
		}
		
		// 验证最终状态
		stats := balancer.GetStats()
		if len(stats) != len(servers) {
			t.Errorf("期望统计信息数量 %d, 实际 %d", len(servers), len(stats))
		}
		
		for server, serverStats := range stats {
			if serverStats.TotalRequests == 0 {
				t.Errorf("服务器 %s 没有收到任何请求", server)
			}
			t.Logf("服务器 %s: 请求数 %d, EWMA %v, 权重 %.6f", 
				server, serverStats.TotalRequests, serverStats.EWMA, serverStats.Weight)
		}
	})
}

// TestErrorHandling 测试错误处理和健康状态管理
func TestErrorHandling(t *testing.T) {
	// 测试用例：错误请求对健康状态和选择的影响
	t.Run("错误请求处理", func(t *testing.T) {
		servers := []string{"healthy:8080", "unhealthy:8080"}
		balancer := NewEWMABalancer(servers, nil)
		
		// 模拟健康节点的成功请求
		for i := 0; i < 20; i++ {
			balancer.UpdateLatency("healthy:8080", 50*time.Millisecond, nil)
		}
		
		// 模拟不健康节点：前10个请求成功，后20个请求失败
		for i := 0; i < 10; i++ {
			balancer.UpdateLatency("unhealthy:8080", 100*time.Millisecond, nil)
		}
		
		// 模拟错误请求
		for i := 0; i < 20; i++ {
			err := &testError{msg: "连接失败"}
			balancer.UpdateLatency("unhealthy:8080", 1000*time.Millisecond, err)
		}
		
		// 检查健康状态
		stats := balancer.GetStats()
		healthyStats := stats["healthy:8080"]
		unhealthyStats := stats["unhealthy:8080"]
		
		if !healthyStats.IsHealthy {
			t.Errorf("健康节点应该保持健康状态")
		}
		
		if unhealthyStats.IsHealthy {
			t.Errorf("不健康节点应该被标记为不健康")
		}
		
		// 验证错误统计
		if unhealthyStats.TotalErrors != 20 {
			t.Errorf("期望错误数 20, 实际 %d", unhealthyStats.TotalErrors)
		}
		
		// 验证最后错误信息
		if unhealthyStats.LastError == nil {
			t.Errorf("应该记录最后一次错误")
		}
		
		t.Logf("健康节点: 健康=%v, 错误数=%d", healthyStats.IsHealthy, healthyStats.TotalErrors)
		t.Logf("不健康节点: 健康=%v, 错误数=%d, 最后错误=%v", 
			unhealthyStats.IsHealthy, unhealthyStats.TotalErrors, unhealthyStats.LastError)
	})
}

// TestEWMALifecycleManagement 测试生命周期管理
func TestEWMALifecycleManagement(t *testing.T) {
	// 测试用例：启动和停止功能
	t.Run("启动和停止", func(t *testing.T) {
		servers := []string{"server1:8080"}
		balancer := NewEWMABalancer(servers, nil)
		
		// 测试启动
		balancer.Start()
		if !balancer.started {
			t.Errorf("负载均衡器应该已启动")
		}
		
		// 测试重复启动不会出错
		balancer.Start()
		
		// 等待一段时间确保衰减goroutine正常运行
		time.Sleep(100 * time.Millisecond)
		
		// 测试停止
		balancer.Stop()
		if balancer.started {
			t.Errorf("负载均衡器应该已停止")
		}
		
		// 测试重复停止不会出错
		balancer.Stop()
	})
}

// testError 测试用错误类型
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

// TestUpdateServers 测试服务器列表更新功能
func TestUpdateServers(t *testing.T) {
	// 测试用例：动态更新服务器列表
	t.Run("动态服务器更新", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080"}
		balancer := NewEWMABalancer(initialServers, nil)
		
		// 更新延迟建立统计信息
		balancer.UpdateLatency("server1:8080", 50*time.Millisecond, nil)
		balancer.UpdateLatency("server2:8080", 100*time.Millisecond, nil)
		
		// 更新服务器列表：移除server2，添加server3
		newServers := []string{"server1:8080", "server3:8080"}
		balancer.UpdateServers(newServers)
		
		// 验证服务器数量
		if balancer.GetServerCount() != 2 {
			t.Errorf("期望服务器数量 2, 实际 %d", balancer.GetServerCount())
		}
		
		// 验证旧服务器的统计信息保留
		stats := balancer.GetStats()
		if _, exists := stats["server1:8080"]; !exists {
			t.Errorf("server1的统计信息应该保留")
		}
		
		// 验证被移除的服务器统计信息被清理
		if _, exists := stats["server2:8080"]; exists {
			t.Errorf("server2的统计信息应该被清理")
		}
		
		// 验证新服务器有初始统计信息
		if _, exists := stats["server3:8080"]; !exists {
			t.Errorf("server3应该有初始统计信息")
		}
		
		// 验证选择功能正常
		for i := 0; i < 10; i++ {
			selected := balancer.Select()
			if selected != "server1:8080" && selected != "server3:8080" {
				t.Errorf("选择的服务器 %s 不在新的服务器列表中", selected)
			}
		}
	})
}