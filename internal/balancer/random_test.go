// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 随机负载均衡器单元测试 - 验证随机选择算法和分布统计
package balancer

import (
	"fmt"
	"math"
	"testing"
	"time"
)

// TestNewRandomBalancer 测试随机负载均衡器的创建和初始化
func TestNewRandomBalancer(t *testing.T) {
	// 测试用例：基本创建功能
	t.Run("基本创建功能", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		if balancer == nil {
			t.Fatal("随机负载均衡器创建失败")
		}
		
		// 验证服务器数量
		if balancer.GetServerCount() != len(servers) {
			t.Errorf("期望服务器数量 %d, 实际 %d", len(servers), balancer.GetServerCount())
		}
		
		// 验证健康服务器数量（随机负载均衡器不区分健康状态）
		if balancer.GetHealthyServerCount() != len(servers) {
			t.Errorf("期望健康服务器数量 %d, 实际 %d", 
				len(servers), balancer.GetHealthyServerCount())
		}
	})
	
	// 测试用例：自定义配置创建
	t.Run("自定义配置创建", func(t *testing.T) {
		config := &RandomConfig{
			Seed:        12345, // 固定种子便于测试
			EnableStats: true,
		}
		
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(servers, config)
		
		if balancer.config.Seed != 12345 {
			t.Errorf("期望种子 12345, 实际 %d", balancer.config.Seed)
		}
		
		if !balancer.config.EnableStats {
			t.Errorf("期望启用统计")
		}
		
		// 验证统计信息初始化
		stats := balancer.GetStats()
		if stats == nil {
			t.Errorf("启用统计时应该有统计信息")
		}
	})
	
	// 测试用例：默认配置
	t.Run("默认配置", func(t *testing.T) {
		servers := []string{"server1:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		// 应该使用默认配置
		if balancer.config == nil {
			t.Errorf("应该有默认配置")
		}
		
		// 默认应该启用统计
		if !balancer.config.EnableStats {
			t.Errorf("默认应该启用统计")
		}
		
		// 默认种子应该是0（使用时间种子）
		if balancer.config.Seed != 0 {
			t.Errorf("默认种子应该是0, 实际 %d", balancer.config.Seed)
		}
	})
	
	// 测试用例：空服务器列表
	t.Run("空服务器列表", func(t *testing.T) {
		balancer := NewRandomBalancer([]string{}, nil)
		
		if balancer.GetServerCount() != 0 {
			t.Errorf("期望服务器数量 0, 实际 %d", balancer.GetServerCount())
		}
		
		selected := balancer.Select()
		if selected != "" {
			t.Errorf("空服务器列表应该返回空字符串, 实际 %s", selected)
		}
	})
}

// TestRandomSelection 测试随机选择算法
func TestRandomSelection(t *testing.T) {
	// 测试用例：固定种子的可重现性
	t.Run("固定种子可重现性", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		seed := int64(42)
		
		// 创建两个使用相同种子的负载均衡器
		config1 := &RandomConfig{Seed: seed, EnableStats: true}
		config2 := &RandomConfig{Seed: seed, EnableStats: true}
		
		balancer1 := NewRandomBalancer(servers, config1)
		balancer2 := NewRandomBalancer(servers, config2)
		
		// 进行相同次数的选择，结果应该完全一致
		selections1 := make([]string, 20)
		selections2 := make([]string, 20)
		
		for i := 0; i < 20; i++ {
			selections1[i] = balancer1.Select()
			selections2[i] = balancer2.Select()
		}
		
		// 验证序列完全一致
		for i := 0; i < 20; i++ {
			if selections1[i] != selections2[i] {
				t.Errorf("第 %d 次选择不一致: balancer1=%s, balancer2=%s", 
					i+1, selections1[i], selections2[i])
			}
		}
		
		t.Logf("固定种子序列前10次: %v", selections1[:10])
	})
	
	// 测试用例：单个服务器始终返回
	t.Run("单个服务器", func(t *testing.T) {
		servers := []string{"only-server:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		// 多次选择都应该返回同一个服务器
		for i := 0; i < 10; i++ {
			selected := balancer.Select()
			if selected != servers[0] {
				t.Errorf("第 %d 次选择: 期望 %s, 实际 %s", 
					i+1, servers[0], selected)
			}
		}
	})
	
	// 测试用例：所有服务器都有机会被选中
	t.Run("覆盖性测试", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		selectedServers := make(map[string]bool)
		maxAttempts := 1000 // 在1000次选择内，所有服务器都应该被选中
		
		for i := 0; i < maxAttempts; i++ {
			selected := balancer.Select()
			if selected != "" {
				selectedServers[selected] = true
			}
			
			// 如果所有服务器都被选中，提前结束
			if len(selectedServers) == len(servers) {
				t.Logf("在第 %d 次选择后覆盖了所有服务器", i+1)
				break
			}
		}
		
		// 验证所有服务器都被选中
		for _, server := range servers {
			if !selectedServers[server] {
				t.Errorf("服务器 %s 在 %d 次选择中从未被选中", server, maxAttempts)
			}
		}
		
		if len(selectedServers) != len(servers) {
			t.Errorf("期望选中 %d 个服务器, 实际 %d", len(servers), len(selectedServers))
		}
	})
}

