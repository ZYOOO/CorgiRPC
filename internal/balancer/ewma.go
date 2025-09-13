// Copyright 2024 CorgiRPC Authors. All rights reserved.
// EWMA负载均衡器 - 基于指数加权移动平均的响应时间负载均衡
package balancer

import (
	"fmt"
	"sync"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/observability"
)

// EWMAConfig EWMA负载均衡器配置
type EWMAConfig struct {
	// Alpha EWMA平滑系数 (0 < α < 1)
	// 较大的α值对新观察值更敏感，较小的α值更平稳
	Alpha float64 `json:"alpha"`
	
	// InitialLatency 初始延迟时间，用于新节点
	// 设置为适中的值，避免新节点获得过多或过少的流量
	InitialLatency time.Duration `json:"initial_latency"`
	
	// MinLatency 最小延迟时间，避免除零错误
	MinLatency time.Duration `json:"min_latency"`
	
	// MaxLatency 最大延迟时间，用于异常值限制
	MaxLatency time.Duration `json:"max_latency"`
	
	// DecayFactor 衰减因子，用于处理长时间未访问的节点
	// 定期衰减权重，避免过时的统计信息影响负载均衡
	DecayFactor float64 `json:"decay_factor"`
	
	// DecayInterval 衰减间隔时间
	DecayInterval time.Duration `json:"decay_interval"`
	
	// EnableMetrics 是否启用指标收集
	EnableMetrics bool `json:"enable_metrics"`
}

// DefaultEWMAConfig 返回EWMA负载均衡器的默认配置
func DefaultEWMAConfig() *EWMAConfig {
	return &EWMAConfig{
		Alpha:          0.1,                  // 较小的α值，更平稳的响应
		InitialLatency: 50 * time.Millisecond, // 50ms初始延迟
		MinLatency:     1 * time.Millisecond,  // 最小1ms
		MaxLatency:     10 * time.Second,      // 最大10秒
		DecayFactor:    0.99,                 // 1%的衰减
		DecayInterval:  30 * time.Second,     // 30秒衰减一次
		EnableMetrics:  true,                 // 默认启用指标
	}
}

// ServerStats 服务器统计信息
// 包含EWMA响应时间计算所需的所有数据
type ServerStats struct {
	// 基本信息
	Addr string `json:"addr"` // 服务器地址
	
	// EWMA响应时间统计
	EWMA        time.Duration `json:"ewma"`         // 当前EWMA响应时间
	Weight      float64       `json:"weight"`       // 基于响应时间计算的权重 (1/rt)
	LastUpdate  time.Time     `json:"last_update"`  // 最后更新时间
	
	// 请求统计
	PickCount     int64 `json:"pick_count"`     // 被选中次数
	TotalRequests int64 `json:"total_requests"` // 总请求数
	TotalErrors   int64 `json:"total_errors"`   // 总错误数
	
	// 响应时间统计
	MinObservedRT time.Duration `json:"min_observed_rt"` // 观察到的最小响应时间
	MaxObservedRT time.Duration `json:"max_observed_rt"` // 观察到的最大响应时间
	LastRT        time.Duration `json:"last_rt"`         // 最近一次响应时间
	
	// 健康状态
	IsHealthy     bool      `json:"is_healthy"`     // 是否健康
	LastError     error     `json:"last_error"`     // 最后一次错误
	LastErrorTime time.Time `json:"last_error_time"` // 最后错误时间
}

// NewServerStats 创建新的服务器统计信息
func NewServerStats(addr string, config *EWMAConfig) *ServerStats {
	now := time.Now()
	return &ServerStats{
		Addr:          addr,
		EWMA:          config.InitialLatency,
		Weight:        1.0 / config.InitialLatency.Seconds(),
		LastUpdate:    now,
		PickCount:     0,
		TotalRequests: 0,
		TotalErrors:   0,
		MinObservedRT: config.MaxLatency, // 初始值设为最大值
		MaxObservedRT: config.MinLatency, // 初始值设为最小值
		LastRT:        config.InitialLatency,
		IsHealthy:     true,
		LastError:     nil,
		LastErrorTime: time.Time{},
	}
}

// EWMABalancer EWMA负载均衡器
// 基于指数加权移动平均的响应时间进行负载均衡，响应时间越低权重越高
type EWMABalancer struct {
	config *EWMAConfig
	
	// 统计信息和状态
	mu    sync.RWMutex              // 读写锁保护并发访问
	stats map[string]*ServerStats  // 服务器统计信息映射
	
	// 服务器列表管理
	servers   []string // 当前可用服务器列表
	totalWeight float64 // 总权重，用于加权随机选择
	
	// 衰减处理
	lastDecay time.Time   // 最后衰减时间
	stopDecay chan struct{} // 停止衰减信号
	
	// 指标收集
	obsManager *observability.Manager // 可观测性管理器
	
	// 生命周期管理
	started bool // 是否已启动
}

