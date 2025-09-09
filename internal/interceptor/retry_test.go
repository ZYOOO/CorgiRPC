package interceptor

import (
	"context"
	"errors"
	"io"
	"net"
	"syscall"
	"testing"
	"time"
)

// mockError 模拟不同类型的错误
type mockError struct {
	msg       string
	isTimeout bool
	isTemp    bool
}

func (e *mockError) Error() string {
	return e.msg
}

func (e *mockError) Timeout() bool {
	return e.isTimeout
}

func (e *mockError) Temporary() bool {
	return e.isTemp
}

// TestRetryInterceptor_IdempotentMethod 测试幂等方法的重试行为
func TestRetryInterceptor_IdempotentMethod(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:    3,
		BaseDelay:      10 * time.Millisecond,
		MaxDelay:       100 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false, // 禁用抖动以便测试
		OnlyIdempotent: true,
	}
	
	interceptor := NewRetryInterceptor(policy)
	
	callCount := 0
	retryableErr := &mockError{msg: "timeout error", isTimeout: true}
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		if callCount < 3 { // 前两次调用失败
			return retryableErr
		}
		return nil // 第三次调用成功
	}
	
	ctx := context.Background()
	err := interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	
	if err != nil {
		t.Errorf("期望调用成功，但收到错误: %v", err)
	}
	
	if callCount != 3 {
		t.Errorf("期望调用3次，实际调用%d次", callCount)
	}
}

// TestRetryInterceptor_NonIdempotentMethod 测试非幂等方法不重试
func TestRetryInterceptor_NonIdempotentMethod(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:    3,
		BaseDelay:      10 * time.Millisecond,
		MaxDelay:       100 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false,
		OnlyIdempotent: true,
	}
	
	interceptor := NewRetryInterceptor(policy)
	
	callCount := 0
	retryableErr := &mockError{msg: "timeout error", isTimeout: true}
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		return retryableErr // 总是失败
	}
	
	ctx := context.Background()
	err := interceptor.InterceptCall(ctx, "CreateUser", nil, nil, callFunc)
	
	if err != retryableErr {
		t.Errorf("期望收到原始错误，但收到: %v", err)
	}
	
	if callCount != 1 {
		t.Errorf("期望仅调用1次（非幂等方法不重试），实际调用%d次", callCount)
	}
}

// TestRetryInterceptor_ContextDeadline 测试上下文超时时停止重试
func TestRetryInterceptor_ContextDeadline(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:    5,
		BaseDelay:      50 * time.Millisecond,
		MaxDelay:       200 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false,
		OnlyIdempotent: true,
	}
	
	interceptor := NewRetryInterceptor(policy)
	
	callCount := 0
	retryableErr := &mockError{msg: "timeout error", isTimeout: true}
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		return retryableErr // 总是失败
	}
	
	// 设置短超时
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	
	start := time.Now()
	err := interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	elapsed := time.Since(start)
	
	// 应该因为上下文超时而快速返回
	if elapsed > 150*time.Millisecond {
		t.Errorf("调用时间过长: %v, 期望在150ms内完成", elapsed)
	}
	
	// 应该只调用了1-2次（取决于时机）
	if callCount > 2 {
		t.Errorf("期望最多调用2次，实际调用%d次", callCount)
	}
	
	// 应该返回上下文错误或最后一个RPC错误
	if err != context.DeadlineExceeded && err != retryableErr {
		t.Errorf("期望收到context.DeadlineExceeded或原始错误，但收到: %v", err)
	}
}

// TestRetryInterceptor_BackoffCalculation 测试退避算法计算
func TestRetryInterceptor_BackoffCalculation(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts: 4,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    1 * time.Second,
		Multiplier:  2.0,
		Jitter:      false,
	}
	
	interceptor := NewRetryInterceptor(policy)
	
	testCases := []struct {
		attempt  int
		expected time.Duration
	}{
		{1, 100 * time.Millisecond},  // 基础延迟
		{2, 200 * time.Millisecond},  // 100 * 2^1
		{3, 400 * time.Millisecond},  // 100 * 2^2
		{4, 800 * time.Millisecond},  // 100 * 2^3
	}
	
	for _, tc := range testCases {
		t.Run("", func(t *testing.T) {
			delay := interceptor.calculateBackoff(tc.attempt)
			if delay != tc.expected {
				t.Errorf("尝试 %d: 期望延迟 %v, 实际 %v", tc.attempt, tc.expected, delay)
			}
		})
	}
}

