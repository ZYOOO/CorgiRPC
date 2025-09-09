package main

import (
	"context"
	"fmt"
	"time"

	"corgirpc/internal/interceptor"
	"corgirpc/pkg/corgirpc"
)

func main() {
	// 创建自定义重试策略
	retryPolicy := &interceptor.RetryPolicy{
		MaxAttempts:       5,                    // 最大重试5次
		BaseDelay:         100 * time.Millisecond, // 基础延迟100ms
		MaxDelay:          5 * time.Second,      // 最大延迟5秒
		Multiplier:        2.0,                  // 指数退避倍数
		Jitter:            true,                 // 启用抖动
		RetryableStatuses: []string{"TIMEOUT", "UNAVAILABLE", "INTERNAL"},
		OnlyIdempotent:    true,                 // 仅对幂等方法重试
	}

	// 创建客户端选项并配置重试
	_ = corgirpc.DefaultClientOptions().
		WithRetryPolicy(retryPolicy).
		WithRetryEnabled(true)

	fmt.Println("=== CorgiRPC 重试功能示例 ===")
	fmt.Printf("重试配置:\n")
	fmt.Printf("  最大重试次数: %d\n", retryPolicy.MaxAttempts)
	fmt.Printf("  基础延迟: %v\n", retryPolicy.BaseDelay)
	fmt.Printf("  最大延迟: %v\n", retryPolicy.MaxDelay)
	fmt.Printf("  退避倍数: %.1f\n", retryPolicy.Multiplier)
	fmt.Printf("  启用抖动: %t\n", retryPolicy.Jitter)
	fmt.Printf("  仅幂等方法: %t\n", retryPolicy.OnlyIdempotent)
	fmt.Println()

	// 演示重试拦截器的直接使用
	fmt.Println("=== 演示1: 幂等方法重试成功 ===")
	demonstrateIdempotentRetry(retryPolicy)

	fmt.Println("\n=== 演示2: 非幂等方法不重试 ===")
	demonstrateNonIdempotentNoRetry(retryPolicy)

	fmt.Println("\n=== 演示3: 强制重试非幂等方法 ===")
	demonstrateForceRetryNonIdempotent(retryPolicy)

	fmt.Println("\n=== 演示4: 上下文超时停止重试 ===")
	demonstrateContextTimeout(retryPolicy)

	fmt.Println("\n=== 演示5: 不可重试错误直接返回 ===")
	demonstrateNonRetryableError(retryPolicy)
}

// demonstrateIdempotentRetry 演示幂等方法的重试行为
func demonstrateIdempotentRetry(policy *interceptor.RetryPolicy) {
	interceptor := interceptor.NewRetryInterceptor(policy)
	
	callCount := 0
	startTime := time.Now()
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		fmt.Printf("  第%d次调用 %s (耗时: %v)\n", callCount, method, time.Since(startTime))
		
		if callCount < 3 {
			return fmt.Errorf("timeout error") // 前两次失败
		}
		return nil // 第三次成功
	}
	
	ctx := context.Background()
	err := interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	
	fmt.Printf("结果: ")
	if err == nil {
		fmt.Printf("成功! 总共调用%d次，耗时: %v\n", callCount, time.Since(startTime))
	} else {
		fmt.Printf("失败: %v\n", err)
	}
}

// demonstrateNonIdempotentNoRetry 演示非幂等方法不重试
func demonstrateNonIdempotentNoRetry(policy *interceptor.RetryPolicy) {
	interceptor := interceptor.NewRetryInterceptor(policy)
	
	callCount := 0
	startTime := time.Now()
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		fmt.Printf("  第%d次调用 %s (耗时: %v)\n", callCount, method, time.Since(startTime))
		return fmt.Errorf("timeout error") // 总是失败
	}
	
	ctx := context.Background()
	err := interceptor.InterceptCall(ctx, "CreateUser", nil, nil, callFunc)
	
	fmt.Printf("结果: 失败: %v (调用%d次，耗时: %v)\n", err, callCount, time.Since(startTime))
}

// demonstrateForceRetryNonIdempotent 演示强制重试非幂等方法
func demonstrateForceRetryNonIdempotent(policy *interceptor.RetryPolicy) {
	// 创建副本并修改策略
	modifiedPolicy := *policy
	modifiedPolicy.OnlyIdempotent = false
	
	interceptor := interceptor.NewRetryInterceptor(&modifiedPolicy)
	
	callCount := 0
	startTime := time.Now()
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		fmt.Printf("  第%d次调用 %s (耗时: %v)\n", callCount, method, time.Since(startTime))
		
		if callCount < 2 {
			return fmt.Errorf("timeout error") // 第一次失败
		}
		return nil // 第二次成功
	}
	
	ctx := context.Background()
	err := interceptor.InterceptCall(ctx, "CreateUser", nil, nil, callFunc)
	
	fmt.Printf("结果: ")
	if err == nil {
		fmt.Printf("成功! 总共调用%d次，耗时: %v\n", callCount, time.Since(startTime))
	} else {
		fmt.Printf("失败: %v\n", err)
	}
}

// demonstrateContextTimeout 演示上下文超时停止重试
func demonstrateContextTimeout(policy *interceptor.RetryPolicy) {
	interceptor := interceptor.NewRetryInterceptor(policy)
	
	callCount := 0
	startTime := time.Now()
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		fmt.Printf("  第%d次调用 %s (耗时: %v)\n", callCount, method, time.Since(startTime))
		return fmt.Errorf("timeout error") // 总是失败
	}
	
	// 设置短超时
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	
	err := interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	
	fmt.Printf("结果: 超时停止: %v (调用%d次，耗时: %v)\n", err, callCount, time.Since(startTime))
}

// demonstrateNonRetryableError 演示不可重试错误直接返回
func demonstrateNonRetryableError(policy *interceptor.RetryPolicy) {
	interceptor := interceptor.NewRetryInterceptor(policy)
	
	callCount := 0
	startTime := time.Now()
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		fmt.Printf("  第%d次调用 %s (耗时: %v)\n", callCount, method, time.Since(startTime))
		return fmt.Errorf("authentication failed") // 不可重试错误
	}
	
	ctx := context.Background()
	err := interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	
	fmt.Printf("结果: 不可重试错误: %v (调用%d次，耗时: %v)\n", err, callCount, time.Since(startTime))
}