// TestRandomDistribution 测试随机分布特性
func TestRandomDistribution(t *testing.T) {
	// 测试用例：大样本下的近似均匀分布
	t.Run("大样本均匀分布", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		sampleSize := 10000
		selectionCounts := make(map[string]int)
		
		// 进行大量选择
		for i := 0; i < sampleSize; i++ {
			selected := balancer.Select()
			if selected != "" {
				selectionCounts[selected]++
			}
		}
		
		// 计算分布统计
		expectedPerServer := float64(sampleSize) / float64(len(servers))
		tolerance := expectedPerServer * 0.1 // 10%容忍度
		
		for server, count := range selectionCounts {
			percentage := float64(count) / float64(sampleSize) * 100
			t.Logf("服务器 %s: %d 次 (%.2f%%)", server, count, percentage)
			
			// 验证分布在合理范围内
			if math.Abs(float64(count)-expectedPerServer) > tolerance {
				t.Errorf("服务器 %s 分布偏离期望: 实际 %d, 期望约 %.0f", 
					server, count, expectedPerServer)
			}
		}
		
		// 验证总数
		totalSelections := 0
		for _, count := range selectionCounts {
			totalSelections += count
		}
		if totalSelections != sampleSize {
			t.Errorf("总选择次数 %d 不等于样本大小 %d", totalSelections, sampleSize)
		}
	})
	
	// 测试用例：分布统计获取
	t.Run("分布统计获取", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		// 进行一些选择
		for i := 0; i < 1000; i++ {
			balancer.Select()
		}
		
		// 获取分布
		distribution := balancer.GetDistribution()
		if distribution == nil {
			t.Fatal("应该有分布统计")
		}
		
		// 验证分布总和为1
		totalDistribution := 0.0
		for server, percentage := range distribution {
			if percentage < 0 || percentage > 1 {
				t.Errorf("服务器 %s 分布比例 %f 不在[0,1]范围内", server, percentage)
			}
			totalDistribution += percentage
			t.Logf("服务器 %s 分布: %.2f%%", server, percentage*100)
		}
		
		// 总分布应该接近1（允许浮点误差）
		if math.Abs(totalDistribution-1.0) > 0.001 {
			t.Errorf("总分布 %f 应该接近1.0", totalDistribution)
		}
	})
	
	// 测试用例：零选择时的理论分布
	t.Run("零选择理论分布", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		// 不进行任何选择，直接获取分布
		distribution := balancer.GetDistribution()
		if distribution == nil {
			t.Fatal("零选择时也应该有理论分布")
		}
		
		expectedDistribution := 1.0 / float64(len(servers))
		for server, percentage := range distribution {
			if math.Abs(percentage-expectedDistribution) > 0.001 {
				t.Errorf("服务器 %s 理论分布 %f 应该等于 %f", 
					server, percentage, expectedDistribution)
			}
		}
	})
}

