// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 负载均衡管理器单元测试 - 验证策略切换和统一管理功能
package balancer

import (
	"testing"
	"time"
)

// TestNewLoadBalancerManager 测试负载均衡管理器的创建和初始化
func TestNewLoadBalancerManager(t *testing.T) {
	// 测试用例：使用默认配置创建管理器
	t.Run("默认配置创建", func(t *testing.T) {
		manager, err := NewLoadBalancerManager(nil)
		if err != nil {
			t.Fatalf("创建负载均衡管理器失败: %v", err)
		}
		
		if manager == nil {
			t.Fatal("负载均衡管理器不应该为nil")
		}
		
		// 验证默认类型是EWMA
		if manager.GetLoadBalancerType() != EWMA {
			t.Errorf("期望默认类型 %s, 实际 %s", EWMA, manager.GetLoadBalancerType())
		}
		
		// 验证初始状态
		if manager.IsStarted() {
			t.Errorf("新创建的管理器不应该已启动")
		}
	})
	
	// 测试用例：使用自定义配置创建管理器
	t.Run("自定义配置创建", func(t *testing.T) {
		config := &LoadBalancerConfig{
			Type:    RoundRobin,
			Servers: []string{"server1:8080", "server2:8080"},
			RoundRobinConfig: &RoundRobinConfig{
				EnableStats:   true,
				ResetOnUpdate: false,
			},
			EnableMetrics: true,
		}
		
		manager, err := NewLoadBalancerManager(config)
		if err != nil {
			t.Fatalf("创建负载均衡管理器失败: %v", err)
		}
		
		// 验证配置应用
		if manager.GetLoadBalancerType() != RoundRobin {
			t.Errorf("期望类型 %s, 实际 %s", RoundRobin, manager.GetLoadBalancerType())
		}
		
		// 验证服务器选择功能
		selected := manager.Select()
		if selected == "" {
			t.Errorf("应该能够选择到服务器")
		}
		
		// 验证选择的服务器在配置的列表中
		found := false
		for _, server := range config.Servers {
			if server == selected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("选择的服务器 %s 不在配置列表中", selected)
		}
	})
	
	// 测试用例：不支持的负载均衡器类型
	t.Run("不支持的负载均衡器类型", func(t *testing.T) {
		config := &LoadBalancerConfig{
			Type:    "unsupported_type",
			Servers: []string{"server1:8080"},
		}
		
		manager, err := NewLoadBalancerManager(config)
		if err == nil {
			t.Errorf("应该返回错误，不支持的类型")
		}
		
		if manager != nil {
			t.Errorf("不支持的类型应该返回nil管理器")
		}
	})
}

// TestLoadBalancerTypeSwitching 测试负载均衡策略切换功能
func TestLoadBalancerTypeSwitching(t *testing.T) {
	// 测试用例：策略切换验证
	t.Run("策略切换功能", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080", "server3:8080"}
		config := &LoadBalancerConfig{
			Type:    EWMA,
			Servers: servers,
		}
		
		manager, err := NewLoadBalancerManager(config)
		if err != nil {
			t.Fatalf("创建管理器失败: %v", err)
		}
		
		// 初始状态验证
		if manager.GetLoadBalancerType() != EWMA {
			t.Errorf("初始类型应该是 %s", EWMA)
		}
		
		// 切换到RoundRobin
		err = manager.SetLoadBalancerType(RoundRobin)
		if err != nil {
			t.Fatalf("切换到RoundRobin失败: %v", err)
		}
		
		if manager.GetLoadBalancerType() != RoundRobin {
			t.Errorf("切换后类型应该是 %s", RoundRobin)
		}
		
		// 验证RoundRobin行为：连续选择应该是轮询的
		selections := make([]string, 6) // 选择6次，应该每个服务器被选中2次
		for i := 0; i < 6; i++ {
			selections[i] = manager.Select()
		}
		
		// 验证轮询模式：前三次选择应该是不同的服务器
		uniqueFirstThree := make(map[string]bool)
		for i := 0; i < 3; i++ {
			uniqueFirstThree[selections[i]] = true
		}
		
		if len(uniqueFirstThree) != 3 {
			t.Errorf("RoundRobin前三次选择应该选择不同服务器，实际选择: %v", selections[:3])
		}
		
		// 切换到Random
		err = manager.SetLoadBalancerType(Random)
		if err != nil {
			t.Fatalf("切换到Random失败: %v", err)
		}
		
		if manager.GetLoadBalancerType() != Random {
			t.Errorf("切换后类型应该是 %s", Random)
		}
		
		// 验证Random行为：应该能正常选择（具体分布无法精确预测）
		randomSelections := make(map[string]int)
		for i := 0; i < 100; i++ {
			selected := manager.Select()
			if selected != "" {
				randomSelections[selected]++
			}
		}
		
		// 验证所有服务器都有机会被选中（随机性测试）
		if len(randomSelections) == 0 {
			t.Errorf("Random负载均衡器应该有选择结果")
		}
		
		// 切换回EWMA
		err = manager.SetLoadBalancerType(EWMA)
		if err != nil {
			t.Fatalf("切换回EWMA失败: %v", err)
		}
		
		if manager.GetLoadBalancerType() != EWMA {
			t.Errorf("最终类型应该是 %s", EWMA)
		}
	})
	
	// 测试用例：切换到相同类型不应该报错
	t.Run("切换到相同类型", func(t *testing.T) {
		manager, _ := NewLoadBalancerManager(nil) // 默认EWMA
		
		err := manager.SetLoadBalancerType(EWMA)
		if err != nil {
			t.Errorf("切换到相同类型不应该报错: %v", err)
		}
	})
	
	// 测试用例：切换到不支持的类型
	t.Run("切换到不支持类型", func(t *testing.T) {
		manager, _ := NewLoadBalancerManager(nil)
		
		err := manager.SetLoadBalancerType("invalid_type")
		if err == nil {
			t.Errorf("切换到不支持类型应该返回错误")
		}
		
		// 验证类型没有改变
		if manager.GetLoadBalancerType() != EWMA {
			t.Errorf("切换失败后类型应该保持不变")
		}
	})
}

