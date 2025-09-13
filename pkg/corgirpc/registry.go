// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 服务注册发现功能的公共API包装器

package corgirpc

import (
	"github.com/ZYOOO/CorgiRPC/internal/registry"
)

// Registry 服务注册发现接口 - 公共API
type Registry = registry.Registry

// MemoryRegistry 内存注册中心 - 公共API  
type MemoryRegistry = registry.MemoryRegistry

// EtcdRegistry ETCD注册中心 - 公共API
type EtcdRegistry = registry.EtcdRegistry

// ServiceInstance 服务实例信息 - 公共API
type ServiceInstance = registry.ServiceInstance

// HealthChecker 健康检查器 - 公共API
type HealthChecker = registry.HealthChecker

// MemoryRegistryConfig 内存注册中心配置 - 公共API
type MemoryRegistryConfig = registry.MemoryRegistryConfig

// EtcdRegistryConfig ETCD注册中心配置 - 公共API
type EtcdRegistryConfig = registry.EtcdRegistryConfig

// NewMemoryRegistry 创建内存注册中心 - 公共API
func NewMemoryRegistry(config *MemoryRegistryConfig) *MemoryRegistry {
	return registry.NewMemoryRegistry(config)
}

// NewEtcdRegistry 创建ETCD注册中心 - 公共API
func NewEtcdRegistry(config *EtcdRegistryConfig) (*EtcdRegistry, error) {
	return registry.NewEtcdRegistry(config)
}