// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 负载均衡管理器 - 统一管理不同负载均衡策略
package balancer

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/observability"
)

// LoadBalancerType 负载均衡策略类型
type LoadBalancerType string

const (
	// EWMA 基于指数加权移动平均的负载均衡
	EWMA LoadBalancerType = "ewma"
	
	// RoundRobin 轮询负载均衡
	RoundRobin LoadBalancerType = "roundrobin"
	
	// Random 随机负载均衡
	Random LoadBalancerType = "random"
	
	// WeightedRoundRobin 加权轮询负载均衡
	WeightedRoundRobin LoadBalancerType = "weighted_roundrobin"
)

// LoadBalancer 负载均衡器接口
// 定义了所有负载均衡器必须实现的基本方法
type LoadBalancer interface {
	// Select 选择一个服务器
	// 返回选中的服务器地址，如果没有可用服务器返回空字符串
	Select() string
	
	// UpdateServers 更新服务器列表
	// servers: 新的服务器列表
	UpdateServers(servers []string)
	
	// String 返回负载均衡器的字符串表示
	String() string
}

// LatencyAwareBalancer 延迟感知负载均衡器接口
// 支持根据响应时间调整负载均衡决策的扩展接口
type LatencyAwareBalancer interface {
	LoadBalancer
	
	// UpdateLatency 更新服务器响应时间
	// server: 服务器地址
	// latency: 响应时间
	// err: 错误信息，nil表示成功
	UpdateLatency(server string, latency time.Duration, err error)
}

// MetricsAwareBalancer 指标感知负载均衡器接口
// 支持获取详细统计信息的扩展接口
type MetricsAwareBalancer interface {
	LoadBalancer
	
	// GetStats 获取服务器统计信息
	GetStats() interface{}
	
	// GetServerCount 获取服务器总数
	GetServerCount() int
	
	// GetHealthyServerCount 获取健康服务器数量
	GetHealthyServerCount() int
}

// LifecycleAwareBalancer 生命周期感知负载均衡器接口
// 支持启动和停止操作的扩展接口
type LifecycleAwareBalancer interface {
	LoadBalancer
	
	// Start 启动负载均衡器
	Start()
	
	// Stop 停止负载均衡器
	Stop()
}

// LoadBalancerConfig 负载均衡器配置
type LoadBalancerConfig struct {
	// Type 负载均衡策略类型
	Type LoadBalancerType `json:"type"`
	
	// Servers 初始服务器列表
	Servers []string `json:"servers"`
	
	// EWMAConfig EWMA负载均衡器的专用配置
	EWMAConfig *EWMAConfig `json:"ewma_config,omitempty"`
	
	// RoundRobinConfig 轮询负载均衡器的专用配置
	RoundRobinConfig *RoundRobinConfig `json:"roundrobin_config,omitempty"`
	
	// RandomConfig 随机负载均衡器的专用配置
	RandomConfig *RandomConfig `json:"random_config,omitempty"`
	
	// EnableMetrics 是否启用指标收集
	EnableMetrics bool `json:"enable_metrics"`
	
	// ObservabilityManager 可观测性管理器
	ObservabilityManager *observability.Manager `json:"-"`
}

// DefaultLoadBalancerConfig 返回默认的负载均衡器配置
func DefaultLoadBalancerConfig() *LoadBalancerConfig {
	return &LoadBalancerConfig{
		Type:                 EWMA,
		Servers:              []string{},
		EWMAConfig:          DefaultEWMAConfig(),
		RoundRobinConfig:    DefaultRoundRobinConfig(),
		RandomConfig:        DefaultRandomConfig(),
		EnableMetrics:       true,
		ObservabilityManager: observability.GetDefaultManager(),
	}
}

// LoadBalancerManager 负载均衡管理器
// 提供统一的负载均衡器创建、管理和切换功能
type LoadBalancerManager struct {
	mu sync.RWMutex // 读写锁保护并发访问
	
	config    *LoadBalancerConfig // 当前配置
	balancer  LoadBalancer        // 当前负载均衡器实例
	
	// 统计信息
	totalSelections int64     // 总选择次数
	startTime       time.Time // 启动时间
	
	// 可观测性
	obsManager *observability.Manager
	
	// 生命周期
	started bool // 是否已启动
}

