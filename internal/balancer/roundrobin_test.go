// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 轮询负载均衡器单元测试 - 验证轮询算法和分布统计
package balancer

import (
	"fmt"
	"testing"
)

// TestNewRoundRobinBalancer 测试轮询负载均衡器的创建和初始化
func TestNewRoundRobinBalancer(t *testing.T) {
	// 测试用例：基本创建功能
	t.Run("基本创建功能", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		if balancer == nil {
			t.Fatal("轮询负载均衡器创建失败")
		}
		
		// 验证服务器数量
		if balancer.GetServerCount() != len(servers) {
			t.Errorf("期望服务器数量 %d, 实际 %d", len(servers), balancer.GetServerCount())
		}
		
		// 验证初始索引位置
		if balancer.GetCurrentIndex() != 0 {
			t.Errorf("期望初始索引 0, 实际 %d", balancer.GetCurrentIndex())
		}
		
		// 验证下一个服务器
		nextServer := balancer.GetNextServer()
		if nextServer != servers[0] {
			t.Errorf("期望下一个服务器 %s, 实际 %s", servers[0], nextServer)
		}
	})
	
	// 测试用例：自定义配置创建
	t.Run("自定义配置创建", func(t *testing.T) {
		config := &RoundRobinConfig{
			EnableStats:   true,
			ResetOnUpdate: true,
		}
		
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRoundRobinBalancer(servers, config)
		
		if balancer.config.EnableStats != true {
			t.Errorf("期望启用统计，实际 %v", balancer.config.EnableStats)
		}
		
		if balancer.config.ResetOnUpdate != true {
			t.Errorf("期望更新时重置，实际 %v", balancer.config.ResetOnUpdate)
		}
		
		// 验证统计信息初始化
		stats := balancer.GetStats()
		if stats == nil {
			t.Errorf("启用统计时应该有统计信息")
		}
	})
	
	// 测试用例：空服务器列表
	t.Run("空服务器列表", func(t *testing.T) {
		balancer := NewRoundRobinBalancer([]string{}, nil)
		
		if balancer.GetServerCount() != 0 {
			t.Errorf("期望服务器数量 0, 实际 %d", balancer.GetServerCount())
		}
		
		selected := balancer.Select()
		if selected != "" {
			t.Errorf("空服务器列表应该返回空字符串, 实际 %s", selected)
		}
	})
}

// TestRoundRobinAlgorithm 测试轮询算法的核心逻辑
func TestRoundRobinAlgorithm(t *testing.T) {
	// 测试用例：基本轮询顺序验证
	t.Run("基本轮询顺序", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 进行两轮完整的轮询
		expectedSequence := []string{
			"server1:8080", "server2:8080", "server3:8080", // 第一轮
			"server1:8080", "server2:8080", "server3:8080", // 第二轮
		}
		
		for i, expected := range expectedSequence {
			selected := balancer.Select()
			if selected != expected {
				t.Errorf("第 %d 次选择: 期望 %s, 实际 %s", i+1, expected, selected)
			}
		}
		
		// 验证索引回到起始位置
		if balancer.GetCurrentIndex() != 0 {
			t.Errorf("两轮完整轮询后索引应该回到0, 实际 %d", balancer.GetCurrentIndex())
		}
	})
	
	// 测试用例：单个服务器轮询
	t.Run("单个服务器轮询", func(t *testing.T) {
		servers := []string{"single-server:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 多次选择都应该返回同一个服务器
		for i := 0; i < 10; i++ {
			selected := balancer.Select()
			if selected != servers[0] {
				t.Errorf("第 %d 次选择: 期望 %s, 实际 %s", i+1, servers[0], selected)
			}
			
			// 索引应该始终是0
			if balancer.GetCurrentIndex() != 0 {
				t.Errorf("单服务器情况下索引应该始终是0, 实际 %d", balancer.GetCurrentIndex())
			}
		}
	})
	
	// 测试用例：轮询统计信息验证
	t.Run("轮询统计信息", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		config := &RoundRobinConfig{
			EnableStats: true,
		}
		balancer := NewRoundRobinBalancer(servers, config)
		
		// 进行两轮完整轮询（6次选择）
		totalSelections := 6
		for i := 0; i < totalSelections; i++ {
			balancer.Select()
		}
		
		stats := balancer.GetStats()
		if stats == nil {
			t.Fatal("应该有统计信息")
		}
		
		rrStats := stats.(*RoundRobinStats)
		
		// 验证总选择次数
		if rrStats.TotalSelections != int64(totalSelections) {
			t.Errorf("期望总选择次数 %d, 实际 %d", totalSelections, rrStats.TotalSelections)
		}
		
		// 验证每个服务器被选中次数（应该都是2次）
		expectedPicksPerServer := int64(2)
		for _, server := range servers {
			if picks := rrStats.ServerPicks[server]; picks != expectedPicksPerServer {
				t.Errorf("服务器 %s 期望被选中 %d 次, 实际 %d 次", 
					server, expectedPicksPerServer, picks)
			}
		}
		
		// 验证轮询轮数（应该是2轮）
		if rrStats.TotalRounds != 2 {
			t.Errorf("期望完成 2 轮轮询, 实际 %d 轮", rrStats.TotalRounds)
		}
		
		// 验证当前索引位置
		if rrStats.CurrentIndex != 0 {
			t.Errorf("完成两轮后期望索引 0, 实际 %d", rrStats.CurrentIndex)
		}
	})
}

