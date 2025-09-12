// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 随机负载均衡器 - 随机选择服务器进行负载均衡
package balancer

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// RandomConfig 随机负载均衡器配置
type RandomConfig struct {
	// Seed 随机数种子，0表示使用时间种子
	Seed int64 `json:"seed"`
	
	// EnableStats 是否启用统计信息收集
	EnableStats bool `json:"enable_stats"`
}

// DefaultRandomConfig 返回默认的随机负载均衡器配置
func DefaultRandomConfig() *RandomConfig {
	return &RandomConfig{
		Seed:        0, // 使用时间种子
		EnableStats: true,
	}
}

// RandomStats 随机负载均衡器统计信息
type RandomStats struct {
	// 基本统计
	TotalSelections int64            `json:"total_selections"` // 总选择次数
	ServerPicks     map[string]int64 `json:"server_picks"`     // 每个服务器被选中的次数
	
	// 时间统计
	StartTime  time.Time `json:"start_time"`  // 启动时间
	LastSelect time.Time `json:"last_select"` // 最后选择时间
}

// RandomBalancer 随机负载均衡器
// 使用随机算法选择服务器，适用于服务器性能相近的场景
type RandomBalancer struct {
	config *RandomConfig
	
	// 服务器管理
	mu      sync.RWMutex // 读写锁保护并发访问
	servers []string     // 服务器列表
	
	// 随机数生成器
	rnd *rand.Rand // 随机数生成器实例
	
	// 统计信息
	stats *RandomStats // 统计信息
}

// NewRandomBalancer 创建新的随机负载均衡器
// servers: 初始服务器列表
// config: 配置参数，传nil使用默认配置
func NewRandomBalancer(servers []string, config *RandomConfig) *RandomBalancer {
	if config == nil {
		config = DefaultRandomConfig()
	}
	
	// 设置随机数种子
	seed := config.Seed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	
	balancer := &RandomBalancer{
		config:  config,
		servers: make([]string, len(servers)),
		rnd:     rand.New(rand.NewSource(seed)),
	}
	
	// 复制服务器列表
	copy(balancer.servers, servers)
	
	// 初始化统计信息
	if config.EnableStats {
		balancer.stats = &RandomStats{
			TotalSelections: 0,
			ServerPicks:     make(map[string]int64),
			StartTime:       time.Now(),
			LastSelect:      time.Time{},
		}
		
		// 初始化服务器选择计数
		for _, server := range servers {
			balancer.stats.ServerPicks[server] = 0
		}
	}
	
	return balancer
}

// Select 选择一个服务器
// 使用随机算法从可用服务器中选择一个
func (r *RandomBalancer) Select() string {
	r.mu.RLock()
	serverCount := len(r.servers)
	r.mu.RUnlock()
	
	if serverCount == 0 {
		return ""
	}
	
	// 生成随机索引
	index := r.rnd.Intn(serverCount)
	
	r.mu.RLock()
	var selectedServer string
	if index < len(r.servers) {
		selectedServer = r.servers[index]
	}
	r.mu.RUnlock()
	
	// 更新统计信息
	if selectedServer != "" && r.config.EnableStats && r.stats != nil {
		r.mu.Lock()
		r.stats.TotalSelections++
		r.stats.ServerPicks[selectedServer]++
		r.stats.LastSelect = time.Now()
		r.mu.Unlock()
	}
	
	return selectedServer
}

// UpdateServers 更新服务器列表
// servers: 新的服务器列表
func (r *RandomBalancer) UpdateServers(servers []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 更新服务器列表
	r.servers = make([]string, len(servers))
	copy(r.servers, servers)
	
	// 更新统计信息
	if r.config.EnableStats && r.stats != nil {
		// 保留现有服务器的统计信息
		newServerPicks := make(map[string]int64)
		for _, server := range servers {
			if count, exists := r.stats.ServerPicks[server]; exists {
				newServerPicks[server] = count
			} else {
				newServerPicks[server] = 0
			}
		}
		r.stats.ServerPicks = newServerPicks
	}
}

// GetStats 获取统计信息
// 返回统计信息的副本，避免外部修改
func (r *RandomBalancer) GetStats() interface{} {
	if !r.config.EnableStats || r.stats == nil {
		return nil
	}
	
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// 创建副本
	statsCopy := &RandomStats{
		TotalSelections: r.stats.TotalSelections,
		ServerPicks:     make(map[string]int64),
		StartTime:       r.stats.StartTime,
		LastSelect:      r.stats.LastSelect,
	}
	
	// 复制服务器选择计数
	for server, count := range r.stats.ServerPicks {
		statsCopy.ServerPicks[server] = count
	}
	
	return statsCopy
}

// GetServerCount 获取服务器数量
func (r *RandomBalancer) GetServerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	return len(r.servers)
}

// GetHealthyServerCount 获取健康服务器数量
// 随机负载均衡器不区分健康状态，返回总数
func (r *RandomBalancer) GetHealthyServerCount() int {
	return r.GetServerCount()
}

// GetServers 获取当前服务器列表
// 返回服务器列表的副本
func (r *RandomBalancer) GetServers() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	result := make([]string, len(r.servers))
	copy(result, r.servers)
	return result
}

// Reset 重置统计信息
// 清空所有统计数据，重新开始计数
func (r *RandomBalancer) Reset() {
	if !r.config.EnableStats || r.stats == nil {
		return
	}
	
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.stats.TotalSelections = 0
	r.stats.StartTime = time.Now()
	r.stats.LastSelect = time.Time{}
	
	// 重置服务器选择计数
	for server := range r.stats.ServerPicks {
		r.stats.ServerPicks[server] = 0
	}
}

// GetDistribution 获取负载分布情况
// 返回每个服务器的选择比例
func (r *RandomBalancer) GetDistribution() map[string]float64 {
	if !r.config.EnableStats || r.stats == nil {
		return nil
	}
	
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	distribution := make(map[string]float64)
	
	if r.stats.TotalSelections == 0 {
		// 没有选择记录，返回均匀分布
		evenDistribution := 1.0 / float64(len(r.servers))
		for _, server := range r.servers {
			distribution[server] = evenDistribution
		}
		return distribution
	}
	
	// 计算实际分布比例
	for server, count := range r.stats.ServerPicks {
		distribution[server] = float64(count) / float64(r.stats.TotalSelections)
	}
	
	return distribution
}

// String 返回负载均衡器的字符串表示
func (r *RandomBalancer) String() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var selections int64
	if r.config.EnableStats && r.stats != nil {
		selections = r.stats.TotalSelections
	}
	
	return fmt.Sprintf("RandomBalancer{servers: %d, selections: %d}", 
		len(r.servers), selections)
}