// TestRetryInterceptor_JitterDistribution 测试抖动分布
func TestRetryInterceptor_JitterDistribution(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts: 4,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    1 * time.Second,
		Multiplier:  2.0,
		Jitter:      true,
	}
	
	interceptor := NewRetryInterceptor(policy)
	
	attempt := 2
	baseDelay := 200 * time.Millisecond
	
	var delays []time.Duration
	for i := 0; i < 100; i++ {
		delay := interceptor.calculateBackoff(attempt)
		delays = append(delays, delay)
		
		// 抖动后的延迟应该在0到baseDelay之间
		if delay < 0 || delay > baseDelay {
			t.Errorf("延迟超出范围: %v, 期望在 [0, %v] 范围内", delay, baseDelay)
		}
	}
	
	// 验证有足够的分布性（不是所有值都相同）
	uniqueCount := 0
	seen := make(map[time.Duration]bool)
	for _, delay := range delays {
		if !seen[delay] {
			seen[delay] = true
			uniqueCount++
		}
	}
	
	// 期望至少有10个不同的值（表明抖动在工作）
	if uniqueCount < 10 {
		t.Errorf("抖动分布不足: 只有 %d 个唯一值", uniqueCount)
	}
}

// TestRetryInterceptor_RetryableErrors 测试可重试错误识别
func TestRetryInterceptor_RetryableErrors(t *testing.T) {
	policy := DefaultRetryPolicy()
	policy.OnlyIdempotent = false // 允许所有方法重试
	interceptor := NewRetryInterceptor(policy)
	
	testCases := []struct {
		name      string
		err       error
		retryable bool
	}{
		{"EOF错误", io.EOF, true},
		{"超时错误", &mockError{msg: "timeout", isTimeout: true}, true},
		{"临时网络错误", &mockError{msg: "network error", isTemp: true}, true},
		{"连接重置", &net.OpError{Err: syscall.ECONNRESET}, true},
		{"服务繁忙", errors.New("server busy"), true},
		{"速率限制", errors.New("rate limit exceeded"), true},
		{"普通业务错误", errors.New("invalid argument"), false},
		{"认证失败", errors.New("authentication failed"), false},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := interceptor.isRetryableError(tc.err)
			if result != tc.retryable {
				t.Errorf("错误 '%v': 期望可重试=%v, 实际=%v", tc.err, tc.retryable, result)
			}
		})
	}
}

// TestRetryInterceptor_IdempotentMethodDetection 测试幂等方法识别
func TestRetryInterceptor_IdempotentMethodDetection(t *testing.T) {
	interceptor := NewRetryInterceptor(DefaultRetryPolicy())
	
	testCases := []struct {
		method     string
		idempotent bool
	}{
		// 幂等方法
		{"GetUser", true},
		{"QueryUsers", true},
		{"SearchProducts", true},
		{"ListOrders", true},
		{"FindItem", true},
		{"ReadFile", true},
		{"FetchData", true},
		{"DescribeService", true},
		{"ShowStatus", true},
		{"ViewProfile", true},
		{"CheckHealth", true},
		{"ValidateToken", true},
		{"PingService", true},
		{"GetStatus", true},
		{"Service.GetUser", true},
		{"UserService.QueryUsers", true},
		
		// 非幂等方法
		{"CreateUser", false},
		{"InsertRecord", false},
		{"AddItem", false},
		{"PostMessage", false},
		{"SubmitForm", false},
		{"SendEmail", false},
		{"UpdateUser", false},
		{"ModifyRecord", false},
		{"EditProfile", false},
		{"ChangePassword", false},
		{"SetConfiguration", false},
		{"DeleteUser", false},
		{"RemoveItem", false},
		{"DropTable", false},
		{"ClearCache", false},
		{"ResetPassword", false},
		{"IncrementCounter", false},
		{"DecrementBalance", false},
		{"AppendLog", false},
		{"PushNotification", false},
		{"PublishMessage", false},
		{"Service.CreateUser", false},
		{"UserService.UpdateUser", false},
		
		// 未知方法（默认非幂等）
		{"UnknownMethod", false},
		{"SomeRandomOperation", false},
	}
	
	for _, tc := range testCases {
		t.Run(tc.method, func(t *testing.T) {
			result := interceptor.isIdempotentMethod(tc.method)
			if result != tc.idempotent {
				t.Errorf("方法 '%s': 期望幂等=%v, 实际=%v", tc.method, tc.idempotent, result)
			}
		})
	}
}

