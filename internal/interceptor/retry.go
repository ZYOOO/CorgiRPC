package interceptor

import (
	"context"
	"errors"
	"io"
	"math"
	"math/rand"
	"net"
	"strings"
	"syscall"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/log"
)

// RetryPolicy 定义重试策略配置
type RetryPolicy struct {
	MaxAttempts       int           // 最大重试次数（包含首次调用）
	BaseDelay         time.Duration // 基础延迟时间
	MaxDelay          time.Duration // 最大延迟时间
	Multiplier        float64       // 退避倍数
	Jitter            bool          // 是否启用抖动
	RetryableStatuses []string      // 可重试的错误状态
	OnlyIdempotent    bool          // 是否仅对幂等方法重试
}

// DefaultRetryPolicy 返回默认重试策略
func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxAttempts:       3,
		BaseDelay:         100 * time.Millisecond,
		MaxDelay:          30 * time.Second,
		Multiplier:        2.0,
		Jitter:            true,
		RetryableStatuses: []string{"TIMEOUT", "UNAVAILABLE", "INTERNAL"},
		OnlyIdempotent:    true,
	}
}

// RetryInterceptor 重试拦截器
type RetryInterceptor struct {
	policy *RetryPolicy
	rng    *rand.Rand
}

// NewRetryInterceptor 创建新的重试拦截器
func NewRetryInterceptor(policy *RetryPolicy) *RetryInterceptor {
	if policy == nil {
		policy = DefaultRetryPolicy()
	}
	return &RetryInterceptor{
		policy: policy,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// InterceptCall 拦截RPC调用并实现重试逻辑
func (r *RetryInterceptor) InterceptCall(ctx context.Context, method string, req, reply interface{}, callFunc func(context.Context, string, interface{}, interface{}) error) error {
	// 检查是否为幂等方法，如果策略要求仅对幂等方法重试
	if r.policy.OnlyIdempotent && !r.isIdempotentMethod(method) {
		return callFunc(ctx, method, req, reply)
	}

	var lastErr error
	for attempt := 0; attempt < r.policy.MaxAttempts; attempt++ {
		// 如果不是第一次尝试，计算并执行退避延迟
		if attempt > 0 {
			delay := r.calculateBackoff(attempt)
			select {
			case <-ctx.Done():
				// 上下文超时或取消，返回最后一个错误
				if lastErr != nil {
					return lastErr
				}
				return ctx.Err()
			case <-time.After(delay):
				// 继续重试
			}
		}

		// 检查上下文是否仍然有效
		if ctx.Err() != nil {
			if lastErr != nil {
				return lastErr
			}
			return ctx.Err()
		}

		// 执行RPC调用
		err := callFunc(ctx, method, req, reply)
		if err == nil {
			// 调用成功，直接返回
			return nil
		}

		lastErr = err

		// 检查是否为可重试错误
		if !r.isRetryableError(err) {
			// 不可重试的错误，直接返回
			return err
		}

		// 如果是最后一次尝试，不再重试
		if attempt == r.policy.MaxAttempts-1 {
			break
		}
	}

	return lastErr
}

// calculateBackoff 计算退避延迟时间，使用Exponential Backoff + Full Jitter
func (r *RetryInterceptor) calculateBackoff(attempt int) time.Duration {
	// 计算指数退避延迟
	exponentialDelay := float64(r.policy.BaseDelay) * math.Pow(r.policy.Multiplier, float64(attempt-1))
	
	// 限制最大延迟
	if exponentialDelay > float64(r.policy.MaxDelay) {
		exponentialDelay = float64(r.policy.MaxDelay)
	}

	if !r.policy.Jitter {
		return time.Duration(exponentialDelay)
	}

	// 应用Full Jitter：在0到计算出的延迟之间随机选择
	jitteredDelay := r.rng.Float64() * exponentialDelay
	
	return time.Duration(jitteredDelay)
}

// isRetryableError 检查错误是否可重试
func (r *RetryInterceptor) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// 检查常见的可重试网络错误
	if r.isNetworkError(err) {
		return true
	}

	// 检查超时错误
	if r.isTimeoutError(err) {
		return true
	}

	// 检查连接重置错误
	if r.isConnectionResetError(err) {
		return true
	}

	// 检查EOF错误
	if errors.Is(err, io.EOF) {
		return true
	}

	// 检查服务端繁忙错误
	if r.isServerBusyError(err) {
		return true
	}

	// 检查自定义错误状态
	errStr := err.Error()
	for _, status := range r.policy.RetryableStatuses {
		if strings.Contains(strings.ToUpper(errStr), strings.ToUpper(status)) {
			return true
		}
	}

	return false
}

// isNetworkError 检查是否为网络错误
func (r *RetryInterceptor) isNetworkError(err error) bool {
	if netErr, ok := err.(net.Error); ok {
		return netErr.Temporary() || netErr.Timeout()
	}

	// 检查系统调用错误
	if opErr, ok := err.(*net.OpError); ok {
		if syscallErr, ok := opErr.Err.(*syscall.Errno); ok {
			switch *syscallErr {
			case syscall.ECONNREFUSED, syscall.ECONNRESET, syscall.ECONNABORTED:
				return true
			}
		}
	}

	return false
}

// isTimeoutError 检查是否为超时错误
func (r *RetryInterceptor) isTimeoutError(err error) bool {
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}

	// 检查上下文超时
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	// 检查错误消息中的超时关键词
	errStr := strings.ToLower(err.Error())
	timeoutKeywords := []string{"timeout", "time out", "deadline exceeded"}
	for _, keyword := range timeoutKeywords {
		if strings.Contains(errStr, keyword) {
			return true
		}
	}

	return false
}