// TestLoadDistribution 测试负载分布分析
func TestLoadDistribution(t *testing.T) {
	// 测试用例：完美均匀分布验证
	t.Run("均匀分布验证", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 进行300次选择（每个服务器100次）
		totalSelections := 300
		for i := 0; i < totalSelections; i++ {
			balancer.Select()
		}
		
		// 获取分布情况
		distribution := balancer.GetDistribution()
		if distribution == nil {
			t.Fatal("应该有分布统计")
		}
		
		expectedPercentage := 1.0 / 3.0 // 33.33%
		tolerance := 0.01             // 1%误差容忍
		
		for server, percentage := range distribution {
			t.Logf("服务器 %s 分布: %.2f%%", server, percentage*100)
			
			if percentage < expectedPercentage-tolerance || 
			   percentage > expectedPercentage+tolerance {
				t.Errorf("服务器 %s 分布 %.2f%% 偏离期望 %.2f%% 超过容忍范围", 
					server, percentage*100, expectedPercentage*100)
			}
		}
		
		// 验证期望分布
		expectedDistribution := balancer.GetExpectedDistribution()
		for server, expected := range expectedDistribution {
			actual := distribution[server]
			if actual < expected-tolerance || actual > expected+tolerance {
				t.Errorf("服务器 %s 实际分布 %.2f%% 与期望 %.2f%% 差异过大", 
					server, actual*100, expected*100)
			}
		}
	})
	
	// 测试用例：不完整轮询的分布
	t.Run("不完整轮询分布", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 只进行5次选择（不完整的两轮）
		for i := 0; i < 5; i++ {
			balancer.Select()
		}
		
		distribution := balancer.GetDistribution()
		stats := balancer.GetStats().(*RoundRobinStats)
		
		// 验证选择次数：server1=2, server2=2, server3=1
		expectedCounts := map[string]int64{
			"server1:8080": 2,
			"server2:8080": 2,
			"server3:8080": 1,
		}
		
		for server, expectedCount := range expectedCounts {
			actualCount := stats.ServerPicks[server]
			if actualCount != expectedCount {
				t.Errorf("服务器 %s 期望被选中 %d 次, 实际 %d 次", 
					server, expectedCount, actualCount)
			}
			
			expectedPercentage := float64(expectedCount) / 5.0
			actualPercentage := distribution[server]
			
			if actualPercentage != expectedPercentage {
				t.Errorf("服务器 %s 期望分布 %.2f%%, 实际 %.2f%%", 
					server, expectedPercentage*100, actualPercentage*100)
			}
		}
	})
}