// TestRetryInterceptor_MaxDelayLimit 测试最大延迟限制
func TestRetryInterceptor_MaxDelayLimit(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts: 10,
		BaseDelay:   100 * time.Millisecond,
		MaxDelay:    500 * time.Millisecond, // 设置较小的最大延迟
		Multiplier:  2.0,
		Jitter:      false,
	}
	
	interceptor := NewRetryInterceptor(policy)
	
	// 测试大的尝试次数，应该被最大延迟限制
	for attempt := 5; attempt <= 8; attempt++ {
		delay := interceptor.calculateBackoff(attempt)
		if delay > policy.MaxDelay {
			t.Errorf("尝试 %d: 延迟 %v 超过最大延迟 %v", attempt, delay, policy.MaxDelay)
		}
		// 当指数增长超过最大值时，应该使用最大延迟
		if delay != policy.MaxDelay {
			t.Errorf("尝试 %d: 期望延迟 %v, 实际 %v", attempt, policy.MaxDelay, delay)
		}
	}
}

// TestRetryInterceptor_NonRetryableError 测试不可重试错误直接返回
func TestRetryInterceptor_NonRetryableError(t *testing.T) {
	policy := &RetryPolicy{
		MaxAttempts:    3,
		BaseDelay:      10 * time.Millisecond,
		MaxDelay:       100 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false,
		OnlyIdempotent: false, // 允许所有方法重试
	}
	
	interceptor := NewRetryInterceptor(policy)
	
	callCount := 0
	nonRetryableErr := errors.New("authentication failed") // 不可重试的错误
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		callCount++
		return nonRetryableErr
	}
	
	ctx := context.Background()
	err := interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	
	if err != nonRetryableErr {
		t.Errorf("期望收到原始不可重试错误，但收到: %v", err)
	}
	
	if callCount != 1 {
		t.Errorf("期望仅调用1次（不可重试错误），实际调用%d次", callCount)
	}
}

// BenchmarkRetryInterceptor_SuccessfulCall 基准测试成功调用的性能
func BenchmarkRetryInterceptor_SuccessfulCall(b *testing.B) {
	policy := DefaultRetryPolicy()
	interceptor := NewRetryInterceptor(policy)
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		return nil // 总是成功
	}
	
	ctx := context.Background()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	}
}

// BenchmarkRetryInterceptor_WithRetries 基准测试有重试的性能
func BenchmarkRetryInterceptor_WithRetries(b *testing.B) {
	policy := &RetryPolicy{
		MaxAttempts:    3,
		BaseDelay:      1 * time.Millisecond, // 很短的延迟以加快测试
		MaxDelay:       5 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false,
		OnlyIdempotent: true,
	}
	interceptor := NewRetryInterceptor(policy)
	
	callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
		// 前两次失败，第三次成功
		if ctx.Value("attempt").(int) < 3 {
			return &mockError{msg: "timeout", isTimeout: true}
		}
		return nil
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := context.WithValue(context.Background(), "attempt", i%3+1)
		_ = interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
	}
}