// TestRandomStatisticsCollection 测试统计信息收集
func TestRandomStatisticsCollection(t *testing.T) {
	// 测试用例：详细统计信息验证
	t.Run("详细统计验证", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		startTime := time.Now()
		
		// 进行指定次数选择
		totalSelections := 100
		for i := 0; i < totalSelections; i++ {
			balancer.Select()
			// 模拟一些时间间隔
			time.Sleep(1 * time.Millisecond)
		}
		
		stats := balancer.GetStats()
		if stats == nil {
			t.Fatal("应该有统计信息")
		}
		
		randomStats := stats.(*RandomStats)
		
		// 验证总选择次数
		if randomStats.TotalSelections != int64(totalSelections) {
			t.Errorf("期望总选择次数 %d, 实际 %d", 
				totalSelections, randomStats.TotalSelections)
		}
		
		// 验证开始时间
		if randomStats.StartTime.Before(startTime) {
			t.Errorf("开始时间应该在测试开始之后")
		}
		
		// 验证最后选择时间
		if randomStats.LastSelect.IsZero() {
			t.Errorf("最后选择时间不应该为零")
		}
		
		if randomStats.LastSelect.Before(randomStats.StartTime) {
			t.Errorf("最后选择时间应该在开始时间之后")
		}
		
		// 验证服务器选择计数总和
		totalPicks := int64(0)
		for server, picks := range randomStats.ServerPicks {
			if picks < 0 {
				t.Errorf("服务器 %s 选择次数不能为负: %d", server, picks)
			}
			totalPicks += picks
			t.Logf("服务器 %s 被选中 %d 次", server, picks)
		}
		
		if totalPicks != int64(totalSelections) {
			t.Errorf("服务器选择总次数 %d 不等于总选择次数 %d", 
				totalPicks, totalSelections)
		}
	})
	
	// 测试用例：统计信息副本安全性
	t.Run("统计信息副本安全", func(t *testing.T) {
		servers := []string{"server1:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		balancer.Select()
		
		// 获取统计信息
		stats1 := balancer.GetStats()
		stats2 := balancer.GetStats()
		
		if stats1 == stats2 {
			t.Errorf("应该返回不同的统计信息实例（副本）")
		}
		
		randomStats1 := stats1.(*RandomStats)
		randomStats2 := stats2.(*RandomStats)
		
		// 修改第一个副本不应该影响第二个
		randomStats1.TotalSelections = 9999
		
		if randomStats2.TotalSelections == 9999 {
			t.Errorf("修改统计副本不应该影响其他副本")
		}
		
		// 修改ServerPicks映射
		randomStats1.ServerPicks["server1:8080"] = 9999
		if randomStats2.ServerPicks["server1:8080"] == 9999 {
			t.Errorf("修改统计副本的ServerPicks不应该影响其他副本")
		}
	})
}

// TestRandomServerManagement 测试服务器管理功能
func TestRandomServerManagement(t *testing.T) {
	// 测试用例：服务器列表更新
	t.Run("服务器列表更新", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(initialServers, nil)
		
		// 进行一些选择建立统计信息
		for i := 0; i < 50; i++ {
			balancer.Select()
		}
		
		stats := balancer.GetStats().(*RandomStats)
		server1PicksBefore := stats.ServerPicks["server1:8080"]
		
		// 更新服务器列表：保留server1，移除server2，添加server3
		newServers := []string{"server1:8080", "server3:8080"}
		balancer.UpdateServers(newServers)
		
		// 验证服务器数量更新
		if balancer.GetServerCount() != 2 {
			t.Errorf("更新后期望服务器数量 2, 实际 %d", balancer.GetServerCount())
		}
		
		// 验证只选择新列表中的服务器
		validSelections := make(map[string]bool)
		for _, server := range newServers {
			validSelections[server] = true
		}
		
		for i := 0; i < 100; i++ {
			selected := balancer.Select()
			if selected != "" && !validSelections[selected] {
				t.Errorf("选择了不在新列表中的服务器: %s", selected)
			}
		}
		
		// 验证统计信息处理
		updatedStats := balancer.GetStats().(*RandomStats)
		
		// server1的统计应该保留
		if updatedStats.ServerPicks["server1:8080"] != server1PicksBefore {
			t.Errorf("server1统计应该保留: 更新前 %d, 更新后 %d", 
				server1PicksBefore, updatedStats.ServerPicks["server1:8080"])
		}
		
		// server2的统计应该被移除
		if _, exists := updatedStats.ServerPicks["server2:8080"]; exists {
			t.Errorf("被移除的server2统计应该被清理")
		}
		
		// server3应该有统计信息（可能已被选中）
		if _, exists := updatedStats.ServerPicks["server3:8080"]; !exists {
			t.Errorf("新添加的server3应该有统计信息")
		}
		
		// server3的选择次数应该是非负数
		server3Picks := updatedStats.ServerPicks["server3:8080"]
		if server3Picks < 0 {
			t.Errorf("server3选择次数不应该为负: %d", server3Picks)
		}
	})
	
	// 测试用例：获取服务器列表
	t.Run("获取服务器列表", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		retrievedServers := balancer.GetServers()
		
		// 验证长度
		if len(retrievedServers) != len(servers) {
			t.Errorf("期望服务器列表长度 %d, 实际 %d", 
				len(servers), len(retrievedServers))
		}
		
		// 验证内容（顺序可能不同，但内容应该一致）
		serverSet := make(map[string]bool)
		for _, server := range servers {
			serverSet[server] = true
		}
		
		for _, retrieved := range retrievedServers {
			if !serverSet[retrieved] {
				t.Errorf("返回了不在原列表中的服务器: %s", retrieved)
			}
		}
		
		// 验证返回的是副本（修改不影响原始）
		retrievedServers[0] = "modified:8080"
		
		// 原始负载均衡器不应该受影响
		currentServers := balancer.GetServers()
		if currentServers[0] == "modified:8080" {
			t.Errorf("修改返回的服务器列表不应该影响负载均衡器内部状态")
		}
	})
}

