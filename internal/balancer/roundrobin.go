// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 轮询负载均衡器 - 按顺序循环选择服务器进行负载均衡
package balancer

import (
	"fmt"
	"sync"
	"time"
)

// RoundRobinConfig 轮询负载均衡器配置
type RoundRobinConfig struct {
	// EnableStats 是否启用统计信息收集
	EnableStats bool `json:"enable_stats"`
	
	// ResetOnUpdate 更新服务器列表时是否重置计数器
	ResetOnUpdate bool `json:"reset_on_update"`
}

// DefaultRoundRobinConfig 返回默认的轮询负载均衡器配置
func DefaultRoundRobinConfig() *RoundRobinConfig {
	return &RoundRobinConfig{
		EnableStats:   true,
		ResetOnUpdate: false, // 默认不重置，保持连续性
	}
}

// RoundRobinStats 轮询负载均衡器统计信息
type RoundRobinStats struct {
	// 基本统计
	TotalSelections int64            `json:"total_selections"` // 总选择次数
	ServerPicks     map[string]int64 `json:"server_picks"`     // 每个服务器被选中的次数
	CurrentIndex    int              `json:"current_index"`    // 当前索引位置
	
	// 时间统计
	StartTime  time.Time `json:"start_time"`  // 启动时间
	LastSelect time.Time `json:"last_select"` // 最后选择时间
	
	// 轮询统计
	TotalRounds int64 `json:"total_rounds"` // 总轮询轮数
}

// RoundRobinBalancer 轮询负载均衡器
// 按照固定顺序循环选择服务器，确保请求均匀分布
type RoundRobinBalancer struct {
	config *RoundRobinConfig
	
	// 服务器管理
	mu      sync.RWMutex // 读写锁保护并发访问
	servers []string     // 服务器列表
	current int          // 当前索引位置
	
	// 统计信息
	stats *RoundRobinStats // 统计信息
}

// NewRoundRobinBalancer 创建新的轮询负载均衡器
// servers: 初始服务器列表
// config: 配置参数，传nil使用默认配置
func NewRoundRobinBalancer(servers []string, config *RoundRobinConfig) *RoundRobinBalancer {
	if config == nil {
		config = DefaultRoundRobinConfig()
	}
	
	balancer := &RoundRobinBalancer{
		config:  config,
		servers: make([]string, len(servers)),
		current: 0,
	}
	
	// 复制服务器列表
	copy(balancer.servers, servers)
	
	// 初始化统计信息
	if config.EnableStats {
		balancer.stats = &RoundRobinStats{
			TotalSelections: 0,
			ServerPicks:     make(map[string]int64),
			CurrentIndex:    0,
			StartTime:       time.Now(),
			LastSelect:      time.Time{},
			TotalRounds:     0,
		}
		
		// 初始化服务器选择计数
		for _, server := range servers {
			balancer.stats.ServerPicks[server] = 0
		}
	}
	
	return balancer
}

// Select 选择一个服务器
// 按照轮询算法顺序选择下一个服务器
func (r *RoundRobinBalancer) Select() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if len(r.servers) == 0 {
		return ""
	}
	
	// 获取当前服务器
	selectedServer := r.servers[r.current]
	
	// 更新索引到下一个位置
	r.current = (r.current + 1) % len(r.servers)
	
	// 检查是否完成了一轮
	var completedRound bool
	if r.current == 0 {
		completedRound = true
	}
	
	// 更新统计信息
	if r.config.EnableStats && r.stats != nil {
		r.stats.TotalSelections++
		r.stats.ServerPicks[selectedServer]++
		r.stats.CurrentIndex = r.current
		r.stats.LastSelect = time.Now()
		
		if completedRound {
			r.stats.TotalRounds++
		}
	}
	
	return selectedServer
}

// UpdateServers 更新服务器列表
// servers: 新的服务器列表
func (r *RoundRobinBalancer) UpdateServers(servers []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 更新服务器列表
	r.servers = make([]string, len(servers))
	copy(r.servers, servers)
	
	// 根据配置决定是否重置索引
	if r.config.ResetOnUpdate || r.current >= len(servers) {
		r.current = 0
	} else if len(servers) > 0 {
		// 确保索引在有效范围内
		r.current = r.current % len(servers)
	}
	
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
		r.stats.CurrentIndex = r.current
	}
}

