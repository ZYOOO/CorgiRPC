// Copyright 2024 CorgiRPC Authors. All rights reserved.
package breaker

import (
	"testing"
	"time"
)

func TestMetricBucket(t *testing.T) {
	bucket := NewMetricBucket(time.Now())
	slowThreshold := 500 * time.Millisecond
	
	// 测试初始状态
	if bucket.TotalRequests() != 0 {
		t.Errorf("初始总请求数应为0，实际为 %d", bucket.TotalRequests())
	}
	
	// 测试记录成功请求
	bucket.Record(MetricSuccess, 100*time.Millisecond, slowThreshold)
	if bucket.SuccessCount != 1 {
		t.Errorf("成功请求数应为1，实际为 %d", bucket.SuccessCount)
	}
	if bucket.TotalLatency != 100*time.Millisecond {
		t.Errorf("总响应时间应为100ms，实际为 %v", bucket.TotalLatency)
	}
	if bucket.MinLatency != 100*time.Millisecond {
		t.Errorf("最小响应时间应为100ms，实际为 %v", bucket.MinLatency)
	}
	
	// 测试记录失败请求
	bucket.Record(MetricFailure, 200*time.Millisecond, slowThreshold)
	if bucket.FailureCount != 1 {
		t.Errorf("失败请求数应为1，实际为 %d", bucket.FailureCount)
	}
	if bucket.TotalRequests() != 2 {
		t.Errorf("总请求数应为2，实际为 %d", bucket.TotalRequests())
	}
	
	// 测试记录慢请求
	bucket.Record(MetricSuccess, 600*time.Millisecond, slowThreshold)
	if bucket.SlowCount != 1 {
		t.Errorf("慢请求数应为1，实际为 %d", bucket.SlowCount)
	}
	if bucket.MaxLatency != 600*time.Millisecond {
		t.Errorf("最大响应时间应为600ms，实际为 %v", bucket.MaxLatency)
	}
	
	// 测试错误率计算
	expectedErrorRate := 1.0 / 3.0 // 1个失败，3个总请求
	if rate := bucket.ErrorRate(); rate != expectedErrorRate {
		t.Errorf("错误率应为 %.3f，实际为 %.3f", expectedErrorRate, rate)
	}
	
	// 测试平均响应时间
	expectedAvg := (100 + 200 + 600) / 3 * time.Millisecond
	if avg := bucket.AverageLatency(); avg != expectedAvg {
		t.Errorf("平均响应时间应为 %v，实际为 %v", expectedAvg, avg)
	}
}

func TestSlidingWindowConfig(t *testing.T) {
	// 测试默认配置
	config := DefaultSlidingWindowConfig()
	if err := config.Validate(); err != nil {
		t.Errorf("默认配置应该有效，但验证失败: %v", err)
	}
	
	// 测试桶数量计算
	expectedBuckets := int(config.WindowSize / config.BucketSize)
	if count := config.BucketCount(); count != expectedBuckets {
		t.Errorf("桶数量应为 %d，实际为 %d", expectedBuckets, count)
	}
	
	// 测试无效配置
	invalidConfigs := []*SlidingWindowConfig{
		{WindowSize: 0, BucketSize: 1 * time.Second},               // 窗口大小为0
		{WindowSize: 10 * time.Second, BucketSize: 0},              // 桶大小为0  
		{WindowSize: 5 * time.Second, BucketSize: 10 * time.Second}, // 窗口小于桶
		{WindowSize: 10 * time.Second, BucketSize: 3 * time.Second}, // 不能整除
	}
	
	for i, config := range invalidConfigs {
		if err := config.Validate(); err == nil {
			t.Errorf("无效配置 %d 应该验证失败，但验证通过", i)
		}
	}
}