// isConnectionResetError 检查是否为连接重置错误
func (r *RetryInterceptor) isConnectionResetError(err error) bool {
	if opErr, ok := err.(*net.OpError); ok {
		if syscallErr, ok := opErr.Err.(*syscall.Errno); ok {
			return *syscallErr == syscall.ECONNRESET
		}
	}

	// 检查错误消息
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "connection reset")
}

// isServerBusyError 检查是否为服务端繁忙错误
func (r *RetryInterceptor) isServerBusyError(err error) bool {
	errStr := strings.ToLower(err.Error())
	busyKeywords := []string{
		"server busy", "service unavailable", "overloaded",
		"rate limit", "too many requests", "resource exhausted",
	}
	
	for _, keyword := range busyKeywords {
		if strings.Contains(errStr, keyword) {
			return true
		}
	}
	
	return false
}

// isIdempotentMethod 判断方法是否为幂等方法
// 这里采用简单的启发式规则，实际应用中可能需要更复杂的逻辑
func (r *RetryInterceptor) isIdempotentMethod(method string) bool {
	methodUpper := strings.ToUpper(method)
	
	// GET类操作通常是幂等的
	idempotentPrefixes := []string{
		"GET", "QUERY", "SEARCH", "LIST", "FIND", "READ", "FETCH",
		"DESCRIBE", "SHOW", "VIEW", "CHECK", "VALIDATE", "PING",
		"STATUS", "HEALTH", "INFO",
	}
	
	for _, prefix := range idempotentPrefixes {
		if strings.HasPrefix(methodUpper, prefix) || 
		   strings.Contains(methodUpper, "."+prefix) {
			return true
		}
	}
	
	// 非幂等操作（修改状态的操作）
	nonIdempotentPrefixes := []string{
		"CREATE", "INSERT", "ADD", "POST", "SUBMIT", "SEND",
		"UPDATE", "MODIFY", "EDIT", "CHANGE", "SET",
		"DELETE", "REMOVE", "DROP", "CLEAR", "RESET",
		"INCREMENT", "DECREMENT", "APPEND", "PUSH", "PUBLISH",
	}
	
	for _, prefix := range nonIdempotentPrefixes {
		if strings.HasPrefix(methodUpper, prefix) || 
		   strings.Contains(methodUpper, "."+prefix) {
			return false
		}
	}
	
	// 默认情况下，如果无法确定，则认为是非幂等的（安全策略）
	return false
}

// SetMaxAttempts 设置最大重试次数
func (r *RetryInterceptor) SetMaxAttempts(maxAttempts int) {
	if maxAttempts > 0 {
		r.policy.MaxAttempts = maxAttempts
	}
}

// SetBaseDelay 设置基础延迟时间
func (r *RetryInterceptor) SetBaseDelay(baseDelay time.Duration) {
	if baseDelay > 0 {
		r.policy.BaseDelay = baseDelay
	}
}

// SetMaxDelay 设置最大延迟时间
func (r *RetryInterceptor) SetMaxDelay(maxDelay time.Duration) {
	if maxDelay > 0 {
		r.policy.MaxDelay = maxDelay
	}
}