// GetStats 获取统计信息
// 返回统计信息的副本，避免外部修改
func (r *RoundRobinBalancer) GetStats() interface{} {
	if !r.config.EnableStats || r.stats == nil {
		return nil
	}
	
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// 创建副本
	statsCopy := &RoundRobinStats{
		TotalSelections: r.stats.TotalSelections,
		ServerPicks:     make(map[string]int64),
		CurrentIndex:    r.stats.CurrentIndex,
		StartTime:       r.stats.StartTime,
		LastSelect:      r.stats.LastSelect,
		TotalRounds:     r.stats.TotalRounds,
	}
	
	// 复制服务器选择计数
	for server, count := range r.stats.ServerPicks {
		statsCopy.ServerPicks[server] = count
	}
	
	return statsCopy
}

// GetServerCount 获取服务器数量
func (r *RoundRobinBalancer) GetServerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	return len(r.servers)
}

// GetHealthyServerCount 获取健康服务器数量
// 轮询负载均衡器不区分健康状态，返回总数
func (r *RoundRobinBalancer) GetHealthyServerCount() int {
	return r.GetServerCount()
}

// GetCurrentIndex 获取当前索引位置
func (r *RoundRobinBalancer) GetCurrentIndex() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	return r.current
}

// GetNextServer 获取下一个将被选择的服务器（不改变状态）
func (r *RoundRobinBalancer) GetNextServer() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if len(r.servers) == 0 {
		return ""
	}
	
	return r.servers[r.current]
}

// GetServers 获取当前服务器列表
// 返回服务器列表的副本
func (r *RoundRobinBalancer) GetServers() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	result := make([]string, len(r.servers))
	copy(result, r.servers)
	return result
}

// Reset 重置统计信息和索引
// 清空所有统计数据，重置索引到起始位置
func (r *RoundRobinBalancer) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 重置索引
	r.current = 0
	
	// 重置统计信息
	if r.config.EnableStats && r.stats != nil {
		r.stats.TotalSelections = 0
		r.stats.CurrentIndex = 0
		r.stats.StartTime = time.Now()
		r.stats.LastSelect = time.Time{}
		r.stats.TotalRounds = 0
		
		// 重置服务器选择计数
		for server := range r.stats.ServerPicks {
			r.stats.ServerPicks[server] = 0
		}
	}
}

// SetCurrentIndex 设置当前索引位置
// index: 新的索引位置，会自动调整到有效范围内
func (r *RoundRobinBalancer) SetCurrentIndex(index int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if len(r.servers) == 0 {
		r.current = 0
		return
	}
	
	// 确保索引在有效范围内
	if index < 0 {
		r.current = 0
	} else {
		r.current = index % len(r.servers)
	}
	
	// 更新统计信息中的索引
	if r.config.EnableStats && r.stats != nil {
		r.stats.CurrentIndex = r.current
	}
}

// GetDistribution 获取负载分布情况
// 返回每个服务器的选择比例
func (r *RoundRobinBalancer) GetDistribution() map[string]float64 {
	if !r.config.EnableStats || r.stats == nil {
		return nil
	}
	
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	distribution := make(map[string]float64)
	
	if r.stats.TotalSelections == 0 {
		// 没有选择记录，返回理论均匀分布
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

// GetExpectedDistribution 获取期望的负载分布
// 轮询算法的理论分布应该是均匀的
func (r *RoundRobinBalancer) GetExpectedDistribution() map[string]float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	distribution := make(map[string]float64)
	if len(r.servers) == 0 {
		return distribution
	}
	
	evenDistribution := 1.0 / float64(len(r.servers))
	for _, server := range r.servers {
		distribution[server] = evenDistribution
	}
	
	return distribution
}

// String 返回负载均衡器的字符串表示
func (r *RoundRobinBalancer) String() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var selections int64
	var rounds int64
	if r.config.EnableStats && r.stats != nil {
		selections = r.stats.TotalSelections
		rounds = r.stats.TotalRounds
	}
	
	return fmt.Sprintf("RoundRobinBalancer{servers: %d, current: %d, selections: %d, rounds: %d}", 
		len(r.servers), r.current, selections, rounds)
}