func TestSlidingWindow(t *testing.T) {
	config := &SlidingWindowConfig{
		WindowSize:    10 * time.Second,
		BucketSize:    2 * time.Second,
		SlowThreshold: 500 * time.Millisecond,
	}
	
	sw, err := NewSlidingWindow(config)
	if err != nil {
		t.Fatalf("创建滑动窗口失败: %v", err)
	}
	
	// 测试初始状态
	snapshot := sw.GetSnapshot()
	if snapshot.TotalRequests != 0 {
		t.Errorf("初始总请求数应为0，实际为 %d", snapshot.TotalRequests)
	}
	
	// 记录一些请求
	sw.Record(MetricSuccess, 100*time.Millisecond)
	sw.Record(MetricFailure, 200*time.Millisecond)
	sw.Record(MetricTimeout, 300*time.Millisecond)
	sw.Record(MetricSuccess, 600*time.Millisecond) // 慢请求
	
	// 检查快照
	snapshot = sw.GetSnapshot()
	if snapshot.TotalRequests != 4 {
		t.Errorf("总请求数应为4，实际为 %d", snapshot.TotalRequests)
	}
	if snapshot.SuccessCount != 2 {
		t.Errorf("成功请求数应为2，实际为 %d", snapshot.SuccessCount)
	}
	if snapshot.FailureCount != 1 {
		t.Errorf("失败请求数应为1，实际为 %d", snapshot.FailureCount)
	}
	if snapshot.TimeoutCount != 1 {
		t.Errorf("超时请求数应为1，实际为 %d", snapshot.TimeoutCount)
	}
	if snapshot.SlowCount != 1 {
		t.Errorf("慢请求数应为1，实际为 %d", snapshot.SlowCount)
	}
	
	// 测试错误率和慢请求率
	expectedErrorRate := 2.0 / 4.0 // 失败+超时
	if snapshot.ErrorRate != expectedErrorRate {
		t.Errorf("错误率应为 %.3f，实际为 %.3f", expectedErrorRate, snapshot.ErrorRate)
	}
	
	expectedSlowRate := 1.0 / 3.0 // 1个慢请求，3个非拒绝请求
	if snapshot.SlowRate != expectedSlowRate {
		t.Errorf("慢请求率应为 %.3f，实际为 %.3f", expectedSlowRate, snapshot.SlowRate)
	}
	
	// 测试健康检查
	if !snapshot.IsHealthy(0.6, 0.6) { // 阈值都设为60%
		t.Error("在阈值60%时应该是健康的")
	}
	
	if snapshot.IsHealthy(0.4, 0.4) { // 阈值都设为40%
		t.Error("在阈值40%时应该是不健康的")
	}
}

func TestSlidingWindowConcurrency(t *testing.T) {
	config := &SlidingWindowConfig{
		WindowSize:    5 * time.Second,
		BucketSize:    1 * time.Second,
		SlowThreshold: 500 * time.Millisecond,
	}
	
	sw, err := NewSlidingWindow(config)
	if err != nil {
		t.Fatalf("创建滑动窗口失败: %v", err)
	}
	
	// 并发测试
	numGoroutines := 10
	requestsPerGoroutine := 100
	
	done := make(chan bool, numGoroutines)
	
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			for j := 0; j < requestsPerGoroutine; j++ {
				metricType := MetricSuccess
				latency := time.Duration(j%500) * time.Millisecond
				
				if j%10 == 0 {
					metricType = MetricFailure
				} else if j%20 == 0 {
					metricType = MetricTimeout
				}
				
				sw.Record(metricType, latency)
				
				// 偶尔获取快照
				if j%50 == 0 {
					sw.GetSnapshot()
				}
			}
			done <- true
		}(i)
	}
	
	// 等待所有goroutine完成
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
	
	// 检查最终状态
	snapshot := sw.GetSnapshot()
	expectedTotal := numGoroutines * requestsPerGoroutine
	if snapshot.TotalRequests != int64(expectedTotal) {
		t.Errorf("总请求数应为 %d，实际为 %d", expectedTotal, snapshot.TotalRequests)
	}
	
	// 验证数据一致性
	calculatedTotal := snapshot.SuccessCount + snapshot.FailureCount + 
		snapshot.TimeoutCount + snapshot.RejectCount
	if calculatedTotal != snapshot.TotalRequests {
		t.Errorf("计算的总数 %d 与记录的总数 %d 不匹配", calculatedTotal, snapshot.TotalRequests)
	}
}