// TestIndexManagement 测试索引管理功能
func TestIndexManagement(t *testing.T) {
	// 测试用例：手动设置索引
	t.Run("手动设置索引", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 设置索引到第2个位置
		balancer.SetCurrentIndex(2)
		if balancer.GetCurrentIndex() != 2 {
			t.Errorf("期望索引 2, 实际 %d", balancer.GetCurrentIndex())
		}
		
		// 下一次选择应该是第3个服务器（索引2）
		selected := balancer.Select()
		if selected != servers[2] {
			t.Errorf("期望选择 %s, 实际 %s", servers[2], selected)
		}
		
		// 下一次应该回到第1个服务器（索引0）
		selected = balancer.Select()
		if selected != servers[0] {
			t.Errorf("期望选择 %s, 实际 %s", servers[0], selected)
		}
	})
	
	// 测试用例：索引边界处理
	t.Run("索引边界处理", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 测试负数索引
		balancer.SetCurrentIndex(-5)
		if balancer.GetCurrentIndex() != 0 {
			t.Errorf("负数索引应该被设置为0, 实际 %d", balancer.GetCurrentIndex())
		}
		
		// 测试超出范围的索引
		balancer.SetCurrentIndex(10)
		expectedIndex := 10 % len(servers) // 应该是 0
		if balancer.GetCurrentIndex() != expectedIndex {
			t.Errorf("超出范围索引应该取模, 期望 %d, 实际 %d", 
				expectedIndex, balancer.GetCurrentIndex())
		}
		
		// 测试空服务器列表时设置索引
		emptyBalancer := NewRoundRobinBalancer([]string{}, nil)
		emptyBalancer.SetCurrentIndex(5)
		if emptyBalancer.GetCurrentIndex() != 0 {
			t.Errorf("空服务器列表时索引应该是0, 实际 %d", emptyBalancer.GetCurrentIndex())
		}
	})
}

// TestServerListUpdates 测试服务器列表更新功能
func TestServerListUpdates(t *testing.T) {
	// 测试用例：更新服务器列表不重置索引
	t.Run("更新服务器列表保持索引", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080", "server3:8080"}
		config := &RoundRobinConfig{
			ResetOnUpdate: false, // 不重置索引
			EnableStats:   true,
		}
		balancer := NewRoundRobinBalancer(initialServers, config)
		
		// 选择两次，索引应该在位置2
		balancer.Select() // 选择server1，索引变为1
		balancer.Select() // 选择server2，索引变为2
		
		currentIndex := balancer.GetCurrentIndex()
		if currentIndex != 2 {
			t.Errorf("期望当前索引 2, 实际 %d", currentIndex)
		}
		
		// 更新服务器列表（保留原有服务器）
		newServers := []string{"server1:8080", "server2:8080", "server3:8080", "server4:8080"}
		balancer.UpdateServers(newServers)
		
		// 索引应该保持不变
		if balancer.GetCurrentIndex() != currentIndex {
			t.Errorf("更新后期望索引保持 %d, 实际 %d", currentIndex, balancer.GetCurrentIndex())
		}
		
		// 下一次选择应该是server3
		selected := balancer.Select()
		if selected != "server3:8080" {
			t.Errorf("期望选择 server3:8080, 实际 %s", selected)
		}
	})
	
	// 测试用例：更新服务器列表重置索引
	t.Run("更新服务器列表重置索引", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080"}
		config := &RoundRobinConfig{
			ResetOnUpdate: true, // 重置索引
			EnableStats:   true,
		}
		balancer := NewRoundRobinBalancer(initialServers, config)
		
		// 选择一次，索引变为1
		balancer.Select()
		if balancer.GetCurrentIndex() != 1 {
			t.Errorf("期望当前索引 1, 实际 %d", balancer.GetCurrentIndex())
		}
		
		// 更新服务器列表
		newServers := []string{"server3:8080", "server4:8080"}
		balancer.UpdateServers(newServers)
		
		// 索引应该重置为0
		if balancer.GetCurrentIndex() != 0 {
			t.Errorf("重置更新后期望索引 0, 实际 %d", balancer.GetCurrentIndex())
		}
		
		// 下一次选择应该从新列表的第一个开始
		selected := balancer.Select()
		if selected != "server3:8080" {
			t.Errorf("期望选择 server3:8080, 实际 %s", selected)
		}
	})
	
	// 测试用例：缩小服务器列表时索引调整
	t.Run("缩小服务器列表索引调整", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080", "server3:8080", "server4:8080"}
		config := &RoundRobinConfig{ResetOnUpdate: false}
		balancer := NewRoundRobinBalancer(initialServers, config)
		
		// 将索引移动到位置3
		balancer.SetCurrentIndex(3)
		
		// 缩小服务器列表到只有2个服务器
		newServers := []string{"server1:8080", "server2:8080"}
		balancer.UpdateServers(newServers)
		
		// 索引应该被调整到有效范围内或重置为0（取决于实现）
		currentIndex := balancer.GetCurrentIndex()
		if currentIndex >= len(newServers) || currentIndex < 0 {
			t.Errorf("缩小列表后索引 %d 应该在有效范围[0,%d)内", currentIndex, len(newServers))
		}
	})
	
	// 测试用例：统计信息在更新后的保持
	t.Run("更新后统计信息保持", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080"}
		balancer := NewRoundRobinBalancer(initialServers, nil)
		
		// 进行一些选择建立统计信息
		for i := 0; i < 10; i++ {
			balancer.Select()
		}
		
		stats := balancer.GetStats().(*RoundRobinStats)
		server1PicksBefore := stats.ServerPicks["server1:8080"]
		
		// 更新服务器列表（保留server1，移除server2，添加server3）
		newServers := []string{"server1:8080", "server3:8080"}
		balancer.UpdateServers(newServers)
		
		// 验证server1的统计信息被保留
		statsAfter := balancer.GetStats().(*RoundRobinStats)
		server1PicksAfter := statsAfter.ServerPicks["server1:8080"]
		
		if server1PicksAfter != server1PicksBefore {
			t.Errorf("server1统计应该保留: 更新前 %d, 更新后 %d", 
				server1PicksBefore, server1PicksAfter)
		}
		
		// 验证被移除的server2统计信息被清理
		if _, exists := statsAfter.ServerPicks["server2:8080"]; exists {
			t.Errorf("被移除的server2统计信息应该被清理")
		}
		
		// 验证新添加的server3有初始统计信息
		if server3Picks := statsAfter.ServerPicks["server3:8080"]; server3Picks != 0 {
			t.Errorf("新添加的server3应该有初始统计信息0, 实际 %d", server3Picks)
		}
	})
}

