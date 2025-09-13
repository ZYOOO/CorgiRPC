package benchmarks

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"github.com/ZYOOO/CorgiRPC/internal/connpool"
	"github.com/ZYOOO/CorgiRPC/internal/transport"
)

// BenchmarkConfig 基准测试配置
type BenchmarkConfig struct {
	Concurrency int           // 并发数
	PayloadSize int           // 负载大小
	Duration    time.Duration // 测试持续时间
	ServerAddr  string        // 服务端地址
}

// DefaultBenchmarkConfig 返回默认基准测试配置
func DefaultBenchmarkConfig() *BenchmarkConfig {
	return &BenchmarkConfig{
		Concurrency: 100,
		PayloadSize: 64,
		Duration:    10 * time.Second,
		ServerAddr:  "localhost:18080",
	}
}

// MockEchoServer 模拟回显服务器
type MockEchoServer struct {
	listener net.Listener
	config   *transport.MuxConfig
	stopped  int32
}

// NewMockEchoServer 创建模拟回显服务器
func NewMockEchoServer(addr string) (*MockEchoServer, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	
	server := &MockEchoServer{
		listener: listener,
		config:   transport.DefaultMuxConfig(),
	}
	
	go server.serve()
	return server, nil
}

// serve 服务循环
func (s *MockEchoServer) serve() {
	for {
		if atomic.LoadInt32(&s.stopped) != 0 {
			return
		}
		
		conn, err := s.listener.Accept()
		if err != nil {
			if atomic.LoadInt32(&s.stopped) != 0 {
				return
			}
			continue
		}
		
		go s.handleConnection(conn)
	}
}

// handleConnection 处理连接
func (s *MockEchoServer) handleConnection(conn net.Conn) {
	defer conn.Close()
	
	mux := transport.NewMultiplexer(conn, s.config)
	defer mux.Close()
	
	// 模拟服务端处理
	codec := transport.NewStreamFrameCodec(conn)
	defer codec.Close()
	
	for {
		frame, err := codec.ReadFrame()
		if err != nil {
			return
		}
		
		// 回显响应
		responseFrame := &transport.Frame{
			Header: transport.FrameHeader{
				Magic:     transport.MagicNumber,
				Version:   transport.ProtocolVersion,
				Flags:     transport.SerializationGob,
				RequestID: frame.Header.RequestID,
				Length:    uint32(len(frame.Body)),
			},
			Body: frame.Body,
		}
		
		codec.WriteFrame(responseFrame)
	}
}

// Stop 停止服务器
func (s *MockEchoServer) Stop() {
	atomic.StoreInt32(&s.stopped, 1)
	s.listener.Close()
}

// BenchmarkResult 基准测试结果
type BenchmarkResult struct {
	TotalRequests   int64         // 总请求数
	SuccessRequests int64         // 成功请求数
	FailedRequests  int64         // 失败请求数
	Duration        time.Duration // 实际持续时间
	QPS             float64       // 每秒查询数
	AvgLatency      time.Duration // 平均延迟
	P95Latency      time.Duration // P95延迟
	P99Latency      time.Duration // P99延迟
}

// String 返回结果的字符串表示
func (r *BenchmarkResult) String() string {
	return fmt.Sprintf(
		"QPS: %.2f, AvgLatency: %v, P95: %v, P99: %v, Success: %d/%d",
		r.QPS, r.AvgLatency, r.P95Latency, r.P99Latency,
		r.SuccessRequests, r.TotalRequests,
	)
}

// LatencyRecorder 延迟记录器
type LatencyRecorder struct {
	latencies []time.Duration
	mu        sync.Mutex
}

func NewLatencyRecorder() *LatencyRecorder {
	return &LatencyRecorder{
		latencies: make([]time.Duration, 0, 10000),
	}
}

func (r *LatencyRecorder) Record(latency time.Duration) {
	r.mu.Lock()
	r.latencies = append(r.latencies, latency)
	r.mu.Unlock()
}