// NewEWMABalancer 创建新的EWMA负载均衡器
// servers: 初始服务器列表
// config: 配置参数，传nil使用默认配置
func NewEWMABalancer(servers []string, config *EWMAConfig) *EWMABalancer {
	if config == nil {
		config = DefaultEWMAConfig()
	}
	
	// 创建服务器统计信息
	stats := make(map[string]*ServerStats)
	for _, server := range servers {
		stats[server] = NewServerStats(server, config)
	}
	
	balancer := &EWMABalancer{
		config:      config,
		stats:       stats,
		servers:     make([]string, len(servers)),
		totalWeight: 0,
		lastDecay:   time.Now(),
		stopDecay:   make(chan struct{}),
		obsManager:  observability.GetDefaultManager(),
		started:     false,
	}
	
	// 复制服务器列表
	copy(balancer.servers, servers)
	
	// 计算初始权重
	balancer.updateTotalWeight()
	
	return balancer
}

// Start 启动EWMA负载均衡器
// 启动后台衰减goroutine
func (e *EWMABalancer) Start() {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	if e.started {
		return
	}
	
	e.started = true
	
	// 启动衰减处理goroutine
	go e.decayLoop()
}

// Stop 停止EWMA负载均衡器
func (e *EWMABalancer) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	if !e.started {
		return
	}
	
	e.started = false
	close(e.stopDecay)
}

// Select 选择一个服务器
// 基于权重进行加权随机选择，权重 = 1 / EWMA响应时间
// 返回选中的服务器地址，如果没有可用服务器返回空字符串
func (e *EWMABalancer) Select() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	if len(e.servers) == 0 {
		return ""
	}
	
	// 如果只有一个服务器，直接返回
	if len(e.servers) == 1 {
		addr := e.servers[0]
		e.recordPick(addr)
		return addr
	}
	
	// 加权随机选择
	// 生成0到总权重之间的随机数
	r := e.totalWeight * fastRand()
	
	// 累积权重选择
	var cumulativeWeight float64
	for _, addr := range e.servers {
		if stats, ok := e.stats[addr]; ok && stats.IsHealthy {
			cumulativeWeight += stats.Weight
			if r <= cumulativeWeight {
				e.recordPick(addr)
				return addr
			}
		}
	}
	
	// 降级选择：如果所有服务器都不健康，选择第一个
	if len(e.servers) > 0 {
		addr := e.servers[0]
		e.recordPick(addr)
		return addr
	}
	
	return ""
}

// UpdateLatency 更新服务器响应时间
// server: 服务器地址
// latency: 本次请求的响应时间
// err: 请求错误信息，nil表示成功
func (e *EWMABalancer) UpdateLatency(server string, latency time.Duration, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	stats, ok := e.stats[server]
	if !ok {
		return
	}
	
	now := time.Now()
	
	// 限制延迟时间在合理范围内
	if latency < e.config.MinLatency {
		latency = e.config.MinLatency
	}
	if latency > e.config.MaxLatency {
		latency = e.config.MaxLatency
	}
	
	// 更新EWMA: rt = α*new + (1-α)*old
	if stats.TotalRequests == 0 {
		// 第一次请求，直接使用观察值
		stats.EWMA = latency
	} else {
		// 应用EWMA公式
		oldEWMA := float64(stats.EWMA)
		newLatency := float64(latency)
		newEWMA := e.config.Alpha*newLatency + (1-e.config.Alpha)*oldEWMA
		stats.EWMA = time.Duration(newEWMA)
	}
	
	// 更新权重：权重 = 1 / 响应时间
	stats.Weight = 1.0 / stats.EWMA.Seconds()
	
	// 更新统计信息
	stats.LastRT = latency
	stats.LastUpdate = now
	stats.TotalRequests++
	
	// 更新最小/最大响应时间
	if latency < stats.MinObservedRT {
		stats.MinObservedRT = latency
	}
	if latency > stats.MaxObservedRT {
		stats.MaxObservedRT = latency
	}
	
	// 处理错误情况
	if err != nil {
		stats.TotalErrors++
		stats.LastError = err
		stats.LastErrorTime = now
		
		// 错误率过高时标记为不健康
		errorRate := float64(stats.TotalErrors) / float64(stats.TotalRequests)
		if errorRate > 0.5 && stats.TotalRequests > 10 {
			stats.IsHealthy = false
		}
	} else {
		// 成功请求，如果之前不健康则可能恢复
		if !stats.IsHealthy && stats.TotalRequests > stats.TotalErrors*2 {
			stats.IsHealthy = true
		}
	}
	
	// 更新总权重
	e.updateTotalWeight()
	
	// 记录指标
	if e.config.EnableMetrics && e.obsManager != nil {
		e.recordMetrics(server, stats)
	}
}