// TestRoundRobinReset 测试重置功能
func TestRoundRobinReset(t *testing.T) {
	// 测试用例：完全重置
	t.Run("完全重置", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 进行一些操作
		for i := 0; i < 15; i++ {
			balancer.Select()
		}
		
		// 设置索引到非零位置
		balancer.SetCurrentIndex(1)
		
		// 重置
		balancer.Reset()
		
		// 验证索引重置
		if balancer.GetCurrentIndex() != 0 {
			t.Errorf("重置后期望索引 0, 实际 %d", balancer.GetCurrentIndex())
		}
		
		// 验证统计信息重置
		stats := balancer.GetStats()
		if stats != nil {
			rrStats := stats.(*RoundRobinStats)
			
			if rrStats.TotalSelections != 0 {
				t.Errorf("重置后期望总选择次数 0, 实际 %d", rrStats.TotalSelections)
			}
			
			if rrStats.TotalRounds != 0 {
				t.Errorf("重置后期望总轮数 0, 实际 %d", rrStats.TotalRounds)
			}
			
			for server, picks := range rrStats.ServerPicks {
				if picks != 0 {
					t.Errorf("重置后服务器 %s 选择次数应该是0, 实际 %d", server, picks)
				}
			}
		}
	})
}

// TestRoundRobinConcurrentAccess 测试并发访问安全性
func TestRoundRobinConcurrentAccess(t *testing.T) {
	// 测试用例：并发选择操作
	t.Run("并发选择安全", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		concurrency := 10
		selectionsPerGoroutine := 100
		totalExpected := concurrency * selectionsPerGoroutine
		
		done := make(chan struct{}, concurrency)
		results := make(chan string, totalExpected)
		
		// 启动多个并发选择器
		for i := 0; i < concurrency; i++ {
			go func() {
				defer func() { done <- struct{}{} }()
				
				for j := 0; j < selectionsPerGoroutine; j++ {
					selected := balancer.Select()
					results <- selected
				}
			}()
		}
		
		// 等待所有goroutine完成
		for i := 0; i < concurrency; i++ {
			<-done
		}
		close(results)
		
		// 收集结果
		selectionCounts := make(map[string]int)
		totalReceived := 0
		
		for result := range results {
			if result != "" {
				selectionCounts[result]++
				totalReceived++
			}
		}
		
		// 验证总数
		if totalReceived != totalExpected {
			t.Errorf("期望收到 %d 个结果, 实际 %d", totalExpected, totalReceived)
		}
		
		// 验证没有选择到非法服务器
		for selectedServer := range selectionCounts {
			found := false
			for _, validServer := range servers {
				if selectedServer == validServer {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("选择了无效服务器: %s", selectedServer)
			}
		}
		
		// 在高并发下，分布应该大致均匀（允许一定波动）
		expectedPerServer := totalExpected / len(servers)
		tolerance := expectedPerServer / 5 // 20%容忍度
		
		for server, count := range selectionCounts {
			if count < expectedPerServer-tolerance || count > expectedPerServer+tolerance {
				t.Logf("警告: 服务器 %s 被选中 %d 次, 期望约 %d 次 (并发环境下的正常波动)", 
					server, count, expectedPerServer)
			}
		}
		
		t.Logf("并发测试结果: 总计 %d 次选择", totalReceived)
		for server, count := range selectionCounts {
			percentage := float64(count) / float64(totalReceived) * 100
			t.Logf("  %s: %d 次 (%.1f%%)", server, count, percentage)
		}
	})
}