func (r *LatencyRecorder) GetPercentile(p float64) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if len(r.latencies) == 0 {
		return 0
	}
	
	// 简单排序计算分位数
	sorted := make([]time.Duration, len(r.latencies))
	copy(sorted, r.latencies)
	
	// 简单冒泡排序（测试用）
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	
	index := int(float64(len(sorted)) * p)
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	
	return sorted[index]
}

func (r *LatencyRecorder) GetAverage() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if len(r.latencies) == 0 {
		return 0
	}
	
	var total time.Duration
	for _, latency := range r.latencies {
		total += latency
	}
	
	return total / time.Duration(len(r.latencies))
}

// runShortConnectionBenchmark 运行短连接基准测试
func runShortConnectionBenchmark(config *BenchmarkConfig) (*BenchmarkResult, error) {
	payload := make([]byte, config.PayloadSize)
	for i := range payload {
		payload[i] = byte(i % 256)
	}
	
	var wg sync.WaitGroup
	var totalRequests int64
	var successRequests int64
	var failedRequests int64
	
	recorder := NewLatencyRecorder()
	start := time.Now()
	
	// 启动并发协程
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			for time.Since(start) < config.Duration {
				atomic.AddInt64(&totalRequests, 1)
				
				// 每次请求创建新连接
				reqStart := time.Now()
				conn, err := net.Dial("tcp", config.ServerAddr)
				if err != nil {
					atomic.AddInt64(&failedRequests, 1)
					continue
				}
				
				// 发送请求
				codec := transport.NewStreamFrameCodec(conn)
				frame := transport.NewFrame(1, payload)
				err = codec.WriteFrame(frame)
				if err != nil {
					conn.Close()
					atomic.AddInt64(&failedRequests, 1)
					continue
				}
				
				// 接收响应
				_, err = codec.ReadFrame()
				conn.Close()
				
				latency := time.Since(reqStart)
				
				if err != nil {
					atomic.AddInt64(&failedRequests, 1)
				} else {
					atomic.AddInt64(&successRequests, 1)
					recorder.Record(latency)
				}
			}
		}()
	}
	
	wg.Wait()
	actualDuration := time.Since(start)
	
	return &BenchmarkResult{
		TotalRequests:   atomic.LoadInt64(&totalRequests),
		SuccessRequests: atomic.LoadInt64(&successRequests),
		FailedRequests:  atomic.LoadInt64(&failedRequests),
		Duration:        actualDuration,
		QPS:             float64(atomic.LoadInt64(&successRequests)) / actualDuration.Seconds(),
		AvgLatency:      recorder.GetAverage(),
		P95Latency:      recorder.GetPercentile(0.95),
		P99Latency:      recorder.GetPercentile(0.99),
	}, nil
}