// TestManagerLifecycleManagement 测试管理器生命周期管理
func TestManagerLifecycleManagement(t *testing.T) {
	// 测试用例：启动和停止功能
	t.Run("启动停止功能", func(t *testing.T) {
		manager, _ := NewLoadBalancerManager(nil)
		
		// 初始状态应该未启动
		if manager.IsStarted() {
			t.Errorf("初始状态应该未启动")
		}
		
		// 测试启动
		err := manager.Start()
		if err != nil {
			t.Fatalf("启动失败: %v", err)
		}
		
		if !manager.IsStarted() {
			t.Errorf("启动后状态应该是已启动")
		}
		
		// 测试重复启动不报错
		err = manager.Start()
		if err != nil {
			t.Errorf("重复启动不应该报错: %v", err)
		}
		
		// 测试停止
		err = manager.Stop()
		if err != nil {
			t.Fatalf("停止失败: %v", err)
		}
		
		if manager.IsStarted() {
			t.Errorf("停止后状态应该是未启动")
		}
		
		// 测试重复停止不报错
		err = manager.Stop()
		if err != nil {
			t.Errorf("重复停止不应该报错: %v", err)
		}
	})
	
	// 测试用例：生命周期管理与策略切换的交互
	t.Run("生命周期与策略切换交互", func(t *testing.T) {
		config := &LoadBalancerConfig{
			Type:    EWMA,
			Servers: []string{"server1:8080"},
		}
		
		manager, _ := NewLoadBalancerManager(config)
		
		// 启动管理器
		manager.Start()
		
		// 在启动状态下切换策略
		err := manager.SetLoadBalancerType(RoundRobin)
		if err != nil {
			t.Fatalf("启动状态下切换策略失败: %v", err)
		}
		
		// 验证新策略正常工作
		selected := manager.Select()
		if selected == "" {
			t.Errorf("策略切换后应该能正常选择服务器")
		}
		
		// 停止管理器
		manager.Stop()
	})
}