// TestRoundRobinStringRepresentation 测试字符串表示
func TestRoundRobinStringRepresentation(t *testing.T) {
	// 测试用例：字符串格式
	t.Run("字符串格式验证", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 进行一些选择
		for i := 0; i < 7; i++ { // 3轮多一次
			balancer.Select()
		}
		
		str := balancer.String()
		if str == "" {
			t.Errorf("字符串表示不应该为空")
		}
		
		t.Logf("RoundRobin字符串表示: %s", str)
		
		// 验证包含关键信息
		if !containsSubstring(str, "RoundRobinBalancer") {
			t.Errorf("应该包含类型名称")
		}
		
		// 验证包含服务器数量
		if !containsSubstring(str, "2") {
			t.Errorf("应该包含服务器数量")
		}
	})
}

// 辅助函数：简单的子字符串检查
func containsSubstring(s, substr string) bool {
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestRoundRobinEdgeCases 测试边界情况
func TestRoundRobinEdgeCases(t *testing.T) {
	// 测试用例：禁用统计时的行为
	t.Run("禁用统计", func(t *testing.T) {
		config := &RoundRobinConfig{
			EnableStats: false,
		}
		servers := []string{"server1:8080"}
		balancer := NewRoundRobinBalancer(servers, config)
		
		// 进行选择
		balancer.Select()
		
		// 统计信息应该为nil
		stats := balancer.GetStats()
		if stats != nil {
			t.Errorf("禁用统计时应该返回nil, 实际 %v", stats)
		}
		
		// 分布信息也应该为nil
		distribution := balancer.GetDistribution()
		if distribution != nil {
			t.Errorf("禁用统计时分布应该返回nil, 实际 %v", distribution)
		}
	})
	
	// 测试用例：大量服务器的处理
	t.Run("大量服务器处理", func(t *testing.T) {
		// 创建100个服务器
		var servers []string
		for i := 0; i < 100; i++ {
			servers = append(servers, fmt.Sprintf("server%d:8080", i))
		}
		
		balancer := NewRoundRobinBalancer(servers, nil)
		
		// 进行完整轮询
		selectionMap := make(map[string]bool)
		for i := 0; i < 100; i++ {
			selected := balancer.Select()
			selectionMap[selected] = true
		}
		
		// 验证每个服务器都被选中一次
		if len(selectionMap) != 100 {
			t.Errorf("期望选中100个不同服务器, 实际 %d", len(selectionMap))
		}
		
		// 验证索引回到起始位置
		if balancer.GetCurrentIndex() != 0 {
			t.Errorf("完整轮询后索引应该回到0, 实际 %d", balancer.GetCurrentIndex())
		}
	})
}