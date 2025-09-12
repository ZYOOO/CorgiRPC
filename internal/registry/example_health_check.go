package registry

import (
	"context"
	"fmt"
	"log"
	"time"
)

// ExampleHealthCheck demonstrates the health check functionality
func ExampleHealthCheck() {
	// 创建内存注册中心
	registry := NewMemoryRegistry(nil)
	defer registry.Close()

	// 创建服务实例
	instance := &ServiceInstance{
		ID:       "test-service-1",
		Name:     "test-service",
		Address:  "127.0.0.1",
		Port:     8080,
		Health:   HealthHealthy,
		TTL:      time.Minute,
		Metadata: map[string]string{
			"version": "1.0.0",
		},
	}

	// 注册服务实例
	ctx := context.Background()
	if err := registry.Register(ctx, instance); err != nil {
		log.Fatalf("注册服务实例失败: %v", err)
	}

	fmt.Printf("服务实例注册成功: %s\n", instance.ID)

	// 获取健康检查统计信息
	if registry.healthManager != nil {
		stats := registry.healthManager.GetHealthCheckStats()
		fmt.Printf("健康检查统计: %+v\n", stats)
	}

	// 等待一段时间，观察健康检查
	fmt.Println("等待健康检查运行...")
	time.Sleep(35 * time.Second) // 等待超过一个健康检查周期

	// 再次获取统计信息
	if registry.healthManager != nil {
		stats := registry.healthManager.GetHealthCheckStats()
		fmt.Printf("更新后的健康检查统计: %+v\n", stats)
		
		// 获取特定实例的健康状态
		if status, exists := registry.healthManager.GetInstanceHealth(instance.ID); exists {
			fmt.Printf("实例 %s 的健康状态: %s\n", instance.ID, status)
		}
	}

	// 列出健康的服务实例
	instances, err := registry.List(ctx, "test-service")
	if err != nil {
		log.Printf("获取服务列表失败: %v", err)
		return
	}

	fmt.Printf("找到 %d 个 test-service 实例:\n", len(instances))
	for _, inst := range instances {
		fmt.Printf("- %s (%s:%d) 健康状态: %s\n", 
			inst.ID, inst.Address, inst.Port, inst.Health)
	}
}

// CustomHealthChecker 自定义健康检查器示例
type CustomHealthChecker struct{}

func (c *CustomHealthChecker) Name() string {
	return "custom"
}

func (c *CustomHealthChecker) Check(ctx context.Context, instance *ServiceInstance) HealthStatus {
	// 自定义健康检查逻辑
	// 这里只是示例，实际使用中可以实现复杂的检查逻辑
	if instance.Metadata["custom_health"] == "ok" {
		return HealthHealthy
	}
	return HealthUnhealthy
}

// ExampleCustomHealthChecker demonstrates custom health checker
func ExampleCustomHealthChecker() {

	// 创建健康检查配置
	config := &HealthCheckConfig{
		Interval:         10 * time.Second,
		Timeout:          3 * time.Second,
		FailureThreshold: 2,
		SuccessThreshold: 1,
		EnableTCP:        false,
		EnableHTTP:       false,
	}

	// 创建注册中心
	registryConfig := DefaultMemoryRegistryConfig()
	registryConfig.HealthCheckConfig = config
	registry := NewMemoryRegistry(registryConfig)
	defer registry.Close()

	// 添加自定义健康检查器
	if registry.healthManager != nil {
		registry.healthManager.AddChecker(&CustomHealthChecker{})
	}

	// 创建服务实例
	instance := &ServiceInstance{
		ID:       "custom-service-1",
		Name:     "custom-service",
		Address:  "127.0.0.1",
		Port:     9090,
		Health:   HealthHealthy,
		TTL:      time.Minute,
		Metadata: map[string]string{
			"custom_health": "ok", // 自定义健康标记
		},
	}

	// 注册服务实例
	ctx := context.Background()
	if err := registry.Register(ctx, instance); err != nil {
		log.Fatalf("注册服务实例失败: %v", err)
	}

	fmt.Printf("自定义健康检查示例: 服务实例 %s 已注册\n", instance.ID)

	// 等待健康检查
	time.Sleep(15 * time.Second)

	// 获取实例健康状态
	if registry.healthManager != nil {
		if status, exists := registry.healthManager.GetInstanceHealth(instance.ID); exists {
			fmt.Printf("自定义健康检查结果: 实例 %s 状态为 %s\n", instance.ID, status)
		}
	}
}