func TestSlidingWindowReset(t *testing.T) {
	config := DefaultSlidingWindowConfig()
	sw, err := NewSlidingWindow(config)
	if err != nil {
		t.Fatalf("创建滑动窗口失败: %v", err)
	}
	
	// 记录一些数据
	sw.Record(MetricSuccess, 100*time.Millisecond)
	sw.Record(MetricFailure, 200*time.Millisecond)
	
	// 检查数据存在
	snapshot := sw.GetSnapshot()
	if snapshot.TotalRequests != 2 {
		t.Errorf("重置前总请求数应为2，实际为 %d", snapshot.TotalRequests)
	}
	
	// 重置
	sw.Reset()
	
	// 检查数据被清空
	snapshot = sw.GetSnapshot()
	if snapshot.TotalRequests != 0 {
		t.Errorf("重置后总请求数应为0，实际为 %d", snapshot.TotalRequests)
	}
	if snapshot.SuccessCount != 0 {
		t.Errorf("重置后成功请求数应为0，实际为 %d", snapshot.SuccessCount)
	}
	if snapshot.FailureCount != 0 {
		t.Errorf("重置后失败请求数应为0，实际为 %d", snapshot.FailureCount)
	}
}

func TestMetricTypeString(t *testing.T) {
	tests := []struct {
		metric   MetricType
		expected string
	}{
		{MetricSuccess, "success"},
		{MetricFailure, "failure"},
		{MetricTimeout, "timeout"},
		{MetricReject, "reject"},
		{MetricType(999), "unknown"}, // 未知类型
	}
	
	for _, test := range tests {
		if result := test.metric.String(); result != test.expected {
			t.Errorf("MetricType %d String()应返回 %s，实际返回 %s", 
				test.metric, test.expected, result)
		}
	}
}

func TestWindowSnapshotString(t *testing.T) {
	snapshot := &WindowSnapshot{
		WindowStart:     time.Now().Add(-10 * time.Second),
		WindowEnd:       time.Now(),
		WindowSize:      10 * time.Second,
		BucketSize:      2 * time.Second,
		SlowThreshold:   500 * time.Millisecond,
		TotalRequests:   100,
		SuccessCount:    70,
		FailureCount:    20,
		TimeoutCount:    10,
		ErrorRequests:   30,
		SlowCount:       15,
		AverageLatency:  250 * time.Millisecond,
		ErrorRate:       0.3,
		SlowRate:        0.15,
	}
	
	str := snapshot.String()
	if str == "" {
		t.Error("String()不应返回空字符串")
	}
	
	// 检查是否包含关键信息
	expectedSubstrings := []string{
		"total: 100",
		"success: 70", 
		"error: 30",
		"error_rate: 30.00%",
		"slow_rate: 15.00%",
	}
	
	for _, expected := range expectedSubstrings {
		if !testContains(str, expected) {
			t.Errorf("String()输出应包含 '%s'，实际输出: %s", expected, str)
		}
	}
}

// 辅助函数：检查字符串是否包含子串
func testContains(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// 基准测试
func BenchmarkSlidingWindowRecord(b *testing.B) {
	config := DefaultSlidingWindowConfig()
	sw, _ := NewSlidingWindow(config)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sw.Record(MetricSuccess, 100*time.Millisecond)
		}
	})
}

func BenchmarkSlidingWindowGetSnapshot(b *testing.B) {
	config := DefaultSlidingWindowConfig()
	sw, _ := NewSlidingWindow(config)
	
	// 预先记录一些数据
	for i := 0; i < 1000; i++ {
		sw.Record(MetricSuccess, time.Duration(i)*time.Microsecond)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sw.GetSnapshot()
	}
}

func BenchmarkMetricBucketRecord(b *testing.B) {
	bucket := NewMetricBucket(time.Now())
	slowThreshold := 500 * time.Millisecond
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bucket.Record(MetricSuccess, 100*time.Millisecond, slowThreshold)
	}
}