// NewLoadBalancerManager 创建新的负载均衡管理器
// config: 配置参数，传nil使用默认配置
func NewLoadBalancerManager(config *LoadBalancerConfig) (*LoadBalancerManager, error) {
	if config == nil {
		config = DefaultLoadBalancerConfig()
	}
	
	manager := &LoadBalancerManager{
		config:          config,
		totalSelections: 0,
		startTime:       time.Now(),
		obsManager:      config.ObservabilityManager,
		started:         false,
	}
	
	// 创建初始负载均衡器
	balancer, err := manager.createBalancer(config.Type, config.Servers)
	if err != nil {
		return nil, fmt.Errorf("创建负载均衡器失败: %w", err)
	}
	
	manager.balancer = balancer
	
	return manager, nil
}

// Start 启动负载均衡管理器
func (lbm *LoadBalancerManager) Start() error {
	lbm.mu.Lock()
	defer lbm.mu.Unlock()
	
	if lbm.started {
		return nil
	}
	
	// 启动负载均衡器（如果支持生命周期管理）
	if lifecycleBalancer, ok := lbm.balancer.(LifecycleAwareBalancer); ok {
		lifecycleBalancer.Start()
	}
	
	lbm.started = true
	return nil
}

// Stop 停止负载均衡管理器
func (lbm *LoadBalancerManager) Stop() error {
	lbm.mu.Lock()
	defer lbm.mu.Unlock()
	
	if !lbm.started {
		return nil
	}
	
	// 停止负载均衡器（如果支持生命周期管理）
	if lifecycleBalancer, ok := lbm.balancer.(LifecycleAwareBalancer); ok {
		lifecycleBalancer.Stop()
	}
	
	lbm.started = false
	return nil
}

// Select 选择一个服务器
// 返回选中的服务器地址
func (lbm *LoadBalancerManager) Select() string {
	lbm.mu.RLock()
	balancer := lbm.balancer
	lbm.mu.RUnlock()
	
	if balancer == nil {
		return ""
	}
	
	// 执行选择
	server := balancer.Select()
	
	// 更新统计信息
	if server != "" {
		lbm.mu.Lock()
		lbm.totalSelections++
		lbm.mu.Unlock()
		
		// 记录指标
		if lbm.config.EnableMetrics && lbm.obsManager != nil {
			lbm.obsManager.RecordLBPick(string(lbm.config.Type), server)
		}
	}
	
	return server
}

// UpdateLatency 更新服务器响应时间
// 仅在使用延迟感知负载均衡器时生效
func (lbm *LoadBalancerManager) UpdateLatency(server string, latency time.Duration, err error) {
	lbm.mu.RLock()
	balancer := lbm.balancer
	lbm.mu.RUnlock()
	
	// 检查是否支持延迟感知
	if latencyBalancer, ok := balancer.(LatencyAwareBalancer); ok {
		latencyBalancer.UpdateLatency(server, latency, err)
	}
}

// UpdateServers 更新服务器列表
func (lbm *LoadBalancerManager) UpdateServers(servers []string) {
	lbm.mu.Lock()
	defer lbm.mu.Unlock()
	
	// 更新配置
	lbm.config.Servers = make([]string, len(servers))
	copy(lbm.config.Servers, servers)
	
	// 更新负载均衡器
	if lbm.balancer != nil {
		lbm.balancer.UpdateServers(servers)
	}
}

// SetLoadBalancerType 切换负载均衡策略
func (lbm *LoadBalancerManager) SetLoadBalancerType(lbType LoadBalancerType) error {
	lbm.mu.Lock()
	defer lbm.mu.Unlock()
	
	if lbm.config.Type == lbType {
		return nil // 已经是目标类型
	}
	
	// 停止旧的负载均衡器
	if lbm.started {
		if lifecycleBalancer, ok := lbm.balancer.(LifecycleAwareBalancer); ok {
			lifecycleBalancer.Stop()
		}
	}
	
	// 创建新的负载均衡器
	newBalancer, err := lbm.createBalancer(lbType, lbm.config.Servers)
	if err != nil {
		return fmt.Errorf("切换到 %s 负载均衡器失败: %w", lbType, err)
	}
	
	// 启动新的负载均衡器
	if lbm.started {
		if lifecycleBalancer, ok := newBalancer.(LifecycleAwareBalancer); ok {
			lifecycleBalancer.Start()
		}
	}
	
	// 更新配置和实例
	lbm.config.Type = lbType
	lbm.balancer = newBalancer
	
	return nil
}

// GetLoadBalancerType 获取当前负载均衡策略类型
func (lbm *LoadBalancerManager) GetLoadBalancerType() LoadBalancerType {
	lbm.mu.RLock()
	defer lbm.mu.RUnlock()
	
	return lbm.config.Type
}