// TestRandomReset 测试重置功能
func TestRandomReset(t *testing.T) {
	// 测试用例：统计信息重置
	t.Run("统计信息重置", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		// 进行一些选择
		for i := 0; i < 100; i++ {
			balancer.Select()
		}
		
		// 验证有统计信息
		stats := balancer.GetStats().(*RandomStats)
		if stats.TotalSelections == 0 {
			t.Errorf("重置前应该有选择统计")
		}
		
		originalStartTime := stats.StartTime
		
		// 等待一小段时间确保时间差异
		time.Sleep(10 * time.Millisecond)
		
		// 重置
		balancer.Reset()
		
		// 验证重置后的统计
		resetStats := balancer.GetStats().(*RandomStats)
		
		if resetStats.TotalSelections != 0 {
			t.Errorf("重置后总选择次数应该是0, 实际 %d", resetStats.TotalSelections)
		}
		
		if resetStats.StartTime.Before(originalStartTime) || 
		   resetStats.StartTime.Equal(originalStartTime) {
			t.Errorf("重置后开始时间应该更新")
		}
		
		if !resetStats.LastSelect.IsZero() {
			t.Errorf("重置后最后选择时间应该是零值, 实际 %v", resetStats.LastSelect)
		}
		
		// 验证所有服务器的选择计数被重置
		for server, count := range resetStats.ServerPicks {
			if count != 0 {
				t.Errorf("重置后服务器 %s 选择次数应该是0, 实际 %d", server, count)
			}
		}
	})
	
	// 测试用例：禁用统计时的重置
	t.Run("禁用统计时重置", func(t *testing.T) {
		config := &RandomConfig{EnableStats: false}
		balancer := NewRandomBalancer([]string{"server1:8080"}, config)
		
		balancer.Select()
		balancer.Reset() // 不应该崩溃
		
		stats := balancer.GetStats()
		if stats != nil {
			t.Errorf("禁用统计时Reset后仍应该返回nil")
		}
	})
}

// TestDisabledStatistics 测试禁用统计的行为
func TestDisabledStatistics(t *testing.T) {
	// 测试用例：禁用统计时的行为
	t.Run("禁用统计行为", func(t *testing.T) {
		config := &RandomConfig{
			EnableStats: false,
		}
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(servers, config)
		
		// 进行选择
		for i := 0; i < 10; i++ {
			selected := balancer.Select()
			if selected == "" {
				t.Errorf("禁用统计不应该影响选择功能")
			}
		}
		
		// 所有统计相关方法应该返回nil
		if stats := balancer.GetStats(); stats != nil {
			t.Errorf("禁用统计时GetStats应该返回nil, 实际 %v", stats)
		}
		
		if distribution := balancer.GetDistribution(); distribution != nil {
			t.Errorf("禁用统计时GetDistribution应该返回nil, 实际 %v", distribution)
		}
		
		// Reset应该不报错
		balancer.Reset()
	})
}