// runConnectionPoolBenchmark 运行连接池基准测试
func runConnectionPoolBenchmark(config *BenchmarkConfig) (*BenchmarkResult, error) {
	payload := make([]byte, config.PayloadSize)
	for i := range payload {
		payload[i] = byte(i % 256)
	}
	
	// 创建连接池
	poolConfig := connpool.DefaultPoolConfig()
	poolConfig.MaxConnsPerHost = config.Concurrency / 2 // 连接数是并发数的一半
	poolConfig.HealthCheckInterval = 0 // 禁用健康检查提高性能
	
	factory := func(address string) (net.Conn, error) {
		return net.Dial("tcp", address)
	}
	
	pool := connpool.NewConnectionPool(poolConfig, factory)
	defer pool.Close()
	
	var wg sync.WaitGroup
	var totalRequests int64
	var successRequests int64
	var failedRequests int64
	
	recorder := NewLatencyRecorder()
	start := time.Now()
	
	// 启动并发协程
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			for time.Since(start) < config.Duration {
				atomic.AddInt64(&totalRequests, 1)
				
				reqStart := time.Now()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				
				// 从连接池获取连接
				conn, err := pool.GetConnection(ctx, config.ServerAddr)
				if err != nil {
					atomic.AddInt64(&failedRequests, 1)
					cancel()
					continue
				}
				
				// 发送请求
				_, err = conn.SendRequest(ctx, payload)
				
				// 归还连接
				pool.PutConnection(conn)
				cancel()
				
				latency := time.Since(reqStart)
				
				if err != nil {
					atomic.AddInt64(&failedRequests, 1)
				} else {
					atomic.AddInt64(&successRequests, 1)
					recorder.Record(latency)
				}
			}
		}()
	}
	
	wg.Wait()
	actualDuration := time.Since(start)
	
	return &BenchmarkResult{
		TotalRequests:   atomic.LoadInt64(&totalRequests),
		SuccessRequests: atomic.LoadInt64(&successRequests),
		FailedRequests:  atomic.LoadInt64(&failedRequests),
		Duration:        actualDuration,
		QPS:             float64(atomic.LoadInt64(&successRequests)) / actualDuration.Seconds(),
		AvgLatency:      recorder.GetAverage(),
		P95Latency:      recorder.GetPercentile(0.95),
		P99Latency:      recorder.GetPercentile(0.99),
	}, nil
}

// BenchmarkShortConnection_vs_ConnectionPool 对比短连接和连接池的性能
func BenchmarkShortConnection_vs_ConnectionPool(b *testing.B) {
	// 启动模拟服务器
	server, err := NewMockEchoServer(":18080")
	if err != nil {
		b.Fatalf("启动服务器失败: %v", err)
	}
	defer server.Stop()
	
	// 等待服务器启动
	time.Sleep(100 * time.Millisecond)
	
	config := DefaultBenchmarkConfig()
	config.Duration = 5 * time.Second // 缩短测试时间
	
	b.Run("ShortConnection", func(b *testing.B) {
		result, err := runShortConnectionBenchmark(config)
		if err != nil {
			b.Fatalf("短连接测试失败: %v", err)
		}
		
		b.Logf("短连接结果: %s", result.String())
		
		// 设置基准测试指标
		b.ReportMetric(result.QPS, "qps")
		b.ReportMetric(float64(result.AvgLatency.Nanoseconds())/1000000, "avg_latency_ms")
		b.ReportMetric(float64(result.P95Latency.Nanoseconds())/1000000, "p95_latency_ms")
	})
	
	b.Run("ConnectionPool", func(b *testing.B) {
		result, err := runConnectionPoolBenchmark(config)
		if err != nil {
			b.Fatalf("连接池测试失败: %v", err)
		}
		
		b.Logf("连接池结果: %s", result.String())
		
		// 设置基准测试指标
		b.ReportMetric(result.QPS, "qps")
		b.ReportMetric(float64(result.AvgLatency.Nanoseconds())/1000000, "avg_latency_ms")
		b.ReportMetric(float64(result.P95Latency.Nanoseconds())/1000000, "p95_latency_ms")
	})
}

