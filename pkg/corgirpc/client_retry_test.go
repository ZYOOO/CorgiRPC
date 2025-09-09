package corgirpc

import (
	"context"
	"errors"
	"testing"
	"time"
	"corgirpc/internal/interceptor"
)

// TestClientOptions_RetryConfiguration 测试客户端重试配置
func TestClientOptions_RetryConfiguration(t *testing.T) {
	// 测试默认配置
	opts := DefaultClientOptions()
	if !opts.EnableRetry {
		t.Error("默认应该启用重试")
	}
	if opts.RetryPolicy == nil {
		t.Error("默认应该有重试策略")
	}
	if opts.ForceRetry {
		t.Error("默认不应该强制重试")
	}
	if opts.RetryToken != "" {
		t.Error("默认重试token应该为空")
	}
	
	// 测试链式配置
	customPolicy := &interceptor.RetryPolicy{
		MaxAttempts: 5,
		BaseDelay:   200 * time.Millisecond,
	}
	
	opts = opts.
		WithRetryEnabled(false).
		WithRetryPolicy(customPolicy).
		WithForceRetry(true).
		WithRetryToken("test-token")
	
	if opts.EnableRetry {
		t.Error("应该禁用重试")
	}
	if opts.RetryPolicy != customPolicy {
		t.Error("重试策略未正确设置")
	}
	if !opts.ForceRetry {
		t.Error("应该启用强制重试")
	}
	if opts.RetryToken != "test-token" {
		t.Error("重试token未正确设置")
	}
}

// TestRetryInterceptor_Integration 测试重试拦截器集成
func TestRetryInterceptor_Integration(t *testing.T) {
	t.Run("幂等方法重试测试", func(t *testing.T) {
		policy := &interceptor.RetryPolicy{
			MaxAttempts:       3,
			BaseDelay:         1 * time.Millisecond, // 很短的延迟以加快测试
			MaxDelay:          5 * time.Millisecond,
			Multiplier:        2.0,
			Jitter:            false,
			RetryableStatuses: []string{"TIMEOUT"},
			OnlyIdempotent:    true,
		}
		
		retryInterceptor := interceptor.NewRetryInterceptor(policy)
		
		callCount := 0
		timeoutErr := errors.New("timeout error")
		
		callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
			callCount++
			if callCount < 3 {
				return timeoutErr
			}
			return nil
		}
		
		ctx := context.Background()
		err := retryInterceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
		
		if err != nil {
			t.Errorf("期望调用成功，但收到错误: %v", err)
		}
		if callCount != 3 {
			t.Errorf("期望调用3次，实际调用%d次", callCount)
		}
	})
	
	t.Run("非幂等方法不重试测试", func(t *testing.T) {
		policy := &interceptor.RetryPolicy{
			MaxAttempts:       3,
			BaseDelay:         1 * time.Millisecond,
			MaxDelay:          5 * time.Millisecond,
			Multiplier:        2.0,
			Jitter:            false,
			RetryableStatuses: []string{"TIMEOUT"},
			OnlyIdempotent:    true,
		}
		
		retryInterceptor := interceptor.NewRetryInterceptor(policy)
		
		callCount := 0
		timeoutErr := errors.New("timeout error")
		
		callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
			callCount++
			return timeoutErr
		}
		
		ctx := context.Background()
		err := retryInterceptor.InterceptCall(ctx, "CreateUser", nil, nil, callFunc)
		
		if err != timeoutErr {
			t.Errorf("期望收到超时错误，但收到: %v", err)
		}
		if callCount != 1 {
			t.Errorf("期望仅调用1次，实际调用%d次", callCount)
		}
	})
	
	t.Run("上下文超时停止重试测试", func(t *testing.T) {
		policy := &interceptor.RetryPolicy{
			MaxAttempts:       5,
			BaseDelay:         10 * time.Millisecond,
			MaxDelay:          50 * time.Millisecond,
			Multiplier:        2.0,
			Jitter:            false,
			RetryableStatuses: []string{"TIMEOUT"},
			OnlyIdempotent:    true,
		}
		
		retryInterceptor := interceptor.NewRetryInterceptor(policy)
		
		callCount := 0
		timeoutErr := errors.New("timeout error")
		
		callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
			callCount++
			return timeoutErr
		}
		
		// 设置很短的超时
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
		defer cancel()
		
		start := time.Now()
		err := retryInterceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
		elapsed := time.Since(start)
		
		// 应该因为上下文超时而快速返回
		if elapsed > 50*time.Millisecond {
			t.Errorf("调用时间过长: %v, 期望在50ms内完成", elapsed)
		}
		
		// 不应该调用太多次
		if callCount > 3 {
			t.Errorf("调用次数过多: %d, 期望最多3次", callCount)
		}
		
		// 应该返回超时相关错误
		if err == nil {
			t.Error("期望收到错误，但调用成功了")
		}
	})
}