// UpdateServers 更新服务器列表
// servers: 新的服务器列表
func (e *EWMABalancer) UpdateServers(servers []string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	// 创建新的服务器集合
	newServerSet := make(map[string]bool)
	for _, server := range servers {
		newServerSet[server] = true
	}
	
	// 移除不再存在的服务器
	for addr := range e.stats {
		if !newServerSet[addr] {
			delete(e.stats, addr)
		}
	}
	
	// 添加新的服务器
	for _, server := range servers {
		if _, exists := e.stats[server]; !exists {
			e.stats[server] = NewServerStats(server, e.config)
		}
	}
	
	// 更新服务器列表
	e.servers = make([]string, len(servers))
	copy(e.servers, servers)
	
	// 重新计算总权重
	e.updateTotalWeight()
}

// GetStats 获取所有服务器的统计信息
// 返回服务器统计信息的副本，避免外部修改
func (e *EWMABalancer) GetStats() map[string]*ServerStats {
	e.mu.RLock()
	defer e.mu.RUnlock()
	
	result := make(map[string]*ServerStats)
	for addr, stats := range e.stats {
		// 创建副本
		statsCopy := *stats
		result[addr] = &statsCopy
	}
	
	return result
}

// GetServerCount 获取服务器数量
func (e *EWMABalancer) GetServerCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	
	return len(e.servers)
}

// GetHealthyServerCount 获取健康服务器数量
func (e *EWMABalancer) GetHealthyServerCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	
	count := 0
	for _, stats := range e.stats {
		if stats.IsHealthy {
			count++
		}
	}
	
	return count
}

// recordPick 记录服务器被选中
func (e *EWMABalancer) recordPick(addr string) {
	if stats, ok := e.stats[addr]; ok {
		stats.PickCount++
	}
}

// updateTotalWeight 更新总权重
func (e *EWMABalancer) updateTotalWeight() {
	e.totalWeight = 0
	for _, stats := range e.stats {
		if stats.IsHealthy {
			e.totalWeight += stats.Weight
		}
	}
}

// recordMetrics 记录指标到可观测性系统
func (e *EWMABalancer) recordMetrics(server string, stats *ServerStats) {
	// 记录pick_count指标
	if metrics := e.obsManager.GetMetrics(); metrics != nil {
		// 这里可以扩展具体的指标记录逻辑
		e.obsManager.RecordLBPick("ewma", server)
	}
}

// decayLoop 衰减处理循环
// 定期对长时间未更新的服务器进行权重衰减
func (e *EWMABalancer) decayLoop() {
	interval := e.config.DecayInterval
	if interval <= 0 {
		interval = 30 * time.Second // 默认30秒
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-e.stopDecay:
			return
		case <-ticker.C:
			e.applyDecay()
		}
	}
}

// applyDecay 应用衰减
func (e *EWMABalancer) applyDecay() {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	now := time.Now()
	decayThreshold := now.Add(-e.config.DecayInterval)
	
	for _, stats := range e.stats {
		// 对长时间未更新的服务器应用衰减
		if stats.LastUpdate.Before(decayThreshold) {
			// 增加EWMA响应时间（降低权重）
			oldEWMA := float64(stats.EWMA)
			newEWMA := oldEWMA / e.config.DecayFactor
			stats.EWMA = time.Duration(newEWMA)
			stats.Weight = 1.0 / stats.EWMA.Seconds()
		}
	}
	
	// 更新总权重
	e.updateTotalWeight()
	e.lastDecay = now
}

// fastRand 快速随机数生成器
// 使用简单的线性同余生成器，避免锁竞争
var rngState uint64 = 1

func fastRand() float64 {
	// 简单的LCG算法
	rngState = rngState*1103515245 + 12345
	return float64(rngState&0x7fffffff) / float64(0x7fffffff)
}

// String 返回负载均衡器的字符串表示
func (e *EWMABalancer) String() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	
	return fmt.Sprintf("EWMABalancer{servers: %d, healthy: %d, totalWeight: %.3f}", 
		len(e.servers), e.GetHealthyServerCount(), e.totalWeight)
}