// TestManagerServerManagement 测试服务器列表管理
func TestManagerServerManagement(t *testing.T) {
	// 测试用例：更新服务器列表
	t.Run("更新服务器列表", func(t *testing.T) {
		initialServers := []string{"server1:8080", "server2:8080"}
		config := &LoadBalancerConfig{
			Type:    RoundRobin,
			Servers: initialServers,
		}
		
		manager, _ := NewLoadBalancerManager(config)
		
		// 验证初始服务器选择
		selections := make(map[string]bool)
		for i := 0; i < 10; i++ {
			selected := manager.Select()
			selections[selected] = true
		}
		
		// 应该只选择到初始的两个服务器
		for server := range selections {
			found := false
			for _, initial := range initialServers {
				if server == initial {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("选择了不在初始列表中的服务器: %s", server)
			}
		}
		
		// 更新服务器列表
		newServers := []string{"server2:8080", "server3:8080", "server4:8080"}
		manager.UpdateServers(newServers)
		
		// 验证更新后的服务器选择
		newSelections := make(map[string]bool)
		for i := 0; i < 15; i++ {
			selected := manager.Select()
			newSelections[selected] = true
		}
		
		// 应该只选择到新的服务器列表中的服务器
		for server := range newSelections {
			found := false
			for _, newServer := range newServers {
				if server == newServer {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("选择了不在新列表中的服务器: %s", server)
			}
		}
		
		// 验证server1不再被选择（已被移除）
		if newSelections["server1:8080"] {
			t.Errorf("已移除的server1:8080不应该被选择")
		}
		
		// 验证新服务器被选择
		if !newSelections["server3:8080"] || !newSelections["server4:8080"] {
			t.Errorf("新添加的服务器应该被选择到")
		}
	})
}

// TestLatencyAwareFeatures 测试延迟感知功能
func TestLatencyAwareFeatures(t *testing.T) {
	// 测试用例：EWMA延迟感知功能
	t.Run("EWMA延迟感知", func(t *testing.T) {
		servers := []string{"fast:8080", "slow:8080"}
		config := &LoadBalancerConfig{
			Type:    EWMA,
			Servers: servers,
		}
		
		manager, _ := NewLoadBalancerManager(config)
		
		// 更新不同服务器的延迟
		manager.UpdateLatency("fast:8080", 50*time.Millisecond, nil)
		manager.UpdateLatency("slow:8080", 200*time.Millisecond, nil)
		
		// 多次更新以建立稳定的EWMA值
		for i := 0; i < 20; i++ {
			manager.UpdateLatency("fast:8080", 50*time.Millisecond, nil)
			manager.UpdateLatency("slow:8080", 200*time.Millisecond, nil)
		}
		
		// 统计选择分布
		selections := make(map[string]int)
		totalSelections := 1000
		
		for i := 0; i < totalSelections; i++ {
			selected := manager.Select()
			if selected != "" {
				selections[selected]++
			}
		}
		
		fastCount := selections["fast:8080"]
		slowCount := selections["slow:8080"]
		
		t.Logf("快服务器被选中 %d 次 (%.1f%%)", fastCount, float64(fastCount)/float64(totalSelections)*100)
		t.Logf("慢服务器被选中 %d 次 (%.1f%%)", slowCount, float64(slowCount)/float64(totalSelections)*100)
		
		// 快服务器应该被选择更多次（EWMA权重更高）
		if fastCount <= slowCount {
			t.Errorf("快服务器 %d 次选择应该多于慢服务器 %d 次", fastCount, slowCount)
		}
		
		// 快服务器应该占大部分流量（至少60%）
		fastPercentage := float64(fastCount) / float64(totalSelections) * 100
		if fastPercentage < 60 {
			t.Errorf("快服务器应该占至少60%%的流量，实际 %.1f%%", fastPercentage)
		}
	})
	
	// 测试用例：非延迟感知策略不受延迟更新影响
	t.Run("非延迟感知策略", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		config := &LoadBalancerConfig{
			Type:    RoundRobin,
			Servers: servers,
		}
		
		manager, _ := NewLoadBalancerManager(config)
		
		// 尝试更新延迟（应该被忽略）
		manager.UpdateLatency("server1:8080", 50*time.Millisecond, nil)
		manager.UpdateLatency("server2:8080", 500*time.Millisecond, nil)
		
		// RoundRobin应该仍然均匀分布
		selections := make(map[string]int)
		for i := 0; i < 100; i++ {
			selected := manager.Select()
			if selected != "" {
				selections[selected]++
			}
		}
		
		// 验证大致均匀分布（允许一定误差）
		for server, count := range selections {
			percentage := float64(count) / 100.0 * 100
			t.Logf("RoundRobin %s: %d 次 (%.1f%%)", server, count, percentage)
			
			// 应该在40%-60%范围内（轮询应该相对均匀）
			if percentage < 40 || percentage > 60 {
				t.Errorf("RoundRobin分布应该相对均匀，%s 占比 %.1f%%", server, percentage)
			}
		}
	})
}

// TestManagerStatisticsCollection 测试统计信息收集
func TestManagerStatisticsCollection(t *testing.T) {
	// 测试用例：统计信息获取
	t.Run("统计信息获取", func(t *testing.T) {
		servers := []string{"server1:8080", "server2:8080"}
		config := &LoadBalancerConfig{
			Type:    EWMA,
			Servers: servers,
		}
		
		manager, _ := NewLoadBalancerManager(config)
		
		// 进行一些选择操作
		for i := 0; i < 50; i++ {
			manager.Select()
		}
		
		// 获取统计信息
		stats := manager.GetStats()
		
		if stats == nil {
			t.Fatal("统计信息不应该为nil")
		}
		
		// 验证基本统计信息
		if stats.Type != EWMA {
			t.Errorf("统计类型应该是 %s, 实际 %s", EWMA, stats.Type)
		}
		
		if stats.TotalSelections != 50 {
			t.Errorf("总选择次数应该是 50, 实际 %d", stats.TotalSelections)
		}
		
		if stats.ServersCount != 2 {
			t.Errorf("服务器数量应该是 2, 实际 %d", stats.ServersCount)
		}
		
		if stats.Uptime <= 0 {
			t.Errorf("运行时间应该大于0, 实际 %v", stats.Uptime)
		}
		
		t.Logf("统计信息: 类型=%s, 选择次数=%d, 服务器数=%d, 运行时间=%v", 
			stats.Type, stats.TotalSelections, stats.ServersCount, stats.Uptime)
	})
}

// TestConfigurationParsing 测试配置解析功能
func TestConfigurationParsing(t *testing.T) {
	// 测试用例：负载均衡器类型解析
	t.Run("负载均衡器类型解析", func(t *testing.T) {
		testCases := []struct {
			input    string
			expected LoadBalancerType
			hasError bool
		}{
			{"ewma", EWMA, false},
			{"EWMA", EWMA, false},
			{"roundrobin", RoundRobin, false},
			{"RoundRobin", RoundRobin, false},
			{"round_robin", RoundRobin, false},
			{"rr", RoundRobin, false},
			{"random", Random, false},
			{"Random", Random, false},
			{"rand", Random, false},
			{"weighted_roundrobin", WeightedRoundRobin, false},
			{"wrr", WeightedRoundRobin, false},
			{"invalid", "", true},
			{"", "", true},
		}
		
		for _, tc := range testCases {
			result, err := ParseLoadBalancerType(tc.input)
			
			if tc.hasError {
				if err == nil {
					t.Errorf("输入 %s 应该返回错误", tc.input)
				}
			} else {
				if err != nil {
					t.Errorf("输入 %s 不应该返回错误: %v", tc.input, err)
				}
				
				if result != tc.expected {
					t.Errorf("输入 %s: 期望 %s, 实际 %s", tc.input, tc.expected, result)
				}
			}
		}
	})
	
	// 测试用例：负载均衡器类型验证
	t.Run("负载均衡器类型验证", func(t *testing.T) {
		validTypes := []LoadBalancerType{EWMA, RoundRobin, Random, WeightedRoundRobin}
		invalidTypes := []LoadBalancerType{"invalid", "", "unknown"}
		
		for _, validType := range validTypes {
			if !ValidateLoadBalancerType(validType) {
				t.Errorf("有效类型 %s 应该通过验证", validType)
			}
		}
		
		for _, invalidType := range invalidTypes {
			if ValidateLoadBalancerType(invalidType) {
				t.Errorf("无效类型 %s 不应该通过验证", invalidType)
			}
		}
	})
	
	// 测试用例：支持的类型列表
	t.Run("支持的类型列表", func(t *testing.T) {
		supportedTypes := GetSupportedLoadBalancerTypes()
		
		if len(supportedTypes) == 0 {
			t.Errorf("应该有支持的负载均衡器类型")
		}
		
		// 验证返回的类型都是有效的
		for _, lbType := range supportedTypes {
			if !ValidateLoadBalancerType(lbType) {
				t.Errorf("支持列表中的类型 %s 应该是有效的", lbType)
			}
		}
		
		t.Logf("支持的负载均衡器类型: %v", supportedTypes)
	})
}

// TestManagerStringRepresentation 测试字符串表示
func TestManagerStringRepresentation(t *testing.T) {
	// 测试用例：管理器字符串表示
	t.Run("管理器字符串表示", func(t *testing.T) {
		config := &LoadBalancerConfig{
			Type:    RoundRobin,
			Servers: []string{"server1:8080"},
		}
		
		manager, _ := NewLoadBalancerManager(config)
		
		// 进行一些操作
		for i := 0; i < 5; i++ {
			manager.Select()
		}
		
		// 获取字符串表示
		str := manager.String()
		
		if str == "" {
			t.Errorf("字符串表示不应该为空")
		}
		
		t.Logf("管理器字符串表示: %s", str)
		
		// 验证字符串包含关键信息
		if !contains(str, "LoadBalancerManager") {
			t.Errorf("字符串表示应该包含类型名称")
		}
		
		if !contains(str, "RoundRobin") {
			t.Errorf("字符串表示应该包含负载均衡器类型")
		}
	})
}

// 辅助函数：检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || 
		s[len(s)-len(substr):] == substr || 
		containsMiddle(s, substr))))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}