// EnableJitter 启用或禁用抖动
func (r *RetryInterceptor) EnableJitter(enable bool) {
	r.policy.Jitter = enable
}

// SetOnlyIdempotent 设置是否仅对幂等方法重试
func (r *RetryInterceptor) SetOnlyIdempotent(onlyIdempotent bool) {
	r.policy.OnlyIdempotent = onlyIdempotent
}

// GetPolicy 获取当前重试策略
func (r *RetryInterceptor) GetPolicy() *RetryPolicy {
	return r.policy
}

// SetPolicy 设置重试策略
func (r *RetryInterceptor) SetPolicy(policy *RetryPolicy) {
	if policy != nil {
		r.policy = policy
	}
}

// 实现新的链接口方法
func (r *RetryInterceptor) Type() InterceptorType {
	return TypeRetry
}

func (r *RetryInterceptor) Priority() int {
	return 400
}

func (r *RetryInterceptor) Name() string {
	return "retry"
}

func (r *RetryInterceptor) ServerInterceptor() UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		// 检查是否为幂等方法，如果策略要求仅对幂等方法重试
		if r.policy.OnlyIdempotent && !r.isIdempotentMethod(info.Method) {
			return handler(ctx, req)
		}

		var lastErr error
		for attempt := 0; attempt < r.policy.MaxAttempts; attempt++ {
			// 如果不是第一次尝试，计算并执行退避延迟
			if attempt > 0 {
				delay := r.calculateBackoff(attempt)
				select {
				case <-ctx.Done():
					// 上下文超时或取消，返回最后一个错误
					if lastErr != nil {
						return nil, lastErr
					}
					return nil, ctx.Err()
				case <-time.After(delay):
					// 继续重试
				}
			}

			// 检查上下文是否仍然有效
			if ctx.Err() != nil {
				if lastErr != nil {
					return nil, lastErr
				}
				return nil, ctx.Err()
			}

			// 执行RPC调用
			resp, err := handler(ctx, req)
			if err == nil {
				// 调用成功，直接返回
				return resp, nil
			}

			lastErr = err

			// 检查是否为可重试错误
			if !r.isRetryableError(err) {
				// 不可重试的错误，直接返回
				return resp, err
			}

			// 最后一次尝试，不继续重试
			if attempt == r.policy.MaxAttempts-1 {
				return resp, err
			}
		}

		return nil, lastErr
	}
}

func (r *RetryInterceptor) ClientInterceptor() UnaryClientInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		// 检查是否为幂等方法，如果策略要求仅对幂等方法重试
		if r.policy.OnlyIdempotent && !r.isIdempotentMethod(info.Method) {
			return invoker(ctx, req)
		}

		var lastErr error
		for attempt := 0; attempt < r.policy.MaxAttempts; attempt++ {
			// 如果不是第一次尝试，计算并执行退避延迟
			if attempt > 0 {
				delay := r.calculateBackoff(attempt)
				select {
				case <-ctx.Done():
					// 上下文超时或取消，返回最后一个错误
					if lastErr != nil {
						return nil, lastErr
					}
					return nil, ctx.Err()
				case <-time.After(delay):
					// 继续重试
				}
			}

			// 检查上下文是否仍然有效
			if ctx.Err() != nil {
				if lastErr != nil {
					return nil, lastErr
				}
				return nil, ctx.Err()
			}

			// 记录重试次数到上下文（用于日志记录）
			if attempt > 0 {
				ctx = log.SetRetries(ctx, attempt)
			}

			// 执行RPC调用
			resp, err := invoker(ctx, req)
			if err == nil {
				// 调用成功，直接返回
				return resp, nil
			}

			lastErr = err

			// 检查是否为可重试错误
			if !r.isRetryableError(err) {
				// 不可重试的错误，直接返回
				return resp, err
			}

			// 最后一次尝试，不继续重试
			if attempt == r.policy.MaxAttempts-1 {
				return resp, err
			}
		}

		return nil, lastErr
	}
}

// 工厂函数
func NewServerRetryInterceptor(policy *RetryPolicy) UnaryServerInterceptor {
	interceptor := NewRetryInterceptor(policy)
	return interceptor.ServerInterceptor()
}

func NewClientRetryInterceptor(policy *RetryPolicy) UnaryClientInterceptor {
	interceptor := NewRetryInterceptor(policy)
	return interceptor.ClientInterceptor()
}