// GetStats 获取负载均衡器统计信息
func (lbm *LoadBalancerManager) GetStats() *LoadBalancerStats {
	lbm.mu.RLock()
	config := lbm.config
	balancer := lbm.balancer
	totalSelections := lbm.totalSelections
	startTime := lbm.startTime
	lbm.mu.RUnlock()
	
	stats := &LoadBalancerStats{
		Type:              config.Type,
		TotalSelections:   totalSelections,
		Uptime:            time.Since(startTime),
		ServersCount:      len(config.Servers),
		HealthyServers:    len(config.Servers), // 默认值
		BalancerDetails:   nil,
	}
	
	// 获取详细统计信息
	if metricsBalancer, ok := balancer.(MetricsAwareBalancer); ok {
		stats.ServersCount = metricsBalancer.GetServerCount()
		stats.HealthyServers = metricsBalancer.GetHealthyServerCount()
		stats.BalancerDetails = metricsBalancer.GetStats()
	}
	
	return stats
}

// GetBalancer 获取当前负载均衡器实例
// 返回的接口可以根据需要转换为特定类型
func (lbm *LoadBalancerManager) GetBalancer() LoadBalancer {
	lbm.mu.RLock()
	defer lbm.mu.RUnlock()
	
	return lbm.balancer
}

// IsStarted 检查管理器是否已启动
func (lbm *LoadBalancerManager) IsStarted() bool {
	lbm.mu.RLock()
	defer lbm.mu.RUnlock()
	
	return lbm.started
}

// createBalancer 创建指定类型的负载均衡器
func (lbm *LoadBalancerManager) createBalancer(lbType LoadBalancerType, servers []string) (LoadBalancer, error) {
	switch lbType {
	case EWMA:
		config := lbm.config.EWMAConfig
		if config == nil {
			config = DefaultEWMAConfig()
		}
		return NewEWMABalancer(servers, config), nil
		
	case RoundRobin:
		config := lbm.config.RoundRobinConfig
		if config == nil {
			config = DefaultRoundRobinConfig()
		}
		return NewRoundRobinBalancer(servers, config), nil
		
	case Random:
		config := lbm.config.RandomConfig
		if config == nil {
			config = DefaultRandomConfig()
		}
		return NewRandomBalancer(servers, config), nil
		
	default:
		return nil, fmt.Errorf("不支持的负载均衡器类型: %s", lbType)
	}
}

// LoadBalancerStats 负载均衡器统计信息
type LoadBalancerStats struct {
	Type              LoadBalancerType `json:"type"`               // 负载均衡器类型
	TotalSelections   int64            `json:"total_selections"`   // 总选择次数
	Uptime            time.Duration    `json:"uptime"`             // 运行时间
	ServersCount      int              `json:"servers_count"`      // 服务器总数
	HealthyServers    int              `json:"healthy_servers"`    // 健康服务器数
	BalancerDetails   interface{}      `json:"balancer_details"`   // 负载均衡器特定的详细信息
}

// String 返回负载均衡管理器的字符串表示
func (lbm *LoadBalancerManager) String() string {
	lbm.mu.RLock()
	defer lbm.mu.RUnlock()
	
	balancerStr := "nil"
	if lbm.balancer != nil {
		balancerStr = lbm.balancer.String()
	}
	
	return fmt.Sprintf("LoadBalancerManager{type: %s, selections: %d, uptime: %v, balancer: %s}", 
		lbm.config.Type, lbm.totalSelections, time.Since(lbm.startTime), balancerStr)
}

// 全局便利函数

// ParseLoadBalancerType 解析负载均衡器类型字符串
// 支持不区分大小写的解析
func ParseLoadBalancerType(typeStr string) (LoadBalancerType, error) {
	switch strings.ToLower(typeStr) {
	case "ewma":
		return EWMA, nil
	case "roundrobin", "round_robin", "rr":
		return RoundRobin, nil
	case "random", "rand":
		return Random, nil
	case "weighted_roundrobin", "wrr":
		return WeightedRoundRobin, nil
	default:
		return "", fmt.Errorf("未知的负载均衡器类型: %s", typeStr)
	}
}

// ValidateLoadBalancerType 验证负载均衡器类型是否有效
func ValidateLoadBalancerType(lbType LoadBalancerType) bool {
	switch lbType {
	case EWMA, RoundRobin, Random, WeightedRoundRobin:
		return true
	default:
		return false
	}
}

// GetSupportedLoadBalancerTypes 获取支持的负载均衡器类型列表
func GetSupportedLoadBalancerTypes() []LoadBalancerType {
	return []LoadBalancerType{EWMA, RoundRobin, Random}
}