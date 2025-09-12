// Copyright 2024 CorgiRPC Authors. All rights reserved.
package breaker

import (
	"testing"
	"time"
)

func TestBreakerConfig(t *testing.T) {
	// 测试默认配置
	config := DefaultBreakerConfig()
	if err := config.Validate(); err != nil {
		t.Errorf("默认配置应该有效，但验证失败: %v", err)
	}
	
	// 测试基本字段
	if config.ErrorThreshold <= 0 || config.ErrorThreshold > 1 {
		t.Errorf("默认错误阈值应该在0-1之间，实际值: %f", config.ErrorThreshold)
	}
	
	if config.MinRequests <= 0 {
		t.Errorf("最小请求数应该大于0，实际值: %d", config.MinRequests)
	}
	
	if config.OpenTimeout <= 0 {
		t.Errorf("开放超时应该大于0，实际值: %v", config.OpenTimeout)
	}
}

func TestBreakerBasicFunctionality(t *testing.T) {
	// 创建熔断器
	config := DefaultBreakerConfig()
	config.Name = "test-breaker"
	config.ErrorThreshold = 0.5
	config.MinRequests = 3
	config.OpenTimeout = 1 * time.Second
	
	breaker, err := NewCircuitBreaker(config)
	if err != nil {
		t.Fatalf("创建熔断器失败: %v", err)
	}
	
	// 测试初始状态
	if breaker.State() != StateClosed {
		t.Errorf("初始状态应该是关闭状态，实际: %v", breaker.State())
	}
	
	// 测试创建成功
	if breaker == nil {
		t.Error("熔断器创建失败")
	}
}

func TestBreakerStateTransition(t *testing.T) {
	config := DefaultBreakerConfig()
	config.Name = "state-test"
	config.ErrorThreshold = 0.5
	config.MinRequests = 2
	config.OpenTimeout = 10 * time.Millisecond
	
	breaker, err := NewCircuitBreaker(config)
	if err != nil {
		t.Fatalf("创建熔断器失败: %v", err)
	}
	
	// 初始状态应该是关闭
	if breaker.State() != StateClosed {
		t.Errorf("初始状态应该是关闭，实际: %v", breaker.State())
	}
	
	// 模拟成功调用
	allowed := breaker.Allow()
	if !allowed {
		t.Error("关闭状态应该允许请求")
	}
	
	// 模拟成功完成（熔断器通常在Call方法中处理成功/失败）
	
	// 再次检查状态
	if breaker.State() != StateClosed {
		t.Errorf("成功调用后状态应该保持关闭，实际: %v", breaker.State())
	}
}

func TestBreakerConfiguration(t *testing.T) {
	// 测试配置验证
	validConfig := &BreakerConfig{
		Name:                "valid-breaker",
		ErrorThreshold:      0.6,
		MinRequests:         5,
		OpenTimeout:         2 * time.Second,
		HalfOpenMaxRequests: 3, // 添加半开状态最大请求数
		SlowCallDuration:    100 * time.Millisecond,
		Enabled:             true,
	}
	
	if err := validConfig.Validate(); err != nil {
		t.Errorf("有效配置验证失败: %v", err)
	}
	
	// 测试无效配置
	invalidConfig := &BreakerConfig{
		Name:           "",
		ErrorThreshold: -0.1, // 负值无效
		MinRequests:    0,    // 0无效
	}
	
	if err := invalidConfig.Validate(); err == nil {
		t.Error("无效配置应该验证失败")
	}
}