// TestRandomConcurrentAccess 测试并发访问安全性
func TestRandomConcurrentAccess(t *testing.T) {
	// 测试用例：并发选择和更新
	t.Run("并发选择安全", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		concurrency := 10
		selectionsPerGoroutine := 100
		totalExpected := concurrency * selectionsPerGoroutine
		
		done := make(chan struct{}, concurrency)
		results := make(chan string, totalExpected)
		
		// 启动并发选择器
		for i := 0; i < concurrency; i++ {
			go func() {
				defer func() { done <- struct{}{} }()
				
				for j := 0; j < selectionsPerGoroutine; j++ {
					selected := balancer.Select()
					results <- selected
				}
			}()
		}
		
		// 等待完成
		for i := 0; i < concurrency; i++ {
			<-done
		}
		close(results)
		
		// 统计结果
		selectionCounts := make(map[string]int)
		totalReceived := 0
		
		for result := range results {
			if result != "" {
				selectionCounts[result]++
				totalReceived++
			}
		}
		
		// 验证
		if totalReceived != totalExpected {
			t.Errorf("期望收到 %d 个结果, 实际 %d", totalExpected, totalReceived)
		}
		
		// 验证没有选择到无效服务器
		validServers := make(map[string]bool)
		for _, server := range servers {
			validServers[server] = true
		}
		
		for selectedServer := range selectionCounts {
			if !validServers[selectedServer] {
				t.Errorf("选择了无效服务器: %s", selectedServer)
			}
		}
		
		t.Logf("并发测试结果: 总计 %d 次选择", totalReceived)
		for server, count := range selectionCounts {
			percentage := float64(count) / float64(totalReceived) * 100
			t.Logf("  %s: %d 次 (%.1f%%)", server, count, percentage)
		}
	})
	
	// 测试用例：并发更新服务器列表
	t.Run("并发更新服务器", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(initialServers, nil)
		
		// 启动选择器
		done := make(chan struct{})
		go func() {
			defer close(done)
			for i := 0; i < 1000; i++ {
				balancer.Select()
			}
		}()
		
		// 并发更新服务器列表
		updateDone := make(chan struct{})
		go func() {
			defer close(updateDone)
			for i := 0; i < 10; i++ {
				newServers := []string{
					fmt.Sprintf("server%d:8080", i),
					fmt.Sprintf("server%d:8080", i+10),
				}
				balancer.UpdateServers(newServers)
				time.Sleep(10 * time.Millisecond)
			}
		}()
		
		// 等待完成
		<-done
		<-updateDone
		
		// 验证最终状态
		finalCount := balancer.GetServerCount()
		if finalCount != 2 {
			t.Errorf("最终服务器数量应该是2, 实际 %d", finalCount)
		}
		
		t.Logf("并发更新测试完成，最终服务器数量: %d", finalCount)
	})
}

// TestRandomStringRepresentation 测试字符串表示
func TestRandomStringRepresentation(t *testing.T) {
	// 测试用例：字符串格式验证
	t.Run("字符串格式", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		balancer := NewRandomBalancer(servers, nil)
		
		// 进行一些选择
		for i := 0; i < 50; i++ {
			balancer.Select()
		}
		
		str := balancer.String()
		if str == "" {
			t.Errorf("字符串表示不应该为空")
		}
		
		t.Logf("Random字符串表示: %s", str)
		
		// 验证包含关键信息
		if !stringContains(str, "RandomBalancer") {
			t.Errorf("应该包含类型名称")
		}
		
		if !stringContains(str, "2") {
			t.Errorf("应该包含服务器数量")
		}
		
		if !stringContains(str, "50") {
			t.Errorf("应该包含选择次数")
		}
	})
	
	// 测试用例：禁用统计时的字符串表示
	t.Run("禁用统计字符串", func(t *testing.T) {
		config := &RandomConfig{EnableStats: false}
		balancer := NewRandomBalancer([]string{"server1:8080"}, config)
		
		balancer.Select()
		
		str := balancer.String()
		t.Logf("禁用统计时字符串表示: %s", str)
		
		// 应该显示选择次数为0（因为没有统计）
		if !stringContains(str, "0") {
			t.Errorf("禁用统计时应该显示0选择次数")
		}
	})
}

// 辅助函数：字符串包含检查
func stringContains(s, substr string) bool {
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

// TestRandomEdgeCases 测试边界情况
func TestRandomEdgeCases(t *testing.T) {
	// 测试用例：大量服务器
	t.Run("大量服务器", func(t *testing.T) {
		var servers []string
		for i := 0; i < 1000; i++ {
			servers = append(servers, fmt.Sprintf("server%d:8080", i))
		}
		
		balancer := NewRandomBalancer(servers, nil)
		
		if balancer.GetServerCount() != 1000 {
			t.Errorf("期望服务器数量 1000, 实际 %d", balancer.GetServerCount())
		}
		
		// 进行选择应该正常工作
		selected := balancer.Select()
		if selected == "" {
			t.Errorf("大量服务器时选择不应该为空")
		}
		
		// 验证选择的服务器在列表中
		found := false
		for _, server := range servers {
			if server == selected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("选择的服务器不在服务器列表中")
		}
	})
	
	// 测试用例：频繁更新服务器列表
	t.Run("频繁服务器更新", func(t *testing.T) {
		balancer := NewRandomBalancer([]string{"initial:8080"}, nil)
		
		// 频繁更新服务器列表
		for i := 0; i < 100; i++ {
			servers := []string{fmt.Sprintf("server%d:8080", i)}
			balancer.UpdateServers(servers)
			
			// 每次更新后都应该能正常选择
			selected := balancer.Select()
			if selected != servers[0] {
				t.Errorf("更新 %d 后期望选择 %s, 实际 %s", 
					i, servers[0], selected)
			}
		}
	})
}