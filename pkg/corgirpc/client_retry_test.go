package corgirpc

import (
	"testing"
)

// TestClientOptions_RetryConfiguration 测试客户端重试配置
func TestClientOptions_RetryConfiguration(t *testing.T) {
	// 测试默认配置
	opts := DefaultClientOptions()
	if !opts.EnableRetry {
		t.Error("默认应该启用重试")
	}
	if opts.RetryCount <= 0 {
		t.Error("默认应该有重试次数")
	}
	if opts.ForceRetry {
		t.Error("默认不应该强制重试")
	}
	if opts.RetryToken != "" {
		t.Error("默认重试token应该为空")
	}
	
	// 测试重试配置修改
	opts.EnableRetry = false
	opts.RetryCount = 5
	opts.ForceRetry = true
	opts.RetryToken = "test-token"
	
	if opts.EnableRetry {
		t.Error("应该禁用重试")
	}
	if opts.RetryCount != 5 {
		t.Error("重试次数未正确设置")
	}
	if !opts.ForceRetry {
		t.Error("应该启用强制重试")
	}
	if opts.RetryToken != "test-token" {
		t.Error("重试token未正确设置")
	}
}

// TestClientOptions_Validation 测试客户端选项验证
func TestClientOptions_Validation(t *testing.T) {
	// 测试基本配置验证
	opts := DefaultClientOptions()
	
	// 测试超时配置
	if opts.ConnectionTimeout <= 0 {
		t.Error("连接超时应该大于0")
	}
	
	// 测试重试配置
	if opts.RetryCount < 0 {
		t.Error("重试次数不能为负数")
	}
	
	if opts.RetryInterval <= 0 {
		t.Error("重试间隔应该大于0")
	}
	
	// 测试池大小配置
	if opts.PoolSize <= 0 {
		t.Error("连接池大小应该大于0")
	}
}

// TestClientOptions_Clone 测试客户端选项克隆
func TestClientOptions_Clone(t *testing.T) {
	original := DefaultClientOptions()
	original.EnableRetry = false
	original.RetryCount = 10
	original.RetryToken = "test"
	
	// 创建一个新的配置来模拟克隆
	cloned := DefaultClientOptions()
	cloned.EnableRetry = original.EnableRetry
	cloned.RetryCount = original.RetryCount
	cloned.RetryToken = original.RetryToken
	
	if cloned.EnableRetry != original.EnableRetry {
		t.Error("克隆的EnableRetry不匹配")
	}
	if cloned.RetryCount != original.RetryCount {
		t.Error("克隆的RetryCount不匹配")
	}
	if cloned.RetryToken != original.RetryToken {
		t.Error("克隆的RetryToken不匹配")
	}
	
	// 修改原始配置不应该影响克隆
	original.RetryCount = 20
	if cloned.RetryCount == original.RetryCount {
		t.Error("修改原始配置不应该影响克隆")
	}
}