// TestPerformanceComparison 性能对比测试
func TestPerformanceComparison(t *testing.T) {
	// 启动服务器
	server, err := NewMockEchoServer(":18081")
	if err != nil {
		t.Fatalf("启动服务器失败: %v", err)
	}
	defer server.Stop()
	
	time.Sleep(100 * time.Millisecond)
	
	config := DefaultBenchmarkConfig()
	config.ServerAddr = "localhost:18081"
	config.Duration = 3 * time.Second
	
	t.Logf("开始性能对比测试...")
	t.Logf("配置: 并发=%d, 负载大小=%d字节, 持续时间=%v",
		config.Concurrency, config.PayloadSize, config.Duration)
	
	// 测试短连接
	t.Logf("测试短连接性能...")
	shortResult, err := runShortConnectionBenchmark(config)
	if err != nil {
		t.Fatalf("短连接测试失败: %v", err)
	}
	
	// 测试连接池
	t.Logf("测试连接池性能...")
	poolResult, err := runConnectionPoolBenchmark(config)
	if err != nil {
		t.Fatalf("连接池测试失败: %v", err)
	}
	
	// 输出结果
	t.Logf("=== 性能对比结果 ===")
	t.Logf("短连接: %s", shortResult.String())
	t.Logf("连接池: %s", poolResult.String())
	
	// 计算提升比例
	if shortResult.QPS > 0 {
		qpsImprovement := (poolResult.QPS - shortResult.QPS) / shortResult.QPS * 100
		t.Logf("QPS 提升: %.1f%%", qpsImprovement)
	}
	
	if shortResult.AvgLatency > 0 {
		latencyImprovement := (float64(shortResult.AvgLatency-poolResult.AvgLatency) / float64(shortResult.AvgLatency)) * 100
		t.Logf("平均延迟改善: %.1f%%", latencyImprovement)
	}
	
	if shortResult.P95Latency > 0 {
		p95Improvement := (float64(shortResult.P95Latency-poolResult.P95Latency) / float64(shortResult.P95Latency)) * 100
		t.Logf("P95延迟改善: %.1f%%", p95Improvement)
	}
	
	// 验证连接池性能优于短连接
	if poolResult.QPS <= shortResult.QPS {
		t.Logf("警告: 连接池QPS (%v) 没有显著优于短连接 (%v)", poolResult.QPS, shortResult.QPS)
	}
	
	if poolResult.AvgLatency >= shortResult.AvgLatency {
		t.Logf("警告: 连接池平均延迟 (%v) 没有显著优于短连接 (%v)", poolResult.AvgLatency, shortResult.AvgLatency)
	}
}

// TestConcurrencyJitter 测试并发抖动场景
func TestConcurrencyJitter(t *testing.T) {
	server, err := NewMockEchoServer(":18082")
	if err != nil {
		t.Fatalf("启动服务器失败: %v", err)
	}
	defer server.Stop()
	
	time.Sleep(100 * time.Millisecond)
	
	// 创建连接池
	poolConfig := connpool.DefaultPoolConfig()
	poolConfig.HealthCheckInterval = 0
	
	factory := func(address string) (net.Conn, error) {
		return net.Dial("tcp", "localhost:18082")
	}
	
	pool := connpool.NewConnectionPool(poolConfig, factory)
	defer pool.Close()
	
	payload := make([]byte, 64)
	var successCount int64
	var errorCount int64
	
	// 模拟不规则的并发模式
	concurrencyLevels := []int{10, 50, 100, 200, 50, 20, 100}
	
	t.Logf("开始并发抖动测试...")
	
	for i, concurrency := range concurrencyLevels {
		t.Logf("阶段 %d: 并发数 %d", i+1, concurrency)
		
		var wg sync.WaitGroup
		start := time.Now()
		
		for j := 0; j < concurrency; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				
				conn, err := pool.GetConnection(ctx, "localhost:18082")
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					return
				}
				
				_, err = conn.SendRequest(ctx, payload)
				pool.PutConnection(conn)
				
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
				} else {
					atomic.AddInt64(&successCount, 1)
				}
			}()
		}
		
		wg.Wait()
		t.Logf("阶段 %d 完成，耗时: %v", i+1, time.Since(start))
		
		// 短暂暂停
		time.Sleep(10 * time.Millisecond)
	}
	
	t.Logf("并发抖动测试完成")
	t.Logf("总成功: %d, 总失败: %d", successCount, errorCount)
	
	// 获取最终统计
	stats := pool.GetStats()
	for addr, stat := range stats {
		t.Logf("地址 %s: 总连接=%d, 活跃=%d, 空闲=%d, 错误=%d",
			addr, stat.TotalConns, stat.ActiveConns, stat.IdleConns, stat.Errors)
	}
	
	if successCount == 0 {
		t.Fatal("所有请求都失败了")
	}
}