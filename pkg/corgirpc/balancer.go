// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 负载均衡器功能的公共API包装器

package corgirpc

import (
	"github.com/ZYOOO/CorgiRPC/internal/balancer"
)

// LoadBalancer 负载均衡器接口 - 公共API
type LoadBalancer = balancer.LoadBalancer

// LoadBalancerManager 负载均衡管理器 - 公共API
type LoadBalancerManager = balancer.LoadBalancerManager

// InternalLoadBalancerConfig 内部负载均衡配置 - 公共API
type InternalLoadBalancerConfig = balancer.LoadBalancerConfig

// EWMABalancer EWMA负载均衡器 - 公共API
type EWMABalancer = balancer.EWMABalancer

// RandomBalancer 随机负载均衡器 - 公共API
type RandomBalancer = balancer.RandomBalancer

// RoundRobinBalancer 轮询负载均衡器 - 公共API
type RoundRobinBalancer = balancer.RoundRobinBalancer

// EWMAConfig EWMA配置 - 公共API
type EWMAConfig = balancer.EWMAConfig

// RandomConfig 随机配置 - 公共API
type RandomConfig = balancer.RandomConfig

// RoundRobinConfig 轮询配置 - 公共API
type RoundRobinConfig = balancer.RoundRobinConfig

// NewEWMABalancer 创建EWMA负载均衡器 - 公共API
func NewEWMABalancer(servers []string, config *EWMAConfig) *EWMABalancer {
	return balancer.NewEWMABalancer(servers, config)
}

// NewRandomBalancer 创建随机负载均衡器 - 公共API
func NewRandomBalancer(servers []string, config *RandomConfig) *RandomBalancer {
	return balancer.NewRandomBalancer(servers, config)
}

// NewRoundRobinBalancer 创建轮询负载均衡器 - 公共API
func NewRoundRobinBalancer(servers []string, config *RoundRobinConfig) *RoundRobinBalancer {
	return balancer.NewRoundRobinBalancer(servers, config)
}

// NewLoadBalancerManager 创建负载均衡管理器 - 公共API
func NewLoadBalancerManager(config *InternalLoadBalancerConfig) (*LoadBalancerManager, error) {
	return balancer.NewLoadBalancerManager(config)
}
