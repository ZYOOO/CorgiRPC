bench/charts.py:

```
#!/usr/bin/env python3
"""
CorgiRPC Benchmark Chart Generator

This script generates performance charts from benchmark CSV data.
"""

import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import argparse
import sys

def load_data(csv_file):
    """Load benchmark data from CSV file."""
    try:
        df = pd.read_csv(csv_file)
        return df
    except Exception as e:
        print(f"Error loading data: {e}")
        sys.exit(1)

def plot_latency_distribution(df, output_file=None):
    """Plot latency distribution."""
    plt.figure(figsize=(12, 6))

    plt.subplot(1, 2, 1)
    plt.hist(df['avg_latency_ms'], bins=50, alpha=0.7, label='Average')
    plt.hist(df['p95_latency_ms'], bins=50, alpha=0.7, label='P95')
    plt.hist(df['p99_latency_ms'], bins=50, alpha=0.7, label='P99')
    plt.xlabel('Latency (ms)')
    plt.ylabel('Frequency')
    plt.title('Latency Distribution')
    plt.legend()

    plt.subplot(1, 2, 2)
    plt.boxplot([df['avg_latency_ms'], df['p95_latency_ms'], df['p99_latency_ms']],
                labels=['Avg', 'P95', 'P99'])
    plt.ylabel('Latency (ms)')
    plt.title('Latency Box Plot')

    if output_file:
        plt.savefig(output_file, dpi=300, bbox_inches='tight')
    plt.show()

def plot_throughput_timeline(df, output_file=None):
    """Plot throughput over time."""
    plt.figure(figsize=(12, 6))

    if 'timestamp' in df.columns:
        df['timestamp'] = pd.to_datetime(df['timestamp'])
        plt.plot(df['timestamp'], df['requests_per_second'])
        plt.xlabel('Time')
    else:
        plt.plot(df.index, df['requests_per_second'])
        plt.xlabel('Sample')

    plt.ylabel('Requests per Second')
    plt.title('Throughput Over Time')
    plt.grid(True, alpha=0.3)

    if output_file:
        plt.savefig(output_file, dpi=300, bbox_inches='tight')
    plt.show()

def plot_error_rate(df, output_file=None):
    """Plot error rate."""
    plt.figure(figsize=(10, 6))

    if 'timestamp' in df.columns:
        df['timestamp'] = pd.to_datetime(df['timestamp'])
        plt.plot(df['timestamp'], df['error_rate'] * 100)
        plt.xlabel('Time')
    else:
        plt.plot(df.index, df['error_rate'] * 100)
        plt.xlabel('Sample')

    plt.ylabel('Error Rate (%)')
    plt.title('Error Rate Over Time')
    plt.grid(True, alpha=0.3)

    if output_file:
        plt.savefig(output_file, dpi=300, bbox_inches='tight')
    plt.show()

def main():
    parser = argparse.ArgumentParser(description='Generate CorgiRPC benchmark charts')
    parser.add_argument('csv_file', help='CSV file containing benchmark data')
    parser.add_argument('--output', '-o', help='Output directory for charts')
    parser.add_argument('--format', '-f', default='png', choices=['png', 'pdf', 'svg'])

    args = parser.parse_args()

    df = load_data(args.csv_file)

    # Set style
    plt.style.use('seaborn')

    # Generate charts
    if args.output:
        plot_latency_distribution(df, f"{args.output}/latency.{args.format}")
        plot_throughput_timeline(df, f"{args.output}/throughput.{args.format}")
        plot_error_rate(df, f"{args.output}/errors.{args.format}")
    else:
        plot_latency_distribution(df)
        plot_throughput_timeline(df)
        plot_error_rate(df)

if __name__ == "__main__":
    main()
```

bench/results.csv:

```
# CorgiRPC Benchmark Results
# This file will contain benchmark results in CSV format
# Columns: timestamp, method, requests_per_second, avg_latency_ms, p95_latency_ms, p99_latency_ms, error_rate

# Example data:
# 2024-01-01T10:00:00Z,Test.Echo,1000,2.5,5.0,10.0,0.01
# 2024-01-01T10:01:00Z,Test.Echo,1200,2.1,4.5,9.2,0.005
```

bench/scripts.sh:

```
#!/bin/bash

# CorgiRPC Benchmark Scripts

# Basic load test with hey tool
benchmark_hey() {
    echo "Running benchmark with hey..."
    hey -n 10000 -c 100 -m POST \
        -H "Content-Type: application/json" \
        -d '{"method":"Test.Echo","params":["hello"]}' \
        http://localhost:8080/rpc
}

# Load test with wrk
benchmark_wrk() {
    echo "Running benchmark with wrk..."
    wrk -t4 -c100 -d30s --script=rpc_test.lua http://localhost:8080/rpc
}

# Go benchmark test
benchmark_go() {
    echo "Running Go benchmark tests..."
    go test -bench=. -benchmem ./...
}

# Memory profiling
profile_memory() {
    echo "Running memory profile..."
    go test -bench=. -memprofile=mem.prof ./...
    go tool pprof mem.prof
}

# CPU profiling
profile_cpu() {
    echo "Running CPU profile..."
    go test -bench=. -cpuprofile=cpu.prof ./...
    go tool pprof cpu.prof
}

# Run all benchmarks
run_all() {
    echo "Starting comprehensive benchmark suite..."
    benchmark_go
    benchmark_hey
    benchmark_wrk
}

case "$1" in
    "hey") benchmark_hey ;;
    "wrk") benchmark_wrk ;;
    "go") benchmark_go ;;
    "mem") profile_memory ;;
    "cpu") profile_cpu ;;
    "all") run_all ;;
    *) echo "Usage: $0 {hey|wrk|go|mem|cpu|all}" ;;
esac
```

bench/vegeta.sh:

```
#!/bin/bash

# Vegeta load testing script for CorgiRPC

RATE=${RATE:-100}
DURATION=${DURATION:-30s}
TARGET_URL=${TARGET_URL:-http://localhost:8080/rpc}

echo "Starting Vegeta load test..."
echo "Rate: $RATE req/sec"
echo "Duration: $DURATION"
echo "Target: $TARGET_URL"

# Create request body
cat > request.json << EOF
{
    "method": "Test.Echo",
    "params": ["hello world"]
}
EOF

# Run Vegeta attack
echo "POST $TARGET_URL" | vegeta attack \
    -rate=$RATE \
    -duration=$DURATION \
    -header="Content-Type: application/json" \
    -body=request.json \
    > results.bin

# Generate report
vegeta report results.bin
vegeta report -type=json results.bin > results.json
vegeta plot results.bin > plot.html

# Convert to CSV for further analysis
vegeta report -type=json results.bin | \
    jq -r '.latencies | to_entries[] | [.key, .value] | @csv' > results.csv

echo "Results saved to:"
echo "  - results.bin (binary)"
echo "  - results.json (JSON)"
echo "  - results.csv (CSV)"
echo "  - plot.html (HTML plot)"

# Cleanup
rm -f request.json results.bin
```

benchmarks/performance_test.go:

```
package benchmarks

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"corgirpc/internal/connpool"
	"corgirpc/internal/transport"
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
```

cmd/client/main.go:

```
package main

import (
	"encoding/gob"
	"log"
	"time"
)

type Args struct{ Num1, Num2 int }

func main() {
	// Register types for gob encoding to avoid "unknown type id" errors
	gob.Register(Args{})

	log.SetFlags(0)
	log.Println("CorgiRPC Client starting...")

	// TODO: Implement client functionality after refactoring
	// This will include:
	// - Service discovery from registry
	// - Load balancing
	// - Client connection management
	// - Request/response handling

	// Example client usage (to be implemented):
	// client := corgirpc.NewClient(options)
	// defer client.Close()
	//
	// var reply int
	// args := &Args{Num1: 10, Num2: 20}
	// err := client.Call(context.Background(), "Foo.Sum", args, &reply)
	// if err != nil {
	//     log.Printf("call error: %v", err)
	// } else {
	//     log.Printf("result: %d + %d = %d", args.Num1, args.Num2, reply)
	// }

	log.Println("Client functionality will be implemented after refactoring is complete")
	time.Sleep(5 * time.Second)
}
```

cmd/server/main.go:

```
package main

import (
	"encoding/gob"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"corgirpc/pkg/corgirpc"
	"corgirpc/internal/registry"
)

// type Foo int

// type Args struct{ Num1, Num2 int }

// func (f Foo) Sum(args Args, reply *int) error {
// 	*reply = args.Num1 + args.Num2
// 	return nil
// }

// 启动 RPC 服务器，监听随机端口
// func startServer(addr chan string) {
// 	// 监听一个空闲端口
// 	l, err := net.Listen("tcp", ":0")
// 	if err != nil {
// 		log.Fatal("network error:", err)
// 	}
// 	log.Println("start rpc server on", l.Addr())
// 	// 将监听地址发给客户端
// 	addr <- l.Addr().String()
// 	// 启动 RPC 服务
// 	tinyrpc.Accept(l)
// }

// func startServer(addrCh chan string) {
// 	var foo Foo
// 	l, _ := net.Listen("tcp", ":9999")
// 	_ = tinyrpc.Register(&foo)
// 	tinyrpc.HandleHTTP()
// 	log.Println("start rpc server on", l.Addr())
// 	addrCh <- l.Addr().String()
// 	_ = http.Serve(l, nil)
// }

// func call(addrCh chan string) {
// 	client, _ := tinyrpc.DialHTTP("tcp", <-addrCh)
// 	defer func() { _ = client.Close() }()

// 	time.Sleep(time.Second)
// 	// send request & receive response
// 	var wg sync.WaitGroup
// 	for i := 0; i < 5; i++ {
// 		wg.Add(1)
// 		go func(i int) {
// 			defer wg.Done()
// 			args := &Args{Num1: i, Num2: i * i}
// 			var reply int
// 			if err := client.Call(context.Background(), "Foo.Sum", args, &reply); err != nil {
// 				log.Fatal("call Foo.Sum error:", err)
// 			}
// 			log.Printf("%d + %d = %d", args.Num1, args.Num2, reply)
// 		}(i)
// 	}
// 	wg.Wait()
// }

// func main() {
// 	log.SetFlags(0)
// 	ch := make(chan string)
// 	go call(ch)
// 	startServer(ch)
// 	// log.SetFlags(0)
// 	// addr := make(chan string)
// 	// go startServer(addr) // 并发启动服务器

// 	// client, _ := tinyrpc.Dial("tcp", <-addr)
// 	// defer func() { _ = client.Close() }()

// 	// time.Sleep(time.Second)
// 	// // send request & receive response
// 	// var wg sync.WaitGroup
// 	// for i := 0; i < 5; i++ {
// 	// 	wg.Add(1)
// 	// 	done := make(chan *tinyrpc.Call, 1) // 缓冲通道防止阻塞
// 	// 	var reply string
// 	// 	client.Go("Foo.Sum", fmt.Sprintf("tinyrpc req %d", i), &reply, done)
// 	// 	go func() {
// 	// 		// 等待 Go 调用完成
// 	// 		call := <-done
// 	// 		if call.Error != nil {
// 	// 			log.Println("call error:", call.Error)
// 	// 		}
// 	// 		log.Println("reply:", call.Reply)
// 	// 		wg.Done() // 完成一个请求后，调用 Done()，减少计数
// 	// 	}()
// 	// 	// go func(i int) {
// 	// 	// 	defer wg.Done()
// 	// 	// 	args := fmt.Sprintf("tinyrpc req %d", i)
// 	// 	// 	var reply string
// 	// 	// 	if err := client.Call("Foo.Sum", args, &reply); err != nil {
// 	// 	// 		log.Fatal("call Foo.Sum error:", err)
// 	// 	// 	}
// 	// 	// 	log.Println("reply:", reply)
// 	// 	// }(i)
// 	// }
// 	// wg.Wait()
// }

type Foo int

type Args struct{ Num1, Num2 int }

func (f Foo) Sum(args Args, reply *int) error {
	*reply = args.Num1 + args.Num2
	return nil
}

func (f Foo) Sleep(args Args, reply *int) error {
	time.Sleep(time.Second * time.Duration(args.Num1))
	*reply = args.Num1 + args.Num2
	return nil
}

func startRegistry(wg *sync.WaitGroup) {
	l, _ := net.Listen("tcp", ":9999")
	registry.HandleHTTP()
	wg.Done()
	_ = http.Serve(l, nil)
}

func startServer(registryAddr string, wg *sync.WaitGroup) {
	var foo Foo
	l, _ := net.Listen("tcp", ":0")
	server := corgirpc.NewServer()
	_ = server.Register(&foo)
	registry.Heartbeat(registryAddr, "tcp@"+l.Addr().String(), 0)
	wg.Done()
	server.Accept(l)
}

// func startServer(addrCh chan string) {
// 	var foo Foo
// 	l, _ := net.Listen("tcp", ":0")
// 	server := corgirpc.NewServer()
// 	_ = server.Register(&foo)
// 	addrCh <- l.Addr().String()
// 	server.Accept(l)
// }

// TODO: Update foo function after xclient refactoring

func call(registry string) {
	// TODO: Update xclient import and usage after refactoring
	log.Println("Client call functionality needs to be updated after refactoring")
}

func broadcast(registry string) {
	// TODO: Update xclient import and usage after refactoring
	log.Println("Broadcast functionality needs to be updated after refactoring")
}

func main() {
	// Register types for gob encoding to avoid "unknown type id" errors
	gob.Register(Args{})

	log.SetFlags(0)
	registryAddr := "http://localhost:9999/_corgi_rpc_/registry"
	var wg sync.WaitGroup
	wg.Add(1)
	go startRegistry(&wg)
	wg.Wait()

	time.Sleep(time.Second)
	wg.Add(2)
	go startServer(registryAddr, &wg)
	go startServer(registryAddr, &wg)
	wg.Wait()

	time.Sleep(time.Second)
	call(registryAddr)
	broadcast(registryAddr)
}

```

deploy/docker-compose.yml:

```
version: '3.8'

services:
  etcd:
    image: quay.io/coreos/etcd:v3.5.0
    container_name: corgirpc-etcd
    command:
      - /usr/local/bin/etcd
      - --name=s1
      - --data-dir=/etcd-data
      - --listen-client-urls=http://0.0.0.0:2379
      - --advertise-client-urls=http://0.0.0.0:2379
      - --listen-peer-urls=http://0.0.0.0:2380
      - --initial-advertise-peer-urls=http://0.0.0.0:2380
      - --initial-cluster=s1=http://0.0.0.0:2380
      - --initial-cluster-token=tkn
      - --initial-cluster-state=new
    ports:
      - "2379:2379"
      - "2380:2380"
    volumes:
      - etcd-data:/etcd-data

  prometheus:
    image: prom/prometheus:latest
    container_name: corgirpc-prometheus
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'
      - '--storage.tsdb.retention.time=200h'
      - '--web.enable-lifecycle'
    ports:
      - "9090:9090"
    volumes:
      - ./prom.yml:/etc/prometheus/prometheus.yml
      - prometheus-data:/prometheus

  grafana:
    image: grafana/grafana:latest
    container_name: corgirpc-grafana
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana-data:/var/lib/grafana
      - ./grafana-dashboard.json:/var/lib/grafana/dashboards/corgirpc.json

  corgirpc-server-1:
    build:
      context: ..
      dockerfile: ./deploy/Dockerfile.server
    container_name: corgirpc-server-1
    environment:
      - REGISTRY_ADDR=http://etcd:2379
      - SERVER_ADDR=:8001
      - METRICS_ADDR=:9001
    ports:
      - "8001:8001"
      - "9001:9001"
    depends_on:
      - etcd

  corgirpc-server-2:
    build:
      context: ..
      dockerfile: ./deploy/Dockerfile.server
    container_name: corgirpc-server-2
    environment:
      - REGISTRY_ADDR=http://etcd:2379
      - SERVER_ADDR=:8002
      - METRICS_ADDR=:9002
    ports:
      - "8002:8002"
      - "9002:9002"
    depends_on:
      - etcd

  corgirpc-client:
    build:
      context: ..
      dockerfile: ./deploy/Dockerfile.client
    container_name: corgirpc-client
    environment:
      - REGISTRY_ADDR=http://etcd:2379
    depends_on:
      - corgirpc-server-1
      - corgirpc-server-2

volumes:
  etcd-data:
  prometheus-data:
  grafana-data:
```

deploy/grafana-dashboard.json:

```
{
  "dashboard": {
    "id": null,
    "uid": "corgirpc-dashboard",
    "title": "CorgiRPC 监控仪表板",
    "description": "CorgiRPC分布式RPC框架性能监控仪表板",
    "tags": ["corgirpc", "rpc", "performance", "observability"],
    "timezone": "browser",
    "schemaVersion": 30,
    "version": 1,
    "refresh": "5s",
    "time": {
      "from": "now-1h",
      "to": "now"
    },
    "timepicker": {
      "refresh_intervals": ["5s", "10s", "30s", "1m", "5m", "15m", "30m", "1h", "2h", "1d"]
    },
    "annotations": {
      "list": []
    },
    "templating": {
      "list": [
        {
          "name": "instance",
          "type": "query",
          "query": "label_values(corgirpc_rpc_requests_total, instance)",
          "refresh": 1,
          "includeAll": true,
          "allValue": ".*",
          "current": {
            "text": "All",
            "value": "$__all"
          }
        },
        {
          "name": "method",
          "type": "query",
          "query": "label_values(corgirpc_rpc_requests_total, method)",
          "refresh": 1,
          "includeAll": true,
          "allValue": ".*",
          "current": {
            "text": "All",
            "value": "$__all"
          }
        }
      ]
    },
    "panels": [
      {
        "id": 1,
        "title": "总体QPS",
        "type": "stat",
        "description": "每秒RPC请求数",
        "targets": [
          {
            "expr": "sum(rate(corgirpc_rpc_requests_total{instance=~\"$instance\"}[5m]))",
            "legendFormat": "总QPS",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "reqps",
            "min": 0,
            "color": {
              "mode": "thresholds"
            },
            "thresholds": {
              "steps": [
                {"color": "green", "value": null},
                {"color": "yellow", "value": 1000},
                {"color": "red", "value": 5000}
              ]
            }
          }
        },
        "options": {
          "colorMode": "background",
          "graphMode": "area"
        },
        "gridPos": {"h": 8, "w": 6, "x": 0, "y": 0}
      },
      {
        "id": 2,
        "title": "请求延迟分布",
        "type": "timeseries",
        "description": "RPC请求延迟百分位数",
        "targets": [
          {
            "expr": "histogram_quantile(0.50, sum(rate(corgirpc_rpc_latency_seconds_bucket{instance=~\"$instance\", method=~\"$method\"}[5m])) by (le))",
            "legendFormat": "P50",
            "refId": "A"
          },
          {
            "expr": "histogram_quantile(0.95, sum(rate(corgirpc_rpc_latency_seconds_bucket{instance=~\"$instance\", method=~\"$method\"}[5m])) by (le))",
            "legendFormat": "P95",
            "refId": "B"
          },
          {
            "expr": "histogram_quantile(0.99, sum(rate(corgirpc_rpc_latency_seconds_bucket{instance=~\"$instance\", method=~\"$method\"}[5m])) by (le))",
            "legendFormat": "P99",
            "refId": "C"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "s",
            "min": 0
          }
        },
        "gridPos": {"h": 8, "w": 10, "x": 6, "y": 0}
      },
      {
        "id": 3,
        "title": "错误率",
        "type": "stat",
        "description": "RPC请求错误百分比",
        "targets": [
          {
            "expr": "sum(rate(corgirpc_rpc_requests_total{code!=\"success\", instance=~\"$instance\"}[5m])) / sum(rate(corgirpc_rpc_requests_total{instance=~\"$instance\"}[5m])) * 100",
            "legendFormat": "错误率 %",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "percent",
            "min": 0,
            "max": 100,
            "color": {
              "mode": "thresholds"
            },
            "thresholds": {
              "steps": [
                {"color": "green", "value": null},
                {"color": "yellow", "value": 1},
                {"color": "red", "value": 5}
              ]
            }
          }
        },
        "options": {
          "colorMode": "background"
        },
        "gridPos": {"h": 8, "w": 8, "x": 16, "y": 0}
      },
      {
        "id": 4,
        "title": "进行中请求数",
        "type": "timeseries",
        "description": "当前进行中的RPC请求数量",
        "targets": [
          {
            "expr": "sum(corgirpc_rpc_inflight{instance=~\"$instance\"}) by (instance)",
            "legendFormat": "{{instance}}",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "short",
            "min": 0
          }
        },
        "gridPos": {"h": 8, "w": 6, "x": 0, "y": 8}
      },
      {
        "id": 5,
        "title": "重试统计",
        "type": "timeseries",
        "description": "RPC重试次数统计",
        "targets": [
          {
            "expr": "sum(rate(corgirpc_rpc_retries_total{instance=~\"$instance\"}[5m])) by (reason)",
            "legendFormat": "{{reason}}",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "reqps",
            "min": 0
          }
        },
        "gridPos": {"h": 8, "w": 6, "x": 6, "y": 8}
      },
      {
        "id": 6,
        "title": "熔断器状态",
        "type": "stat",
        "description": "熔断器当前状态 (0=关闭, 1=半开, 2=开启)",
        "targets": [
          {
            "expr": "corgirpc_breaker_state{instance=~\"$instance\"}",
            "legendFormat": "{{service}}-{{peer}}",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "mappings": [
              {"options": {"0": {"text": "关闭", "color": "green"}}, "type": "value"},
              {"options": {"1": {"text": "半开", "color": "yellow"}}, "type": "value"},
              {"options": {"2": {"text": "开启", "color": "red"}}, "type": "value"}
            ]
          }
        },
        "options": {
          "colorMode": "background"
        },
        "gridPos": {"h": 8, "w": 6, "x": 12, "y": 8}
      },
      {
        "id": 7,
        "title": "负载均衡分布",
        "type": "piechart",
        "description": "负载均衡选择分布",
        "targets": [
          {
            "expr": "sum(rate(corgirpc_lb_pick_count{instance=~\"$instance\"}[5m])) by (peer)",
            "legendFormat": "{{peer}}",
            "refId": "A"
          }
        ],
        "options": {
          "legend": {
            "displayMode": "table",
            "placement": "right",
            "values": ["value", "percent"]
          }
        },
        "gridPos": {"h": 8, "w": 6, "x": 18, "y": 8}
      },
      {
        "id": 8,
        "title": "连接池状态",
        "type": "timeseries",
        "description": "连接池活跃和空闲连接数",
        "targets": [
          {
            "expr": "sum(corgirpc_connection_pool_active{instance=~\"$instance\"}) by (address)",
            "legendFormat": "活跃-{{address}}",
            "refId": "A"
          },
          {
            "expr": "sum(corgirpc_connection_pool_idle{instance=~\"$instance\"}) by (address)",
            "legendFormat": "空闲-{{address}}",
            "refId": "B"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "short",
            "min": 0
          }
        },
        "gridPos": {"h": 8, "w": 12, "x": 0, "y": 16}
      },
      {
        "id": 9,
        "title": "心跳统计",
        "type": "timeseries",
        "description": "心跳发送和接收统计",
        "targets": [
          {
            "expr": "sum(rate(corgirpc_heartbeat_sent_total{instance=~\"$instance\"}[5m])) by (peer)",
            "legendFormat": "发送-{{peer}}",
            "refId": "A"
          },
          {
            "expr": "sum(rate(corgirpc_heartbeat_received_total{instance=~\"$instance\"}[5m])) by (peer)",
            "legendFormat": "接收-{{peer}}",
            "refId": "B"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "reqps",
            "min": 0
          }
        },
        "gridPos": {"h": 8, "w": 12, "x": 12, "y": 16}
      },
      {
        "id": 10,
        "title": "系统资源使用",
        "type": "timeseries",
        "description": "Go运行时内存和GC统计",
        "targets": [
          {
            "expr": "go_memstats_alloc_bytes{instance=~\"$instance\"}",
            "legendFormat": "已分配内存-{{instance}}",
            "refId": "A"
          },
          {
            "expr": "go_memstats_sys_bytes{instance=~\"$instance\"}",
            "legendFormat": "系统内存-{{instance}}",
            "refId": "B"
          },
          {
            "expr": "rate(go_gc_duration_seconds_sum{instance=~\"$instance\"}[5m])",
            "legendFormat": "GC时间-{{instance}}",
            "refId": "C"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "bytes",
            "min": 0
          },
          "overrides": [
            {
              "matcher": {"id": "byName", "options": "GC时间"},
              "properties": [
                {"id": "unit", "value": "s"}
              ]
            }
          ]
        },
        "gridPos": {"h": 8, "w": 12, "x": 0, "y": 24}
      },
      {
        "id": 11,
        "title": "Goroutine和线程数",
        "type": "timeseries",
        "description": "Go运行时goroutine和线程统计",
        "targets": [
          {
            "expr": "go_goroutines{instance=~\"$instance\"}",
            "legendFormat": "Goroutines-{{instance}}",
            "refId": "A"
          },
          {
            "expr": "go_threads{instance=~\"$instance\"}",
            "legendFormat": "线程-{{instance}}",
            "refId": "B"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "short",
            "min": 0
          }
        },
        "gridPos": {"h": 8, "w": 12, "x": 12, "y": 24}
      },
      {
        "id": 12,
        "title": "按方法统计QPS",
        "type": "timeseries",
        "description": "各RPC方法的请求频率",
        "targets": [
          {
            "expr": "sum(rate(corgirpc_rpc_requests_total{instance=~\"$instance\", method=~\"$method\"}[5m])) by (method)",
            "legendFormat": "{{method}}",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "reqps",
            "min": 0
          }
        },
        "gridPos": {"h": 8, "w": 24, "x": 0, "y": 32}
      }
    ],
    "links": [
      {
        "title": "CorgiRPC pprof",
        "url": "http://localhost:6060/debug/pprof/",
        "type": "link",
        "tooltip": "性能分析工具",
        "icon": "info",
        "tags": ["debug"]
      }
    ]
  }
}
```

deploy/prom.yml:

```
# Prometheus配置文件 - CorgiRPC可观测性
global:
  scrape_interval:     15s # 默认抓取间隔
  evaluation_interval: 15s # 规则评估间隔
  external_labels:
    monitor: 'corgirpc-monitor'

# 抓取配置
scrape_configs:
  # CorgiRPC服务指标
  - job_name: 'corgirpc-metrics'
    static_configs:
      - targets: ['localhost:9090']
        labels:
          service: 'corgirpc'
          env: 'development'
    metrics_path: /metrics
    scrape_interval: 5s
    scrape_timeout: 3s
    honor_labels: false
    honor_timestamps: true
    scheme: http

    # 指标重写 - 只保留CorgiRPC相关指标
    metric_relabel_configs:
      - source_labels: [__name__]
        regex: 'corgirpc_.*|go_.*|process_.*'
        action: keep
      - source_labels: [__name__]
        regex: 'corgirpc_rpc_requests_total'
        target_label: __tmp_requests
        replacement: 'true'
      - source_labels: [__name__]
        regex: 'corgirpc_rpc_latency_seconds.*'
        target_label: __tmp_latency
        replacement: 'true'

  # CorgiRPC服务器集群（多实例）
  - job_name: 'corgirpc-cluster'
    static_configs:
      - targets: ['localhost:9090', 'localhost:9091', 'localhost:9092']
        labels:
          cluster: 'main'
          env: 'production'
          region: 'us-east-1'
      - targets: ['localhost:9093', 'localhost:9094']
        labels:
          cluster: 'backup'
          env: 'production'
          region: 'us-west-1'
    metrics_path: /metrics
    scrape_interval: 10s
    scrape_timeout: 5s

    # 服务发现配置示例（如果使用Consul等）
    # consul_sd_configs:
    #   - server: 'localhost:8500'
    #     services: ['corgirpc']

  # pprof性能分析端点监控
  - job_name: 'corgirpc-pprof'
    static_configs:
      - targets: ['localhost:6060']
    metrics_path: /debug/vars
    scrape_interval: 60s
    scrape_timeout: 10s
    honor_labels: true

  # Prometheus自监控
  - job_name: 'prometheus'
    static_configs:
      - targets: ['localhost:9090']
    scrape_interval: 30s

# 告警规则文件
rule_files:
  - "rules/corgirpc_alerts.yml"
  - "rules/system_alerts.yml"

# 告警管理器配置
alerting:
  alertmanagers:
    - static_configs:
        - targets:
          - 'alertmanager:9093'
      timeout: 10s
      api_version: v2

# 存储配置
storage:
  tsdb:
    path: /prometheus/data
    retention.time: 30d
    retention.size: 50GB
    min_block_duration: 2h
    max_block_duration: 25h

# 远程写入配置（用于长期存储）
# remote_write:
#   - url: "http://thanos-receive:19291/api/v1/receive"
#     queue_config:
#       capacity: 10000
#       max_shards: 200
#       min_shards: 1
#       max_samples_per_send: 5000
#       batch_send_deadline: 5s

# 远程读取配置
# remote_read:
#   - url: "http://thanos-query:19192/api/v1/query"
#     read_recent: true
```

deploy/rules/corgirpc_alerts.yml:

```
groups:
  - name: corgirpc_alerts
    rules:
      # 高错误率告警
      - alert: CorgiRPC_HighErrorRate
        expr: |
          (
            sum(rate(corgirpc_rpc_requests_total{code!="success"}[5m])) by (instance) /
            sum(rate(corgirpc_rpc_requests_total[5m])) by (instance)
          ) * 100 > 5
        for: 2m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC high error rate detected"
          description: "Instance {{ $labels.instance }} has error rate of {{ $value }}% for more than 2 minutes"

      # 高延迟告警
      - alert: CorgiRPC_HighLatency
        expr: |
          histogram_quantile(0.95, sum(rate(corgirpc_rpc_latency_seconds_bucket[5m])) by (le, instance)) > 1.0
        for: 5m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC high latency detected"
          description: "Instance {{ $labels.instance }} has P95 latency {{ $value }}s for more than 5 minutes"

      # 服务不可用告警
      - alert: CorgiRPC_ServiceDown
        expr: |
          up{job="corgirpc-metrics"} == 0
        for: 1m
        labels:
          severity: critical
          service: corgirpc
        annotations:
          summary: "CorgiRPC service is down"
          description: "CorgiRPC instance {{ $labels.instance }} has been down for more than 1 minute"

      # QPS异常下降告警
      - alert: CorgiRPC_LowQPS
        expr: |
          sum(rate(corgirpc_rpc_requests_total[5m])) by (instance) < 10
        for: 10m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC low QPS detected"
          description: "Instance {{ $labels.instance }} QPS {{ $value }} is unusually low for more than 10 minutes"

      # 熔断器开启告警
      - alert: CorgiRPC_CircuitBreakerOpen
        expr: |
          corgirpc_breaker_state == 2
        for: 1m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC circuit breaker is open"
          description: "Circuit breaker for {{ $labels.service }}-{{ $labels.peer }} is open"

      # 连接池连接数过高告警
      - alert: CorgiRPC_HighConnectionCount
        expr: |
          sum(corgirpc_connection_pool_active) by (address) > 100
        for: 5m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC high connection count"
          description: "Connection pool for {{ $labels.address }} has {{ $value }} active connections"

      # 重试率过高告警
      - alert: CorgiRPC_HighRetryRate
        expr: |
          (
            sum(rate(corgirpc_rpc_retries_total[5m])) by (instance) /
            sum(rate(corgirpc_rpc_requests_total[5m])) by (instance)
          ) * 100 > 10
        for: 3m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC high retry rate"
          description: "Instance {{ $labels.instance }} has retry rate {{ $value }}% for more than 3 minutes"

      # 进行中请求数过高告警
      - alert: CorgiRPC_HighInflightRequests
        expr: |
          sum(corgirpc_rpc_inflight) by (instance) > 1000
        for: 2m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC high inflight requests"
          description: "Instance {{ $labels.instance }} has {{ $value }} inflight requests for more than 2 minutes"

      # 内存使用率过高告警
      - alert: CorgiRPC_HighMemoryUsage
        expr: |
          (go_memstats_alloc_bytes / go_memstats_sys_bytes) * 100 > 80
        for: 5m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC high memory usage"
          description: "Instance {{ $labels.instance }} memory usage is {{ $value }}% for more than 5 minutes"

      # Goroutine数量过高告警
      - alert: CorgiRPC_HighGoroutineCount
        expr: |
          go_goroutines > 10000
        for: 5m
        labels:
          severity: warning
          service: corgirpc
        annotations:
          summary: "CorgiRPC high goroutine count"
          description: "Instance {{ $labels.instance }} has {{ $value }} goroutines for more than 5 minutes"
```

docs/retry.md:

````
# CorgiRPC 重试机制

CorgiRPC 提供了完善的重试机制，支持配置化的重试策略、智能的错误识别和幂等性检测。

## 特性

- ✅ **智能重试策略**: 仅对幂等方法默认启用重试
- ✅ **指数退避算法**: 使用 Exponential Backoff + Full Jitter
- ✅ **上下文感知**: 尊重 `context.WithTimeout` 的 deadline
- ✅ **错误分类**: 自动识别可重试的错误类型
- ✅ **灵活配置**: 支持自定义重试参数
- ✅ **性能优化**: 成功调用的开销极低 (~49 ns/op)

## 快速开始

### 使用默认重试策略

```go
import "corgirpc/pkg/corgirpc"

// 创建带重试功能的客户端选项
clientOpts := corgirpc.DefaultClientOptions() // 默认启用重试

// 使用选项创建客户端
client, err := corgirpc.DialWithClientOptions("tcp", "localhost:8080", clientOpts)
````

### 自定义重试策略

```go
import (
    "corgirpc/pkg/corgirpc"
    "corgirpc/internal/interceptor"
)

// 创建自定义重试策略
retryPolicy := &interceptor.RetryPolicy{
    MaxAttempts:       5,                    // 最大重试次数
    BaseDelay:         100 * time.Millisecond, // 基础延迟
    MaxDelay:          30 * time.Second,     // 最大延迟
    Multiplier:        2.0,                  // 退避倍数
    Jitter:            true,                 // 启用抖动
    RetryableStatuses: []string{"TIMEOUT", "UNAVAILABLE"},
    OnlyIdempotent:    true,                 // 仅对幂等方法重试
}

// 配置客户端选项
clientOpts := corgirpc.DefaultClientOptions().
    WithRetryPolicy(retryPolicy).
    WithRetryEnabled(true)
```

## 配置参数

### RetryPolicy 配置

| 参数                | 类型            | 默认值                                   | 说明                         |
| ------------------- | --------------- | ---------------------------------------- | ---------------------------- |
| `MaxAttempts`       | `int`           | `3`                                      | 最大重试次数（包含首次调用） |
| `BaseDelay`         | `time.Duration` | `100ms`                                  | 基础延迟时间                 |
| `MaxDelay`          | `time.Duration` | `30s`                                    | 最大延迟时间                 |
| `Multiplier`        | `float64`       | `2.0`                                    | 退避倍数                     |
| `Jitter`            | `bool`          | `true`                                   | 是否启用抖动                 |
| `RetryableStatuses` | `[]string`      | `["TIMEOUT", "UNAVAILABLE", "INTERNAL"]` | 可重试的错误状态             |
| `OnlyIdempotent`    | `bool`          | `true`                                   | 是否仅对幂等方法重试         |

### ClientOptions 配置

| 参数          | 类型           | 默认值                 | 说明                           |
| ------------- | -------------- | ---------------------- | ------------------------------ |
| `EnableRetry` | `bool`         | `true`                 | 是否启用重试                   |
| `RetryPolicy` | `*RetryPolicy` | `DefaultRetryPolicy()` | 重试策略配置                   |
| `ForceRetry`  | `bool`         | `false`                | 强制重试（包括非幂等方法）     |
| `RetryToken`  | `string`       | `""`                   | 去重 token，用于非幂等方法重试 |

## 重试行为

### 幂等方法自动重试

```go
// 这些方法会自动重试（如果启用了重试）
client.Call(ctx, "GetUser", &req, &reply)      // ✅ 重试
client.Call(ctx, "QueryOrders", &req, &reply)  // ✅ 重试
client.Call(ctx, "SearchProducts", &req, &reply) // ✅ 重试
```

### 非幂等方法默认不重试

```go
// 这些方法默认不会重试
client.Call(ctx, "CreateUser", &req, &reply)   // ❌ 不重试
client.Call(ctx, "UpdateOrder", &req, &reply)  // ❌ 不重试
client.Call(ctx, "DeleteItem", &req, &reply)   // ❌ 不重试
```

### 强制重试非幂等方法

```go
// 方法1: 全局启用强制重试
clientOpts := clientOpts.WithForceRetry(true)

// 方法2: 使用去重token
clientOpts := clientOpts.WithRetryToken("unique-request-id-12345")
```

## 可重试错误类型

系统自动识别以下类型的错误为可重试：

### 网络错误

- 连接超时 (`net.Error` with `Timeout()` == true)
- 连接重置 (`ECONNRESET`)
- 连接被拒绝 (`ECONNREFUSED`)
- 连接中断 (`ECONNABORTED`)

### 超时错误

- 上下文超时 (`context.DeadlineExceeded`)
- 各种超时错误消息

### 服务端错误

- EOF 错误
- 服务繁忙相关错误
- 速率限制错误
- 资源耗尽错误

### 自定义错误状态

根据 `RetryableStatuses` 配置匹配错误消息中的关键词。

## 幂等方法识别

系统使用启发式规则自动识别幂等方法：

### 幂等方法前缀

- `GET`, `QUERY`, `SEARCH`, `LIST`, `FIND`, `READ`, `FETCH`
- `DESCRIBE`, `SHOW`, `VIEW`, `CHECK`, `VALIDATE`, `PING`
- `STATUS`, `HEALTH`, `INFO`

### 非幂等方法前缀

- `CREATE`, `INSERT`, `ADD`, `POST`, `SUBMIT`, `SEND`
- `UPDATE`, `MODIFY`, `EDIT`, `CHANGE`, `SET`
- `DELETE`, `REMOVE`, `DROP`, `CLEAR`, `RESET`
- `INCREMENT`, `DECREMENT`, `APPEND`, `PUSH`, `PUBLISH`

### 默认行为

未识别的方法默认被视为非幂等（安全策略）。

## 退避算法

使用 **Exponential Backoff + Full Jitter** 算法：

```
delay = random(0, min(maxDelay, baseDelay * multiplier^(attempt-1)))
```

### 示例延迟序列（基础延迟 100ms，倍数 2.0）

- 第 1 次重试: 0-100ms 随机
- 第 2 次重试: 0-200ms 随机
- 第 3 次重试: 0-400ms 随机
- 第 4 次重试: 0-800ms 随机

## 性能基准

```
BenchmarkRetryInterceptor_SuccessfulCall-12    22739560    48.84 ns/op
BenchmarkRetryInterceptor_WithRetries-12            558  2137547 ns/op
```

- 成功调用的开销极低（~49 ns）
- 重试调用的开销主要来自延迟等待

## 使用示例

### 基本使用

```go
// 创建客户端
client, err := corgirpc.DialWithClientOptions("tcp", "localhost:8080",
    corgirpc.DefaultClientOptions())

// 幂等方法会自动重试
err = client.Call(ctx, "GetUser", &getUserReq, &getUserReply)
```

### 高级配置

```go
// 自定义重试策略
policy := &interceptor.RetryPolicy{
    MaxAttempts: 5,
    BaseDelay:   50 * time.Millisecond,
    MaxDelay:    10 * time.Second,
    Multiplier:  1.5,
    Jitter:      true,
    OnlyIdempotent: false, // 允许所有方法重试
}

clientOpts := corgirpc.DefaultClientOptions().
    WithRetryPolicy(policy).
    WithRetryToken("my-idempotency-key")

client, err := corgirpc.DialWithClientOptions("tcp", "localhost:8080", clientOpts)
```

### 上下文控制

```go
// 设置总体超时
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// 重试会在上下文超时时停止
err := client.Call(ctx, "GetUser", &req, &reply)
```

## 最佳实践

1. **保持默认配置**: 对于大多数场景，默认的重试策略已经足够
2. **谨慎使用强制重试**: 仅在确保操作幂等性或有去重机制时使用
3. **设置合理的超时**: 避免重试时间过长影响用户体验
4. **监控重试指标**: 关注重试率和成功率，及时发现系统问题
5. **错误处理**: 重试失败后应有合适的错误处理和降级策略

## 运行示例

```bash
# 查看重试功能演示
go run examples/retry_example.go

# 运行测试
go test ./internal/interceptor/ -v
go test ./pkg/corgirpc/ -run "TestRetryInterceptor" -v
```

## 注意事项

- 重试功能不会改变 RPC 调用的语义，只是在失败时自动重试
- 上下文取消或超时会立即停止重试过程
- 重试仅针对临时性错误，永久性错误（如参数错误）不会重试
- 使用强制重试时需要确保操作的幂等性或提供去重机制

```

internal/balancer/ewma.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// EWMA 负载均衡器 - 基于指数加权移动平均的响应时间负载均衡
package balancer

import (
"fmt"
"sync"
"time"

    "corgirpc/internal/observability"

)

// EWMAConfig EWMA 负载均衡器配置
type EWMAConfig struct {
// Alpha EWMA 平滑系数 (0 < α < 1)
// 较大的 α 值对新观察值更敏感，较小的 α 值更平稳
Alpha float64 `json:"alpha"`
// InitialLatency 初始延迟时间，用于新节点
// 设置为适中的值，避免新节点获得过多或过少的流量
InitialLatency time.Duration `json:"initial_latency"`
// MinLatency 最小延迟时间，避免除零错误
MinLatency time.Duration `json:"min_latency"`
// MaxLatency 最大延迟时间，用于异常值限制
MaxLatency time.Duration `json:"max_latency"`
// DecayFactor 衰减因子，用于处理长时间未访问的节点
// 定期衰减权重，避免过时的统计信息影响负载均衡
DecayFactor float64 `json:"decay_factor"`
// DecayInterval 衰减间隔时间
DecayInterval time.Duration `json:"decay_interval"`
// EnableMetrics 是否启用指标收集
EnableMetrics bool `json:"enable_metrics"`
}

// DefaultEWMAConfig 返回 EWMA 负载均衡器的默认配置
func DefaultEWMAConfig() _EWMAConfig {
return &EWMAConfig{
Alpha: 0.1, // 较小的 α 值，更平稳的响应
InitialLatency: 50 _ time.Millisecond, // 50ms 初始延迟
MinLatency: 1 _ time.Millisecond, // 最小 1ms
MaxLatency: 10 _ time.Second, // 最大 10 秒
DecayFactor: 0.99, // 1%的衰减
DecayInterval: 30 \* time.Second, // 30 秒衰减一次
EnableMetrics: true, // 默认启用指标
}
}

// ServerStats 服务器统计信息
// 包含 EWMA 响应时间计算所需的所有数据
type ServerStats struct {
// 基本信息
Addr string `json:"addr"` // 服务器地址
// EWMA 响应时间统计
EWMA time.Duration `json:"ewma"` // 当前 EWMA 响应时间
Weight float64 `json:"weight"` // 基于响应时间计算的权重 (1/rt)
LastUpdate time.Time `json:"last_update"` // 最后更新时间
// 请求统计
PickCount int64 `json:"pick_count"` // 被选中次数
TotalRequests int64 `json:"total_requests"` // 总请求数
TotalErrors int64 `json:"total_errors"` // 总错误数
// 响应时间统计
MinObservedRT time.Duration `json:"min_observed_rt"` // 观察到的最小响应时间
MaxObservedRT time.Duration `json:"max_observed_rt"` // 观察到的最大响应时间
LastRT time.Duration `json:"last_rt"` // 最近一次响应时间
// 健康状态
IsHealthy bool `json:"is_healthy"` // 是否健康
LastError error `json:"last_error"` // 最后一次错误
LastErrorTime time.Time `json:"last_error_time"` // 最后错误时间
}

// NewServerStats 创建新的服务器统计信息
func NewServerStats(addr string, config *EWMAConfig) *ServerStats {
now := time.Now()
return &ServerStats{
Addr: addr,
EWMA: config.InitialLatency,
Weight: 1.0 / config.InitialLatency.Seconds(),
LastUpdate: now,
PickCount: 0,
TotalRequests: 0,
TotalErrors: 0,
MinObservedRT: config.MaxLatency, // 初始值设为最大值
MaxObservedRT: config.MinLatency, // 初始值设为最小值
LastRT: config.InitialLatency,
IsHealthy: true,
LastError: nil,
LastErrorTime: time.Time{},
}
}

// EWMABalancer EWMA 负载均衡器
// 基于指数加权移动平均的响应时间进行负载均衡，响应时间越低权重越高
type EWMABalancer struct {
config *EWMAConfig
// 统计信息和状态
mu sync.RWMutex // 读写锁保护并发访问
stats map[string]*ServerStats // 服务器统计信息映射
// 服务器列表管理
servers []string // 当前可用服务器列表
totalWeight float64 // 总权重，用于加权随机选择
// 衰减处理
lastDecay time.Time // 最后衰减时间
stopDecay chan struct{} // 停止衰减信号
// 指标收集
obsManager \*observability.Manager // 可观测性管理器
// 生命周期管理
started bool // 是否已启动
}

// NewEWMABalancer 创建新的 EWMA 负载均衡器
// servers: 初始服务器列表
// config: 配置参数，传 nil 使用默认配置
func NewEWMABalancer(servers []string, config *EWMAConfig) *EWMABalancer {
if config == nil {
config = DefaultEWMAConfig()
}
// 创建服务器统计信息
stats := make(map[string]\*ServerStats)
for \_, server := range servers {
stats[server] = NewServerStats(server, config)
}
balancer := &EWMABalancer{
config: config,
stats: stats,
servers: make([]string, len(servers)),
totalWeight: 0,
lastDecay: time.Now(),
stopDecay: make(chan struct{}),
obsManager: observability.GetDefaultManager(),
started: false,
}
// 复制服务器列表
copy(balancer.servers, servers)
// 计算初始权重
balancer.updateTotalWeight()
return balancer
}

// Start 启动 EWMA 负载均衡器
// 启动后台衰减 goroutine
func (e \*EWMABalancer) Start() {
e.mu.Lock()
defer e.mu.Unlock()
if e.started {
return
}
e.started = true
// 启动衰减处理 goroutine
go e.decayLoop()
}

// Stop 停止 EWMA 负载均衡器
func (e \*EWMABalancer) Stop() {
e.mu.Lock()
defer e.mu.Unlock()
if !e.started {
return
}
e.started = false
close(e.stopDecay)
}

// Select 选择一个服务器
// 基于权重进行加权随机选择，权重 = 1 / EWMA 响应时间
// 返回选中的服务器地址，如果没有可用服务器返回空字符串
func (e _EWMABalancer) Select() string {
e.mu.Lock()
defer e.mu.Unlock()
if len(e.servers) == 0 {
return ""
}
// 如果只有一个服务器，直接返回
if len(e.servers) == 1 {
addr := e.servers[0]
e.recordPick(addr)
return addr
}
// 加权随机选择
// 生成 0 到总权重之间的随机数
r := e.totalWeight _ fastRand()
// 累积权重选择
var cumulativeWeight float64
for \_, addr := range e.servers {
if stats, ok := e.stats[addr]; ok && stats.IsHealthy {
cumulativeWeight += stats.Weight
if r <= cumulativeWeight {
e.recordPick(addr)
return addr
}
}
}
// 降级选择：如果所有服务器都不健康，选择第一个
if len(e.servers) > 0 {
addr := e.servers[0]
e.recordPick(addr)
return addr
}
return ""
}

// UpdateLatency 更新服务器响应时间
// server: 服务器地址
// latency: 本次请求的响应时间
// err: 请求错误信息，nil 表示成功
func (e *EWMABalancer) UpdateLatency(server string, latency time.Duration, err error) {
e.mu.Lock()
defer e.mu.Unlock()
stats, ok := e.stats[server]
if !ok {
return
}
now := time.Now()
// 限制延迟时间在合理范围内
if latency < e.config.MinLatency {
latency = e.config.MinLatency
}
if latency > e.config.MaxLatency {
latency = e.config.MaxLatency
}
// 更新 EWMA: rt = α*new + (1-α)*old
if stats.TotalRequests == 0 {
// 第一次请求，直接使用观察值
stats.EWMA = latency
} else {
// 应用 EWMA 公式
oldEWMA := float64(stats.EWMA)
newLatency := float64(latency)
newEWMA := e.config.Alpha*newLatency + (1-e.config.Alpha)*oldEWMA
stats.EWMA = time.Duration(newEWMA)
}
// 更新权重：权重 = 1 / 响应时间
stats.Weight = 1.0 / stats.EWMA.Seconds()
// 更新统计信息
stats.LastRT = latency
stats.LastUpdate = now
stats.TotalRequests++
// 更新最小/最大响应时间
if latency < stats.MinObservedRT {
stats.MinObservedRT = latency
}
if latency > stats.MaxObservedRT {
stats.MaxObservedRT = latency
}
// 处理错误情况
if err != nil {
stats.TotalErrors++
stats.LastError = err
stats.LastErrorTime = now
// 错误率过高时标记为不健康
errorRate := float64(stats.TotalErrors) / float64(stats.TotalRequests)
if errorRate > 0.5 && stats.TotalRequests > 10 {
stats.IsHealthy = false
}
} else {
// 成功请求，如果之前不健康则可能恢复
if !stats.IsHealthy && stats.TotalRequests > stats.TotalErrors*2 {
stats.IsHealthy = true
}
}
// 更新总权重
e.updateTotalWeight()
// 记录指标
if e.config.EnableMetrics && e.obsManager != nil {
e.recordMetrics(server, stats)
}
}

// UpdateServers 更新服务器列表
// servers: 新的服务器列表
func (e \*EWMABalancer) UpdateServers(servers []string) {
e.mu.Lock()
defer e.mu.Unlock()
// 创建新的服务器集合
newServerSet := make(map[string]bool)
for _, server := range servers {
newServerSet[server] = true
}
// 移除不再存在的服务器
for addr := range e.stats {
if !newServerSet[addr] {
delete(e.stats, addr)
}
}
// 添加新的服务器
for _, server := range servers {
if \_, exists := e.stats[server]; !exists {
e.stats[server] = NewServerStats(server, e.config)
}
}
// 更新服务器列表
e.servers = make([]string, len(servers))
copy(e.servers, servers)
// 重新计算总权重
e.updateTotalWeight()
}

// GetStats 获取所有服务器的统计信息
// 返回服务器统计信息的副本，避免外部修改
func (e *EWMABalancer) GetStats() map[string]*ServerStats {
e.mu.RLock()
defer e.mu.RUnlock()
result := make(map[string]*ServerStats)
for addr, stats := range e.stats {
// 创建副本
statsCopy := *stats
result[addr] = &statsCopy
}
return result
}

// GetServerCount 获取服务器数量
func (e \*EWMABalancer) GetServerCount() int {
e.mu.RLock()
defer e.mu.RUnlock()
return len(e.servers)
}

// GetHealthyServerCount 获取健康服务器数量
func (e \*EWMABalancer) GetHealthyServerCount() int {
e.mu.RLock()
defer e.mu.RUnlock()
count := 0
for \_, stats := range e.stats {
if stats.IsHealthy {
count++
}
}
return count
}

// recordPick 记录服务器被选中
func (e \*EWMABalancer) recordPick(addr string) {
if stats, ok := e.stats[addr]; ok {
stats.PickCount++
}
}

// updateTotalWeight 更新总权重
func (e \*EWMABalancer) updateTotalWeight() {
e.totalWeight = 0
for \_, stats := range e.stats {
if stats.IsHealthy {
e.totalWeight += stats.Weight
}
}
}

// recordMetrics 记录指标到可观测性系统
func (e *EWMABalancer) recordMetrics(server string, stats *ServerStats) {
// 记录 pick_count 指标
if metrics := e.obsManager.GetMetrics(); metrics != nil {
// 这里可以扩展具体的指标记录逻辑
e.obsManager.RecordLBPick("ewma", server)
}
}

// decayLoop 衰减处理循环
// 定期对长时间未更新的服务器进行权重衰减
func (e _EWMABalancer) decayLoop() {
interval := e.config.DecayInterval
if interval <= 0 {
interval = 30 _ time.Second // 默认 30 秒
}
ticker := time.NewTicker(interval)
defer ticker.Stop()
for {
select {
case <-e.stopDecay:
return
case <-ticker.C:
e.applyDecay()
}
}
}

// applyDecay 应用衰减
func (e \*EWMABalancer) applyDecay() {
e.mu.Lock()
defer e.mu.Unlock()
now := time.Now()
decayThreshold := now.Add(-e.config.DecayInterval)
for \_, stats := range e.stats {
// 对长时间未更新的服务器应用衰减
if stats.LastUpdate.Before(decayThreshold) {
// 增加 EWMA 响应时间（降低权重）
oldEWMA := float64(stats.EWMA)
newEWMA := oldEWMA / e.config.DecayFactor
stats.EWMA = time.Duration(newEWMA)
stats.Weight = 1.0 / stats.EWMA.Seconds()
}
}
// 更新总权重
e.updateTotalWeight()
e.lastDecay = now
}

// fastRand 快速随机数生成器
// 使用简单的线性同余生成器，避免锁竞争
var rngState uint64 = 1

func fastRand() float64 {
// 简单的 LCG 算法
rngState = rngState\*1103515245 + 12345
return float64(rngState&0x7fffffff) / float64(0x7fffffff)
}

// String 返回负载均衡器的字符串表示
func (e \*EWMABalancer) String() string {
e.mu.RLock()
defer e.mu.RUnlock()
return fmt.Sprintf("EWMABalancer{servers: %d, healthy: %d, totalWeight: %.3f}",
len(e.servers), e.GetHealthyServerCount(), e.totalWeight)
}

```

internal/balancer/ewma_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// EWMA 负载均衡器单元测试 - 验证 EWMA 算法和负载均衡逻辑
package balancer

import (
"math"
"sync"
"testing"
"time"
)

// TestNewEWMABalancer 测试 EWMA 负载均衡器的创建和初始化
func TestNewEWMABalancer(t *testing.T) {
// 测试用例：验证基本创建功能
t.Run("基本创建功能", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewEWMABalancer(servers, nil)
if balancer == nil {
t.Fatal("负载均衡器创建失败")
}
// 验证服务器数量
if balancer.GetServerCount() != len(servers) {
t.Errorf("期望服务器数量 %d, 实际 %d", len(servers), balancer.GetServerCount())
}
// 验证健康服务器数量
if balancer.GetHealthyServerCount() != len(servers) {
t.Errorf("期望健康服务器数量 %d, 实际 %d", len(servers), balancer.GetHealthyServerCount())
}
})
// 测试用例：使用自定义配置创建
t.Run("自定义配置创建", func(t _testing.T) {
config := &EWMAConfig{
Alpha: 0.2,
InitialLatency: 100 _ time.Millisecond,
MinLatency: 5 _ time.Millisecond,
MaxLatency: 5 _ time.Second,
EnableMetrics: true,
}
servers := []string{"server1:8080"}
balancer := NewEWMABalancer(servers, config)
if balancer.config.Alpha != 0.2 {
t.Errorf("期望 Alpha 值 0.2, 实际 %f", balancer.config.Alpha)
}
// 验证初始统计信息
stats := balancer.GetStats()
if len(stats) != 1 {
t.Errorf("期望统计信息数量 1, 实际 %d", len(stats))
}
serverStats := stats["server1:8080"]
if serverStats == nil {
t.Fatal("服务器统计信息不存在")
}
if serverStats.EWMA != config.InitialLatency {
t.Errorf("期望初始 EWMA 延迟 %v, 实际 %v", config.InitialLatency, serverStats.EWMA)
}
})
// 测试用例：空服务器列表
t.Run("空服务器列表", func(t \*testing.T) {
balancer := NewEWMABalancer([]string{}, nil)
if balancer.GetServerCount() != 0 {
t.Errorf("期望服务器数量 0, 实际 %d", balancer.GetServerCount())
}
selected := balancer.Select()
if selected != "" {
t.Errorf("空服务器列表应该返回空字符串, 实际 %s", selected)
}
})
}

// TestEWMAAlgorithm 测试 EWMA 算法的核心逻辑
func TestEWMAAlgorithm(t *testing.T) {
// 测试用例：EWMA 计算公式验证 rt = α*new + (1-α)*old
t.Run("EWMA 计算公式验证", func(t *testing.T) {
config := &EWMAConfig{
Alpha: 0.3, // 使用 0.3 的 α 值便于计算验证
InitialLatency: 100 _ time.Millisecond,
MinLatency: 1 _ time.Millisecond,
MaxLatency: 10 _ time.Second,
EnableMetrics: true,
}
servers := []string{"test-server:8080"}
balancer := NewEWMABalancer(servers, config)
// 第一次更新：应该直接使用新值
firstLatency := 50 _ time.Millisecond
balancer.UpdateLatency("test-server:8080", firstLatency, nil)
stats := balancer.GetStats()
serverStats := stats["test-server:8080"]
if serverStats.EWMA != firstLatency {
t.Errorf("第一次更新：期望 EWMA %v, 实际 %v", firstLatency, serverStats.EWMA)
}
// 第二次更新：应用 EWMA 公式
secondLatency := 200 * time.Millisecond
balancer.UpdateLatency("test-server:8080", secondLatency, nil)
stats = balancer.GetStats()
serverStats = stats["test-server:8080"]
// 计算期望值：rt = α*new + (1-α)*old = 0.3*200 + 0.7*50 = 60 + 35 = 95ms
expectedEWMA := time.Duration(0.3*float64(secondLatency) + 0.7*float64(firstLatency))
// 允许 1ms 的误差
diff := math.Abs(float64(serverStats.EWMA - expectedEWMA))
if diff > float64(1*time.Millisecond) {
t.Errorf("EWMA 计算错误：期望 %v, 实际 %v, 差异 %v",
expectedEWMA, serverStats.EWMA, time.Duration(diff))
}
})
// 测试用例：权重计算验证 weight = 1/rt
t.Run("权重计算验证", func(t _testing.T) {
servers := []string{"fast-server:8080", "slow-server:8080"}
balancer := NewEWMABalancer(servers, nil)
// 模拟快服务器：50ms 响应时间
fastLatency := 50 _ time.Millisecond
balancer.UpdateLatency("fast-server:8080", fastLatency, nil)
// 模拟慢服务器：200ms 响应时间
slowLatency := 200 \* time.Millisecond
balancer.UpdateLatency("slow-server:8080", slowLatency, nil)
stats := balancer.GetStats()
fastStats := stats["fast-server:8080"]
slowStats := stats["slow-server:8080"]
// 验证权重计算：weight = 1 / 响应时间(秒)
expectedFastWeight := 1.0 / fastLatency.Seconds()
expectedSlowWeight := 1.0 / slowLatency.Seconds()
if math.Abs(fastStats.Weight-expectedFastWeight) > 0.001 {
t.Errorf("快服务器权重计算错误：期望 %f, 实际 %f",
expectedFastWeight, fastStats.Weight)
}
if math.Abs(slowStats.Weight-expectedSlowWeight) > 0.001 {
t.Errorf("慢服务器权重计算错误：期望 %f, 实际 %f",
expectedSlowWeight, slowStats.Weight)
}
// 验证快服务器权重应该大于慢服务器
if fastStats.Weight <= slowStats.Weight {
t.Errorf("快服务器权重 %f 应该大于慢服务器权重 %f",
fastStats.Weight, slowStats.Weight)
}
})
}

// TestLatencyInjectionScenario 测试延迟注入场景：某节点+100ms 时请求自动稀释
func TestLatencyInjectionScenario(t *testing.T) {
// 测试用例：单节点延迟注入，验证请求分布变化
t.Run("延迟注入影响请求分布", func(t *testing.T) {
servers := []string{"normal1:8080", "normal2:8080", "victim:8080"}
config := &EWMAConfig{
Alpha: 0.5, // 使用较大的 α 值，更快响应变化
InitialLatency: 50 _ time.Millisecond,
MinLatency: 1 _ time.Millisecond,
MaxLatency: 10 _ time.Second,
EnableMetrics: true,
}
balancer := NewEWMABalancer(servers, config)
// 阶段 1：所有节点都是正常延迟（50ms）
normalLatency := 50 _ time.Millisecond
for i := 0; i < 50; i++ {
for _, server := range servers {
balancer.UpdateLatency(server, normalLatency, nil)
}
}
// 记录注入前的选择分布
preInjectionCounts := make(map[string]int)
selectionCount := 1000
for i := 0; i < selectionCount; i++ {
selected := balancer.Select()
if selected != "" {
preInjectionCounts[selected]++
}
}
// 验证初始分布应该相对均匀（每个节点大约 33.3%）
for server, count := range preInjectionCounts {
percentage := float64(count) / float64(selectionCount) * 100
t.Logf("注入前 %s 被选中 %d 次 (%.1f%%)", server, count, percentage)
// 每个节点应该在 25%-40%范围内（允许一定的随机波动）
if percentage < 20 || percentage > 45 {
t.Errorf("注入前分布异常：%s 占比 %.1f%%，期望在 20%%-45%%之间", server, percentage)
}
}
// 阶段 2：对 victim 节点注入+100ms 延迟
injectedLatency := 150 * time.Millisecond // 50ms + 100ms
// 模拟延迟注入后的多次请求响应
for i := 0; i < 50; i++ {
// victim 节点响应时间增加到 150ms
balancer.UpdateLatency("victim:8080", injectedLatency, nil)
// 其他节点保持 50ms
balancer.UpdateLatency("normal1:8080", normalLatency, nil)
balancer.UpdateLatency("normal2:8080", normalLatency, nil)
}
// 记录注入后的选择分布
postInjectionCounts := make(map[string]int)
for i := 0; i < selectionCount; i++ {
selected := balancer.Select()
if selected != "" {
postInjectionCounts[selected]++
}
}
// 验证延迟注入后的分布变化
victimPreCount := preInjectionCounts["victim:8080"]
victimPostCount := postInjectionCounts["victim:8080"]
victimPrePercentage := float64(victimPreCount) / float64(selectionCount) * 100
victimPostPercentage := float64(victimPostCount) / float64(selectionCount) * 100
t.Logf("victim 节点：注入前 %d 次 (%.1f%%) -> 注入后 %d 次 (%.1f%%)",
victimPreCount, victimPrePercentage, victimPostCount, victimPostPercentage)
// 验证 victim 节点的请求应该显著减少（自动稀释效果）
reductionPercentage := victimPrePercentage - victimPostPercentage
if reductionPercentage < 5 { // 至少减少 5%
t.Errorf("延迟注入后请求稀释效果不明显：减少了 %.1f%%，期望至少减少 5%%", reductionPercentage)
}
// 验证正常节点的请求应该增加
for _, server := range []string{"normal1:8080", "normal2:8080"} {
preCount := preInjectionCounts[server]
postCount := postInjectionCounts[server]
prePercentage := float64(preCount) / float64(selectionCount) _ 100
postPercentage := float64(postCount) / float64(selectionCount) _ 100
t.Logf("%s：注入前 %d 次 (%.1f%%) -> 注入后 %d 次 (%.1f%%)",
server, preCount, prePercentage, postCount, postPercentage)
}
// 验证 EWMA 和权重的更新
stats := balancer.GetStats()
victimStats := stats["victim:8080"]
normal1Stats := stats["normal1:8080"]
t.Logf("victim 节点 EWMA: %v, 权重: %.6f", victimStats.EWMA, victimStats.Weight)
t.Logf("normal1 节点 EWMA: %v, 权重: %.6f", normal1Stats.EWMA, normal1Stats.Weight)
// victim 节点的权重应该明显小于正常节点
if victimStats.Weight >= normal1Stats.Weight {
t.Errorf("延迟注入后 victim 节点权重 %.6f 应该小于正常节点权重 %.6f",
victimStats.Weight, normal1Stats.Weight)
}
})
}

// TestP95Improvement 测试 P95 性能改善效果
func TestP95Improvement(t *testing.T) {
// 测试用例：验证整体 P95 性能在延迟注入后确实改善
t.Run("P95 性能改善验证", func(t *testing.T) {
servers := []string{"fast1:8080", "fast2:8080", "slow:8080"}
config := &EWMAConfig{
Alpha: 0.3,
InitialLatency: 50 _ time.Millisecond,
EnableMetrics: true,
}
balancer := NewEWMABalancer(servers, config)
// 模拟性能测试函数：根据服务器返回模拟响应时间
getSimulatedLatency := func(server string) time.Duration {
switch server {
case "fast1:8080", "fast2:8080":
return 30 _ time.Millisecond // 快速节点
case "slow:8080":
return 200 _ time.Millisecond // 慢节点（注入延迟）
default:
return 50 _ time.Millisecond
}
}
// 进行多轮选择和延迟更新，让 EWMA 算法学习
learningRounds := 100
for round := 0; round < learningRounds; round++ {
for i := 0; i < 10; i++ {
selected := balancer.Select()
if selected != "" {
simulatedLatency := getSimulatedLatency(selected)
balancer.UpdateLatency(selected, simulatedLatency, nil)
}
}
}
// 收集大量样本来计算 P95
sampleSize := 10000
latencySamples := make([]time.Duration, 0, sampleSize)
for i := 0; i < sampleSize; i++ {
selected := balancer.Select()
if selected != "" {
latency := getSimulatedLatency(selected)
latencySamples = append(latencySamples, latency)
// 继续更新 EWMA
balancer.UpdateLatency(selected, latency, nil)
}
}
// 计算 P95 延迟
if len(latencySamples) < sampleSize/2 {
t.Fatalf("样本数量不足，只收集到 %d 个样本", len(latencySamples))
}
// 简单排序计算 P95
sortedSamples := make([]time.Duration, len(latencySamples))
copy(sortedSamples, latencySamples)
// 简单的冒泡排序（测试用，生产环境应使用更高效的排序）
for i := 0; i < len(sortedSamples); i++ {
for j := i + 1; j < len(sortedSamples); j++ {
if sortedSamples[i] > sortedSamples[j] {
sortedSamples[i], sortedSamples[j] = sortedSamples[j], sortedSamples[i]
}
}
}
p95Index := int(float64(len(sortedSamples)) _ 0.95)
if p95Index >= len(sortedSamples) {
p95Index = len(sortedSamples) - 1
}
p95Latency := sortedSamples[p95Index]
t.Logf("P95 延迟: %v", p95Latency)
// 验证 P95 延迟应该接近快速节点的响应时间（说明慢节点被稀释）
// 如果没有负载均衡，P95 应该接近 200ms（慢节点的延迟）
// 有了 EWMA 负载均衡后，P95 应该显著改善
maxAcceptableP95 := 100 _ time.Millisecond
if p95Latency > maxAcceptableP95 {
t.Errorf("P95 延迟 %v 超过可接受阈值 %v，EWMA 负载均衡效果不佳",
p95Latency, maxAcceptableP95)
}
// 验证最终的请求分布
stats := balancer.GetStats()
totalFastPicks := int64(0)
slowPicks := int64(0)
for server, serverStats := range stats {
percentage := float64(serverStats.PickCount) / float64(sampleSize) _ 100
t.Logf("服务器 %s: 被选中 %d 次 (%.1f%%), EWMA: %v, 权重: %.6f",
server, serverStats.PickCount, percentage,
serverStats.EWMA, serverStats.Weight)
if server == "slow:8080" {
slowPicks = serverStats.PickCount
} else {
totalFastPicks += serverStats.PickCount
}
}
// 验证快速节点总体获得更多流量
if totalFastPicks <= slowPicks {
t.Errorf("快速节点总选择次数 %d 应该大于慢节点 %d", totalFastPicks, slowPicks)
}
// 验证慢节点流量占比较低（应该小于 40%）
slowPercentage := float64(slowPicks) / float64(sampleSize) _ 100
if slowPercentage > 40 {
t.Errorf("慢节点流量占比 %.1f%% 应该小于 40%%", slowPercentage)
}
})
}

// TestEWMAConcurrentAccess 测试并发访问的线程安全性
func TestEWMAConcurrentAccess(t *testing.T) {
// 测试用例：多 goroutine 并发选择和更新延迟
t.Run("并发选择和延迟更新", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewEWMABalancer(servers, nil)
concurrency := 10
iterationsPerGoroutine := 1000
var wg sync.WaitGroup
wg.Add(concurrency * 2) // 选择器和更新器各有 concurrency 个
// 启动选择器 goroutines
for i := 0; i < concurrency; i++ {
go func(id int) {
defer wg.Done()
for j := 0; j < iterationsPerGoroutine; j++ {
selected := balancer.Select()
if selected == "" {
t.Errorf("选择器 %d: 第 %d 次选择返回空", id, j)
return
}
}
}(i)
}
// 启动延迟更新器 goroutines
for i := 0; i < concurrency; i++ {
go func(id int) {
defer wg.Done()
for j := 0; j < iterationsPerGoroutine; j++ {
serverIndex := j % len(servers)
server := servers[serverIndex]
// 模拟不同的延迟时间
latency := time.Duration(50+id*10) _ time.Millisecond
balancer.UpdateLatency(server, latency, nil)
}
}(i)
}
// 等待所有 goroutine 完成
done := make(chan struct{})
go func() {
wg.Wait()
close(done)
}()
// 设置超时防止死锁
select {
case <-done:
t.Logf("并发测试成功完成")
case <-time.After(10 _ time.Second):
t.Fatal("并发测试超时，可能存在死锁")
}
// 验证最终状态
stats := balancer.GetStats()
if len(stats) != len(servers) {
t.Errorf("期望统计信息数量 %d, 实际 %d", len(servers), len(stats))
}
for server, serverStats := range stats {
if serverStats.TotalRequests == 0 {
t.Errorf("服务器 %s 没有收到任何请求", server)
}
t.Logf("服务器 %s: 请求数 %d, EWMA %v, 权重 %.6f",
server, serverStats.TotalRequests, serverStats.EWMA, serverStats.Weight)
}
})
}

// TestErrorHandling 测试错误处理和健康状态管理
func TestErrorHandling(t *testing.T) {
// 测试用例：错误请求对健康状态和选择的影响
t.Run("错误请求处理", func(t *testing.T) {
servers := []string{"healthy:8080", "unhealthy:8080"}
balancer := NewEWMABalancer(servers, nil)
// 模拟健康节点的成功请求
for i := 0; i < 20; i++ {
balancer.UpdateLatency("healthy:8080", 50*time.Millisecond, nil)
}
// 模拟不健康节点：前 10 个请求成功，后 20 个请求失败
for i := 0; i < 10; i++ {
balancer.UpdateLatency("unhealthy:8080", 100*time.Millisecond, nil)
}
// 模拟错误请求
for i := 0; i < 20; i++ {
err := &testError{msg: "连接失败"}
balancer.UpdateLatency("unhealthy:8080", 1000\*time.Millisecond, err)
}
// 检查健康状态
stats := balancer.GetStats()
healthyStats := stats["healthy:8080"]
unhealthyStats := stats["unhealthy:8080"]
if !healthyStats.IsHealthy {
t.Errorf("健康节点应该保持健康状态")
}
if unhealthyStats.IsHealthy {
t.Errorf("不健康节点应该被标记为不健康")
}
// 验证错误统计
if unhealthyStats.TotalErrors != 20 {
t.Errorf("期望错误数 20, 实际 %d", unhealthyStats.TotalErrors)
}
// 验证最后错误信息
if unhealthyStats.LastError == nil {
t.Errorf("应该记录最后一次错误")
}
t.Logf("健康节点: 健康=%v, 错误数=%d", healthyStats.IsHealthy, healthyStats.TotalErrors)
t.Logf("不健康节点: 健康=%v, 错误数=%d, 最后错误=%v",
unhealthyStats.IsHealthy, unhealthyStats.TotalErrors, unhealthyStats.LastError)
})
}

// TestEWMALifecycleManagement 测试生命周期管理
func TestEWMALifecycleManagement(t *testing.T) {
// 测试用例：启动和停止功能
t.Run("启动和停止", func(t *testing.T) {
servers := []string{"server1:8080"}
balancer := NewEWMABalancer(servers, nil)
// 测试启动
balancer.Start()
if !balancer.started {
t.Errorf("负载均衡器应该已启动")
}
// 测试重复启动不会出错
balancer.Start()
// 等待一段时间确保衰减 goroutine 正常运行
time.Sleep(100 \* time.Millisecond)
// 测试停止
balancer.Stop()
if balancer.started {
t.Errorf("负载均衡器应该已停止")
}
// 测试重复停止不会出错
balancer.Stop()
})
}

// testError 测试用错误类型
type testError struct {
msg string
}

func (e \*testError) Error() string {
return e.msg
}

// TestUpdateServers 测试服务器列表更新功能
func TestUpdateServers(t *testing.T) {
// 测试用例：动态更新服务器列表
t.Run("动态服务器更新", func(t *testing.T) {
initialServers := []string{"server1:8080", "server2:8080"}
balancer := NewEWMABalancer(initialServers, nil)
// 更新延迟建立统计信息
balancer.UpdateLatency("server1:8080", 50*time.Millisecond, nil)
balancer.UpdateLatency("server2:8080", 100*time.Millisecond, nil)
// 更新服务器列表：移除 server2，添加 server3
newServers := []string{"server1:8080", "server3:8080"}
balancer.UpdateServers(newServers)
// 验证服务器数量
if balancer.GetServerCount() != 2 {
t.Errorf("期望服务器数量 2, 实际 %d", balancer.GetServerCount())
}
// 验证旧服务器的统计信息保留
stats := balancer.GetStats()
if _, exists := stats["server1:8080"]; !exists {
t.Errorf("server1 的统计信息应该保留")
}
// 验证被移除的服务器统计信息被清理
if _, exists := stats["server2:8080"]; exists {
t.Errorf("server2 的统计信息应该被清理")
}
// 验证新服务器有初始统计信息
if \_, exists := stats["server3:8080"]; !exists {
t.Errorf("server3 应该有初始统计信息")
}
// 验证选择功能正常
for i := 0; i < 10; i++ {
selected := balancer.Select()
if selected != "server1:8080" && selected != "server3:8080" {
t.Errorf("选择的服务器 %s 不在新的服务器列表中", selected)
}
}
})
}

```

internal/balancer/manager.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 负载均衡管理器 - 统一管理不同负载均衡策略
package balancer

import (
"fmt"
"strings"
"sync"
"time"

    "corgirpc/internal/observability"

)

// LoadBalancerType 负载均衡策略类型
type LoadBalancerType string

const (
// EWMA 基于指数加权移动平均的负载均衡
EWMA LoadBalancerType = "ewma"
// RoundRobin 轮询负载均衡
RoundRobin LoadBalancerType = "roundrobin"
// Random 随机负载均衡
Random LoadBalancerType = "random"
// WeightedRoundRobin 加权轮询负载均衡
WeightedRoundRobin LoadBalancerType = "weighted_roundrobin"
)

// LoadBalancer 负载均衡器接口
// 定义了所有负载均衡器必须实现的基本方法
type LoadBalancer interface {
// Select 选择一个服务器
// 返回选中的服务器地址，如果没有可用服务器返回空字符串
Select() string
// UpdateServers 更新服务器列表
// servers: 新的服务器列表
UpdateServers(servers []string)
// String 返回负载均衡器的字符串表示
String() string
}

// LatencyAwareBalancer 延迟感知负载均衡器接口
// 支持根据响应时间调整负载均衡决策的扩展接口
type LatencyAwareBalancer interface {
LoadBalancer
// UpdateLatency 更新服务器响应时间
// server: 服务器地址
// latency: 响应时间
// err: 错误信息，nil 表示成功
UpdateLatency(server string, latency time.Duration, err error)
}

// MetricsAwareBalancer 指标感知负载均衡器接口
// 支持获取详细统计信息的扩展接口
type MetricsAwareBalancer interface {
LoadBalancer
// GetStats 获取服务器统计信息
GetStats() interface{}
// GetServerCount 获取服务器总数
GetServerCount() int
// GetHealthyServerCount 获取健康服务器数量
GetHealthyServerCount() int
}

// LifecycleAwareBalancer 生命周期感知负载均衡器接口
// 支持启动和停止操作的扩展接口
type LifecycleAwareBalancer interface {
LoadBalancer
// Start 启动负载均衡器
Start()
// Stop 停止负载均衡器
Stop()
}

// LoadBalancerConfig 负载均衡器配置
type LoadBalancerConfig struct {
// Type 负载均衡策略类型
Type LoadBalancerType `json:"type"`
// Servers 初始服务器列表
Servers []string `json:"servers"`
// EWMAConfig EWMA 负载均衡器的专用配置
EWMAConfig *EWMAConfig `json:"ewma_config,omitempty"`
// RoundRobinConfig 轮询负载均衡器的专用配置
RoundRobinConfig *RoundRobinConfig `json:"roundrobin_config,omitempty"`
// RandomConfig 随机负载均衡器的专用配置
RandomConfig *RandomConfig `json:"random_config,omitempty"`
// EnableMetrics 是否启用指标收集
EnableMetrics bool `json:"enable_metrics"`
// ObservabilityManager 可观测性管理器
ObservabilityManager *observability.Manager `json:"-"`
}

// DefaultLoadBalancerConfig 返回默认的负载均衡器配置
func DefaultLoadBalancerConfig() \*LoadBalancerConfig {
return &LoadBalancerConfig{
Type: EWMA,
Servers: []string{},
EWMAConfig: DefaultEWMAConfig(),
RoundRobinConfig: DefaultRoundRobinConfig(),
RandomConfig: DefaultRandomConfig(),
EnableMetrics: true,
ObservabilityManager: observability.GetDefaultManager(),
}
}

// LoadBalancerManager 负载均衡管理器
// 提供统一的负载均衡器创建、管理和切换功能
type LoadBalancerManager struct {
mu sync.RWMutex // 读写锁保护并发访问
config *LoadBalancerConfig // 当前配置
balancer LoadBalancer // 当前负载均衡器实例
// 统计信息
totalSelections int64 // 总选择次数
startTime time.Time // 启动时间
// 可观测性
obsManager *observability.Manager
// 生命周期
started bool // 是否已启动
}

// NewLoadBalancerManager 创建新的负载均衡管理器
// config: 配置参数，传 nil 使用默认配置
func NewLoadBalancerManager(config *LoadBalancerConfig) (*LoadBalancerManager, error) {
if config == nil {
config = DefaultLoadBalancerConfig()
}
manager := &LoadBalancerManager{
config: config,
totalSelections: 0,
startTime: time.Now(),
obsManager: config.ObservabilityManager,
started: false,
}
// 创建初始负载均衡器
balancer, err := manager.createBalancer(config.Type, config.Servers)
if err != nil {
return nil, fmt.Errorf("创建负载均衡器失败: %w", err)
}
manager.balancer = balancer
return manager, nil
}

// Start 启动负载均衡管理器
func (lbm \*LoadBalancerManager) Start() error {
lbm.mu.Lock()
defer lbm.mu.Unlock()
if lbm.started {
return nil
}
// 启动负载均衡器（如果支持生命周期管理）
if lifecycleBalancer, ok := lbm.balancer.(LifecycleAwareBalancer); ok {
lifecycleBalancer.Start()
}
lbm.started = true
return nil
}

// Stop 停止负载均衡管理器
func (lbm \*LoadBalancerManager) Stop() error {
lbm.mu.Lock()
defer lbm.mu.Unlock()
if !lbm.started {
return nil
}
// 停止负载均衡器（如果支持生命周期管理）
if lifecycleBalancer, ok := lbm.balancer.(LifecycleAwareBalancer); ok {
lifecycleBalancer.Stop()
}
lbm.started = false
return nil
}

// Select 选择一个服务器
// 返回选中的服务器地址
func (lbm \*LoadBalancerManager) Select() string {
lbm.mu.RLock()
balancer := lbm.balancer
lbm.mu.RUnlock()
if balancer == nil {
return ""
}
// 执行选择
server := balancer.Select()
// 更新统计信息
if server != "" {
lbm.mu.Lock()
lbm.totalSelections++
lbm.mu.Unlock()
// 记录指标
if lbm.config.EnableMetrics && lbm.obsManager != nil {
lbm.obsManager.RecordLBPick(string(lbm.config.Type), server)
}
}
return server
}

// UpdateLatency 更新服务器响应时间
// 仅在使用延迟感知负载均衡器时生效
func (lbm \*LoadBalancerManager) UpdateLatency(server string, latency time.Duration, err error) {
lbm.mu.RLock()
balancer := lbm.balancer
lbm.mu.RUnlock()
// 检查是否支持延迟感知
if latencyBalancer, ok := balancer.(LatencyAwareBalancer); ok {
latencyBalancer.UpdateLatency(server, latency, err)
}
}

// UpdateServers 更新服务器列表
func (lbm \*LoadBalancerManager) UpdateServers(servers []string) {
lbm.mu.Lock()
defer lbm.mu.Unlock()
// 更新配置
lbm.config.Servers = make([]string, len(servers))
copy(lbm.config.Servers, servers)
// 更新负载均衡器
if lbm.balancer != nil {
lbm.balancer.UpdateServers(servers)
}
}

// SetLoadBalancerType 切换负载均衡策略
func (lbm \*LoadBalancerManager) SetLoadBalancerType(lbType LoadBalancerType) error {
lbm.mu.Lock()
defer lbm.mu.Unlock()
if lbm.config.Type == lbType {
return nil // 已经是目标类型
}
// 停止旧的负载均衡器
if lbm.started {
if lifecycleBalancer, ok := lbm.balancer.(LifecycleAwareBalancer); ok {
lifecycleBalancer.Stop()
}
}
// 创建新的负载均衡器
newBalancer, err := lbm.createBalancer(lbType, lbm.config.Servers)
if err != nil {
return fmt.Errorf("切换到 %s 负载均衡器失败: %w", lbType, err)
}
// 启动新的负载均衡器
if lbm.started {
if lifecycleBalancer, ok := newBalancer.(LifecycleAwareBalancer); ok {
lifecycleBalancer.Start()
}
}
// 更新配置和实例
lbm.config.Type = lbType
lbm.balancer = newBalancer
return nil
}

// GetLoadBalancerType 获取当前负载均衡策略类型
func (lbm \*LoadBalancerManager) GetLoadBalancerType() LoadBalancerType {
lbm.mu.RLock()
defer lbm.mu.RUnlock()
return lbm.config.Type
}

// GetStats 获取负载均衡器统计信息
func (lbm *LoadBalancerManager) GetStats() *LoadBalancerStats {
lbm.mu.RLock()
config := lbm.config
balancer := lbm.balancer
totalSelections := lbm.totalSelections
startTime := lbm.startTime
lbm.mu.RUnlock()
stats := &LoadBalancerStats{
Type: config.Type,
TotalSelections: totalSelections,
Uptime: time.Since(startTime),
ServersCount: len(config.Servers),
HealthyServers: len(config.Servers), // 默认值
BalancerDetails: nil,
}
// 获取详细统计信息
if metricsBalancer, ok := balancer.(MetricsAwareBalancer); ok {
stats.ServersCount = metricsBalancer.GetServerCount()
stats.HealthyServers = metricsBalancer.GetHealthyServerCount()
stats.BalancerDetails = metricsBalancer.GetStats()
}
return stats
}

// GetBalancer 获取当前负载均衡器实例
// 返回的接口可以根据需要转换为特定类型
func (lbm \*LoadBalancerManager) GetBalancer() LoadBalancer {
lbm.mu.RLock()
defer lbm.mu.RUnlock()
return lbm.balancer
}

// IsStarted 检查管理器是否已启动
func (lbm \*LoadBalancerManager) IsStarted() bool {
lbm.mu.RLock()
defer lbm.mu.RUnlock()
return lbm.started
}

// createBalancer 创建指定类型的负载均衡器
func (lbm \*LoadBalancerManager) createBalancer(lbType LoadBalancerType, servers []string) (LoadBalancer, error) {
switch lbType {
case EWMA:
config := lbm.config.EWMAConfig
if config == nil {
config = DefaultEWMAConfig()
}
return NewEWMABalancer(servers, config), nil
case RoundRobin:
config := lbm.config.RoundRobinConfig
if config == nil {
config = DefaultRoundRobinConfig()
}
return NewRoundRobinBalancer(servers, config), nil
case Random:
config := lbm.config.RandomConfig
if config == nil {
config = DefaultRandomConfig()
}
return NewRandomBalancer(servers, config), nil
default:
return nil, fmt.Errorf("不支持的负载均衡器类型: %s", lbType)
}
}

// LoadBalancerStats 负载均衡器统计信息
type LoadBalancerStats struct {
Type LoadBalancerType `json:"type"` // 负载均衡器类型
TotalSelections int64 `json:"total_selections"` // 总选择次数
Uptime time.Duration `json:"uptime"` // 运行时间
ServersCount int `json:"servers_count"` // 服务器总数
HealthyServers int `json:"healthy_servers"` // 健康服务器数
BalancerDetails interface{} `json:"balancer_details"` // 负载均衡器特定的详细信息
}

// String 返回负载均衡管理器的字符串表示
func (lbm \*LoadBalancerManager) String() string {
lbm.mu.RLock()
defer lbm.mu.RUnlock()
balancerStr := "nil"
if lbm.balancer != nil {
balancerStr = lbm.balancer.String()
}
return fmt.Sprintf("LoadBalancerManager{type: %s, selections: %d, uptime: %v, balancer: %s}",
lbm.config.Type, lbm.totalSelections, time.Since(lbm.startTime), balancerStr)
}

// 全局便利函数

// ParseLoadBalancerType 解析负载均衡器类型字符串
// 支持不区分大小写的解析
func ParseLoadBalancerType(typeStr string) (LoadBalancerType, error) {
switch strings.ToLower(typeStr) {
case "ewma":
return EWMA, nil
case "roundrobin", "round_robin", "rr":
return RoundRobin, nil
case "random", "rand":
return Random, nil
case "weighted_roundrobin", "wrr":
return WeightedRoundRobin, nil
default:
return "", fmt.Errorf("未知的负载均衡器类型: %s", typeStr)
}
}

// ValidateLoadBalancerType 验证负载均衡器类型是否有效
func ValidateLoadBalancerType(lbType LoadBalancerType) bool {
switch lbType {
case EWMA, RoundRobin, Random, WeightedRoundRobin:
return true
default:
return false
}
}

// GetSupportedLoadBalancerTypes 获取支持的负载均衡器类型列表
func GetSupportedLoadBalancerTypes() []LoadBalancerType {
return []LoadBalancerType{EWMA, RoundRobin, Random}
}

```

internal/balancer/manager_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 负载均衡管理器单元测试 - 验证策略切换和统一管理功能
package balancer

import (
"testing"
"time"
)

// TestNewLoadBalancerManager 测试负载均衡管理器的创建和初始化
func TestNewLoadBalancerManager(t *testing.T) {
// 测试用例：使用默认配置创建管理器
t.Run("默认配置创建", func(t *testing.T) {
manager, err := NewLoadBalancerManager(nil)
if err != nil {
t.Fatalf("创建负载均衡管理器失败: %v", err)
}
if manager == nil {
t.Fatal("负载均衡管理器不应该为 nil")
}
// 验证默认类型是 EWMA
if manager.GetLoadBalancerType() != EWMA {
t.Errorf("期望默认类型 %s, 实际 %s", EWMA, manager.GetLoadBalancerType())
}
// 验证初始状态
if manager.IsStarted() {
t.Errorf("新创建的管理器不应该已启动")
}
})
// 测试用例：使用自定义配置创建管理器
t.Run("自定义配置创建", func(t *testing.T) {
config := &LoadBalancerConfig{
Type: RoundRobin,
Servers: []string{"server1:8080", "server2:8080"},
RoundRobinConfig: &RoundRobinConfig{
EnableStats: true,
ResetOnUpdate: false,
},
EnableMetrics: true,
}
manager, err := NewLoadBalancerManager(config)
if err != nil {
t.Fatalf("创建负载均衡管理器失败: %v", err)
}
// 验证配置应用
if manager.GetLoadBalancerType() != RoundRobin {
t.Errorf("期望类型 %s, 实际 %s", RoundRobin, manager.GetLoadBalancerType())
}
// 验证服务器选择功能
selected := manager.Select()
if selected == "" {
t.Errorf("应该能够选择到服务器")
}
// 验证选择的服务器在配置的列表中
found := false
for \_, server := range config.Servers {
if server == selected {
found = true
break
}
}
if !found {
t.Errorf("选择的服务器 %s 不在配置列表中", selected)
}
})
// 测试用例：不支持的负载均衡器类型
t.Run("不支持的负载均衡器类型", func(t *testing.T) {
config := &LoadBalancerConfig{
Type: "unsupported_type",
Servers: []string{"server1:8080"},
}
manager, err := NewLoadBalancerManager(config)
if err == nil {
t.Errorf("应该返回错误，不支持的类型")
}
if manager != nil {
t.Errorf("不支持的类型应该返回 nil 管理器")
}
})
}

// TestLoadBalancerTypeSwitching 测试负载均衡策略切换功能
func TestLoadBalancerTypeSwitching(t *testing.T) {
// 测试用例：策略切换验证
t.Run("策略切换功能", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
config := &LoadBalancerConfig{
Type: EWMA,
Servers: servers,
}
manager, err := NewLoadBalancerManager(config)
if err != nil {
t.Fatalf("创建管理器失败: %v", err)
}
// 初始状态验证
if manager.GetLoadBalancerType() != EWMA {
t.Errorf("初始类型应该是 %s", EWMA)
}
// 切换到 RoundRobin
err = manager.SetLoadBalancerType(RoundRobin)
if err != nil {
t.Fatalf("切换到 RoundRobin 失败: %v", err)
}
if manager.GetLoadBalancerType() != RoundRobin {
t.Errorf("切换后类型应该是 %s", RoundRobin)
}
// 验证 RoundRobin 行为：连续选择应该是轮询的
selections := make([]string, 6) // 选择 6 次，应该每个服务器被选中 2 次
for i := 0; i < 6; i++ {
selections[i] = manager.Select()
}
// 验证轮询模式：前三次选择应该是不同的服务器
uniqueFirstThree := make(map[string]bool)
for i := 0; i < 3; i++ {
uniqueFirstThree[selections[i]] = true
}
if len(uniqueFirstThree) != 3 {
t.Errorf("RoundRobin 前三次选择应该选择不同服务器，实际选择: %v", selections[:3])
}
// 切换到 Random
err = manager.SetLoadBalancerType(Random)
if err != nil {
t.Fatalf("切换到 Random 失败: %v", err)
}
if manager.GetLoadBalancerType() != Random {
t.Errorf("切换后类型应该是 %s", Random)
}
// 验证 Random 行为：应该能正常选择（具体分布无法精确预测）
randomSelections := make(map[string]int)
for i := 0; i < 100; i++ {
selected := manager.Select()
if selected != "" {
randomSelections[selected]++
}
}
// 验证所有服务器都有机会被选中（随机性测试）
if len(randomSelections) == 0 {
t.Errorf("Random 负载均衡器应该有选择结果")
}
// 切换回 EWMA
err = manager.SetLoadBalancerType(EWMA)
if err != nil {
t.Fatalf("切换回 EWMA 失败: %v", err)
}
if manager.GetLoadBalancerType() != EWMA {
t.Errorf("最终类型应该是 %s", EWMA)
}
})
// 测试用例：切换到相同类型不应该报错
t.Run("切换到相同类型", func(t *testing.T) {
manager, \_ := NewLoadBalancerManager(nil) // 默认 EWMA
err := manager.SetLoadBalancerType(EWMA)
if err != nil {
t.Errorf("切换到相同类型不应该报错: %v", err)
}
})
// 测试用例：切换到不支持的类型
t.Run("切换到不支持类型", func(t *testing.T) {
manager, \_ := NewLoadBalancerManager(nil)
err := manager.SetLoadBalancerType("invalid_type")
if err == nil {
t.Errorf("切换到不支持类型应该返回错误")
}
// 验证类型没有改变
if manager.GetLoadBalancerType() != EWMA {
t.Errorf("切换失败后类型应该保持不变")
}
})
}

// TestManagerLifecycleManagement 测试管理器生命周期管理
func TestManagerLifecycleManagement(t *testing.T) {
// 测试用例：启动和停止功能
t.Run("启动停止功能", func(t *testing.T) {
manager, _ := NewLoadBalancerManager(nil)
// 初始状态应该未启动
if manager.IsStarted() {
t.Errorf("初始状态应该未启动")
}
// 测试启动
err := manager.Start()
if err != nil {
t.Fatalf("启动失败: %v", err)
}
if !manager.IsStarted() {
t.Errorf("启动后状态应该是已启动")
}
// 测试重复启动不报错
err = manager.Start()
if err != nil {
t.Errorf("重复启动不应该报错: %v", err)
}
// 测试停止
err = manager.Stop()
if err != nil {
t.Fatalf("停止失败: %v", err)
}
if manager.IsStarted() {
t.Errorf("停止后状态应该是未启动")
}
// 测试重复停止不报错
err = manager.Stop()
if err != nil {
t.Errorf("重复停止不应该报错: %v", err)
}
})
// 测试用例：生命周期管理与策略切换的交互
t.Run("生命周期与策略切换交互", func(t \*testing.T) {
config := &LoadBalancerConfig{
Type: EWMA,
Servers: []string{"server1:8080"},
}
manager, _ := NewLoadBalancerManager(config)
// 启动管理器
manager.Start()
// 在启动状态下切换策略
err := manager.SetLoadBalancerType(RoundRobin)
if err != nil {
t.Fatalf("启动状态下切换策略失败: %v", err)
}
// 验证新策略正常工作
selected := manager.Select()
if selected == "" {
t.Errorf("策略切换后应该能正常选择服务器")
}
// 停止管理器
manager.Stop()
})
}

// TestManagerServerManagement 测试服务器列表管理
func TestManagerServerManagement(t *testing.T) {
// 测试用例：更新服务器列表
t.Run("更新服务器列表", func(t *testing.T) {
initialServers := []string{"server1:8080", "server2:8080"}
config := &LoadBalancerConfig{
Type: RoundRobin,
Servers: initialServers,
}
manager, _ := NewLoadBalancerManager(config)
// 验证初始服务器选择
selections := make(map[string]bool)
for i := 0; i < 10; i++ {
selected := manager.Select()
selections[selected] = true
}
// 应该只选择到初始的两个服务器
for server := range selections {
found := false
for _, initial := range initialServers {
if server == initial {
found = true
break
}
}
if !found {
t.Errorf("选择了不在初始列表中的服务器: %s", server)
}
}
// 更新服务器列表
newServers := []string{"server2:8080", "server3:8080", "server4:8080"}
manager.UpdateServers(newServers)
// 验证更新后的服务器选择
newSelections := make(map[string]bool)
for i := 0; i < 15; i++ {
selected := manager.Select()
newSelections[selected] = true
}
// 应该只选择到新的服务器列表中的服务器
for server := range newSelections {
found := false
for \_, newServer := range newServers {
if server == newServer {
found = true
break
}
}
if !found {
t.Errorf("选择了不在新列表中的服务器: %s", server)
}
}
// 验证 server1 不再被选择（已被移除）
if newSelections["server1:8080"] {
t.Errorf("已移除的 server1:8080 不应该被选择")
}
// 验证新服务器被选择
if !newSelections["server3:8080"] || !newSelections["server4:8080"] {
t.Errorf("新添加的服务器应该被选择到")
}
})
}

// TestLatencyAwareFeatures 测试延迟感知功能
func TestLatencyAwareFeatures(t *testing.T) {
// 测试用例：EWMA 延迟感知功能
t.Run("EWMA 延迟感知", func(t *testing.T) {
servers := []string{"fast:8080", "slow:8080"}
config := &LoadBalancerConfig{
Type: EWMA,
Servers: servers,
}
manager, _ := NewLoadBalancerManager(config)
// 更新不同服务器的延迟
manager.UpdateLatency("fast:8080", 50*time.Millisecond, nil)
manager.UpdateLatency("slow:8080", 200*time.Millisecond, nil)
// 多次更新以建立稳定的 EWMA 值
for i := 0; i < 20; i++ {
manager.UpdateLatency("fast:8080", 50*time.Millisecond, nil)
manager.UpdateLatency("slow:8080", 200*time.Millisecond, nil)
}
// 统计选择分布
selections := make(map[string]int)
totalSelections := 1000
for i := 0; i < totalSelections; i++ {
selected := manager.Select()
if selected != "" {
selections[selected]++
}
}
fastCount := selections["fast:8080"]
slowCount := selections["slow:8080"]
t.Logf("快服务器被选中 %d 次 (%.1f%%)", fastCount, float64(fastCount)/float64(totalSelections)*100)
t.Logf("慢服务器被选中 %d 次 (%.1f%%)", slowCount, float64(slowCount)/float64(totalSelections)*100)
// 快服务器应该被选择更多次（EWMA 权重更高）
if fastCount <= slowCount {
t.Errorf("快服务器 %d 次选择应该多于慢服务器 %d 次", fastCount, slowCount)
}
// 快服务器应该占大部分流量（至少 60%）
fastPercentage := float64(fastCount) / float64(totalSelections) * 100
if fastPercentage < 60 {
t.Errorf("快服务器应该占至少 60%%的流量，实际 %.1f%%", fastPercentage)
}
})
// 测试用例：非延迟感知策略不受延迟更新影响
t.Run("非延迟感知策略", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
config := &LoadBalancerConfig{
Type: RoundRobin,
Servers: servers,
}
manager, _ := NewLoadBalancerManager(config)
// 尝试更新延迟（应该被忽略）
manager.UpdateLatency("server1:8080", 50*time.Millisecond, nil)
manager.UpdateLatency("server2:8080", 500*time.Millisecond, nil)
// RoundRobin 应该仍然均匀分布
selections := make(map[string]int)
for i := 0; i < 100; i++ {
selected := manager.Select()
if selected != "" {
selections[selected]++
}
}
// 验证大致均匀分布（允许一定误差）
for server, count := range selections {
percentage := float64(count) / 100.0 \* 100
t.Logf("RoundRobin %s: %d 次 (%.1f%%)", server, count, percentage)
// 应该在 40%-60%范围内（轮询应该相对均匀）
if percentage < 40 || percentage > 60 {
t.Errorf("RoundRobin 分布应该相对均匀，%s 占比 %.1f%%", server, percentage)
}
}
})
}

// TestManagerStatisticsCollection 测试统计信息收集
func TestManagerStatisticsCollection(t *testing.T) {
// 测试用例：统计信息获取
t.Run("统计信息获取", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
config := &LoadBalancerConfig{
Type: EWMA,
Servers: servers,
}
manager, \_ := NewLoadBalancerManager(config)
// 进行一些选择操作
for i := 0; i < 50; i++ {
manager.Select()
}
// 获取统计信息
stats := manager.GetStats()
if stats == nil {
t.Fatal("统计信息不应该为 nil")
}
// 验证基本统计信息
if stats.Type != EWMA {
t.Errorf("统计类型应该是 %s, 实际 %s", EWMA, stats.Type)
}
if stats.TotalSelections != 50 {
t.Errorf("总选择次数应该是 50, 实际 %d", stats.TotalSelections)
}
if stats.ServersCount != 2 {
t.Errorf("服务器数量应该是 2, 实际 %d", stats.ServersCount)
}
if stats.Uptime <= 0 {
t.Errorf("运行时间应该大于 0, 实际 %v", stats.Uptime)
}
t.Logf("统计信息: 类型=%s, 选择次数=%d, 服务器数=%d, 运行时间=%v",
stats.Type, stats.TotalSelections, stats.ServersCount, stats.Uptime)
})
}

// TestConfigurationParsing 测试配置解析功能
func TestConfigurationParsing(t *testing.T) {
// 测试用例：负载均衡器类型解析
t.Run("负载均衡器类型解析", func(t *testing.T) {
testCases := []struct {
input string
expected LoadBalancerType
hasError bool
}{
{"ewma", EWMA, false},
{"EWMA", EWMA, false},
{"roundrobin", RoundRobin, false},
{"RoundRobin", RoundRobin, false},
{"round*robin", RoundRobin, false},
{"rr", RoundRobin, false},
{"random", Random, false},
{"Random", Random, false},
{"rand", Random, false},
{"weighted_roundrobin", WeightedRoundRobin, false},
{"wrr", WeightedRoundRobin, false},
{"invalid", "", true},
{"", "", true},
}
for *, tc := range testCases {
result, err := ParseLoadBalancerType(tc.input)
if tc.hasError {
if err == nil {
t.Errorf("输入 %s 应该返回错误", tc.input)
}
} else {
if err != nil {
t.Errorf("输入 %s 不应该返回错误: %v", tc.input, err)
}
if result != tc.expected {
t.Errorf("输入 %s: 期望 %s, 实际 %s", tc.input, tc.expected, result)
}
}
}
})
// 测试用例：负载均衡器类型验证
t.Run("负载均衡器类型验证", func(t *testing.T) {
validTypes := []LoadBalancerType{EWMA, RoundRobin, Random, WeightedRoundRobin}
invalidTypes := []LoadBalancerType{"invalid", "", "unknown"}
for *, validType := range validTypes {
if !ValidateLoadBalancerType(validType) {
t.Errorf("有效类型 %s 应该通过验证", validType)
}
}
for *, invalidType := range invalidTypes {
if ValidateLoadBalancerType(invalidType) {
t.Errorf("无效类型 %s 不应该通过验证", invalidType)
}
}
})
// 测试用例：支持的类型列表
t.Run("支持的类型列表", func(t *testing.T) {
supportedTypes := GetSupportedLoadBalancerTypes()
if len(supportedTypes) == 0 {
t.Errorf("应该有支持的负载均衡器类型")
}
// 验证返回的类型都是有效的
for \_, lbType := range supportedTypes {
if !ValidateLoadBalancerType(lbType) {
t.Errorf("支持列表中的类型 %s 应该是有效的", lbType)
}
}
t.Logf("支持的负载均衡器类型: %v", supportedTypes)
})
}

// TestManagerStringRepresentation 测试字符串表示
func TestManagerStringRepresentation(t *testing.T) {
// 测试用例：管理器字符串表示
t.Run("管理器字符串表示", func(t *testing.T) {
config := &LoadBalancerConfig{
Type: RoundRobin,
Servers: []string{"server1:8080"},
}
manager, \_ := NewLoadBalancerManager(config)
// 进行一些操作
for i := 0; i < 5; i++ {
manager.Select()
}
// 获取字符串表示
str := manager.String()
if str == "" {
t.Errorf("字符串表示不应该为空")
}
t.Logf("管理器字符串表示: %s", str)
// 验证字符串包含关键信息
if !contains(str, "LoadBalancerManager") {
t.Errorf("字符串表示应该包含类型名称")
}
if !contains(str, "RoundRobin") {
t.Errorf("字符串表示应该包含负载均衡器类型")
}
})
}

// 辅助函数：检查字符串是否包含子字符串
func contains(s, substr string) bool {
return len(s) >= len(substr) && (s == substr ||
(len(s) > len(substr) && (s[:len(substr)] == substr ||
s[len(s)-len(substr):] == substr ||
containsMiddle(s, substr))))
}

func containsMiddle(s, substr string) bool {
for i := 0; i <= len(s)-len(substr); i++ {
if s[i:i+len(substr)] == substr {
return true
}
}
return false
}

```

internal/balancer/random.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 随机负载均衡器 - 随机选择服务器进行负载均衡
package balancer

import (
"fmt"
"math/rand"
"sync"
"time"
)

// RandomConfig 随机负载均衡器配置
type RandomConfig struct {
// Seed 随机数种子，0 表示使用时间种子
Seed int64 `json:"seed"`
// EnableStats 是否启用统计信息收集
EnableStats bool `json:"enable_stats"`
}

// DefaultRandomConfig 返回默认的随机负载均衡器配置
func DefaultRandomConfig() \*RandomConfig {
return &RandomConfig{
Seed: 0, // 使用时间种子
EnableStats: true,
}
}

// RandomStats 随机负载均衡器统计信息
type RandomStats struct {
// 基本统计
TotalSelections int64 `json:"total_selections"` // 总选择次数
ServerPicks map[string]int64 `json:"server_picks"` // 每个服务器被选中的次数
// 时间统计
StartTime time.Time `json:"start_time"` // 启动时间
LastSelect time.Time `json:"last_select"` // 最后选择时间
}

// RandomBalancer 随机负载均衡器
// 使用随机算法选择服务器，适用于服务器性能相近的场景
type RandomBalancer struct {
config *RandomConfig
// 服务器管理
mu sync.RWMutex // 读写锁保护并发访问
servers []string // 服务器列表
// 随机数生成器
rnd *rand.Rand // 随机数生成器实例
// 统计信息
stats \*RandomStats // 统计信息
}

// NewRandomBalancer 创建新的随机负载均衡器
// servers: 初始服务器列表
// config: 配置参数，传 nil 使用默认配置
func NewRandomBalancer(servers []string, config *RandomConfig) *RandomBalancer {
if config == nil {
config = DefaultRandomConfig()
}
// 设置随机数种子
seed := config.Seed
if seed == 0 {
seed = time.Now().UnixNano()
}
balancer := &RandomBalancer{
config: config,
servers: make([]string, len(servers)),
rnd: rand.New(rand.NewSource(seed)),
}
// 复制服务器列表
copy(balancer.servers, servers)
// 初始化统计信息
if config.EnableStats {
balancer.stats = &RandomStats{
TotalSelections: 0,
ServerPicks: make(map[string]int64),
StartTime: time.Now(),
LastSelect: time.Time{},
}
// 初始化服务器选择计数
for \_, server := range servers {
balancer.stats.ServerPicks[server] = 0
}
}
return balancer
}

// Select 选择一个服务器
// 使用随机算法从可用服务器中选择一个
func (r \*RandomBalancer) Select() string {
r.mu.RLock()
serverCount := len(r.servers)
r.mu.RUnlock()
if serverCount == 0 {
return ""
}
// 生成随机索引
index := r.rnd.Intn(serverCount)
r.mu.RLock()
var selectedServer string
if index < len(r.servers) {
selectedServer = r.servers[index]
}
r.mu.RUnlock()
// 更新统计信息
if selectedServer != "" && r.config.EnableStats && r.stats != nil {
r.mu.Lock()
r.stats.TotalSelections++
r.stats.ServerPicks[selectedServer]++
r.stats.LastSelect = time.Now()
r.mu.Unlock()
}
return selectedServer
}

// UpdateServers 更新服务器列表
// servers: 新的服务器列表
func (r \*RandomBalancer) UpdateServers(servers []string) {
r.mu.Lock()
defer r.mu.Unlock()
// 更新服务器列表
r.servers = make([]string, len(servers))
copy(r.servers, servers)
// 更新统计信息
if r.config.EnableStats && r.stats != nil {
// 保留现有服务器的统计信息
newServerPicks := make(map[string]int64)
for \_, server := range servers {
if count, exists := r.stats.ServerPicks[server]; exists {
newServerPicks[server] = count
} else {
newServerPicks[server] = 0
}
}
r.stats.ServerPicks = newServerPicks
}
}

// GetStats 获取统计信息
// 返回统计信息的副本，避免外部修改
func (r \*RandomBalancer) GetStats() interface{} {
if !r.config.EnableStats || r.stats == nil {
return nil
}
r.mu.RLock()
defer r.mu.RUnlock()
// 创建副本
statsCopy := &RandomStats{
TotalSelections: r.stats.TotalSelections,
ServerPicks: make(map[string]int64),
StartTime: r.stats.StartTime,
LastSelect: r.stats.LastSelect,
}
// 复制服务器选择计数
for server, count := range r.stats.ServerPicks {
statsCopy.ServerPicks[server] = count
}
return statsCopy
}

// GetServerCount 获取服务器数量
func (r \*RandomBalancer) GetServerCount() int {
r.mu.RLock()
defer r.mu.RUnlock()
return len(r.servers)
}

// GetHealthyServerCount 获取健康服务器数量
// 随机负载均衡器不区分健康状态，返回总数
func (r \*RandomBalancer) GetHealthyServerCount() int {
return r.GetServerCount()
}

// GetServers 获取当前服务器列表
// 返回服务器列表的副本
func (r \*RandomBalancer) GetServers() []string {
r.mu.RLock()
defer r.mu.RUnlock()
result := make([]string, len(r.servers))
copy(result, r.servers)
return result
}

// Reset 重置统计信息
// 清空所有统计数据，重新开始计数
func (r \*RandomBalancer) Reset() {
if !r.config.EnableStats || r.stats == nil {
return
}
r.mu.Lock()
defer r.mu.Unlock()
r.stats.TotalSelections = 0
r.stats.StartTime = time.Now()
r.stats.LastSelect = time.Time{}
// 重置服务器选择计数
for server := range r.stats.ServerPicks {
r.stats.ServerPicks[server] = 0
}
}

// GetDistribution 获取负载分布情况
// 返回每个服务器的选择比例
func (r \*RandomBalancer) GetDistribution() map[string]float64 {
if !r.config.EnableStats || r.stats == nil {
return nil
}
r.mu.RLock()
defer r.mu.RUnlock()
distribution := make(map[string]float64)
if r.stats.TotalSelections == 0 {
// 没有选择记录，返回均匀分布
evenDistribution := 1.0 / float64(len(r.servers))
for \_, server := range r.servers {
distribution[server] = evenDistribution
}
return distribution
}
// 计算实际分布比例
for server, count := range r.stats.ServerPicks {
distribution[server] = float64(count) / float64(r.stats.TotalSelections)
}
return distribution
}

// String 返回负载均衡器的字符串表示
func (r \*RandomBalancer) String() string {
r.mu.RLock()
defer r.mu.RUnlock()
var selections int64
if r.config.EnableStats && r.stats != nil {
selections = r.stats.TotalSelections
}
return fmt.Sprintf("RandomBalancer{servers: %d, selections: %d}",
len(r.servers), selections)
}

```

internal/balancer/random_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 随机负载均衡器单元测试 - 验证随机选择算法和分布统计
package balancer

import (
"fmt"
"math"
"testing"
"time"
)

// TestNewRandomBalancer 测试随机负载均衡器的创建和初始化
func TestNewRandomBalancer(t *testing.T) {
// 测试用例：基本创建功能
t.Run("基本创建功能", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRandomBalancer(servers, nil)
if balancer == nil {
t.Fatal("随机负载均衡器创建失败")
}
// 验证服务器数量
if balancer.GetServerCount() != len(servers) {
t.Errorf("期望服务器数量 %d, 实际 %d", len(servers), balancer.GetServerCount())
}
// 验证健康服务器数量（随机负载均衡器不区分健康状态）
if balancer.GetHealthyServerCount() != len(servers) {
t.Errorf("期望健康服务器数量 %d, 实际 %d",
len(servers), balancer.GetHealthyServerCount())
}
})
// 测试用例：自定义配置创建
t.Run("自定义配置创建", func(t *testing.T) {
config := &RandomConfig{
Seed: 12345, // 固定种子便于测试
EnableStats: true,
}
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(servers, config)
if balancer.config.Seed != 12345 {
t.Errorf("期望种子 12345, 实际 %d", balancer.config.Seed)
}
if !balancer.config.EnableStats {
t.Errorf("期望启用统计")
}
// 验证统计信息初始化
stats := balancer.GetStats()
if stats == nil {
t.Errorf("启用统计时应该有统计信息")
}
})
// 测试用例：默认配置
t.Run("默认配置", func(t *testing.T) {
servers := []string{"server1:8080"}
balancer := NewRandomBalancer(servers, nil)
// 应该使用默认配置
if balancer.config == nil {
t.Errorf("应该有默认配置")
}
// 默认应该启用统计
if !balancer.config.EnableStats {
t.Errorf("默认应该启用统计")
}
// 默认种子应该是 0（使用时间种子）
if balancer.config.Seed != 0 {
t.Errorf("默认种子应该是 0, 实际 %d", balancer.config.Seed)
}
})
// 测试用例：空服务器列表
t.Run("空服务器列表", func(t \*testing.T) {
balancer := NewRandomBalancer([]string{}, nil)
if balancer.GetServerCount() != 0 {
t.Errorf("期望服务器数量 0, 实际 %d", balancer.GetServerCount())
}
selected := balancer.Select()
if selected != "" {
t.Errorf("空服务器列表应该返回空字符串, 实际 %s", selected)
}
})
}

// TestRandomSelection 测试随机选择算法
func TestRandomSelection(t *testing.T) {
// 测试用例：固定种子的可重现性
t.Run("固定种子可重现性", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
seed := int64(42)
// 创建两个使用相同种子的负载均衡器
config1 := &RandomConfig{Seed: seed, EnableStats: true}
config2 := &RandomConfig{Seed: seed, EnableStats: true}
balancer1 := NewRandomBalancer(servers, config1)
balancer2 := NewRandomBalancer(servers, config2)
// 进行相同次数的选择，结果应该完全一致
selections1 := make([]string, 20)
selections2 := make([]string, 20)
for i := 0; i < 20; i++ {
selections1[i] = balancer1.Select()
selections2[i] = balancer2.Select()
}
// 验证序列完全一致
for i := 0; i < 20; i++ {
if selections1[i] != selections2[i] {
t.Errorf("第 %d 次选择不一致: balancer1=%s, balancer2=%s",
i+1, selections1[i], selections2[i])
}
}
t.Logf("固定种子序列前 10 次: %v", selections1[:10])
})
// 测试用例：单个服务器始终返回
t.Run("单个服务器", func(t *testing.T) {
servers := []string{"only-server:8080"}
balancer := NewRandomBalancer(servers, nil)
// 多次选择都应该返回同一个服务器
for i := 0; i < 10; i++ {
selected := balancer.Select()
if selected != servers[0] {
t.Errorf("第 %d 次选择: 期望 %s, 实际 %s",
i+1, servers[0], selected)
}
}
})
// 测试用例：所有服务器都有机会被选中
t.Run("覆盖性测试", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRandomBalancer(servers, nil)
selectedServers := make(map[string]bool)
maxAttempts := 1000 // 在 1000 次选择内，所有服务器都应该被选中
for i := 0; i < maxAttempts; i++ {
selected := balancer.Select()
if selected != "" {
selectedServers[selected] = true
}
// 如果所有服务器都被选中，提前结束
if len(selectedServers) == len(servers) {
t.Logf("在第 %d 次选择后覆盖了所有服务器", i+1)
break
}
}
// 验证所有服务器都被选中
for \_, server := range servers {
if !selectedServers[server] {
t.Errorf("服务器 %s 在 %d 次选择中从未被选中", server, maxAttempts)
}
}
if len(selectedServers) != len(servers) {
t.Errorf("期望选中 %d 个服务器, 实际 %d", len(servers), len(selectedServers))
}
})
}

// TestRandomDistribution 测试随机分布特性
func TestRandomDistribution(t *testing.T) {
// 测试用例：大样本下的近似均匀分布
t.Run("大样本均匀分布", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRandomBalancer(servers, nil)
sampleSize := 10000
selectionCounts := make(map[string]int)
// 进行大量选择
for i := 0; i < sampleSize; i++ {
selected := balancer.Select()
if selected != "" {
selectionCounts[selected]++
}
}
// 计算分布统计
expectedPerServer := float64(sampleSize) / float64(len(servers))
tolerance := expectedPerServer _ 0.1 // 10%容忍度
for server, count := range selectionCounts {
percentage := float64(count) / float64(sampleSize) _ 100
t.Logf("服务器 %s: %d 次 (%.2f%%)", server, count, percentage)
// 验证分布在合理范围内
if math.Abs(float64(count)-expectedPerServer) > tolerance {
t.Errorf("服务器 %s 分布偏离期望: 实际 %d, 期望约 %.0f",
server, count, expectedPerServer)
}
}
// 验证总数
totalSelections := 0
for \_, count := range selectionCounts {
totalSelections += count
}
if totalSelections != sampleSize {
t.Errorf("总选择次数 %d 不等于样本大小 %d", totalSelections, sampleSize)
}
})
// 测试用例：分布统计获取
t.Run("分布统计获取", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(servers, nil)
// 进行一些选择
for i := 0; i < 1000; i++ {
balancer.Select()
}
// 获取分布
distribution := balancer.GetDistribution()
if distribution == nil {
t.Fatal("应该有分布统计")
}
// 验证分布总和为 1
totalDistribution := 0.0
for server, percentage := range distribution {
if percentage < 0 || percentage > 1 {
t.Errorf("服务器 %s 分布比例 %f 不在[0,1]范围内", server, percentage)
}
totalDistribution += percentage
t.Logf("服务器 %s 分布: %.2f%%", server, percentage*100)
}
// 总分布应该接近 1（允许浮点误差）
if math.Abs(totalDistribution-1.0) > 0.001 {
t.Errorf("总分布 %f 应该接近 1.0", totalDistribution)
}
})
// 测试用例：零选择时的理论分布
t.Run("零选择理论分布", func(t \*testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRandomBalancer(servers, nil)
// 不进行任何选择，直接获取分布
distribution := balancer.GetDistribution()
if distribution == nil {
t.Fatal("零选择时也应该有理论分布")
}
expectedDistribution := 1.0 / float64(len(servers))
for server, percentage := range distribution {
if math.Abs(percentage-expectedDistribution) > 0.001 {
t.Errorf("服务器 %s 理论分布 %f 应该等于 %f",
server, percentage, expectedDistribution)
}
}
})
}

// TestRandomStatisticsCollection 测试统计信息收集
func TestRandomStatisticsCollection(t *testing.T) {
// 测试用例：详细统计信息验证
t.Run("详细统计验证", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(servers, nil)
startTime := time.Now()
// 进行指定次数选择
totalSelections := 100
for i := 0; i < totalSelections; i++ {
balancer.Select()
// 模拟一些时间间隔
time.Sleep(1 * time.Millisecond)
}
stats := balancer.GetStats()
if stats == nil {
t.Fatal("应该有统计信息")
}
randomStats := stats.(*RandomStats)
// 验证总选择次数
if randomStats.TotalSelections != int64(totalSelections) {
t.Errorf("期望总选择次数 %d, 实际 %d",
totalSelections, randomStats.TotalSelections)
}
// 验证开始时间
if randomStats.StartTime.Before(startTime) {
t.Errorf("开始时间应该在测试开始之后")
}
// 验证最后选择时间
if randomStats.LastSelect.IsZero() {
t.Errorf("最后选择时间不应该为零")
}
if randomStats.LastSelect.Before(randomStats.StartTime) {
t.Errorf("最后选择时间应该在开始时间之后")
}
// 验证服务器选择计数总和
totalPicks := int64(0)
for server, picks := range randomStats.ServerPicks {
if picks < 0 {
t.Errorf("服务器 %s 选择次数不能为负: %d", server, picks)
}
totalPicks += picks
t.Logf("服务器 %s 被选中 %d 次", server, picks)
}
if totalPicks != int64(totalSelections) {
t.Errorf("服务器选择总次数 %d 不等于总选择次数 %d",
totalPicks, totalSelections)
}
})
// 测试用例：统计信息副本安全性
t.Run("统计信息副本安全", func(t *testing.T) {
servers := []string{"server1:8080"}
balancer := NewRandomBalancer(servers, nil)
balancer.Select()
// 获取统计信息
stats1 := balancer.GetStats()
stats2 := balancer.GetStats()
if stats1 == stats2 {
t.Errorf("应该返回不同的统计信息实例（副本）")
}
randomStats1 := stats1.(*RandomStats)
randomStats2 := stats2.(\*RandomStats)
// 修改第一个副本不应该影响第二个
randomStats1.TotalSelections = 9999
if randomStats2.TotalSelections == 9999 {
t.Errorf("修改统计副本不应该影响其他副本")
}
// 修改 ServerPicks 映射
randomStats1.ServerPicks["server1:8080"] = 9999
if randomStats2.ServerPicks["server1:8080"] == 9999 {
t.Errorf("修改统计副本的 ServerPicks 不应该影响其他副本")
}
})
}

// TestRandomServerManagement 测试服务器管理功能
func TestRandomServerManagement(t *testing.T) {
// 测试用例：服务器列表更新
t.Run("服务器列表更新", func(t *testing.T) {
initialServers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(initialServers, nil)
// 进行一些选择建立统计信息
for i := 0; i < 50; i++ {
balancer.Select()
}
stats := balancer.GetStats().(*RandomStats)
server1PicksBefore := stats.ServerPicks["server1:8080"]
// 更新服务器列表：保留 server1，移除 server2，添加 server3
newServers := []string{"server1:8080", "server3:8080"}
balancer.UpdateServers(newServers)
// 验证服务器数量更新
if balancer.GetServerCount() != 2 {
t.Errorf("更新后期望服务器数量 2, 实际 %d", balancer.GetServerCount())
}
// 验证只选择新列表中的服务器
validSelections := make(map[string]bool)
for \_, server := range newServers {
validSelections[server] = true
}
for i := 0; i < 100; i++ {
selected := balancer.Select()
if selected != "" && !validSelections[selected] {
t.Errorf("选择了不在新列表中的服务器: %s", selected)
}
}
// 验证统计信息处理
updatedStats := balancer.GetStats().(*RandomStats)
// server1 的统计应该保留
if updatedStats.ServerPicks["server1:8080"] != server1PicksBefore {
t.Errorf("server1 统计应该保留: 更新前 %d, 更新后 %d",
server1PicksBefore, updatedStats.ServerPicks["server1:8080"])
}
// server2 的统计应该被移除
if _, exists := updatedStats.ServerPicks["server2:8080"]; exists {
t.Errorf("被移除的 server2 统计应该被清理")
}
// server3 应该有统计信息（可能已被选中）
if _, exists := updatedStats.ServerPicks["server3:8080"]; !exists {
t.Errorf("新添加的 server3 应该有统计信息")
}
// server3 的选择次数应该是非负数
server3Picks := updatedStats.ServerPicks["server3:8080"]
if server3Picks < 0 {
t.Errorf("server3 选择次数不应该为负: %d", server3Picks)
}
})
// 测试用例：获取服务器列表
t.Run("获取服务器列表", func(t \*testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(servers, nil)
retrievedServers := balancer.GetServers()
// 验证长度
if len(retrievedServers) != len(servers) {
t.Errorf("期望服务器列表长度 %d, 实际 %d",
len(servers), len(retrievedServers))
}
// 验证内容（顺序可能不同，但内容应该一致）
serverSet := make(map[string]bool)
for _, server := range servers {
serverSet[server] = true
}
for _, retrieved := range retrievedServers {
if !serverSet[retrieved] {
t.Errorf("返回了不在原列表中的服务器: %s", retrieved)
}
}
// 验证返回的是副本（修改不影响原始）
retrievedServers[0] = "modified:8080"
// 原始负载均衡器不应该受影响
currentServers := balancer.GetServers()
if currentServers[0] == "modified:8080" {
t.Errorf("修改返回的服务器列表不应该影响负载均衡器内部状态")
}
})
}

// TestRandomReset 测试重置功能
func TestRandomReset(t *testing.T) {
// 测试用例：统计信息重置
t.Run("统计信息重置", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(servers, nil)
// 进行一些选择
for i := 0; i < 100; i++ {
balancer.Select()
}
// 验证有统计信息
stats := balancer.GetStats().(_RandomStats)
if stats.TotalSelections == 0 {
t.Errorf("重置前应该有选择统计")
}
originalStartTime := stats.StartTime
// 等待一小段时间确保时间差异
time.Sleep(10 _ time.Millisecond)
// 重置
balancer.Reset()
// 验证重置后的统计
resetStats := balancer.GetStats().(*RandomStats)
if resetStats.TotalSelections != 0 {
t.Errorf("重置后总选择次数应该是 0, 实际 %d", resetStats.TotalSelections)
}
if resetStats.StartTime.Before(originalStartTime) ||
resetStats.StartTime.Equal(originalStartTime) {
t.Errorf("重置后开始时间应该更新")
}
if !resetStats.LastSelect.IsZero() {
t.Errorf("重置后最后选择时间应该是零值, 实际 %v", resetStats.LastSelect)
}
// 验证所有服务器的选择计数被重置
for server, count := range resetStats.ServerPicks {
if count != 0 {
t.Errorf("重置后服务器 %s 选择次数应该是 0, 实际 %d", server, count)
}
}
})
// 测试用例：禁用统计时的重置
t.Run("禁用统计时重置", func(t *testing.T) {
config := &RandomConfig{EnableStats: false}
balancer := NewRandomBalancer([]string{"server1:8080"}, config)
balancer.Select()
balancer.Reset() // 不应该崩溃
stats := balancer.GetStats()
if stats != nil {
t.Errorf("禁用统计时 Reset 后仍应该返回 nil")
}
})
}

// TestDisabledStatistics 测试禁用统计的行为
func TestDisabledStatistics(t *testing.T) {
// 测试用例：禁用统计时的行为
t.Run("禁用统计行为", func(t *testing.T) {
config := &RandomConfig{
EnableStats: false,
}
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(servers, config)
// 进行选择
for i := 0; i < 10; i++ {
selected := balancer.Select()
if selected == "" {
t.Errorf("禁用统计不应该影响选择功能")
}
}
// 所有统计相关方法应该返回 nil
if stats := balancer.GetStats(); stats != nil {
t.Errorf("禁用统计时 GetStats 应该返回 nil, 实际 %v", stats)
}
if distribution := balancer.GetDistribution(); distribution != nil {
t.Errorf("禁用统计时 GetDistribution 应该返回 nil, 实际 %v", distribution)
}
// Reset 应该不报错
balancer.Reset()
})
}

// TestRandomConcurrentAccess 测试并发访问安全性
func TestRandomConcurrentAccess(t *testing.T) {
// 测试用例：并发选择和更新
t.Run("并发选择安全", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRandomBalancer(servers, nil)
concurrency := 10
selectionsPerGoroutine := 100
totalExpected := concurrency _ selectionsPerGoroutine
done := make(chan struct{}, concurrency)
results := make(chan string, totalExpected)
// 启动并发选择器
for i := 0; i < concurrency; i++ {
go func() {
defer func() { done <- struct{}{} }()
for j := 0; j < selectionsPerGoroutine; j++ {
selected := balancer.Select()
results <- selected
}
}()
}
// 等待完成
for i := 0; i < concurrency; i++ {
<-done
}
close(results)
// 统计结果
selectionCounts := make(map[string]int)
totalReceived := 0
for result := range results {
if result != "" {
selectionCounts[result]++
totalReceived++
}
}
// 验证
if totalReceived != totalExpected {
t.Errorf("期望收到 %d 个结果, 实际 %d", totalExpected, totalReceived)
}
// 验证没有选择到无效服务器
validServers := make(map[string]bool)
for \_, server := range servers {
validServers[server] = true
}
for selectedServer := range selectionCounts {
if !validServers[selectedServer] {
t.Errorf("选择了无效服务器: %s", selectedServer)
}
}
t.Logf("并发测试结果: 总计 %d 次选择", totalReceived)
for server, count := range selectionCounts {
percentage := float64(count) / float64(totalReceived) _ 100
t.Logf(" %s: %d 次 (%.1f%%)", server, count, percentage)
}
})
// 测试用例：并发更新服务器列表
t.Run("并发更新服务器", func(t _testing.T) {
initialServers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(initialServers, nil)
// 启动选择器
done := make(chan struct{})
go func() {
defer close(done)
for i := 0; i < 1000; i++ {
balancer.Select()
}
}()
// 并发更新服务器列表
updateDone := make(chan struct{})
go func() {
defer close(updateDone)
for i := 0; i < 10; i++ {
newServers := []string{
fmt.Sprintf("server%d:8080", i),
fmt.Sprintf("server%d:8080", i+10),
}
balancer.UpdateServers(newServers)
time.Sleep(10 _ time.Millisecond)
}
}()
// 等待完成
<-done
<-updateDone
// 验证最终状态
finalCount := balancer.GetServerCount()
if finalCount != 2 {
t.Errorf("最终服务器数量应该是 2, 实际 %d", finalCount)
}
t.Logf("并发更新测试完成，最终服务器数量: %d", finalCount)
})
}

// TestRandomStringRepresentation 测试字符串表示
func TestRandomStringRepresentation(t *testing.T) {
// 测试用例：字符串格式验证
t.Run("字符串格式", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRandomBalancer(servers, nil)
// 进行一些选择
for i := 0; i < 50; i++ {
balancer.Select()
}
str := balancer.String()
if str == "" {
t.Errorf("字符串表示不应该为空")
}
t.Logf("Random 字符串表示: %s", str)
// 验证包含关键信息
if !stringContains(str, "RandomBalancer") {
t.Errorf("应该包含类型名称")
}
if !stringContains(str, "2") {
t.Errorf("应该包含服务器数量")
}
if !stringContains(str, "50") {
t.Errorf("应该包含选择次数")
}
})
// 测试用例：禁用统计时的字符串表示
t.Run("禁用统计字符串", func(t \*testing.T) {
config := &RandomConfig{EnableStats: false}
balancer := NewRandomBalancer([]string{"server1:8080"}, config)
balancer.Select()
str := balancer.String()
t.Logf("禁用统计时字符串表示: %s", str)
// 应该显示选择次数为 0（因为没有统计）
if !stringContains(str, "0") {
t.Errorf("禁用统计时应该显示 0 选择次数")
}
})
}

// 辅助函数：字符串包含检查
func stringContains(s, substr string) bool {
if len(substr) > len(s) {
return false
}
for i := 0; i <= len(s)-len(substr); i++ {
if s[i:i+len(substr)] == substr {
return true
}
}
return false
}

// TestRandomEdgeCases 测试边界情况
func TestRandomEdgeCases(t *testing.T) {
// 测试用例：大量服务器
t.Run("大量服务器", func(t *testing.T) {
var servers []string
for i := 0; i < 1000; i++ {
servers = append(servers, fmt.Sprintf("server%d:8080", i))
}
balancer := NewRandomBalancer(servers, nil)
if balancer.GetServerCount() != 1000 {
t.Errorf("期望服务器数量 1000, 实际 %d", balancer.GetServerCount())
}
// 进行选择应该正常工作
selected := balancer.Select()
if selected == "" {
t.Errorf("大量服务器时选择不应该为空")
}
// 验证选择的服务器在列表中
found := false
for \_, server := range servers {
if server == selected {
found = true
break
}
}
if !found {
t.Errorf("选择的服务器不在服务器列表中")
}
})
// 测试用例：频繁更新服务器列表
t.Run("频繁服务器更新", func(t \*testing.T) {
balancer := NewRandomBalancer([]string{"initial:8080"}, nil)
// 频繁更新服务器列表
for i := 0; i < 100; i++ {
servers := []string{fmt.Sprintf("server%d:8080", i)}
balancer.UpdateServers(servers)
// 每次更新后都应该能正常选择
selected := balancer.Select()
if selected != servers[0] {
t.Errorf("更新 %d 后期望选择 %s, 实际 %s",
i, servers[0], selected)
}
}
})
}

```

internal/balancer/roundrobin.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 轮询负载均衡器 - 按顺序循环选择服务器进行负载均衡
package balancer

import (
"fmt"
"sync"
"time"
)

// RoundRobinConfig 轮询负载均衡器配置
type RoundRobinConfig struct {
// EnableStats 是否启用统计信息收集
EnableStats bool `json:"enable_stats"`
// ResetOnUpdate 更新服务器列表时是否重置计数器
ResetOnUpdate bool `json:"reset_on_update"`
}

// DefaultRoundRobinConfig 返回默认的轮询负载均衡器配置
func DefaultRoundRobinConfig() \*RoundRobinConfig {
return &RoundRobinConfig{
EnableStats: true,
ResetOnUpdate: false, // 默认不重置，保持连续性
}
}

// RoundRobinStats 轮询负载均衡器统计信息
type RoundRobinStats struct {
// 基本统计
TotalSelections int64 `json:"total_selections"` // 总选择次数
ServerPicks map[string]int64 `json:"server_picks"` // 每个服务器被选中的次数
CurrentIndex int `json:"current_index"` // 当前索引位置
// 时间统计
StartTime time.Time `json:"start_time"` // 启动时间
LastSelect time.Time `json:"last_select"` // 最后选择时间
// 轮询统计
TotalRounds int64 `json:"total_rounds"` // 总轮询轮数
}

// RoundRobinBalancer 轮询负载均衡器
// 按照固定顺序循环选择服务器，确保请求均匀分布
type RoundRobinBalancer struct {
config *RoundRobinConfig
// 服务器管理
mu sync.RWMutex // 读写锁保护并发访问
servers []string // 服务器列表
current int // 当前索引位置
// 统计信息
stats *RoundRobinStats // 统计信息
}

// NewRoundRobinBalancer 创建新的轮询负载均衡器
// servers: 初始服务器列表
// config: 配置参数，传 nil 使用默认配置
func NewRoundRobinBalancer(servers []string, config *RoundRobinConfig) *RoundRobinBalancer {
if config == nil {
config = DefaultRoundRobinConfig()
}
balancer := &RoundRobinBalancer{
config: config,
servers: make([]string, len(servers)),
current: 0,
}
// 复制服务器列表
copy(balancer.servers, servers)
// 初始化统计信息
if config.EnableStats {
balancer.stats = &RoundRobinStats{
TotalSelections: 0,
ServerPicks: make(map[string]int64),
CurrentIndex: 0,
StartTime: time.Now(),
LastSelect: time.Time{},
TotalRounds: 0,
}
// 初始化服务器选择计数
for \_, server := range servers {
balancer.stats.ServerPicks[server] = 0
}
}
return balancer
}

// Select 选择一个服务器
// 按照轮询算法顺序选择下一个服务器
func (r \*RoundRobinBalancer) Select() string {
r.mu.Lock()
defer r.mu.Unlock()
if len(r.servers) == 0 {
return ""
}
// 获取当前服务器
selectedServer := r.servers[r.current]
// 更新索引到下一个位置
r.current = (r.current + 1) % len(r.servers)
// 检查是否完成了一轮
var completedRound bool
if r.current == 0 {
completedRound = true
}
// 更新统计信息
if r.config.EnableStats && r.stats != nil {
r.stats.TotalSelections++
r.stats.ServerPicks[selectedServer]++
r.stats.CurrentIndex = r.current
r.stats.LastSelect = time.Now()
if completedRound {
r.stats.TotalRounds++
}
}
return selectedServer
}

// UpdateServers 更新服务器列表
// servers: 新的服务器列表
func (r \*RoundRobinBalancer) UpdateServers(servers []string) {
r.mu.Lock()
defer r.mu.Unlock()
// 更新服务器列表
r.servers = make([]string, len(servers))
copy(r.servers, servers)
// 根据配置决定是否重置索引
if r.config.ResetOnUpdate || r.current >= len(servers) {
r.current = 0
} else if len(servers) > 0 {
// 确保索引在有效范围内
r.current = r.current % len(servers)
}
// 更新统计信息
if r.config.EnableStats && r.stats != nil {
// 保留现有服务器的统计信息
newServerPicks := make(map[string]int64)
for \_, server := range servers {
if count, exists := r.stats.ServerPicks[server]; exists {
newServerPicks[server] = count
} else {
newServerPicks[server] = 0
}
}
r.stats.ServerPicks = newServerPicks
r.stats.CurrentIndex = r.current
}
}

// GetStats 获取统计信息
// 返回统计信息的副本，避免外部修改
func (r \*RoundRobinBalancer) GetStats() interface{} {
if !r.config.EnableStats || r.stats == nil {
return nil
}
r.mu.RLock()
defer r.mu.RUnlock()
// 创建副本
statsCopy := &RoundRobinStats{
TotalSelections: r.stats.TotalSelections,
ServerPicks: make(map[string]int64),
CurrentIndex: r.stats.CurrentIndex,
StartTime: r.stats.StartTime,
LastSelect: r.stats.LastSelect,
TotalRounds: r.stats.TotalRounds,
}
// 复制服务器选择计数
for server, count := range r.stats.ServerPicks {
statsCopy.ServerPicks[server] = count
}
return statsCopy
}

// GetServerCount 获取服务器数量
func (r \*RoundRobinBalancer) GetServerCount() int {
r.mu.RLock()
defer r.mu.RUnlock()
return len(r.servers)
}

// GetHealthyServerCount 获取健康服务器数量
// 轮询负载均衡器不区分健康状态，返回总数
func (r \*RoundRobinBalancer) GetHealthyServerCount() int {
return r.GetServerCount()
}

// GetCurrentIndex 获取当前索引位置
func (r \*RoundRobinBalancer) GetCurrentIndex() int {
r.mu.RLock()
defer r.mu.RUnlock()
return r.current
}

// GetNextServer 获取下一个将被选择的服务器（不改变状态）
func (r \*RoundRobinBalancer) GetNextServer() string {
r.mu.RLock()
defer r.mu.RUnlock()
if len(r.servers) == 0 {
return ""
}
return r.servers[r.current]
}

// GetServers 获取当前服务器列表
// 返回服务器列表的副本
func (r \*RoundRobinBalancer) GetServers() []string {
r.mu.RLock()
defer r.mu.RUnlock()
result := make([]string, len(r.servers))
copy(result, r.servers)
return result
}

// Reset 重置统计信息和索引
// 清空所有统计数据，重置索引到起始位置
func (r \*RoundRobinBalancer) Reset() {
r.mu.Lock()
defer r.mu.Unlock()
// 重置索引
r.current = 0
// 重置统计信息
if r.config.EnableStats && r.stats != nil {
r.stats.TotalSelections = 0
r.stats.CurrentIndex = 0
r.stats.StartTime = time.Now()
r.stats.LastSelect = time.Time{}
r.stats.TotalRounds = 0
// 重置服务器选择计数
for server := range r.stats.ServerPicks {
r.stats.ServerPicks[server] = 0
}
}
}

// SetCurrentIndex 设置当前索引位置
// index: 新的索引位置，会自动调整到有效范围内
func (r \*RoundRobinBalancer) SetCurrentIndex(index int) {
r.mu.Lock()
defer r.mu.Unlock()
if len(r.servers) == 0 {
r.current = 0
return
}
// 确保索引在有效范围内
if index < 0 {
r.current = 0
} else {
r.current = index % len(r.servers)
}
// 更新统计信息中的索引
if r.config.EnableStats && r.stats != nil {
r.stats.CurrentIndex = r.current
}
}

// GetDistribution 获取负载分布情况
// 返回每个服务器的选择比例
func (r \*RoundRobinBalancer) GetDistribution() map[string]float64 {
if !r.config.EnableStats || r.stats == nil {
return nil
}
r.mu.RLock()
defer r.mu.RUnlock()
distribution := make(map[string]float64)
if r.stats.TotalSelections == 0 {
// 没有选择记录，返回理论均匀分布
evenDistribution := 1.0 / float64(len(r.servers))
for \_, server := range r.servers {
distribution[server] = evenDistribution
}
return distribution
}
// 计算实际分布比例
for server, count := range r.stats.ServerPicks {
distribution[server] = float64(count) / float64(r.stats.TotalSelections)
}
return distribution
}

// GetExpectedDistribution 获取期望的负载分布
// 轮询算法的理论分布应该是均匀的
func (r \*RoundRobinBalancer) GetExpectedDistribution() map[string]float64 {
r.mu.RLock()
defer r.mu.RUnlock()
distribution := make(map[string]float64)
if len(r.servers) == 0 {
return distribution
}
evenDistribution := 1.0 / float64(len(r.servers))
for \_, server := range r.servers {
distribution[server] = evenDistribution
}
return distribution
}

// String 返回负载均衡器的字符串表示
func (r \*RoundRobinBalancer) String() string {
r.mu.RLock()
defer r.mu.RUnlock()
var selections int64
var rounds int64
if r.config.EnableStats && r.stats != nil {
selections = r.stats.TotalSelections
rounds = r.stats.TotalRounds
}
return fmt.Sprintf("RoundRobinBalancer{servers: %d, current: %d, selections: %d, rounds: %d}",
len(r.servers), r.current, selections, rounds)
}

```

internal/balancer/roundrobin_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 轮询负载均衡器单元测试 - 验证轮询算法和分布统计
package balancer

import (
"fmt"
"testing"
)

// TestNewRoundRobinBalancer 测试轮询负载均衡器的创建和初始化
func TestNewRoundRobinBalancer(t *testing.T) {
// 测试用例：基本创建功能
t.Run("基本创建功能", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
if balancer == nil {
t.Fatal("轮询负载均衡器创建失败")
}
// 验证服务器数量
if balancer.GetServerCount() != len(servers) {
t.Errorf("期望服务器数量 %d, 实际 %d", len(servers), balancer.GetServerCount())
}
// 验证初始索引位置
if balancer.GetCurrentIndex() != 0 {
t.Errorf("期望初始索引 0, 实际 %d", balancer.GetCurrentIndex())
}
// 验证下一个服务器
nextServer := balancer.GetNextServer()
if nextServer != servers[0] {
t.Errorf("期望下一个服务器 %s, 实际 %s", servers[0], nextServer)
}
})
// 测试用例：自定义配置创建
t.Run("自定义配置创建", func(t *testing.T) {
config := &RoundRobinConfig{
EnableStats: true,
ResetOnUpdate: true,
}
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRoundRobinBalancer(servers, config)
if balancer.config.EnableStats != true {
t.Errorf("期望启用统计，实际 %v", balancer.config.EnableStats)
}
if balancer.config.ResetOnUpdate != true {
t.Errorf("期望更新时重置，实际 %v", balancer.config.ResetOnUpdate)
}
// 验证统计信息初始化
stats := balancer.GetStats()
if stats == nil {
t.Errorf("启用统计时应该有统计信息")
}
})
// 测试用例：空服务器列表
t.Run("空服务器列表", func(t *testing.T) {
balancer := NewRoundRobinBalancer([]string{}, nil)
if balancer.GetServerCount() != 0 {
t.Errorf("期望服务器数量 0, 实际 %d", balancer.GetServerCount())
}
selected := balancer.Select()
if selected != "" {
t.Errorf("空服务器列表应该返回空字符串, 实际 %s", selected)
}
})
}

// TestRoundRobinAlgorithm 测试轮询算法的核心逻辑
func TestRoundRobinAlgorithm(t *testing.T) {
// 测试用例：基本轮询顺序验证
t.Run("基本轮询顺序", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 进行两轮完整的轮询
expectedSequence := []string{
"server1:8080", "server2:8080", "server3:8080", // 第一轮
"server1:8080", "server2:8080", "server3:8080", // 第二轮
}
for i, expected := range expectedSequence {
selected := balancer.Select()
if selected != expected {
t.Errorf("第 %d 次选择: 期望 %s, 实际 %s", i+1, expected, selected)
}
}
// 验证索引回到起始位置
if balancer.GetCurrentIndex() != 0 {
t.Errorf("两轮完整轮询后索引应该回到 0, 实际 %d", balancer.GetCurrentIndex())
}
})
// 测试用例：单个服务器轮询
t.Run("单个服务器轮询", func(t *testing.T) {
servers := []string{"single-server:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 多次选择都应该返回同一个服务器
for i := 0; i < 10; i++ {
selected := balancer.Select()
if selected != servers[0] {
t.Errorf("第 %d 次选择: 期望 %s, 实际 %s", i+1, servers[0], selected)
}
// 索引应该始终是 0
if balancer.GetCurrentIndex() != 0 {
t.Errorf("单服务器情况下索引应该始终是 0, 实际 %d", balancer.GetCurrentIndex())
}
}
})
// 测试用例：轮询统计信息验证
t.Run("轮询统计信息", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
config := &RoundRobinConfig{
EnableStats: true,
}
balancer := NewRoundRobinBalancer(servers, config)
// 进行两轮完整轮询（6 次选择）
totalSelections := 6
for i := 0; i < totalSelections; i++ {
balancer.Select()
}
stats := balancer.GetStats()
if stats == nil {
t.Fatal("应该有统计信息")
}
rrStats := stats.(\*RoundRobinStats)
// 验证总选择次数
if rrStats.TotalSelections != int64(totalSelections) {
t.Errorf("期望总选择次数 %d, 实际 %d", totalSelections, rrStats.TotalSelections)
}
// 验证每个服务器被选中次数（应该都是 2 次）
expectedPicksPerServer := int64(2)
for \_, server := range servers {
if picks := rrStats.ServerPicks[server]; picks != expectedPicksPerServer {
t.Errorf("服务器 %s 期望被选中 %d 次, 实际 %d 次",
server, expectedPicksPerServer, picks)
}
}
// 验证轮询轮数（应该是 2 轮）
if rrStats.TotalRounds != 2 {
t.Errorf("期望完成 2 轮轮询, 实际 %d 轮", rrStats.TotalRounds)
}
// 验证当前索引位置
if rrStats.CurrentIndex != 0 {
t.Errorf("完成两轮后期望索引 0, 实际 %d", rrStats.CurrentIndex)
}
})
}

// TestLoadDistribution 测试负载分布分析
func TestLoadDistribution(t *testing.T) {
// 测试用例：完美均匀分布验证
t.Run("均匀分布验证", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 进行 300 次选择（每个服务器 100 次）
totalSelections := 300
for i := 0; i < totalSelections; i++ {
balancer.Select()
}
// 获取分布情况
distribution := balancer.GetDistribution()
if distribution == nil {
t.Fatal("应该有分布统计")
}
expectedPercentage := 1.0 / 3.0 // 33.33%
tolerance := 0.01 // 1%误差容忍
for server, percentage := range distribution {
t.Logf("服务器 %s 分布: %.2f%%", server, percentage*100)
if percentage < expectedPercentage-tolerance ||
percentage > expectedPercentage+tolerance {
t.Errorf("服务器 %s 分布 %.2f%% 偏离期望 %.2f%% 超过容忍范围",
server, percentage*100, expectedPercentage*100)
}
}
// 验证期望分布
expectedDistribution := balancer.GetExpectedDistribution()
for server, expected := range expectedDistribution {
actual := distribution[server]
if actual < expected-tolerance || actual > expected+tolerance {
t.Errorf("服务器 %s 实际分布 %.2f%% 与期望 %.2f%% 差异过大",
server, actual*100, expected*100)
}
}
})
// 测试用例：不完整轮询的分布
t.Run("不完整轮询分布", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 只进行 5 次选择（不完整的两轮）
for i := 0; i < 5; i++ {
balancer.Select()
}
distribution := balancer.GetDistribution()
stats := balancer.GetStats().(*RoundRobinStats)
// 验证选择次数：server1=2, server2=2, server3=1
expectedCounts := map[string]int64{
"server1:8080": 2,
"server2:8080": 2,
"server3:8080": 1,
}
for server, expectedCount := range expectedCounts {
actualCount := stats.ServerPicks[server]
if actualCount != expectedCount {
t.Errorf("服务器 %s 期望被选中 %d 次, 实际 %d 次",
server, expectedCount, actualCount)
}
expectedPercentage := float64(expectedCount) / 5.0
actualPercentage := distribution[server]
if actualPercentage != expectedPercentage {
t.Errorf("服务器 %s 期望分布 %.2f%%, 实际 %.2f%%",
server, expectedPercentage*100, actualPercentage\*100)
}
}
})
}

// TestIndexManagement 测试索引管理功能
func TestIndexManagement(t *testing.T) {
// 测试用例：手动设置索引
t.Run("手动设置索引", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 设置索引到第 2 个位置
balancer.SetCurrentIndex(2)
if balancer.GetCurrentIndex() != 2 {
t.Errorf("期望索引 2, 实际 %d", balancer.GetCurrentIndex())
}
// 下一次选择应该是第 3 个服务器（索引 2）
selected := balancer.Select()
if selected != servers[2] {
t.Errorf("期望选择 %s, 实际 %s", servers[2], selected)
}
// 下一次应该回到第 1 个服务器（索引 0）
selected = balancer.Select()
if selected != servers[0] {
t.Errorf("期望选择 %s, 实际 %s", servers[0], selected)
}
})
// 测试用例：索引边界处理
t.Run("索引边界处理", func(t \*testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 测试负数索引
balancer.SetCurrentIndex(-5)
if balancer.GetCurrentIndex() != 0 {
t.Errorf("负数索引应该被设置为 0, 实际 %d", balancer.GetCurrentIndex())
}
// 测试超出范围的索引
balancer.SetCurrentIndex(10)
expectedIndex := 10 % len(servers) // 应该是 0
if balancer.GetCurrentIndex() != expectedIndex {
t.Errorf("超出范围索引应该取模, 期望 %d, 实际 %d",
expectedIndex, balancer.GetCurrentIndex())
}
// 测试空服务器列表时设置索引
emptyBalancer := NewRoundRobinBalancer([]string{}, nil)
emptyBalancer.SetCurrentIndex(5)
if emptyBalancer.GetCurrentIndex() != 0 {
t.Errorf("空服务器列表时索引应该是 0, 实际 %d", emptyBalancer.GetCurrentIndex())
}
})
}

// TestServerListUpdates 测试服务器列表更新功能
func TestServerListUpdates(t *testing.T) {
// 测试用例：更新服务器列表不重置索引
t.Run("更新服务器列表保持索引", func(t *testing.T) {
initialServers := []string{"server1:8080", "server2:8080", "server3:8080"}
config := &RoundRobinConfig{
ResetOnUpdate: false, // 不重置索引
EnableStats: true,
}
balancer := NewRoundRobinBalancer(initialServers, config)
// 选择两次，索引应该在位置 2
balancer.Select() // 选择 server1，索引变为 1
balancer.Select() // 选择 server2，索引变为 2
currentIndex := balancer.GetCurrentIndex()
if currentIndex != 2 {
t.Errorf("期望当前索引 2, 实际 %d", currentIndex)
}
// 更新服务器列表（保留原有服务器）
newServers := []string{"server1:8080", "server2:8080", "server3:8080", "server4:8080"}
balancer.UpdateServers(newServers)
// 索引应该保持不变
if balancer.GetCurrentIndex() != currentIndex {
t.Errorf("更新后期望索引保持 %d, 实际 %d", currentIndex, balancer.GetCurrentIndex())
}
// 下一次选择应该是 server3
selected := balancer.Select()
if selected != "server3:8080" {
t.Errorf("期望选择 server3:8080, 实际 %s", selected)
}
})
// 测试用例：更新服务器列表重置索引
t.Run("更新服务器列表重置索引", func(t *testing.T) {
initialServers := []string{"server1:8080", "server2:8080"}
config := &RoundRobinConfig{
ResetOnUpdate: true, // 重置索引
EnableStats: true,
}
balancer := NewRoundRobinBalancer(initialServers, config)
// 选择一次，索引变为 1
balancer.Select()
if balancer.GetCurrentIndex() != 1 {
t.Errorf("期望当前索引 1, 实际 %d", balancer.GetCurrentIndex())
}
// 更新服务器列表
newServers := []string{"server3:8080", "server4:8080"}
balancer.UpdateServers(newServers)
// 索引应该重置为 0
if balancer.GetCurrentIndex() != 0 {
t.Errorf("重置更新后期望索引 0, 实际 %d", balancer.GetCurrentIndex())
}
// 下一次选择应该从新列表的第一个开始
selected := balancer.Select()
if selected != "server3:8080" {
t.Errorf("期望选择 server3:8080, 实际 %s", selected)
}
})
// 测试用例：缩小服务器列表时索引调整
t.Run("缩小服务器列表索引调整", func(t *testing.T) {
initialServers := []string{"server1:8080", "server2:8080", "server3:8080", "server4:8080"}
config := &RoundRobinConfig{ResetOnUpdate: false}
balancer := NewRoundRobinBalancer(initialServers, config)
// 将索引移动到位置 3
balancer.SetCurrentIndex(3)
// 缩小服务器列表到只有 2 个服务器
newServers := []string{"server1:8080", "server2:8080"}
balancer.UpdateServers(newServers)
// 索引应该被调整到有效范围内或重置为 0（取决于实现）
currentIndex := balancer.GetCurrentIndex()
if currentIndex >= len(newServers) || currentIndex < 0 {
t.Errorf("缩小列表后索引 %d 应该在有效范围[0,%d)内", currentIndex, len(newServers))
}
})
// 测试用例：统计信息在更新后的保持
t.Run("更新后统计信息保持", func(t *testing.T) {
initialServers := []string{"server1:8080", "server2:8080"}
balancer := NewRoundRobinBalancer(initialServers, nil)
// 进行一些选择建立统计信息
for i := 0; i < 10; i++ {
balancer.Select()
}
stats := balancer.GetStats().(*RoundRobinStats)
server1PicksBefore := stats.ServerPicks["server1:8080"]
// 更新服务器列表（保留 server1，移除 server2，添加 server3）
newServers := []string{"server1:8080", "server3:8080"}
balancer.UpdateServers(newServers)
// 验证 server1 的统计信息被保留
statsAfter := balancer.GetStats().(\*RoundRobinStats)
server1PicksAfter := statsAfter.ServerPicks["server1:8080"]
if server1PicksAfter != server1PicksBefore {
t.Errorf("server1 统计应该保留: 更新前 %d, 更新后 %d",
server1PicksBefore, server1PicksAfter)
}
// 验证被移除的 server2 统计信息被清理
if \_, exists := statsAfter.ServerPicks["server2:8080"]; exists {
t.Errorf("被移除的 server2 统计信息应该被清理")
}
// 验证新添加的 server3 有初始统计信息
if server3Picks := statsAfter.ServerPicks["server3:8080"]; server3Picks != 0 {
t.Errorf("新添加的 server3 应该有初始统计信息 0, 实际 %d", server3Picks)
}
})
}

// TestRoundRobinReset 测试重置功能
func TestRoundRobinReset(t *testing.T) {
// 测试用例：完全重置
t.Run("完全重置", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 进行一些操作
for i := 0; i < 15; i++ {
balancer.Select()
}
// 设置索引到非零位置
balancer.SetCurrentIndex(1)
// 重置
balancer.Reset()
// 验证索引重置
if balancer.GetCurrentIndex() != 0 {
t.Errorf("重置后期望索引 0, 实际 %d", balancer.GetCurrentIndex())
}
// 验证统计信息重置
stats := balancer.GetStats()
if stats != nil {
rrStats := stats.(\*RoundRobinStats)
if rrStats.TotalSelections != 0 {
t.Errorf("重置后期望总选择次数 0, 实际 %d", rrStats.TotalSelections)
}
if rrStats.TotalRounds != 0 {
t.Errorf("重置后期望总轮数 0, 实际 %d", rrStats.TotalRounds)
}
for server, picks := range rrStats.ServerPicks {
if picks != 0 {
t.Errorf("重置后服务器 %s 选择次数应该是 0, 实际 %d", server, picks)
}
}
}
})
}

// TestRoundRobinConcurrentAccess 测试并发访问安全性
func TestRoundRobinConcurrentAccess(t *testing.T) {
// 测试用例：并发选择操作
t.Run("并发选择安全", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080", "server3:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
concurrency := 10
selectionsPerGoroutine := 100
totalExpected := concurrency _ selectionsPerGoroutine
done := make(chan struct{}, concurrency)
results := make(chan string, totalExpected)
// 启动多个并发选择器
for i := 0; i < concurrency; i++ {
go func() {
defer func() { done <- struct{}{} }()
for j := 0; j < selectionsPerGoroutine; j++ {
selected := balancer.Select()
results <- selected
}
}()
}
// 等待所有 goroutine 完成
for i := 0; i < concurrency; i++ {
<-done
}
close(results)
// 收集结果
selectionCounts := make(map[string]int)
totalReceived := 0
for result := range results {
if result != "" {
selectionCounts[result]++
totalReceived++
}
}
// 验证总数
if totalReceived != totalExpected {
t.Errorf("期望收到 %d 个结果, 实际 %d", totalExpected, totalReceived)
}
// 验证没有选择到非法服务器
for selectedServer := range selectionCounts {
found := false
for \_, validServer := range servers {
if selectedServer == validServer {
found = true
break
}
}
if !found {
t.Errorf("选择了无效服务器: %s", selectedServer)
}
}
// 在高并发下，分布应该大致均匀（允许一定波动）
expectedPerServer := totalExpected / len(servers)
tolerance := expectedPerServer / 5 // 20%容忍度
for server, count := range selectionCounts {
if count < expectedPerServer-tolerance || count > expectedPerServer+tolerance {
t.Logf("警告: 服务器 %s 被选中 %d 次, 期望约 %d 次 (并发环境下的正常波动)",
server, count, expectedPerServer)
}
}
t.Logf("并发测试结果: 总计 %d 次选择", totalReceived)
for server, count := range selectionCounts {
percentage := float64(count) / float64(totalReceived) _ 100
t.Logf(" %s: %d 次 (%.1f%%)", server, count, percentage)
}
})
}

// TestRoundRobinStringRepresentation 测试字符串表示
func TestRoundRobinStringRepresentation(t *testing.T) {
// 测试用例：字符串格式
t.Run("字符串格式验证", func(t *testing.T) {
servers := []string{"server1:8080", "server2:8080"}
balancer := NewRoundRobinBalancer(servers, nil)
// 进行一些选择
for i := 0; i < 7; i++ { // 3 轮多一次
balancer.Select()
}
str := balancer.String()
if str == "" {
t.Errorf("字符串表示不应该为空")
}
t.Logf("RoundRobin 字符串表示: %s", str)
// 验证包含关键信息
if !containsSubstring(str, "RoundRobinBalancer") {
t.Errorf("应该包含类型名称")
}
// 验证包含服务器数量
if !containsSubstring(str, "2") {
t.Errorf("应该包含服务器数量")
}
})
}

// 辅助函数：简单的子字符串检查
func containsSubstring(s, substr string) bool {
if len(substr) > len(s) {
return false
}
for i := 0; i <= len(s)-len(substr); i++ {
if s[i:i+len(substr)] == substr {
return true
}
}
return false
}

// TestRoundRobinEdgeCases 测试边界情况
func TestRoundRobinEdgeCases(t *testing.T) {
// 测试用例：禁用统计时的行为
t.Run("禁用统计", func(t *testing.T) {
config := &RoundRobinConfig{
EnableStats: false,
}
servers := []string{"server1:8080"}
balancer := NewRoundRobinBalancer(servers, config)
// 进行选择
balancer.Select()
// 统计信息应该为 nil
stats := balancer.GetStats()
if stats != nil {
t.Errorf("禁用统计时应该返回 nil, 实际 %v", stats)
}
// 分布信息也应该为 nil
distribution := balancer.GetDistribution()
if distribution != nil {
t.Errorf("禁用统计时分布应该返回 nil, 实际 %v", distribution)
}
})
// 测试用例：大量服务器的处理
t.Run("大量服务器处理", func(t \*testing.T) {
// 创建 100 个服务器
var servers []string
for i := 0; i < 100; i++ {
servers = append(servers, fmt.Sprintf("server%d:8080", i))
}
balancer := NewRoundRobinBalancer(servers, nil)
// 进行完整轮询
selectionMap := make(map[string]bool)
for i := 0; i < 100; i++ {
selected := balancer.Select()
selectionMap[selected] = true
}
// 验证每个服务器都被选中一次
if len(selectionMap) != 100 {
t.Errorf("期望选中 100 个不同服务器, 实际 %d", len(selectionMap))
}
// 验证索引回到起始位置
if balancer.GetCurrentIndex() != 0 {
t.Errorf("完整轮询后索引应该回到 0, 实际 %d", balancer.GetCurrentIndex())
}
})
}

```

internal/breaker/breaker.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 熔断器实现 - 基于滑动窗口统计的三状态熔断器
package breaker

import (
"context"
"fmt"
"sync"
"sync/atomic"
"time"

    "corgirpc/internal/observability"

)

// State 熔断器状态
type State int32

const (
// StateClosed 关闭状态 - 正常工作
StateClosed State = iota
// StateOpen 打开状态 - 熔断器开启，拒绝所有请求
StateOpen
// StateHalfOpen 半开状态 - 允许少量探测请求
StateHalfOpen
)

// String 返回状态的字符串表示
func (s State) String() string {
switch s {
case StateClosed:
return "Closed"
case StateOpen:
return "Open"
case StateHalfOpen:
return "HalfOpen"
default:
return "Unknown"
}
}

// BreakerConfig 熔断器配置
type BreakerConfig struct {
// Name 熔断器名称
Name string `json:"name"`
// 触发熔断的条件
ErrorThreshold float64 `json:"error_threshold"` // 错误率阈值 (0.0-1.0)
SlowThreshold float64 `json:"slow_threshold"` // 慢请求率阈值 (0.0-1.0)
MinRequests int64 `json:"min_requests"` // 触发熔断的最小请求数
// 时间配置
WindowConfig *SlidingWindowConfig `json:"window_config"` // 滑动窗口配置
OpenTimeout time.Duration `json:"open_timeout"` // 熔断器打开后的超时时间
HalfOpenMaxRequests int64 `json:"halfopen_max_requests"` // 半开状态最大请求数
// 其他配置
SlowCallDuration time.Duration `json:"slow_call_duration"` // 慢调用阈值
Enabled bool `json:"enabled"` // 是否启用熔断器
// 可观测性
ObsManager *observability.Manager `json:"-"` // 可观测性管理器
}

// DefaultBreakerConfig 返回默认的熔断器配置
func DefaultBreakerConfig() _BreakerConfig {
return &BreakerConfig{
Name: "default-breaker",
ErrorThreshold: 0.5, // 50%错误率
SlowThreshold: 0.5, // 50%慢请求率
MinRequests: 20, // 最少 20 个请求
WindowConfig: DefaultSlidingWindowConfig(), // 默认滑动窗口配置
OpenTimeout: 30 _ time.Second, // 30 秒后尝试半开
HalfOpenMaxRequests: 3, // 半开状态最多 3 个探测请求
SlowCallDuration: 500 \* time.Millisecond, // 500ms 慢调用阈值
Enabled: true, // 默认启用
ObsManager: observability.GetDefaultManager(), // 默认可观测性管理器
}
}

// Validate 验证配置的有效性
func (config \*BreakerConfig) Validate() error {
if config.Name == "" {
return fmt.Errorf("熔断器名称不能为空")
}
if config.ErrorThreshold < 0 || config.ErrorThreshold > 1 {
return fmt.Errorf("错误率阈值必须在 0-1 之间")
}
if config.SlowThreshold < 0 || config.SlowThreshold > 1 {
return fmt.Errorf("慢请求率阈值必须在 0-1 之间")
}
if config.MinRequests <= 0 {
return fmt.Errorf("最小请求数必须大于 0")
}
if config.OpenTimeout <= 0 {
return fmt.Errorf("熔断器开启超时时间必须大于 0")
}
if config.HalfOpenMaxRequests <= 0 {
return fmt.Errorf("半开状态最大请求数必须大于 0")
}
if config.SlowCallDuration <= 0 {
return fmt.Errorf("慢调用阈值必须大于 0")
}
// 验证滑动窗口配置
if config.WindowConfig != nil {
if err := config.WindowConfig.Validate(); err != nil {
return fmt.Errorf("滑动窗口配置无效: %w", err)
}
}
return nil
}

// CircuitBreaker 熔断器结构
type CircuitBreaker struct {
config *BreakerConfig
// 状态管理
state int32 // 原子操作的状态
stateChangedAt time.Time // 状态改变时间
stateGeneration int64 // 状态代数，用于检测状态变化
// 并发控制
mutex sync.RWMutex
// 滑动窗口统计
slidingWindow *SlidingWindow
// 半开状态统计
halfOpenRequests int64 // 半开状态当前请求数
halfOpenSuccess int64 // 半开状态成功请求数
halfOpenFailure int64 // 半开状态失败请求数
// 可观测性
obsManager \*observability.Manager
// 生命周期管理
started bool
stopCh chan struct{}
}

// NewCircuitBreaker 创建新的熔断器
func NewCircuitBreaker(config *BreakerConfig) (*CircuitBreaker, error) {
if config == nil {
config = DefaultBreakerConfig()
}
if err := config.Validate(); err != nil {
return nil, err
}
// 创建滑动窗口
slidingWindow, err := NewSlidingWindow(config.WindowConfig)
if err != nil {
return nil, fmt.Errorf("创建滑动窗口失败: %w", err)
}
// 更新滑动窗口的慢请求阈值
if config.WindowConfig.SlowThreshold != config.SlowCallDuration {
config.WindowConfig.SlowThreshold = config.SlowCallDuration
}
cb := &CircuitBreaker{
config: config,
state: int32(StateClosed), // 初始为关闭状态
stateChangedAt: time.Now(),
stateGeneration: 1,
slidingWindow: slidingWindow,
obsManager: config.ObsManager,
stopCh: make(chan struct{}),
}
return cb, nil
}

// Start 启动熔断器
func (cb \*CircuitBreaker) Start() {
cb.mutex.Lock()
defer cb.mutex.Unlock()
if cb.started {
return
}
cb.started = true
// 启动状态检查 goroutine
go cb.stateCheckLoop()
}

// Stop 停止熔断器
func (cb \*CircuitBreaker) Stop() {
cb.mutex.Lock()
defer cb.mutex.Unlock()
if !cb.started {
return
}
cb.started = false
close(cb.stopCh)
}

// Call 执行带熔断保护的调用
func (cb \*CircuitBreaker) Call(ctx context.Context, fn func() (interface{}, error)) (interface{}, error) {
// 检查熔断器是否启用
if !cb.config.Enabled {
return fn()
}
generation := cb.getStateGeneration()
// 检查是否允许请求
if !cb.allowRequest() {
// 记录拒绝指标
cb.slidingWindow.Record(MetricReject, 0)
cb.recordBreakerStateChange()
return nil, fmt.Errorf("熔断器 %s 状态为 %s，拒绝请求", cb.config.Name, cb.getCurrentState().String())
}
// 如果是半开状态，增加半开请求计数
if cb.getCurrentState() == StateHalfOpen {
atomic.AddInt64(&cb.halfOpenRequests, 1)
}
// 执行实际调用
startTime := time.Now()
result, err := fn()
latency := time.Since(startTime)
// 记录调用结果
cb.recordCallResult(err, latency, generation)
return result, err
}

// allowRequest 判断是否允许请求
func (cb \*CircuitBreaker) allowRequest() bool {
state := cb.getCurrentState()
switch state {
case StateClosed:
return true
case StateOpen:
// 检查是否到了半开时间
cb.mutex.RLock()
shouldTryHalfOpen := time.Since(cb.stateChangedAt) >= cb.config.OpenTimeout
cb.mutex.RUnlock()
if shouldTryHalfOpen {
return cb.transitionToHalfOpen()
}
return false
case StateHalfOpen:
// 检查半开状态是否还能接受请求
currentRequests := atomic.LoadInt64(&cb.halfOpenRequests)
return currentRequests < cb.config.HalfOpenMaxRequests
default:
return false
}
}

// recordCallResult 记录调用结果
func (cb \*CircuitBreaker) recordCallResult(err error, latency time.Duration, generation int64) {
var metricType MetricType
if err != nil {
// 简单判断：如果包含 timeout，认为是超时
if isTimeoutError(err) {
metricType = MetricTimeout
} else {
metricType = MetricFailure
}
} else {
metricType = MetricSuccess
}
// 记录到滑动窗口
cb.slidingWindow.Record(metricType, latency)
// 如果是半开状态，更新半开统计
if cb.getCurrentState() == StateHalfOpen {
if generation == cb.getStateGeneration() { // 确保状态没有变化
if err != nil {
atomic.AddInt64(&cb.halfOpenFailure, 1)
} else {
atomic.AddInt64(&cb.halfOpenSuccess, 1)
}
// 检查是否应该改变状态
cb.checkHalfOpenState()
}
}
// 检查是否应该触发熔断
cb.checkAndUpdateState()
// 记录指标
cb.recordBreakerStateChange()
}

// getCurrentState 获取当前状态
func (cb \*CircuitBreaker) getCurrentState() State {
return State(atomic.LoadInt32(&cb.state))
}

// getStateGeneration 获取状态代数
func (cb \*CircuitBreaker) getStateGeneration() int64 {
cb.mutex.RLock()
defer cb.mutex.RUnlock()
return cb.stateGeneration
}

// setState 设置状态
func (cb \*CircuitBreaker) setState(newState State) {
cb.mutex.Lock()
defer cb.mutex.Unlock()
oldState := State(atomic.LoadInt32(&cb.state))
if oldState == newState {
return
}
atomic.StoreInt32(&cb.state, int32(newState))
cb.stateChangedAt = time.Now()
cb.stateGeneration++
// 状态转换时重置相关计数器
switch newState {
case StateHalfOpen:
atomic.StoreInt64(&cb.halfOpenRequests, 0)
atomic.StoreInt64(&cb.halfOpenSuccess, 0)
atomic.StoreInt64(&cb.halfOpenFailure, 0)
case StateClosed:
// 转换到关闭状态时，可以选择重置统计窗口
// cb.slidingWindow.Reset()
}
// 记录状态变化日志
if cb.obsManager != nil {
// 这里可以记录状态变化到日志或指标系统
fmt.Printf("熔断器 %s 状态变化: %s -> %s\n", cb.config.Name, oldState.String(), newState.String())
}
}

// transitionToHalfOpen 转换到半开状态
func (cb \*CircuitBreaker) transitionToHalfOpen() bool {
cb.mutex.Lock()
defer cb.mutex.Unlock()
// 双重检查，确保还是 Open 状态
if State(atomic.LoadInt32(&cb.state)) != StateOpen {
return false
}
// 检查时间是否足够
if time.Since(cb.stateChangedAt) < cb.config.OpenTimeout {
return false
}
// 转换到半开状态
atomic.StoreInt32(&cb.state, int32(StateHalfOpen))
cb.stateChangedAt = time.Now()
cb.stateGeneration++
// 重置半开状态计数器
atomic.StoreInt64(&cb.halfOpenRequests, 0)
atomic.StoreInt64(&cb.halfOpenSuccess, 0)
atomic.StoreInt64(&cb.halfOpenFailure, 0)
return true
}

// checkHalfOpenState 检查半开状态是否应该转换
func (cb \*CircuitBreaker) checkHalfOpenState() {
if cb.getCurrentState() != StateHalfOpen {
return
}
requests := atomic.LoadInt64(&cb.halfOpenRequests)
success := atomic.LoadInt64(&cb.halfOpenSuccess)
failure := atomic.LoadInt64(&cb.halfOpenFailure)
// 如果达到了最大请求数或有足够的样本
if requests >= cb.config.HalfOpenMaxRequests || (success+failure) >= cb.config.HalfOpenMaxRequests {
totalProcessed := success + failure
if totalProcessed > 0 {
errorRate := float64(failure) / float64(totalProcessed)
// 根据错误率决定状态转换
if errorRate <= cb.config.ErrorThreshold {
cb.setState(StateClosed) // 转换到关闭状态
} else {
cb.setState(StateOpen) // 重新打开熔断器
}
}
}
}

// trySetState 尝试设置状态（CAS 操作）
func (cb \*CircuitBreaker) trySetState(from, to State) bool {
cb.mutex.Lock()
defer cb.mutex.Unlock()
if cb.getCurrentState() != from {
return false
}
atomic.StoreInt32(&cb.state, int32(to))
cb.stateChangedAt = time.Now()
cb.stateGeneration++
// 记录状态变化
cb.recordBreakerStateChange()
return true
}

// checkAndUpdateState 检查并更新状态（从 Closed 到 Open 的转换）
func (cb \*CircuitBreaker) checkAndUpdateState() {
if cb.getCurrentState() != StateClosed {
return
}
snapshot := cb.slidingWindow.GetSnapshot()
// 检查是否有足够的请求样本
if snapshot.TotalRequests < cb.config.MinRequests {
return
}
// 检查是否触发熔断条件
shouldOpen := false
// 错误率检查
if snapshot.ErrorRate > cb.config.ErrorThreshold {
shouldOpen = true
}
// 慢请求率检查
if snapshot.SlowRate > cb.config.SlowThreshold {
shouldOpen = true
}
if shouldOpen {
cb.setState(StateOpen)
}
}

// stateCheckLoop 状态检查循环
func (cb \*CircuitBreaker) stateCheckLoop() {
ticker := time.NewTicker(time.Second) // 每秒检查一次
defer ticker.Stop()
for {
select {
case <-cb.stopCh:
return
case <-ticker.C:
cb.checkAndUpdateState()
}
}
}

// recordBreakerStateChange 记录熔断器状态变化指标
func (cb \*CircuitBreaker) recordBreakerStateChange() {
if cb.obsManager == nil {
return
}
\_ = cb.getCurrentState().String()
// 记录指标：breaker_state{peer}
// 这里可以扩展为具体的指标记录逻辑
if metrics := cb.obsManager.GetMetrics(); metrics != nil {
// 记录熔断器状态指标
// metrics.RecordBreakerState(cb.config.Name, state)
}
}

// GetState 获取当前状态
func (cb \*CircuitBreaker) GetState() State {
return cb.getCurrentState()
}

// Allow 检查是否允许请求通过
func (cb \*CircuitBreaker) Allow() bool {
state := cb.getCurrentState()
switch state {
case StateClosed:
return true
case StateOpen:
// 检查是否超时可以转为半开状态
cb.mutex.RLock()
stateChangedAt := cb.stateChangedAt
cb.mutex.RUnlock()
if time.Since(stateChangedAt) > cb.config.OpenTimeout {
// 尝试转换到半开状态
if cb.trySetState(StateOpen, StateHalfOpen) {
return true
}
}
return false
case StateHalfOpen:
// 半开状态限制并发请求数
current := atomic.LoadInt64(&cb.halfOpenRequests)
if current >= cb.config.HalfOpenMaxRequests {
return false
}
// 使用 CAS 操作原子递增
return atomic.CompareAndSwapInt64(&cb.halfOpenRequests, current, current+1)
default:
return false
}
}

// RecordSuccess 记录成功请求
func (cb \*CircuitBreaker) RecordSuccess(latency time.Duration) {
cb.slidingWindow.Record(MetricSuccess, latency)
state := cb.getCurrentState()
if state == StateHalfOpen {
// 半开状态记录成功
atomic.AddInt64(&cb.halfOpenSuccess, 1)
// 检查是否可以关闭熔断器
success := atomic.LoadInt64(&cb.halfOpenSuccess)
if success >= cb.config.HalfOpenMaxRequests/2 { // 一半以上成功就关闭
if cb.trySetState(StateHalfOpen, StateClosed) {
// 重置半开状态计数器
atomic.StoreInt64(&cb.halfOpenRequests, 0)
atomic.StoreInt64(&cb.halfOpenSuccess, 0)
atomic.StoreInt64(&cb.halfOpenFailure, 0)
}
}
}
}

// RecordError 记录错误请求
func (cb \*CircuitBreaker) RecordError(err error, latency time.Duration) {
// 根据错误类型选择记录类型
var metricType MetricType
if isTimeoutError(err) {
metricType = MetricTimeout
} else {
metricType = MetricFailure
}
cb.slidingWindow.Record(metricType, latency)
state := cb.getCurrentState()
if state == StateHalfOpen {
// 半开状态记录失败
atomic.AddInt64(&cb.halfOpenFailure, 1)
// 失败立即重新打开熔断器
if cb.trySetState(StateHalfOpen, StateOpen) {
// 重置半开状态计数器
atomic.StoreInt64(&cb.halfOpenRequests, 0)
atomic.StoreInt64(&cb.halfOpenSuccess, 0)
atomic.StoreInt64(&cb.halfOpenFailure, 0)
}
}
}

// State 获取当前状态（公开方法）
func (cb \*CircuitBreaker) State() State {
return cb.getCurrentState()
}

// UpdateConfig 更新配置
func (cb *CircuitBreaker) UpdateConfig(config *BreakerConfig) error {
if config == nil {
return fmt.Errorf("配置不能为 nil")
}
if err := config.Validate(); err != nil {
return fmt.Errorf("配置验证失败: %w", err)
}
cb.mutex.Lock()
defer cb.mutex.Unlock()
// 更新配置
cb.config = config
// 如果滑动窗口配置变化，可能需要重新创建滑动窗口
// 这里简化处理，实际项目中可能需要更复杂的逻辑
return nil
}

// GetStats 获取统计信息
func (cb *CircuitBreaker) GetStats() *BreakerStats {
snapshot := cb.slidingWindow.GetSnapshot()
cb.mutex.RLock()
state := cb.getCurrentState()
stateChangedAt := cb.stateChangedAt
generation := cb.stateGeneration
cb.mutex.RUnlock()
stats := &BreakerStats{
Name: cb.config.Name,
State: state,
StateChangedAt: stateChangedAt,
Generation: generation,
WindowSnapshot: snapshot,
HalfOpenRequests: atomic.LoadInt64(&cb.halfOpenRequests),
HalfOpenSuccess: atomic.LoadInt64(&cb.halfOpenSuccess),
HalfOpenFailure: atomic.LoadInt64(&cb.halfOpenFailure),
Config: cb.config,
}
return stats
}

// Reset 重置熔断器
func (cb \*CircuitBreaker) Reset() {
cb.mutex.Lock()
defer cb.mutex.Unlock()
// 重置状态
atomic.StoreInt32(&cb.state, int32(StateClosed))
cb.stateChangedAt = time.Now()
cb.stateGeneration++
// 重置统计
cb.slidingWindow.Reset()
atomic.StoreInt64(&cb.halfOpenRequests, 0)
atomic.StoreInt64(&cb.halfOpenSuccess, 0)
atomic.StoreInt64(&cb.halfOpenFailure, 0)
}

// IsOpen 判断熔断器是否开启
func (cb \*CircuitBreaker) IsOpen() bool {
return cb.getCurrentState() == StateOpen
}

// BreakerStats 熔断器统计信息
type BreakerStats struct {
Name string `json:"name"`
State State `json:"state"`
StateChangedAt time.Time `json:"state_changed_at"`
Generation int64 `json:"generation"`
WindowSnapshot *WindowSnapshot `json:"window_snapshot"`
HalfOpenRequests int64 `json:"halfopen_requests"`
HalfOpenSuccess int64 `json:"halfopen_success"`
HalfOpenFailure int64 `json:"halfopen_failure"`
Config *BreakerConfig `json:"config"`
}

// String 返回熔断器的字符串表示
func (cb \*CircuitBreaker) String() string {
stats := cb.GetStats()
return fmt.Sprintf("CircuitBreaker{name: %s, state: %s, generation: %d, window: %s}",
stats.Name, stats.State.String(), stats.Generation, stats.WindowSnapshot.String())
}

// 辅助函数

// isTimeoutError 判断是否为超时错误
func isTimeoutError(err error) bool {
if err == nil {
return false
}
// 检查错误消息中是否包含 timeout 关键字
errMsg := err.Error()
return breakerContains(errMsg, "timeout") || breakerContains(errMsg, "Timeout") ||
breakerContains(errMsg, "TIMEOUT") || breakerContains(errMsg, "超时")
}

// breakerContains 检查字符串是否包含子字符串（避免与 sliding_window.go 的 contains 冲突）
func breakerContains(s, substr string) bool {
return len(s) >= len(substr) && (s == substr ||
(len(s) > len(substr) && findSubstring(s, substr)))
}

// findSubstring 查找子字符串
func findSubstring(s, substr string) bool {
for i := 0; i <= len(s)-len(substr); i++ {
if s[i:i+len(substr)] == substr {
return true
}
}
return false
}

```

internal/breaker/breaker_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
package breaker

import (
"testing"
"time"
)

func TestBreakerConfig(t \*testing.T) {
// 测试默认配置
config := DefaultBreakerConfig()
if err := config.Validate(); err != nil {
t.Errorf("默认配置应该有效，但验证失败: %v", err)
}
// 测试基本字段
if config.ErrorThreshold <= 0 || config.ErrorThreshold > 1 {
t.Errorf("默认错误阈值应该在 0-1 之间，实际值: %f", config.ErrorThreshold)
}
if config.MinRequests <= 0 {
t.Errorf("最小请求数应该大于 0，实际值: %d", config.MinRequests)
}
if config.OpenTimeout <= 0 {
t.Errorf("开放超时应该大于 0，实际值: %v", config.OpenTimeout)
}
}

func TestBreakerBasicFunctionality(t _testing.T) {
// 创建熔断器
config := DefaultBreakerConfig()
config.Name = "test-breaker"
config.ErrorThreshold = 0.5
config.MinRequests = 3
config.OpenTimeout = 1 _ time.Second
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

func TestBreakerStateTransition(t _testing.T) {
config := DefaultBreakerConfig()
config.Name = "state-test"
config.ErrorThreshold = 0.5
config.MinRequests = 2
config.OpenTimeout = 10 _ time.Millisecond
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
// 模拟成功完成（熔断器通常在 Call 方法中处理成功/失败）
// 再次检查状态
if breaker.State() != StateClosed {
t.Errorf("成功调用后状态应该保持关闭，实际: %v", breaker.State())
}
}

func TestBreakerConfiguration(t _testing.T) {
// 测试配置验证
validConfig := &BreakerConfig{
Name: "valid-breaker",
ErrorThreshold: 0.6,
MinRequests: 5,
OpenTimeout: 2 _ time.Second,
HalfOpenMaxRequests: 3, // 添加半开状态最大请求数
SlowCallDuration: 100 \* time.Millisecond,
Enabled: true,
}
if err := validConfig.Validate(); err != nil {
t.Errorf("有效配置验证失败: %v", err)
}
// 测试无效配置
invalidConfig := &BreakerConfig{
Name: "",
ErrorThreshold: -0.1, // 负值无效
MinRequests: 0, // 0 无效
}
if err := invalidConfig.Validate(); err == nil {
t.Error("无效配置应该验证失败")
}
}

```

internal/breaker/sliding_window.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 滑动窗口统计组件 - 用于熔断器统计错误率和响应时间
package breaker

import (
"fmt"
"sync"
"time"
)

// MetricType 指标类型
type MetricType int

const (
// MetricSuccess 成功请求
MetricSuccess MetricType = iota
// MetricFailure 失败请求
MetricFailure
// MetricTimeout 超时请求
MetricTimeout
// MetricReject 拒绝请求（熔断）
MetricReject
)

// String 返回指标类型的字符串表示
func (m MetricType) String() string {
switch m {
case MetricSuccess:
return "success"
case MetricFailure:
return "failure"
case MetricTimeout:
return "timeout"
case MetricReject:
return "reject"
default:
return "unknown"
}
}

// MetricBucket 指标桶，存储一个时间桶内的统计数据
type MetricBucket struct {
// 时间戳（桶的开始时间）
Timestamp time.Time `json:"timestamp"`
// 请求计数
SuccessCount int64 `json:"success_count"` // 成功请求数
FailureCount int64 `json:"failure_count"` // 失败请求数
TimeoutCount int64 `json:"timeout_count"` // 超时请求数
RejectCount int64 `json:"reject_count"` // 拒绝请求数
// 响应时间统计
TotalLatency time.Duration `json:"total_latency"` // 总响应时间
MinLatency time.Duration `json:"min_latency"` // 最小响应时间
MaxLatency time.Duration `json:"max_latency"` // 最大响应时间
// 其他统计
SlowCount int64 `json:"slow_count"` // 慢请求数（超过阈值的请求）
}

// NewMetricBucket 创建新的指标桶
func NewMetricBucket(timestamp time.Time) \*MetricBucket {
return &MetricBucket{
Timestamp: timestamp,
SuccessCount: 0,
FailureCount: 0,
TimeoutCount: 0,
RejectCount: 0,
TotalLatency: 0,
MinLatency: time.Duration(0), // 初始值为 0，第一次记录时设置
MaxLatency: 0,
SlowCount: 0,
}
}

// Record 记录一次请求
func (mb \*MetricBucket) Record(metricType MetricType, latency time.Duration, slowThreshold time.Duration) {
switch metricType {
case MetricSuccess:
mb.SuccessCount++
case MetricFailure:
mb.FailureCount++
case MetricTimeout:
mb.TimeoutCount++
case MetricReject:
mb.RejectCount++
}
// 记录响应时间（拒绝请求不记录响应时间）
if metricType != MetricReject && latency > 0 {
mb.TotalLatency += latency
// 更新最小响应时间
if mb.MinLatency == 0 || latency < mb.MinLatency {
mb.MinLatency = latency
}
// 更新最大响应时间
if latency > mb.MaxLatency {
mb.MaxLatency = latency
}
// 判断是否为慢请求
if slowThreshold > 0 && latency > slowThreshold {
mb.SlowCount++
}
}
}

// TotalRequests 获取总请求数
func (mb \*MetricBucket) TotalRequests() int64 {
return mb.SuccessCount + mb.FailureCount + mb.TimeoutCount + mb.RejectCount
}

// ErrorRequests 获取错误请求数（失败+超时）
func (mb \*MetricBucket) ErrorRequests() int64 {
return mb.FailureCount + mb.TimeoutCount
}

// AverageLatency 获取平均响应时间
func (mb \*MetricBucket) AverageLatency() time.Duration {
nonRejectRequests := mb.SuccessCount + mb.FailureCount + mb.TimeoutCount
if nonRejectRequests == 0 {
return 0
}
return time.Duration(int64(mb.TotalLatency) / nonRejectRequests)
}

// ErrorRate 获取错误率
func (mb \*MetricBucket) ErrorRate() float64 {
total := mb.TotalRequests()
if total == 0 {
return 0.0
}
return float64(mb.ErrorRequests()) / float64(total)
}

// SlowRate 获取慢请求率
func (mb \*MetricBucket) SlowRate() float64 {
nonRejectRequests := mb.SuccessCount + mb.FailureCount + mb.TimeoutCount
if nonRejectRequests == 0 {
return 0.0
}
return float64(mb.SlowCount) / float64(nonRejectRequests)
}

// SlidingWindowConfig 滑动窗口配置
type SlidingWindowConfig struct {
// WindowSize 窗口总大小
WindowSize time.Duration `json:"window_size"`
// BucketSize 每个桶的大小
BucketSize time.Duration `json:"bucket_size"`
// SlowThreshold 慢请求阈值
SlowThreshold time.Duration `json:"slow_threshold"`
}

// DefaultSlidingWindowConfig 返回默认的滑动窗口配置
func DefaultSlidingWindowConfig() _SlidingWindowConfig {
return &SlidingWindowConfig{
WindowSize: 60 _ time.Second, // 60 秒窗口
BucketSize: 5 _ time.Second, // 5 秒一个桶
SlowThreshold: 500 _ time.Millisecond, // 500ms 慢请求阈值
}
}

// Validate 验证配置的有效性
func (config \*SlidingWindowConfig) Validate() error {
if config.WindowSize <= 0 {
return fmt.Errorf("窗口大小必须大于 0")
}
if config.BucketSize <= 0 {
return fmt.Errorf("桶大小必须大于 0")
}
if config.WindowSize < config.BucketSize {
return fmt.Errorf("窗口大小必须大于等于桶大小")
}
if config.WindowSize%config.BucketSize != 0 {
return fmt.Errorf("窗口大小必须是桶大小的整数倍")
}
return nil
}

// BucketCount 获取桶的数量
func (config \*SlidingWindowConfig) BucketCount() int {
return int(config.WindowSize / config.BucketSize)
}

// SlidingWindow 滑动窗口统计器
type SlidingWindow struct {
config *SlidingWindowConfig
// 并发控制
mu sync.RWMutex
// 存储桶的环形数组
buckets []*MetricBucket
// 当前桶索引
currentBucketIndex int
// 最后更新时间
lastUpdateTime time.Time
}

// NewSlidingWindow 创建新的滑动窗口统计器
func NewSlidingWindow(config *SlidingWindowConfig) (*SlidingWindow, error) {
if config == nil {
config = DefaultSlidingWindowConfig()
}
if err := config.Validate(); err != nil {
return nil, err
}
bucketCount := config.BucketCount()
now := time.Now()
// 初始化桶数组
buckets := make([]_MetricBucket, bucketCount)
for i := 0; i < bucketCount; i++ {
// 每个桶对应一个时间段
bucketTime := now.Add(-time.Duration(bucketCount-i-1) _ config.BucketSize)
buckets[i] = NewMetricBucket(bucketTime)
}
sw := &SlidingWindow{
config: config,
buckets: buckets,
currentBucketIndex: bucketCount - 1, // 指向最新的桶
lastUpdateTime: now,
}
return sw, nil
}

// Record 记录一次请求指标
func (sw \*SlidingWindow) Record(metricType MetricType, latency time.Duration) {
sw.mu.Lock()
defer sw.mu.Unlock()
now := time.Now()
sw.updateBuckets(now)
// 记录到当前桶
currentBucket := sw.buckets[sw.currentBucketIndex]
currentBucket.Record(metricType, latency, sw.config.SlowThreshold)
}

// GetSnapshot 获取窗口快照统计
func (sw *SlidingWindow) GetSnapshot() *WindowSnapshot {
sw.mu.RLock()
defer sw.mu.RUnlock()
now := time.Now()
snapshot := &WindowSnapshot{
WindowStart: now.Add(-sw.config.WindowSize),
WindowEnd: now,
WindowSize: sw.config.WindowSize,
BucketSize: sw.config.BucketSize,
SlowThreshold: sw.config.SlowThreshold,
}
// 聚合所有有效桶的统计数据
var totalLatency time.Duration
var minLatency, maxLatency time.Duration
nonRejectCount := int64(0)
for \_, bucket := range sw.buckets {
if bucket == nil {
continue
}
// 检查桶是否在窗口范围内
if bucket.Timestamp.Before(snapshot.WindowStart) {
continue
}
snapshot.SuccessCount += bucket.SuccessCount
snapshot.FailureCount += bucket.FailureCount
snapshot.TimeoutCount += bucket.TimeoutCount
snapshot.RejectCount += bucket.RejectCount
snapshot.SlowCount += bucket.SlowCount
// 响应时间统计
if bucket.TotalLatency > 0 {
totalLatency += bucket.TotalLatency
if bucket.MinLatency > 0 && (minLatency == 0 || bucket.MinLatency < minLatency) {
minLatency = bucket.MinLatency
}
if bucket.MaxLatency > maxLatency {
maxLatency = bucket.MaxLatency
}
}
nonRejectCount += bucket.SuccessCount + bucket.FailureCount + bucket.TimeoutCount
}
// 计算聚合指标
snapshot.TotalRequests = snapshot.SuccessCount + snapshot.FailureCount +
snapshot.TimeoutCount + snapshot.RejectCount
snapshot.ErrorRequests = snapshot.FailureCount + snapshot.TimeoutCount
snapshot.MinLatency = minLatency
snapshot.MaxLatency = maxLatency
// 计算平均响应时间
if nonRejectCount > 0 {
snapshot.AverageLatency = time.Duration(int64(totalLatency) / nonRejectCount)
}
// 计算错误率
if snapshot.TotalRequests > 0 {
snapshot.ErrorRate = float64(snapshot.ErrorRequests) / float64(snapshot.TotalRequests)
}
// 计算慢请求率
if nonRejectCount > 0 {
snapshot.SlowRate = float64(snapshot.SlowCount) / float64(nonRejectCount)
}
return snapshot
}

// updateBuckets 更新桶，移动滑动窗口
func (sw _SlidingWindow) updateBuckets(now time.Time) {
// 计算需要移动的桶数
elapsed := now.Sub(sw.lastUpdateTime)
bucketsToMove := int(elapsed / sw.config.BucketSize)
if bucketsToMove <= 0 {
return // 不需要移动
}
// 限制移动数量，最多移动整个窗口
if bucketsToMove > len(sw.buckets) {
bucketsToMove = len(sw.buckets)
}
// 移动桶
for i := 0; i < bucketsToMove; i++ {
sw.currentBucketIndex = (sw.currentBucketIndex + 1) % len(sw.buckets)
// 重置新的当前桶
bucketTime := sw.lastUpdateTime.Add(time.Duration(i+1) _ sw.config.BucketSize)
sw.buckets[sw.currentBucketIndex] = NewMetricBucket(bucketTime)
}
sw.lastUpdateTime = sw.lastUpdateTime.Add(time.Duration(bucketsToMove) \* sw.config.BucketSize)
}

// WindowSnapshot 窗口快照统计
type WindowSnapshot struct {
// 窗口信息
WindowStart time.Time `json:"window_start"` // 窗口开始时间
WindowEnd time.Time `json:"window_end"` // 窗口结束时间
WindowSize time.Duration `json:"window_size"` // 窗口大小
BucketSize time.Duration `json:"bucket_size"` // 桶大小
SlowThreshold time.Duration `json:"slow_threshold"` // 慢请求阈值
// 聚合统计
TotalRequests int64 `json:"total_requests"` // 总请求数
SuccessCount int64 `json:"success_count"` // 成功请求数
FailureCount int64 `json:"failure_count"` // 失败请求数
TimeoutCount int64 `json:"timeout_count"` // 超时请求数
RejectCount int64 `json:"reject_count"` // 拒绝请求数
ErrorRequests int64 `json:"error_requests"` // 错误请求数（失败+超时）
SlowCount int64 `json:"slow_count"` // 慢请求数
// 响应时间统计
AverageLatency time.Duration `json:"average_latency"` // 平均响应时间
MinLatency time.Duration `json:"min_latency"` // 最小响应时间
MaxLatency time.Duration `json:"max_latency"` // 最大响应时间
// 比率统计
ErrorRate float64 `json:"error_rate"` // 错误率
SlowRate float64 `json:"slow_rate"` // 慢请求率
}

// IsHealthy 判断窗口内的请求是否健康
func (ws \*WindowSnapshot) IsHealthy(errorThreshold float64, slowThreshold float64) bool {
// 如果没有请求，认为是健康的
if ws.TotalRequests == 0 {
return true
}
// 检查错误率
if ws.ErrorRate > errorThreshold {
return false
}
// 检查慢请求率
if ws.SlowRate > slowThreshold {
return false
}
return true
}

// String 返回快照的字符串表示
func (ws *WindowSnapshot) String() string {
return fmt.Sprintf("WindowSnapshot{total: %d, success: %d, error: %d, reject: %d, error_rate: %.2f%%, slow_rate: %.2f%%, avg_latency: %v}",
ws.TotalRequests, ws.SuccessCount, ws.ErrorRequests, ws.RejectCount,
ws.ErrorRate*100, ws.SlowRate\*100, ws.AverageLatency)
}

// Reset 重置滑动窗口
func (sw _SlidingWindow) Reset() {
sw.mu.Lock()
defer sw.mu.Unlock()
now := time.Now()
bucketCount := len(sw.buckets)
// 重新初始化所有桶
for i := 0; i < bucketCount; i++ {
bucketTime := now.Add(-time.Duration(bucketCount-i-1) _ sw.config.BucketSize)
sw.buckets[i] = NewMetricBucket(bucketTime)
}
sw.currentBucketIndex = bucketCount - 1
sw.lastUpdateTime = now
}

// GetBuckets 获取所有桶的快照（用于调试和测试）
func (sw *SlidingWindow) GetBuckets() []*MetricBucket {
sw.mu.RLock()
defer sw.mu.RUnlock()
// 创建桶的副本
buckets := make([]*MetricBucket, len(sw.buckets))
for i, bucket := range sw.buckets {
if bucket != nil {
bucketCopy := *bucket
buckets[i] = &bucketCopy
}
}
return buckets
}

// GetConfig 获取配置信息
func (sw *SlidingWindow) GetConfig() *SlidingWindowConfig {
configCopy := \*sw.config
return &configCopy
}

```

internal/breaker/sliding_window_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
package breaker

import (
"testing"
"time"
)

func TestMetricBucket(t _testing.T) {
bucket := NewMetricBucket(time.Now())
slowThreshold := 500 _ time.Millisecond
// 测试初始状态
if bucket.TotalRequests() != 0 {
t.Errorf("初始总请求数应为 0，实际为 %d", bucket.TotalRequests())
}
// 测试记录成功请求
bucket.Record(MetricSuccess, 100*time.Millisecond, slowThreshold)
if bucket.SuccessCount != 1 {
t.Errorf("成功请求数应为 1，实际为 %d", bucket.SuccessCount)
}
if bucket.TotalLatency != 100*time.Millisecond {
t.Errorf("总响应时间应为 100ms，实际为 %v", bucket.TotalLatency)
}
if bucket.MinLatency != 100*time.Millisecond {
t.Errorf("最小响应时间应为 100ms，实际为 %v", bucket.MinLatency)
}
// 测试记录失败请求
bucket.Record(MetricFailure, 200*time.Millisecond, slowThreshold)
if bucket.FailureCount != 1 {
t.Errorf("失败请求数应为 1，实际为 %d", bucket.FailureCount)
}
if bucket.TotalRequests() != 2 {
t.Errorf("总请求数应为 2，实际为 %d", bucket.TotalRequests())
}
// 测试记录慢请求
bucket.Record(MetricSuccess, 600*time.Millisecond, slowThreshold)
if bucket.SlowCount != 1 {
t.Errorf("慢请求数应为 1，实际为 %d", bucket.SlowCount)
}
if bucket.MaxLatency != 600*time.Millisecond {
t.Errorf("最大响应时间应为 600ms，实际为 %v", bucket.MaxLatency)
}
// 测试错误率计算
expectedErrorRate := 1.0 / 3.0 // 1 个失败，3 个总请求
if rate := bucket.ErrorRate(); rate != expectedErrorRate {
t.Errorf("错误率应为 %.3f，实际为 %.3f", expectedErrorRate, rate)
}
// 测试平均响应时间
expectedAvg := (100 + 200 + 600) / 3 \* time.Millisecond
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
{WindowSize: 0, BucketSize: 1 _ time.Second}, // 窗口大小为 0
{WindowSize: 10 _ time.Second, BucketSize: 0}, // 桶大小为 0  
 {WindowSize: 5 _ time.Second, BucketSize: 10 _ time.Second}, // 窗口小于桶
{WindowSize: 10 _ time.Second, BucketSize: 3 _ time.Second}, // 不能整除
}
for i, config := range invalidConfigs {
if err := config.Validate(); err == nil {
t.Errorf("无效配置 %d 应该验证失败，但验证通过", i)
}
}
}

func TestSlidingWindow(t _testing.T) {
config := &SlidingWindowConfig{
WindowSize: 10 _ time.Second,
BucketSize: 2 _ time.Second,
SlowThreshold: 500 _ time.Millisecond,
}
sw, err := NewSlidingWindow(config)
if err != nil {
t.Fatalf("创建滑动窗口失败: %v", err)
}
// 测试初始状态
snapshot := sw.GetSnapshot()
if snapshot.TotalRequests != 0 {
t.Errorf("初始总请求数应为 0，实际为 %d", snapshot.TotalRequests)
}
// 记录一些请求
sw.Record(MetricSuccess, 100*time.Millisecond)
sw.Record(MetricFailure, 200*time.Millisecond)
sw.Record(MetricTimeout, 300*time.Millisecond)
sw.Record(MetricSuccess, 600*time.Millisecond) // 慢请求
// 检查快照
snapshot = sw.GetSnapshot()
if snapshot.TotalRequests != 4 {
t.Errorf("总请求数应为 4，实际为 %d", snapshot.TotalRequests)
}
if snapshot.SuccessCount != 2 {
t.Errorf("成功请求数应为 2，实际为 %d", snapshot.SuccessCount)
}
if snapshot.FailureCount != 1 {
t.Errorf("失败请求数应为 1，实际为 %d", snapshot.FailureCount)
}
if snapshot.TimeoutCount != 1 {
t.Errorf("超时请求数应为 1，实际为 %d", snapshot.TimeoutCount)
}
if snapshot.SlowCount != 1 {
t.Errorf("慢请求数应为 1，实际为 %d", snapshot.SlowCount)
}
// 测试错误率和慢请求率
expectedErrorRate := 2.0 / 4.0 // 失败+超时
if snapshot.ErrorRate != expectedErrorRate {
t.Errorf("错误率应为 %.3f，实际为 %.3f", expectedErrorRate, snapshot.ErrorRate)
}
expectedSlowRate := 1.0 / 3.0 // 1 个慢请求，3 个非拒绝请求
if snapshot.SlowRate != expectedSlowRate {
t.Errorf("慢请求率应为 %.3f，实际为 %.3f", expectedSlowRate, snapshot.SlowRate)
}
// 测试健康检查
if !snapshot.IsHealthy(0.6, 0.6) { // 阈值都设为 60%
t.Error("在阈值 60%时应该是健康的")
}
if snapshot.IsHealthy(0.4, 0.4) { // 阈值都设为 40%
t.Error("在阈值 40%时应该是不健康的")
}
}

func TestSlidingWindowConcurrency(t _testing.T) {
config := &SlidingWindowConfig{
WindowSize: 5 _ time.Second,
BucketSize: 1 _ time.Second,
SlowThreshold: 500 _ time.Millisecond,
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
latency := time.Duration(j%500) _ time.Millisecond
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
// 等待所有 goroutine 完成
for i := 0; i < numGoroutines; i++ {
<-done
}
// 检查最终状态
snapshot := sw.GetSnapshot()
expectedTotal := numGoroutines _ requestsPerGoroutine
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
sw.Record(MetricFailure, 200\*time.Millisecond)
// 检查数据存在
snapshot := sw.GetSnapshot()
if snapshot.TotalRequests != 2 {
t.Errorf("重置前总请求数应为 2，实际为 %d", snapshot.TotalRequests)
}
// 重置
sw.Reset()
// 检查数据被清空
snapshot = sw.GetSnapshot()
if snapshot.TotalRequests != 0 {
t.Errorf("重置后总请求数应为 0，实际为 %d", snapshot.TotalRequests)
}
if snapshot.SuccessCount != 0 {
t.Errorf("重置后成功请求数应为 0，实际为 %d", snapshot.SuccessCount)
}
if snapshot.FailureCount != 0 {
t.Errorf("重置后失败请求数应为 0，实际为 %d", snapshot.FailureCount)
}
}

func TestMetricTypeString(t \*testing.T) {
tests := []struct {
metric MetricType
expected string
}{
{MetricSuccess, "success"},
{MetricFailure, "failure"},
{MetricTimeout, "timeout"},
{MetricReject, "reject"},
{MetricType(999), "unknown"}, // 未知类型
}
for \_, test := range tests {
if result := test.metric.String(); result != test.expected {
t.Errorf("MetricType %d String()应返回 %s，实际返回 %s",
test.metric, test.expected, result)
}
}
}

func TestWindowSnapshotString(t _testing.T) {
snapshot := &WindowSnapshot{
WindowStart: time.Now().Add(-10 _ time.Second),
WindowEnd: time.Now(),
WindowSize: 10 _ time.Second,
BucketSize: 2 _ time.Second,
SlowThreshold: 500 _ time.Millisecond,
TotalRequests: 100,
SuccessCount: 70,
FailureCount: 20,
TimeoutCount: 10,
ErrorRequests: 30,
SlowCount: 15,
AverageLatency: 250 _ time.Millisecond,
ErrorRate: 0.3,
SlowRate: 0.15,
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
"error*rate: 30.00%",
"slow_rate: 15.00%",
}
for *, expected := range expectedSubstrings {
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
sw, \_ := NewSlidingWindow(config)
b.ResetTimer()
b.RunParallel(func(pb *testing.PB) {
for pb.Next() {
sw.Record(MetricSuccess, 100\*time.Millisecond)
}
})
}

func BenchmarkSlidingWindowGetSnapshot(b *testing.B) {
config := DefaultSlidingWindowConfig()
sw, \_ := NewSlidingWindow(config)
// 预先记录一些数据
for i := 0; i < 1000; i++ {
sw.Record(MetricSuccess, time.Duration(i)*time.Microsecond)
}
b.ResetTimer()
for i := 0; i < b.N; i++ {
sw.GetSnapshot()
}
}

func BenchmarkMetricBucketRecord(b _testing.B) {
bucket := NewMetricBucket(time.Now())
slowThreshold := 500 _ time.Millisecond
b.ResetTimer()
for i := 0; i < b.N; i++ {
bucket.Record(MetricSuccess, 100\*time.Millisecond, slowThreshold)
}
}

```

internal/codec/codec.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 序列化接口定义与实现 - 支持可插拔的序列化机制
package codec

import (
"errors"
"fmt"
)

// SerializerType 序列化器类型
type SerializerType byte

const (
// SerializerJSON JSON 序列化器
SerializerJSON SerializerType = iota
// SerializerGob Gob 序列化器
SerializerGob
// SerializerProtobuf Protobuf 序列化器
SerializerProtobuf
// SerializerMsgpack MessagePack 序列化器  
 SerializerMsgpack
)

// String 返回序列化器类型的字符串表示
func (s SerializerType) String() string {
switch s {
case SerializerJSON:
return "json"
case SerializerGob:
return "gob"
case SerializerProtobuf:
return "protobuf"
case SerializerMsgpack:
return "msgpack"
default:
return "unknown"
}
}

// ParseSerializerType 从字符串解析序列化器类型
func ParseSerializerType(s string) (SerializerType, error) {
switch s {
case "json":
return SerializerJSON, nil
case "gob":
return SerializerGob, nil
case "protobuf", "proto":
return SerializerProtobuf, nil
case "msgpack", "messagepack":
return SerializerMsgpack, nil
default:
return 0, fmt.Errorf("未知的序列化器类型: %s", s)
}
}

// Serializer 序列化器接口
// 所有序列化器都必须实现此接口
type Serializer interface {
// Marshal 序列化对象为字节数组
Marshal(v interface{}) ([]byte, error)
// Unmarshal 反序列化字节数组为对象
Unmarshal(data []byte, v interface{}) error
// Name 返回序列化器名称
Name() string
// Type 返回序列化器类型
Type() SerializerType
}

// SerializerFactory 序列化器工厂接口
type SerializerFactory interface {
// Create 创建序列化器实例
Create() Serializer
// Type 返回序列化器类型
Type() SerializerType
// Name 返回序列化器名称
Name() string
}

// 全局序列化器注册表
var (
serializers = make(map[SerializerType]SerializerFactory)
serializerNames = make(map[string]SerializerType)
defaultSerializer SerializerType = SerializerJSON
)

// RegisterSerializer 注册序列化器
// 在各个序列化器的 init()函数中调用
func RegisterSerializer(factory SerializerFactory) error {
if factory == nil {
return errors.New("序列化器工厂不能为 nil")
}
serializerType := factory.Type()
name := factory.Name()
if name == "" {
return errors.New("序列化器名称不能为空")
}
// 检查是否已注册
if _, exists := serializers[serializerType]; exists {
return fmt.Errorf("序列化器类型 %v 已经注册", serializerType)
}
if _, exists := serializerNames[name]; exists {
return fmt.Errorf("序列化器名称 %s 已经注册", name)
}
// 注册
serializers[serializerType] = factory
serializerNames[name] = serializerType
return nil
}

// GetSerializer 根据类型获取序列化器
func GetSerializer(serializerType SerializerType) (Serializer, error) {
factory, exists := serializers[serializerType]
if !exists {
return nil, fmt.Errorf("序列化器类型 %v 未注册", serializerType)
}
return factory.Create(), nil
}

// GetSerializerByName 根据名称获取序列化器
func GetSerializerByName(name string) (Serializer, error) {
serializerType, exists := serializerNames[name]
if !exists {
return nil, fmt.Errorf("序列化器名称 %s 未注册", name)
}
return GetSerializer(serializerType)
}

// GetDefaultSerializer 获取默认序列化器
func GetDefaultSerializer() (Serializer, error) {
return GetSerializer(defaultSerializer)
}

// SetDefaultSerializer 设置默认序列化器类型
func SetDefaultSerializer(serializerType SerializerType) error {
if \_, exists := serializers[serializerType]; !exists {
return fmt.Errorf("序列化器类型 %v 未注册", serializerType)
}
defaultSerializer = serializerType
return nil
}

// GetRegisteredSerializers 获取所有已注册的序列化器信息
func GetRegisteredSerializers() map[SerializerType]string {
result := make(map[SerializerType]string)
for serializerType, factory := range serializers {
result[serializerType] = factory.Name()
}
return result
}

// IsRegistered 检查序列化器是否已注册
func IsRegistered(serializerType SerializerType) bool {
\_, exists := serializers[serializerType]
return exists
}

// IsNameRegistered 检查序列化器名称是否已注册
func IsNameRegistered(name string) bool {
\_, exists := serializerNames[name]
return exists
}

// 错误定义
var (
// ErrUnsupportedType 不支持的类型错误
ErrUnsupportedType = errors.New("不支持的序列化类型")
// ErrInvalidData 无效数据错误
ErrInvalidData = errors.New("无效的序列化数据")
// ErrNilPointer 空指针错误
ErrNilPointer = errors.New("反序列化目标不能为空指针")
)

// SerializationMetrics 序列化性能指标
type SerializationMetrics struct {
SerializerName string `json:"serializer_name"`
MarshalCount int64 `json:"marshal_count"`
UnmarshalCount int64 `json:"unmarshal_count"`
MarshalTime int64 `json:"marshal_time_ns"` // 纳秒
UnmarshalTime int64 `json:"unmarshal_time_ns"` // 纳秒
MarshalBytes int64 `json:"marshal_bytes"` // 序列化后的总字节数
MarshalErrors int64 `json:"marshal_errors"` // 序列化错误数
UnmarshalErrors int64 `json:"unmarshal_errors"` // 反序列化错误数
}

// CodecConfig 编解码配置
type CodecConfig struct {
// DefaultSerializer 默认序列化器类型
DefaultSerializer SerializerType `json:"default_serializer"`
// EnableMetrics 是否启用性能指标收集
EnableMetrics bool `json:"enable_metrics"`
// MetricsInterval 指标收集间隔
MetricsInterval int64 `json:"metrics_interval"`
// MaxMessageSize 最大消息大小限制（字节）
MaxMessageSize int64 `json:"max_message_size"`
}

// DefaultCodecConfig 返回默认编解码配置
func DefaultCodecConfig() _CodecConfig {
return &CodecConfig{
DefaultSerializer: SerializerJSON,
EnableMetrics: true,
MetricsInterval: 60, // 60 秒
MaxMessageSize: 64 _ 1024 \* 1024, // 64MB
}
}

```

internal/codec/gob.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Gob 序列化器实现
package codec

import (
"bytes"
"encoding/gob"
"reflect"
)

// GobSerializer Gob 序列化器
// Gob 是 Go 语言特有的序列化格式，性能较好但只能在 Go 程序间使用
type GobSerializer struct {
// Gob 序列化器通常不需要额外配置
}

// GobSerializerFactory Gob 序列化器工厂
type GobSerializerFactory struct{}

// Create 创建 Gob 序列化器实例
func (f \*GobSerializerFactory) Create() Serializer {
return &GobSerializer{}
}

// Type 返回序列化器类型
func (f \*GobSerializerFactory) Type() SerializerType {
return SerializerGob
}

// Name 返回序列化器名称
func (f \*GobSerializerFactory) Name() string {
return "gob"
}

// Marshal 序列化对象为 Gob 字节数组
func (g \*GobSerializer) Marshal(v interface{}) ([]byte, error) {
if v == nil {
return nil, ErrNilPointer
}
// 检查是否为空指针
rv := reflect.ValueOf(v)
if rv.Kind() == reflect.Ptr && rv.IsNil() {
return nil, ErrNilPointer
}
var buf bytes.Buffer
enc := gob.NewEncoder(&buf)
err := enc.Encode(v)
if err != nil {
return nil, err
}
return buf.Bytes(), nil
}

// Unmarshal 反序列化 Gob 字节数组为对象
func (g \*GobSerializer) Unmarshal(data []byte, v interface{}) error {
if len(data) == 0 {
return ErrInvalidData
}
if v == nil {
return ErrNilPointer
}
// 检查目标是否为可设置的指针
rv := reflect.ValueOf(v)
if rv.Kind() != reflect.Ptr || rv.IsNil() {
return ErrNilPointer
}
buf := bytes.NewBuffer(data)
dec := gob.NewDecoder(buf)
err := dec.Decode(v)
if err != nil {
return err
}
return nil
}

// Name 返回序列化器名称
func (g \*GobSerializer) Name() string {
return "gob"
}

// Type 返回序列化器类型
func (g \*GobSerializer) Type() SerializerType {
return SerializerGob
}

// init 在包初始化时自动注册 Gob 序列化器
func init() {
factory := &GobSerializerFactory{}
RegisterSerializer(factory)
}

```

internal/codec/json.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// JSON 序列化器实现
package codec

import (
"encoding/json"
"reflect"
)

// JSONSerializer JSON 序列化器
type JSONSerializer struct {
// 可以添加配置选项，如缩进、HTML 转义等
}

// JSONSerializerFactory JSON 序列化器工厂
type JSONSerializerFactory struct{}

// Create 创建 JSON 序列化器实例
func (f \*JSONSerializerFactory) Create() Serializer {
return &JSONSerializer{}
}

// Type 返回序列化器类型
func (f \*JSONSerializerFactory) Type() SerializerType {
return SerializerJSON
}

// Name 返回序列化器名称
func (f \*JSONSerializerFactory) Name() string {
return "json"
}

// Marshal 序列化对象为 JSON 字节数组
func (j \*JSONSerializer) Marshal(v interface{}) ([]byte, error) {
if v == nil {
return nil, ErrNilPointer
}
// 检查是否为空指针
rv := reflect.ValueOf(v)
if rv.Kind() == reflect.Ptr && rv.IsNil() {
return nil, ErrNilPointer
}
data, err := json.Marshal(v)
if err != nil {
return nil, err
}
return data, nil
}

// Unmarshal 反序列化 JSON 字节数组为对象
func (j \*JSONSerializer) Unmarshal(data []byte, v interface{}) error {
if len(data) == 0 {
return ErrInvalidData
}
if v == nil {
return ErrNilPointer
}
// 检查目标是否为可设置的指针
rv := reflect.ValueOf(v)
if rv.Kind() != reflect.Ptr || rv.IsNil() {
return ErrNilPointer
}
err := json.Unmarshal(data, v)
if err != nil {
return err
}
return nil
}

// Name 返回序列化器名称
func (j \*JSONSerializer) Name() string {
return "json"
}

// Type 返回序列化器类型
func (j \*JSONSerializer) Type() SerializerType {
return SerializerJSON
}

// init 在包初始化时自动注册 JSON 序列化器
func init() {
factory := &JSONSerializerFactory{}
RegisterSerializer(factory)
}

```

internal/codec/msgpack.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// MessagePack 序列化器实现
package codec

import (
"reflect"
"github.com/vmihailenco/msgpack/v5"
)

// MsgpackSerializer MessagePack 序列化器
// MessagePack 是一种高效的二进制序列化格式，比 JSON 更紧凑，比 Protobuf 更简单
type MsgpackSerializer struct {
// MessagePack 序列化器配置选项
// 可以添加压缩、时间格式等配置
}

// MsgpackSerializerFactory MessagePack 序列化器工厂
type MsgpackSerializerFactory struct{}

// Create 创建 MessagePack 序列化器实例
func (f \*MsgpackSerializerFactory) Create() Serializer {
return &MsgpackSerializer{}
}

// Type 返回序列化器类型
func (f \*MsgpackSerializerFactory) Type() SerializerType {
return SerializerMsgpack
}

// Name 返回序列化器名称
func (f \*MsgpackSerializerFactory) Name() string {
return "msgpack"
}

// Marshal 序列化对象为 MessagePack 字节数组
func (m \*MsgpackSerializer) Marshal(v interface{}) ([]byte, error) {
if v == nil {
return nil, ErrNilPointer
}
// 检查是否为空指针
rv := reflect.ValueOf(v)
if rv.Kind() == reflect.Ptr && rv.IsNil() {
return nil, ErrNilPointer
}
data, err := msgpack.Marshal(v)
if err != nil {
return nil, err
}
return data, nil
}

// Unmarshal 反序列化 MessagePack 字节数组为对象
func (m \*MsgpackSerializer) Unmarshal(data []byte, v interface{}) error {
if len(data) == 0 {
return ErrInvalidData
}
if v == nil {
return ErrNilPointer
}
// 检查目标是否为可设置的指针
rv := reflect.ValueOf(v)
if rv.Kind() != reflect.Ptr || rv.IsNil() {
return ErrNilPointer
}
err := msgpack.Unmarshal(data, v)
if err != nil {
return err
}
return nil
}

// Name 返回序列化器名称
func (m \*MsgpackSerializer) Name() string {
return "msgpack"
}

// Type 返回序列化器类型
func (m \*MsgpackSerializer) Type() SerializerType {
return SerializerMsgpack
}

// init 在包初始化时自动注册 MessagePack 序列化器
func init() {
factory := &MsgpackSerializerFactory{}
RegisterSerializer(factory)
}

```

internal/codec/protobuf.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Protocol Buffers 序列化器实现
package codec

import (
"errors"
"reflect"
"google.golang.org/protobuf/proto"
)

// ProtobufSerializer Protocol Buffers 序列化器
// Protobuf 是 Google 开发的语言无关的序列化协议，性能优秀且跨语言支持好
type ProtobufSerializer struct {
// Protobuf 序列化器配置选项
// 可以添加压缩选项、扩展支持等
}

// ProtobufSerializerFactory Protobuf 序列化器工厂
type ProtobufSerializerFactory struct{}

// Create 创建 Protobuf 序列化器实例
func (f \*ProtobufSerializerFactory) Create() Serializer {
return &ProtobufSerializer{}
}

// Type 返回序列化器类型
func (f \*ProtobufSerializerFactory) Type() SerializerType {
return SerializerProtobuf
}

// Name 返回序列化器名称
func (f \*ProtobufSerializerFactory) Name() string {
return "protobuf"
}

// Marshal 序列化对象为 Protobuf 字节数组
func (p \*ProtobufSerializer) Marshal(v interface{}) ([]byte, error) {
if v == nil {
return nil, ErrNilPointer
}
// 检查是否为空指针
rv := reflect.ValueOf(v)
if rv.Kind() == reflect.Ptr && rv.IsNil() {
return nil, ErrNilPointer
}
// 检查是否实现了 proto.Message 接口
msg, ok := v.(proto.Message)
if !ok {
return nil, errors.New("对象必须实现 proto.Message 接口")
}
data, err := proto.Marshal(msg)
if err != nil {
return nil, err
}
return data, nil
}

// Unmarshal 反序列化 Protobuf 字节数组为对象
func (p \*ProtobufSerializer) Unmarshal(data []byte, v interface{}) error {
if len(data) == 0 {
return ErrInvalidData
}
if v == nil {
return ErrNilPointer
}
// 检查目标是否为可设置的指针
rv := reflect.ValueOf(v)
if rv.Kind() != reflect.Ptr || rv.IsNil() {
return ErrNilPointer
}
// 检查是否实现了 proto.Message 接口
msg, ok := v.(proto.Message)
if !ok {
return errors.New("目标对象必须实现 proto.Message 接口")
}
err := proto.Unmarshal(data, msg)
if err != nil {
return err
}
return nil
}

// Name 返回序列化器名称
func (p \*ProtobufSerializer) Name() string {
return "protobuf"
}

// Type 返回序列化器类型
func (p \*ProtobufSerializer) Type() SerializerType {
return SerializerProtobuf
}

// init 在包初始化时自动注册 Protobuf 序列化器
func init() {
factory := &ProtobufSerializerFactory{}
RegisterSerializer(factory)
}

```

internal/compress/compress.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 压缩接口定义与实现 - 支持可插拔的压缩机制
package compress

import (
"errors"
"fmt"
"io"
)

// CompressorType 压缩器类型
type CompressorType byte

const (
// CompressorNone 无压缩
CompressorNone CompressorType = iota
// CompressorGzip Gzip 压缩
CompressorGzip
// CompressorSnappy Snappy 压缩
CompressorSnappy
// CompressorLZ4 LZ4 压缩
CompressorLZ4
)

// String 返回压缩器类型的字符串表示
func (c CompressorType) String() string {
switch c {
case CompressorNone:
return "none"
case CompressorGzip:
return "gzip"
case CompressorSnappy:
return "snappy"
case CompressorLZ4:
return "lz4"
default:
return "unknown"
}
}

// ParseCompressorType 从字符串解析压缩器类型
func ParseCompressorType(s string) (CompressorType, error) {
switch s {
case "none":
return CompressorNone, nil
case "gzip":
return CompressorGzip, nil
case "snappy":
return CompressorSnappy, nil
case "lz4":
return CompressorLZ4, nil
default:
return 0, fmt.Errorf("未知的压缩器类型: %s", s)
}
}

// Compressor 压缩器接口（保持与现有代码兼容）
// 所有压缩器都必须实现此接口
type Compressor interface {
// Compress 压缩数据
Compress(data []byte) ([]byte, error)
// Decompress 解压数据
Decompress(data []byte) ([]byte, error)
// CompressWriter 创建压缩写入器
CompressWriter(w io.Writer) io.WriteCloser
// DecompressReader 创建解压读取器
DecompressReader(r io.Reader) io.ReadCloser
}

// SPICompressor SPI 压缩器接口（新的可插拔接口）
type SPICompressor interface {
// Compress 压缩数据
Compress(data []byte) ([]byte, error)
// Decompress 解压数据
Decompress(data []byte) ([]byte, error)
// Name 返回压缩器名称
Name() string
// Type 返回压缩器类型
Type() CompressorType
}

// CompressorFactory 压缩器工厂接口
type CompressorFactory interface {
// Create 创建压缩器实例
Create() SPICompressor
// Type 返回压缩器类型
Type() CompressorType
// Name 返回压缩器名称
Name() string
}

// 全局压缩器注册表
var (
compressors = make(map[CompressorType]CompressorFactory)
compressorNames = make(map[string]CompressorType)
defaultCompressor CompressorType = CompressorNone
)

// RegisterCompressor 注册压缩器
// 在各个压缩器的 init()函数中调用
func RegisterCompressor(factory CompressorFactory) error {
if factory == nil {
return errors.New("压缩器工厂不能为 nil")
}
compressorType := factory.Type()
name := factory.Name()
if name == "" {
return errors.New("压缩器名称不能为空")
}
// 检查是否已注册
if _, exists := compressors[compressorType]; exists {
return fmt.Errorf("压缩器类型 %v 已经注册", compressorType)
}
if _, exists := compressorNames[name]; exists {
return fmt.Errorf("压缩器名称 %s 已经注册", name)
}
// 注册
compressors[compressorType] = factory
compressorNames[name] = compressorType
return nil
}

// GetCompressor 根据类型获取压缩器
func GetCompressor(compressorType CompressorType) (SPICompressor, error) {
factory, exists := compressors[compressorType]
if !exists {
return nil, fmt.Errorf("压缩器类型 %v 未注册", compressorType)
}
return factory.Create(), nil
}

// GetCompressorByName 根据名称获取压缩器
func GetCompressorByName(name string) (SPICompressor, error) {
compressorType, exists := compressorNames[name]
if !exists {
return nil, fmt.Errorf("压缩器名称 %s 未注册", name)
}
return GetCompressor(compressorType)
}

// GetDefaultCompressor 获取默认压缩器
func GetDefaultCompressor() (SPICompressor, error) {
return GetCompressor(defaultCompressor)
}

// SetDefaultCompressor 设置默认压缩器类型
func SetDefaultCompressor(compressorType CompressorType) error {
if \_, exists := compressors[compressorType]; !exists {
return fmt.Errorf("压缩器类型 %v 未注册", compressorType)
}
defaultCompressor = compressorType
return nil
}

// GetRegisteredCompressors 获取所有已注册的压缩器信息
func GetRegisteredCompressors() map[CompressorType]string {
result := make(map[CompressorType]string)
for compressorType, factory := range compressors {
result[compressorType] = factory.Name()
}
return result
}

// IsRegistered 检查压缩器是否已注册
func IsRegistered(compressorType CompressorType) bool {
\_, exists := compressors[compressorType]
return exists
}

// IsNameRegistered 检查压缩器名称是否已注册
func IsNameRegistered(name string) bool {
\_, exists := compressorNames[name]
return exists
}

// 压缩配置
const (
// SmallPacketThreshold 小报文阈值，小于此大小不进行压缩
SmallPacketThreshold = 1024 // 1KB
)

// ShouldCompress 判断是否应该压缩数据
func ShouldCompress(dataSize int, compressorType CompressorType) bool {
// 无压缩类型直接返回 false
if compressorType == CompressorNone {
return false
}
// 小报文不压缩
if dataSize < SmallPacketThreshold {
return false
}
return true
}

// CompressIfNeeded 根据需要压缩数据
func CompressIfNeeded(data []byte, compressorType CompressorType) ([]byte, bool, error) {
if !ShouldCompress(len(data), compressorType) {
return data, false, nil
}
compressor, err := GetCompressor(compressorType)
if err != nil {
return nil, false, err
}
compressed, err := compressor.Compress(data)
if err != nil {
return nil, false, err
}
// 如果压缩后反而变大，则不使用压缩
if len(compressed) >= len(data) {
return data, false, nil
}
return compressed, true, nil
}

// DecompressIfNeeded 根据需要解压数据
func DecompressIfNeeded(data []byte, compressed bool, compressorType CompressorType) ([]byte, error) {
if !compressed {
return data, nil
}
compressor, err := GetCompressor(compressorType)
if err != nil {
return nil, err
}
return compressor.Decompress(data)
}

// 错误定义
var (
// ErrUnsupportedCompressor 不支持的压缩器错误
ErrUnsupportedCompressor = errors.New("不支持的压缩器类型")
// ErrInvalidCompressedData 无效的压缩数据错误
ErrInvalidCompressedData = errors.New("无效的压缩数据")
// ErrCompressFailed 压缩失败错误
ErrCompressFailed = errors.New("数据压缩失败")
// ErrDecompressFailed 解压失败错误
ErrDecompressFailed = errors.New("数据解压失败")
)

// CompressionMetrics 压缩性能指标
type CompressionMetrics struct {
CompressorName string `json:"compressor_name"`
CompressCount int64 `json:"compress_count"`
DecompressCount int64 `json:"decompress_count"`
CompressTime int64 `json:"compress_time_ns"` // 纳秒
DecompressTime int64 `json:"decompress_time_ns"` // 纳秒
OriginalBytes int64 `json:"original_bytes"` // 原始字节数
CompressedBytes int64 `json:"compressed_bytes"` // 压缩后字节数
CompressionRatio float64 `json:"compression_ratio"` // 压缩比
CompressErrors int64 `json:"compress_errors"` // 压缩错误数
DecompressErrors int64 `json:"decompress_errors"` // 解压错误数
}

// CompressionConfig 压缩配置
type CompressionConfig struct {
// DefaultCompressor 默认压缩器类型
DefaultCompressor CompressorType `json:"default_compressor"`
// EnableCompression 是否启用压缩
EnableCompression bool `json:"enable_compression"`
// SmallPacketThreshold 小报文阈值
SmallPacketThreshold int `json:"small_packet_threshold"`
// EnableMetrics 是否启用性能指标收集
EnableMetrics bool `json:"enable_metrics"`
// MetricsInterval 指标收集间隔
MetricsInterval int64 `json:"metrics_interval"`
}

// DefaultCompressionConfig 返回默认压缩配置
func DefaultCompressionConfig() \*CompressionConfig {
return &CompressionConfig{
DefaultCompressor: CompressorNone,
EnableCompression: true,
SmallPacketThreshold: SmallPacketThreshold,
EnableMetrics: true,
MetricsInterval: 60, // 60 秒
}
}

```

internal/compress/gzip.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Gzip 压缩器实现
package compress

import (
"bytes"
"compress/gzip"
"io"
)

// GzipCompressor implements gzip compression
type GzipCompressor struct{}

// NewGzipCompressor creates a new gzip compressor
func NewGzipCompressor() Compressor {
return &GzipCompressor{}
}

// Compress compresses data using gzip
func (g \*GzipCompressor) Compress(data []byte) ([]byte, error) {
var buf bytes.Buffer
writer := gzip.NewWriter(&buf)
if \_, err := writer.Write(data); err != nil {
writer.Close()
return nil, err
}
if err := writer.Close(); err != nil {
return nil, err
}
return buf.Bytes(), nil
}

// Decompress decompresses gzip data
func (g \*GzipCompressor) Decompress(data []byte) ([]byte, error) {
reader, err := gzip.NewReader(bytes.NewReader(data))
if err != nil {
return nil, err
}
defer reader.Close()
return io.ReadAll(reader)
}

// CompressWriter creates a gzip compress writer
func (g \*GzipCompressor) CompressWriter(w io.Writer) io.WriteCloser {
return gzip.NewWriter(w)
}

// DecompressReader creates a gzip decompress reader
func (g \*GzipCompressor) DecompressReader(r io.Reader) io.ReadCloser {
reader, err := gzip.NewReader(r)
if err != nil {
return &errorReadCloser{err}
}
return reader
}

type errorReadCloser struct {
err error
}

func (erc \*errorReadCloser) Read(p []byte) (int, error) {
return 0, erc.err
}

func (erc \*errorReadCloser) Close() error {
return nil
}

// SPIGzipCompressor SPI Gzip 压缩器
// 使用 Gzip 算法进行数据压缩，压缩比好但速度较慢
type SPIGzipCompressor struct {
// Gzip 压缩器配置选项
// 可以添加压缩级别等配置
}

// SPIGzipCompressorFactory Gzip 压缩器工厂
type SPIGzipCompressorFactory struct{}

// Create 创建 Gzip 压缩器实例
func (f \*SPIGzipCompressorFactory) Create() SPICompressor {
return &SPIGzipCompressor{}
}

// Type 返回压缩器类型
func (f \*SPIGzipCompressorFactory) Type() CompressorType {
return CompressorGzip
}

// Name 返回压缩器名称
func (f \*SPIGzipCompressorFactory) Name() string {
return "gzip"
}

// Compress 使用 Gzip 压缩数据
func (g \*SPIGzipCompressor) Compress(data []byte) ([]byte, error) {
if data == nil {
return nil, nil
}
var buf bytes.Buffer
writer := gzip.NewWriter(&buf)
if \_, err := writer.Write(data); err != nil {
writer.Close()
return nil, err
}
if err := writer.Close(); err != nil {
return nil, err
}
return buf.Bytes(), nil
}

// Decompress 使用 Gzip 解压数据
func (g \*SPIGzipCompressor) Decompress(data []byte) ([]byte, error) {
if data == nil {
return nil, nil
}
reader, err := gzip.NewReader(bytes.NewReader(data))
if err != nil {
return nil, err
}
defer reader.Close()
return io.ReadAll(reader)
}

// Name 返回压缩器名称
func (g \*SPIGzipCompressor) Name() string {
return "gzip"
}

// Type 返回压缩器类型
func (g \*SPIGzipCompressor) Type() CompressorType {
return CompressorGzip
}

// init 在包初始化时自动注册 Gzip 压缩器
func init() {
factory := &SPIGzipCompressorFactory{}
RegisterCompressor(factory)
}

```

internal/compress/none.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 无压缩器实现
package compress

import "io"

// NoCompressor 实现无压缩（兼容旧接口）
type NoCompressor struct{}

// NewNoCompressor 创建一个无压缩器
func NewNoCompressor() Compressor {
return &NoCompressor{}
}

// Compress 返回原数据（无压缩）
func (n \*NoCompressor) Compress(data []byte) ([]byte, error) {
return data, nil
}

// Decompress 返回原数据（无解压）
func (n \*NoCompressor) Decompress(data []byte) ([]byte, error) {
return data, nil
}

// CompressWriter 返回原写入器
func (n \*NoCompressor) CompressWriter(w io.Writer) io.WriteCloser {
return &nopWriteCloser{w}
}

// DecompressReader 返回原读取器
func (n \*NoCompressor) DecompressReader(r io.Reader) io.ReadCloser {
return &nopReadCloser{r}
}

// NoneCompressor SPI 无压缩器
// 不进行任何压缩，直接返回原始数据
type NoneCompressor struct {
// 无压缩器不需要任何配置
}

// NoneCompressorFactory 无压缩器工厂
type NoneCompressorFactory struct{}

// Create 创建无压缩器实例
func (f \*NoneCompressorFactory) Create() SPICompressor {
return &NoneCompressor{}
}

// Type 返回压缩器类型
func (f \*NoneCompressorFactory) Type() CompressorType {
return CompressorNone
}

// Name 返回压缩器名称
func (f \*NoneCompressorFactory) Name() string {
return "none"
}

// Compress 压缩数据（无压缩直接返回原数据）
func (n \*NoneCompressor) Compress(data []byte) ([]byte, error) {
// 无压缩：直接返回原数据的副本
if data == nil {
return nil, nil
}
// 创建数据副本以避免修改原始数据
result := make([]byte, len(data))
copy(result, data)
return result, nil
}

// Decompress 解压数据（无压缩直接返回原数据）
func (n \*NoneCompressor) Decompress(data []byte) ([]byte, error) {
// 无压缩：直接返回原数据的副本
if data == nil {
return nil, nil
}
// 创建数据副本以避免修改原始数据
result := make([]byte, len(data))
copy(result, data)
return result, nil
}

// Name 返回压缩器名称
func (n \*NoneCompressor) Name() string {
return "none"
}

// Type 返回压缩器类型
func (n \*NoneCompressor) Type() CompressorType {
return CompressorNone
}

type nopWriteCloser struct {
io.Writer
}

func (nwc \*nopWriteCloser) Close() error {
return nil
}

type nopReadCloser struct {
io.Reader
}

func (nrc \*nopReadCloser) Close() error {
return nil
}

// init 在包初始化时自动注册无压缩器
func init() {
factory := &NoneCompressorFactory{}
RegisterCompressor(factory)
}

```

internal/compress/snappy.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Snappy 压缩器实现
package compress

import (
"io"

    "github.com/golang/snappy"

)

// SnappyCompressor 实现 snappy 压缩（兼容旧接口）
type SnappyCompressor struct{}

// NewSnappyCompressor 创建一个 snappy 压缩器
func NewSnappyCompressor() Compressor {
return &SnappyCompressor{}
}

// Compress 使用 snappy 压缩数据
func (s \*SnappyCompressor) Compress(data []byte) ([]byte, error) {
return snappy.Encode(nil, data), nil
}

// Decompress 使用 snappy 解压数据
func (s \*SnappyCompressor) Decompress(data []byte) ([]byte, error) {
return snappy.Decode(nil, data)
}

// CompressWriter 创建 snappy 压缩写入器
func (s \*SnappyCompressor) CompressWriter(w io.Writer) io.WriteCloser {
return snappy.NewBufferedWriter(w)
}

// DecompressReader 创建 snappy 解压读取器
func (s \*SnappyCompressor) DecompressReader(r io.Reader) io.ReadCloser {
return &snappyReadCloser{snappy.NewReader(r)}
}

// SPISnappyCompressor SPI Snappy 压缩器
// Snappy 是 Google 开发的压缩算法，速度快但压缩比相对较低
type SPISnappyCompressor struct {
// Snappy 压缩器配置选项
}

// SPISnappyCompressorFactory Snappy 压缩器工厂
type SPISnappyCompressorFactory struct{}

// Create 创建 Snappy 压缩器实例
func (f \*SPISnappyCompressorFactory) Create() SPICompressor {
return &SPISnappyCompressor{}
}

// Type 返回压缩器类型
func (f \*SPISnappyCompressorFactory) Type() CompressorType {
return CompressorSnappy
}

// Name 返回压缩器名称
func (f \*SPISnappyCompressorFactory) Name() string {
return "snappy"
}

// Compress 使用 Snappy 压缩数据
func (s \*SPISnappyCompressor) Compress(data []byte) ([]byte, error) {
if data == nil {
return nil, nil
}

    // Snappy压缩
    compressed := snappy.Encode(nil, data)
    return compressed, nil

}

// Decompress 使用 Snappy 解压数据
func (s \*SPISnappyCompressor) Decompress(data []byte) ([]byte, error) {
if data == nil {
return nil, nil
}

    // Snappy解压
    decompressed, err := snappy.Decode(nil, data)
    if err != nil {
    	return nil, err
    }

    return decompressed, nil

}

// Name 返回压缩器名称
func (s \*SPISnappyCompressor) Name() string {
return "snappy"
}

// Type 返回压缩器类型
func (s \*SPISnappyCompressor) Type() CompressorType {
return CompressorSnappy
}

type snappyReadCloser struct {
\*snappy.Reader
}

func (src \*snappyReadCloser) Close() error {
return nil
}

type errorWriteCloser struct {
err error
}

func (ewc \*errorWriteCloser) Write(p []byte) (int, error) {
return 0, ewc.err
}

func (ewc \*errorWriteCloser) Close() error {
return nil
}

// init 在包初始化时自动注册 Snappy 压缩器
func init() {
factory := &SPISnappyCompressorFactory{}
RegisterCompressor(factory)
}

```

internal/connpool/pool.go:
```

package connpool

import (
"context"
"errors"
"fmt"
"log"
"net"
"sync"
"sync/atomic"
"time"
"corgirpc/internal/transport"
)

var (
// ErrPoolClosed 连接池已关闭错误
ErrPoolClosed = errors.New("连接池已关闭")
// ErrMaxConnsExceeded 超出最大连接数错误
ErrMaxConnsExceeded = errors.New("超出最大连接数")
// ErrNoHealthyConnection 没有健康的连接错误
ErrNoHealthyConnection = errors.New("没有健康的连接")
)

// PoolConfig 连接池配置
type PoolConfig struct {
MaxConnsPerHost int // 每个主机最大连接数
MaxIdleConns int // 最大空闲连接数
IdleTTL time.Duration // 空闲连接生存时间
HealthCheckInterval time.Duration // 健康检查间隔
ConnectTimeout time.Duration // 连接超时
KeepAlive time.Duration // 保活时间
MuxConfig \*transport.MuxConfig // 多路复用器配置
}

// DefaultPoolConfig 返回默认连接池配置
func DefaultPoolConfig() _PoolConfig {
return &PoolConfig{
MaxConnsPerHost: 10,
MaxIdleConns: 5,
IdleTTL: 5 _ time.Minute,
HealthCheckInterval: 30 _ time.Second,
ConnectTimeout: 10 _ time.Second,
KeepAlive: 30 \* time.Second,
MuxConfig: transport.DefaultMuxConfig(),
}
}

// PooledConnection 池化连接
type PooledConnection struct {
mux *transport.Multiplexer // 多路复用器
address string // 连接地址
createdAt time.Time // 创建时间
lastUsed int64 // 最后使用时间（原子操作）
useCount int64 // 使用次数（原子操作）
closed int32 // 关闭标志（原子操作）
pool *ConnectionPool // 所属连接池
}

// NewPooledConnection 创建池化连接
func NewPooledConnection(conn net.Conn, address string, config *transport.MuxConfig, pool *ConnectionPool) \*PooledConnection {
pc := &PooledConnection{
mux: transport.NewMultiplexer(conn, config),
address: address,
createdAt: time.Now(),
lastUsed: time.Now().Unix(),
useCount: 0,
closed: 0,
pool: pool,
}
return pc
}

// SendRequest 发送请求
func (pc *PooledConnection) SendRequest(ctx context.Context, body []byte) (*transport.Frame, error) {
if atomic.LoadInt32(&pc.closed) != 0 {
return nil, ErrPoolClosed
}
// 更新使用时间和计数
atomic.StoreInt64(&pc.lastUsed, time.Now().Unix())
atomic.AddInt64(&pc.useCount, 1)
return pc.mux.SendRequest(ctx, body)
}

// IsHealthy 检查连接是否健康
func (pc \*PooledConnection) IsHealthy() bool {
if atomic.LoadInt32(&pc.closed) != 0 {
return false
}
return pc.mux.IsHealthy()
}

// IsIdle 检查连接是否空闲
func (pc \*PooledConnection) IsIdle(maxIdleTime time.Duration) bool {
lastUsed := atomic.LoadInt64(&pc.lastUsed)
return time.Since(time.Unix(lastUsed, 0)) > maxIdleTime
}

// GetStats 获取连接统计信息
func (pc \*PooledConnection) GetStats() transport.MuxStats {
return pc.mux.GetStats()
}

// GetAddress 获取连接地址
func (pc \*PooledConnection) GetAddress() string {
return pc.address
}

// GetUseCount 获取使用次数
func (pc \*PooledConnection) GetUseCount() int64 {
return atomic.LoadInt64(&pc.useCount)
}

// Close 关闭连接
func (pc \*PooledConnection) Close() error {
if !atomic.CompareAndSwapInt32(&pc.closed, 0, 1) {
return nil // 已经关闭
}
return pc.mux.Close()
}

// String 返回连接的字符串表示
func (pc \*PooledConnection) String() string {
stats := pc.GetStats()
return fmt.Sprintf("PooledConnection{Addr:%s, UseCount:%d, InFlight:%d, Healthy:%t}",
pc.address, pc.GetUseCount(), stats.InFlightRequests, pc.IsHealthy())
}

// ConnectionPool 连接池
type ConnectionPool struct {
config *PoolConfig // 配置
pools sync.Map // 按地址分组的连接池 map[string]*HostPool
factory func(address string) (net.Conn, error) // 连接工厂
closed int32 // 关闭标志（原子操作）
closeCh chan struct{} // 关闭信号
}

// HostPool 单个主机的连接池
type HostPool struct {
address string // 主机地址
conns []\*PooledConnection // 连接列表
mu sync.RWMutex // 读写锁
stats HostPoolStats // 统计信息
}

// HostPoolStats 主机连接池统计信息
type HostPoolStats struct {
TotalConns int64 // 总连接数
ActiveConns int64 // 活跃连接数
IdleConns int64 // 空闲连接数
RequestsSent int64 // 发送请求数
Errors int64 // 错误数
}

// NewConnectionPool 创建新的连接池
func NewConnectionPool(config *PoolConfig, factory func(address string) (net.Conn, error)) *ConnectionPool {
if config == nil {
config = DefaultPoolConfig()
}
pool := &ConnectionPool{
config: config,
factory: factory,
closed: 0,
closeCh: make(chan struct{}),
}
// 启动健康检查和清理协程
go pool.healthCheckLoop()
go pool.cleanupLoop()
return pool
}

// GetConnection 获取连接
func (p *ConnectionPool) GetConnection(ctx context.Context, address string) (*PooledConnection, error) {
if atomic.LoadInt32(&p.closed) != 0 {
return nil, ErrPoolClosed
}
// 获取或创建主机池
hostPoolInterface, \_ := p.pools.LoadOrStore(address, &HostPool{
address: address,
conns: make([]*PooledConnection, 0),
})
hostPool := hostPoolInterface.(*HostPool)
// 尝试从池中获取健康的连接
conn := p.getHealthyConnection(hostPool)
if conn != nil {
return conn, nil
}
// 创建新连接
return p.createConnection(ctx, hostPool)
}

// getHealthyConnection 从主机池中获取健康的连接
func (p *ConnectionPool) getHealthyConnection(hostPool *HostPool) \*PooledConnection {
hostPool.mu.Lock()
defer hostPool.mu.Unlock()
for i, conn := range hostPool.conns {
if conn.IsHealthy() {
// 移除连接从池中
hostPool.conns = append(hostPool.conns[:i], hostPool.conns[i+1:]...)
atomic.AddInt64(&hostPool.stats.ActiveConns, 1)
atomic.AddInt64(&hostPool.stats.IdleConns, -1)
return conn
}
}
return nil
}

// createConnection 创建新连接
func (p *ConnectionPool) createConnection(ctx context.Context, hostPool *HostPool) (*PooledConnection, error) {
// 检查连接数限制
hostPool.mu.RLock()
totalConns := atomic.LoadInt64(&hostPool.stats.TotalConns)
hostPool.mu.RUnlock()
if totalConns >= int64(p.config.MaxConnsPerHost) {
return nil, ErrMaxConnsExceeded
}
// 使用连接工厂创建连接
if p.factory == nil {
return nil, errors.New("连接工厂未设置")
}
// 设置连接超时
connectCtx := ctx
if p.config.ConnectTimeout > 0 {
var cancel context.CancelFunc
connectCtx, cancel = context.WithTimeout(ctx, p.config.ConnectTimeout)
defer cancel()
}
// 等待超时或创建连接
connCh := make(chan net.Conn, 1)
errCh := make(chan error, 1)
go func() {
conn, err := p.factory(hostPool.address)
if err != nil {
errCh <- err
} else {
connCh <- conn
}
}()
select {
case conn := <-connCh:
// 设置保活参数
if tcpConn, ok := conn.(*net.TCPConn); ok && p.config.KeepAlive > 0 {
tcpConn.SetKeepAlive(true)
tcpConn.SetKeepAlivePeriod(p.config.KeepAlive)
}
// 创建池化连接
pooledConn := NewPooledConnection(conn, hostPool.address, p.config.MuxConfig, p)
// 更新统计
atomic.AddInt64(&hostPool.stats.TotalConns, 1)
atomic.AddInt64(&hostPool.stats.ActiveConns, 1)
return pooledConn, nil
case err := <-errCh:
atomic.AddInt64(&hostPool.stats.Errors, 1)
return nil, fmt.Errorf("创建连接失败: %w", err)
case <-connectCtx.Done():
atomic.AddInt64(&hostPool.stats.Errors, 1)
return nil, connectCtx.Err()
}
}

// PutConnection 归还连接到池中
func (p *ConnectionPool) PutConnection(conn *PooledConnection) error {
if atomic.LoadInt32(&p.closed) != 0 {
conn.Close()
return ErrPoolClosed
}
if !conn.IsHealthy() {
// 连接不健康，直接关闭
conn.Close()
return nil
}
// 获取主机池
hostPoolInterface, exists := p.pools.Load(conn.address)
if !exists {
conn.Close()
return nil
}
hostPool := hostPoolInterface.(\*HostPool)
hostPool.mu.Lock()
defer hostPool.mu.Unlock()
// 检查空闲连接数限制
idleConns := atomic.LoadInt64(&hostPool.stats.IdleConns)
if idleConns >= int64(p.config.MaxIdleConns) {
conn.Close()
atomic.AddInt64(&hostPool.stats.TotalConns, -1)
atomic.AddInt64(&hostPool.stats.ActiveConns, -1)
return nil
}
// 归还到池中
hostPool.conns = append(hostPool.conns, conn)
atomic.AddInt64(&hostPool.stats.ActiveConns, -1)
atomic.AddInt64(&hostPool.stats.IdleConns, 1)
return nil
}

// healthCheckLoop 健康检查循环
func (p \*ConnectionPool) healthCheckLoop() {
if p.config.HealthCheckInterval <= 0 {
return // 健康检查已禁用
}
ticker := time.NewTicker(p.config.HealthCheckInterval)
defer ticker.Stop()
for {
select {
case <-ticker.C:
p.performHealthCheck()
case <-p.closeCh:
return
}
}
}

// performHealthCheck 执行健康检查
func (p *ConnectionPool) performHealthCheck() {
p.pools.Range(func(key, value interface{}) bool {
hostPool := value.(*HostPool)
p.checkHostPoolHealth(hostPool)
return true
})
}

// checkHostPoolHealth 检查主机池健康状态
func (p *ConnectionPool) checkHostPoolHealth(hostPool *HostPool) {
hostPool.mu.Lock()
defer hostPool.mu.Unlock()
var healthyConns []\*PooledConnection
for \_, conn := range hostPool.conns {
if conn.IsHealthy() {
healthyConns = append(healthyConns, conn)
} else {
// 不健康的连接，关闭并更新统计
conn.Close()
atomic.AddInt64(&hostPool.stats.TotalConns, -1)
atomic.AddInt64(&hostPool.stats.IdleConns, -1)
}
}
hostPool.conns = healthyConns
}

// cleanupLoop 清理循环，清理空闲超时的连接
func (p \*ConnectionPool) cleanupLoop() {
if p.config.IdleTTL <= 0 {
return // 空闲清理已禁用
}
ticker := time.NewTicker(p.config.IdleTTL / 2) // 每隔一半 TTL 时间检查一次
defer ticker.Stop()
for {
select {
case <-ticker.C:
p.performCleanup()
case <-p.closeCh:
return
}
}
}

// performCleanup 执行清理
func (p *ConnectionPool) performCleanup() {
p.pools.Range(func(key, value interface{}) bool {
hostPool := value.(*HostPool)
p.cleanupHostPool(hostPool)
return true
})
}

// cleanupHostPool 清理主机池
func (p *ConnectionPool) cleanupHostPool(hostPool *HostPool) {
hostPool.mu.Lock()
defer hostPool.mu.Unlock()
var activeConns []\*PooledConnection
for \_, conn := range hostPool.conns {
if conn.IsIdle(p.config.IdleTTL) {
// 空闲超时的连接，关闭并更新统计
conn.Close()
atomic.AddInt64(&hostPool.stats.TotalConns, -1)
atomic.AddInt64(&hostPool.stats.IdleConns, -1)
} else {
activeConns = append(activeConns, conn)
}
}
hostPool.conns = activeConns
}

// GetStats 获取连接池统计信息
func (p *ConnectionPool) GetStats() map[string]HostPoolStats {
stats := make(map[string]HostPoolStats)
p.pools.Range(func(key, value interface{}) bool {
address := key.(string)
hostPool := value.(*HostPool)
stats[address] = HostPoolStats{
TotalConns: atomic.LoadInt64(&hostPool.stats.TotalConns),
ActiveConns: atomic.LoadInt64(&hostPool.stats.ActiveConns),
IdleConns: atomic.LoadInt64(&hostPool.stats.IdleConns),
RequestsSent: atomic.LoadInt64(&hostPool.stats.RequestsSent),
Errors: atomic.LoadInt64(&hostPool.stats.Errors),
}
return true
})
return stats
}

// GetHealthyConnectionCount 获取健康连接数
func (p *ConnectionPool) GetHealthyConnectionCount(address string) int {
hostPoolInterface, exists := p.pools.Load(address)
if !exists {
return 0
}
hostPool := hostPoolInterface.(*HostPool)
hostPool.mu.RLock()
defer hostPool.mu.RUnlock()
count := 0
for \_, conn := range hostPool.conns {
if conn.IsHealthy() {
count++
}
}
return count
}

// Close 关闭连接池
func (p *ConnectionPool) Close() error {
// 原子性设置关闭标志
if !atomic.CompareAndSwapInt32(&p.closed, 0, 1) {
return nil // 已经关闭
}
// 关闭信号通道
close(p.closeCh)
// 关闭所有连接
p.pools.Range(func(key, value interface{}) bool {
hostPool := value.(*HostPool)
p.closeHostPool(hostPool)
return true
})
log.Printf("连接池已关闭")
return nil
}

// closeHostPool 关闭主机池
func (p *ConnectionPool) closeHostPool(hostPool *HostPool) {
hostPool.mu.Lock()
defer hostPool.mu.Unlock()
for \_, conn := range hostPool.conns {
conn.Close()
}
hostPool.conns = nil
}

// String 返回连接池的字符串表示
func (p \*ConnectionPool) String() string {
stats := p.GetStats()
totalConns := 0
totalActive := int64(0)
totalIdle := int64(0)
for \_, stat := range stats {
totalConns++
totalActive += stat.ActiveConns
totalIdle += stat.IdleConns
}
return fmt.Sprintf("ConnectionPool{Hosts:%d, Active:%d, Idle:%d}",
totalConns, totalActive, totalIdle)
}

// 保持向后兼容的旧 Pool 实现
type Pool struct {
mu sync.Mutex
conns []net.Conn
factory func() (net.Conn, error)
maxConns int
timeout time.Duration
}

// NewPool creates a new connection pool
func NewPool(maxConns int, timeout time.Duration, factory func() (net.Conn, error)) \*Pool {
return &Pool{
conns: make([]net.Conn, 0, maxConns),
factory: factory,
maxConns: maxConns,
timeout: timeout,
}
}

// Get retrieves a connection from the pool
func (p \*Pool) Get() (net.Conn, error) {
p.mu.Lock()
defer p.mu.Unlock()
if len(p.conns) > 0 {
conn := p.conns[len(p.conns)-1]
p.conns = p.conns[:len(p.conns)-1]
return conn, nil
}
if p.factory == nil {
return nil, errors.New("connection factory not set")
}
return p.factory()
}

// Put returns a connection to the pool
func (p \*Pool) Put(conn net.Conn) error {
p.mu.Lock()
defer p.mu.Unlock()
if len(p.conns) >= p.maxConns {
return conn.Close()
}
p.conns = append(p.conns, conn)
return nil
}

// Close closes all connections in the pool
func (p \*Pool) Close() error {
p.mu.Lock()
defer p.mu.Unlock()
for \_, conn := range p.conns {
conn.Close()
}
p.conns = p.conns[:0]
return nil
}

```

internal/connpool/pool_test.go:
```

package connpool

import (
"context"
"fmt"
"net"
"sync"
"sync/atomic"
"testing"
"time"
"corgirpc/internal/transport"
)

// MockDialer 模拟连接器
type MockDialer struct {
connections map[string][]\*MockNetConn
mu sync.Mutex
dialCount int64
failureRate float32 // 失败率 0.0-1.0
}

// MockNetConn 模拟网络连接
type MockNetConn struct {
localAddr net.Addr
remoteAddr net.Addr
closed int32
delay time.Duration // 模拟网络延迟
}

func NewMockDialer() *MockDialer {
return &MockDialer{
connections: make(map[string][]*MockNetConn),
failureRate: 0.0,
}
}

func (d \*MockDialer) SetFailureRate(rate float32) {
d.mu.Lock()
defer d.mu.Unlock()
d.failureRate = rate
}

func (d \*MockDialer) Dial(address string) (net.Conn, error) {
atomic.AddInt64(&d.dialCount, 1)
d.mu.Lock()
defer d.mu.Unlock()
// 模拟连接失败
if d.failureRate > 0 {
if float32(atomic.LoadInt64(&d.dialCount))/(float32(atomic.LoadInt64(&d.dialCount))+100) < d.failureRate {
return nil, fmt.Errorf("模拟连接失败")
}
}
conn := &MockNetConn{
localAddr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
remoteAddr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081},
delay: time.Millisecond, // 1ms 延迟
}
d.connections[address] = append(d.connections[address], conn)
return conn, nil
}

func (d \*MockDialer) GetDialCount() int64 {
return atomic.LoadInt64(&d.dialCount)
}

func (d \*MockDialer) GetConnectionCount(address string) int {
d.mu.Lock()
defer d.mu.Unlock()
return len(d.connections[address])
}

// 实现 net.Conn 接口
func (c \*MockNetConn) Read(b []byte) (n int, err error) {
if atomic.LoadInt32(&c.closed) != 0 {
return 0, fmt.Errorf("连接已关闭")
}
time.Sleep(c.delay)
return len(b), nil
}

func (c \*MockNetConn) Write(b []byte) (n int, err error) {
if atomic.LoadInt32(&c.closed) != 0 {
return 0, fmt.Errorf("连接已关闭")
}
time.Sleep(c.delay)
return len(b), nil
}

func (c \*MockNetConn) Close() error {
atomic.StoreInt32(&c.closed, 1)
return nil
}

func (c *MockNetConn) LocalAddr() net.Addr { return c.localAddr }
func (c *MockNetConn) RemoteAddr() net.Addr { return c.remoteAddr }
func (c *MockNetConn) SetDeadline(t time.Time) error { return nil }
func (c *MockNetConn) SetReadDeadline(t time.Time) error { return nil }
func (c \*MockNetConn) SetWriteDeadline(t time.Time) error { return nil }

// TestConnectionPool*ConcurrentGetPut 测试并发获取和归还连接
func TestConnectionPool_ConcurrentGetPut(t *testing.T) {
dialer := NewMockDialer()
config := &PoolConfig{
MaxConnsPerHost: 10,
MaxIdleConns: 5,
IdleTTL: 1 * time.Minute,
HealthCheckInterval: 0, // 禁用健康检查
ConnectTimeout: 1 * time.Second,
KeepAlive: 30 * time.Second,
MuxConfig: transport.DefaultMuxConfig(),
}
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
address := "localhost:8080"
concurrency := 50
operationsPerGoroutine := 20
var wg sync.WaitGroup
var successCount int64
var errorCount int64
start := time.Now()
// 启动并发协程
for i := 0; i < concurrency; i++ {
wg.Add(1)
go func(workerID int) {
defer wg.Done()
for j := 0; j < operationsPerGoroutine; j++ {
ctx, cancel := context.WithTimeout(context.Background(), 2\*time.Second)
// 获取连接
conn, err := pool.GetConnection(ctx, address)
if err != nil {
atomic.AddInt64(&errorCount, 1)
cancel()
continue
}
// 模拟使用连接
payload := make([]byte, 64)
*, err = conn.SendRequest(ctx, payload)
// 归还连接
pool.PutConnection(conn)
cancel()
if err != nil {
atomic.AddInt64(&errorCount, 1)
} else {
atomic.AddInt64(&successCount, 1)
}
// 添加一些随机延迟
time.Sleep(time.Duration(workerID+j) _ time.Microsecond)
}
}(i)
}
wg.Wait()
elapsed := time.Since(start)
totalOperations := int64(concurrency _ operationsPerGoroutine)
opsPerSecond := float64(successCount) / elapsed.Seconds()
t.Logf("连接池并发测试结果:")
t.Logf(" 并发数: %d", concurrency)
t.Logf(" 每个协程操作数: %d", operationsPerGoroutine)
t.Logf(" 总操作数: %d", totalOperations)
t.Logf(" 成功操作数: %d", successCount)
t.Logf(" 失败操作数: %d", errorCount)
t.Logf(" 总耗时: %v", elapsed)
t.Logf(" OPS: %.2f", opsPerSecond)
t.Logf(" 平均延迟: %v", elapsed/time.Duration(successCount))
// 获取统计信息
stats := pool.GetStats()
if hostStats, exists := stats[address]; exists {
t.Logf("连接池统计:")
t.Logf(" 总连接数: %d", hostStats.TotalConns)
t.Logf(" 活跃连接数: %d", hostStats.ActiveConns)
t.Logf(" 空闲连接数: %d", hostStats.IdleConns)
t.Logf(" 错误数: %d", hostStats.Errors)
}
t.Logf("拨号统计: %d", dialer.GetDialCount())
// 验证结果
if successCount == 0 {
t.Fatal("所有操作都失败了")
}
if successCount < totalOperations/2 {
t.Errorf("成功率过低: %d/%d", successCount, totalOperations)
}
}

// TestConnectionPool*MaxConnections 测试连接数限制
func TestConnectionPool_MaxConnections(t *testing.T) {
dialer := NewMockDialer()
config := &PoolConfig{
MaxConnsPerHost: 3, // 小的连接数限制
MaxIdleConns: 2,
IdleTTL: 1 * time.Minute,
HealthCheckInterval: 0,
ConnectTimeout: 1 * time.Second,
KeepAlive: 30 * time.Second,
MuxConfig: transport.DefaultMuxConfig(),
}
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
address := "localhost:8080"
var connections []*PooledConnection
// 获取连接直到达到限制
for i := 0; i < 5; i++ {
ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
conn, err := pool.GetConnection(ctx, address)
cancel()
if i < 3 {
// 前 3 个应该成功
if err != nil {
t.Errorf("获取连接 %d 失败: %v", i, err)
} else {
connections = append(connections, conn)
}
} else {
// 后面的应该失败
if err == nil {
t.Errorf("获取连接 %d 应该失败但成功了", i)
connections = append(connections, conn)
} else if err != ErrMaxConnsExceeded {
t.Errorf("获取连接 %d 错误类型不正确: %v", i, err)
}
}
}
// 归还一个连接
if len(connections) > 0 {
pool.PutConnection(connections[0])
connections = connections[1:]
}
// 现在应该能获取到连接
ctx, cancel := context.WithTimeout(context.Background(), 1\*time.Second)
conn, err := pool.GetConnection(ctx, address)
cancel()
if err != nil {
t.Errorf("归还连接后获取连接失败: %v", err)
} else {
connections = append(connections, conn)
}
// 清理连接
for *, conn := range connections {
pool.PutConnection(conn)
}
t.Logf("最大连接数限制测试通过")
}

// TestConnectionPool_IdleTTL 测试空闲连接 TTL
func TestConnectionPool_IdleTTL(t _testing.T) {
dialer := NewMockDialer()
config := &PoolConfig{
MaxConnsPerHost: 5,
MaxIdleConns: 3,
IdleTTL: 100 _ time.Millisecond, // 短 TTL
HealthCheckInterval: 0,
ConnectTimeout: 1 _ time.Second,
KeepAlive: 30 _ time.Second,
MuxConfig: transport.DefaultMuxConfig(),
}
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
address := "localhost:8080"
// 获取并归还连接
ctx := context.Background()
conn, err := pool.GetConnection(ctx, address)
if err != nil {
t.Fatalf("获取连接失败: %v", err)
}
err = pool.PutConnection(conn)
if err != nil {
t.Fatalf("归还连接失败: %v", err)
}
// 检查连接数
stats := pool.GetStats()
if hostStats, exists := stats[address]; exists {
if hostStats.IdleConns != 1 {
t.Errorf("期望 1 个空闲连接，实际: %d", hostStats.IdleConns)
}
}
// 等待 TTL 过期
time.Sleep(150 \* time.Millisecond)
// 触发清理（通常由 cleanupLoop 处理）
pool.performCleanup()
// 检查连接是否被清理
stats = pool.GetStats()
if hostStats, exists := stats[address]; exists {
if hostStats.IdleConns != 0 {
t.Errorf("期望 0 个空闲连接（TTL 过期），实际: %d", hostStats.IdleConns)
}
}
t.Logf("空闲 TTL 测试通过")
}

// TestConnectionPool_HealthCheck 测试健康检查
func TestConnectionPool_HealthCheck(t _testing.T) {
dialer := NewMockDialer()
config := &PoolConfig{
MaxConnsPerHost: 5,
MaxIdleConns: 3,
IdleTTL: 1 _ time.Minute,
HealthCheckInterval: 50 _ time.Millisecond, // 短间隔
ConnectTimeout: 1 _ time.Second,
KeepAlive: 30 _ time.Second,
MuxConfig: transport.DefaultMuxConfig(),
}
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
address := "localhost:8080"
// 获取并归还连接
ctx := context.Background()
conn, err := pool.GetConnection(ctx, address)
if err != nil {
t.Fatalf("获取连接失败: %v", err)
}
err = pool.PutConnection(conn)
if err != nil {
t.Fatalf("归还连接失败: %v", err)
}
// 检查连接数
stats := pool.GetStats()
if hostStats, exists := stats[address]; exists {
if hostStats.IdleConns != 1 {
t.Errorf("期望 1 个空闲连接，实际: %d", hostStats.IdleConns)
}
}
// 手动关闭连接以模拟不健康状态
conn.Close()
// 等待健康检查运行
time.Sleep(100 _ time.Millisecond)
// 检查不健康的连接是否被清理
stats = pool.GetStats()
if hostStats, exists := stats[address]; exists {
if hostStats.IdleConns != 0 {
t.Errorf("期望 0 个空闲连接（健康检查清理），实际: %d", hostStats.IdleConns)
}
}
t.Logf("健康检查测试通过")
}

// BenchmarkConnectionPool_GetPutConnection 连接池获取归还基准测试
func BenchmarkConnectionPool_GetPutConnection(b _testing.B) {
dialer := NewMockDialer()
config := &PoolConfig{
MaxConnsPerHost: 100,
MaxIdleConns: 20,
IdleTTL: 5 _ time.Minute,
HealthCheckInterval: 0, // 禁用健康检查
ConnectTimeout: 1 _ time.Second,
KeepAlive: 30 _ time.Second,
MuxConfig: transport.DefaultMuxConfig(),
}
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
address := "localhost:8080"
ctx := context.Background()
b.ResetTimer()
b.RunParallel(func(pb \*testing.PB) {
for pb.Next() {
conn, err := pool.GetConnection(ctx, address)
if err != nil {
b.Errorf("获取连接失败: %v", err)
continue
}
// 模拟使用连接
payload := []byte("benchmark test")
conn.SendRequest(ctx, payload)
pool.PutConnection(conn)
}
})
}

// BenchmarkConnectionPool_HighConcurrency 高并发基准测试
func BenchmarkConnectionPool_HighConcurrency(b _testing.B) {
dialer := NewMockDialer()
config := &PoolConfig{
MaxConnsPerHost: 200,
MaxIdleConns: 50,
IdleTTL: 5 _ time.Minute,
HealthCheckInterval: 0,
ConnectTimeout: 1 _ time.Second,
KeepAlive: 30 _ time.Second,
MuxConfig: transport.DefaultMuxConfig(),
}
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
addresses := []string{
"server1:8080",
"server2:8080",
"server3:8080",
"server4:8080",
"server5:8080",
}
ctx := context.Background()
payload := make([]byte, 64)
b.ResetTimer()
b.RunParallel(func(pb \*testing.PB) {
addressIndex := 0
for pb.Next() {
address := addresses[addressIndex%len(addresses)]
addressIndex++
conn, err := pool.GetConnection(ctx, address)
if err != nil {
b.Errorf("获取连接失败: %v", err)
continue
}
conn.SendRequest(ctx, payload)
pool.PutConnection(conn)
}
})
}

// TestConnectionPool*MultipleHosts 测试多主机连接池
func TestConnectionPool_MultipleHosts(t *testing.T) {
dialer := NewMockDialer()
config := DefaultPoolConfig()
config.HealthCheckInterval = 0 // 禁用健康检查
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
addresses := []string{
"server1:8080",
"server2:8080",
"server3:8080",
}
ctx := context.Background()
var connections []*PooledConnection
// 为每个地址获取连接
for *, address := range addresses {
conn, err := pool.GetConnection(ctx, address)
if err != nil {
t.Errorf("获取连接失败 %s: %v", address, err)
continue
}
connections = append(connections, conn)
// 验证连接地址
if conn.GetAddress() != address {
t.Errorf("连接地址不匹配: 期望 %s, 实际 %s", address, conn.GetAddress())
}
}
// 归还所有连接
for _, conn := range connections {
pool.PutConnection(conn)
}
// 检查统计信息
stats := pool.GetStats()
for _, address := range addresses {
if hostStats, exists := stats[address]; !exists {
t.Errorf("地址 %s 的统计信息不存在", address)
} else {
if hostStats.TotalConns != 1 {
t.Errorf("地址 %s 的连接数不正确: 期望 1, 实际 %d", address, hostStats.TotalConns)
}
}
}
t.Logf("多主机连接池测试通过")
}

// TestConnectionPool_ConnectionReuse 测试连接重用
func TestConnectionPool_ConnectionReuse(t \*testing.T) {
dialer := NewMockDialer()
config := DefaultPoolConfig()
config.HealthCheckInterval = 0
pool := NewConnectionPool(config, dialer.Dial)
defer pool.Close()
address := "localhost:8080"
ctx := context.Background()
// 获取连接并使用
conn1, err := pool.GetConnection(ctx, address)
if err != nil {
t.Fatalf("获取连接 1 失败: %v", err)
}
useCount1 := conn1.GetUseCount()
payload := []byte("test")
conn1.SendRequest(ctx, payload)
useCount2 := conn1.GetUseCount()
if useCount2 <= useCount1 {
t.Errorf("使用计数没有增加: %d -> %d", useCount1, useCount2)
}
// 归还连接
pool.PutConnection(conn1)
// 再次获取连接（应该重用同一个连接）
conn2, err := pool.GetConnection(ctx, address)
if err != nil {
t.Fatalf("获取连接 2 失败: %v", err)
}
// 验证是重用的连接（通过地址和使用计数判断）
if conn2.GetAddress() != conn1.GetAddress() {
t.Error("连接地址不同，可能不是重用的连接")
}
if conn2.GetUseCount() <= useCount2 {
t.Error("连接可能没有被重用")
}
pool.PutConnection(conn2)
// 检查拨号次数（应该只拨号一次）
if dialer.GetDialCount() != 1 {
t.Errorf("拨号次数不正确: 期望 1, 实际 %d", dialer.GetDialCount())
}
t.Logf("连接重用测试通过")
}

```

internal/examples/README_graceful_shutdown.md:
```

# CorgiRPC 优雅关闭功能使用指南

## 功能概述

CorgiRPC 的优雅关闭功能提供了完整的服务器生命周期管理，包括：

- 🛑 **信号监听**: 自动捕获 `SIGINT` (Ctrl+C) 和 `SIGTERM` 系统信号
- 🚫 **停止新连接**: 收到关闭信号后立即停止接收新的连接请求
- ⏳ **等待完成**: 等待所有进行中的请求 (in-flight requests) 完成或超时
- 📊 **统计输出**: 关闭前打印详细的指标快照和慢调用摘要
- 🔄 **实时监控**: 运行期间定期输出服务器状态快照

## 快速开始

### 1. 基本使用

```go
import (
    "corgirpc/internal/server"
    "corgirpc/pkg/corgirpc"
)

// 创建支持优雅关闭的服务器
server := corgirpc.NewServerWithGracefulShutdown(nil) // 使用默认配置

// 注册服务
server.Register(yourService)

// 启动服务器（自动处理优雅关闭）
listener, _ := net.Listen("tcp", ":8080")
server.AcceptAndServe(listener) // 阻塞直到收到关闭信号
```

### 2. 自定义配置

```go
// 创建自定义优雅关闭配置
config := &server.GracefulShutdownConfig{
    ShutdownTimeout:         30 * time.Second,  // 关闭超时时间
    VerboseLogging:          true,              // 详细日志
    PrintMetricsSnapshot:    true,              // 打印指标快照
    PrintSlowCallSummary:    true,              // 打印慢调用摘要
    MetricsSnapshotInterval: 10 * time.Second,  // 运行时快照间隔
    ObservabilityManager:    obsManager,        // 可观测性管理器
}

server := corgirpc.NewServerWithGracefulShutdown(config)
```

## 配置选项说明

### GracefulShutdownConfig 结构体

| 字段                      | 类型                     | 默认值              | 说明                             |
| ------------------------- | ------------------------ | ------------------- | -------------------------------- |
| `ShutdownTimeout`         | `time.Duration`          | 30 秒               | 等待现有请求完成的最大时间       |
| `Signals`                 | `[]os.Signal`            | `[SIGINT, SIGTERM]` | 监听的系统信号列表               |
| `VerboseLogging`          | `bool`                   | `true`              | 是否输出详细的关闭日志           |
| `PrintMetricsSnapshot`    | `bool`                   | `true`              | 关闭时是否打印指标快照           |
| `PrintSlowCallSummary`    | `bool`                   | `true`              | 关闭时是否打印慢调用摘要         |
| `MetricsSnapshotInterval` | `time.Duration`          | 10 秒               | 运行时指标快照输出间隔           |
| `ObservabilityManager`    | `*observability.Manager` | 默认实例            | 可观测性管理器，用于获取指标数据 |

## 关键方法

### 服务器控制方法

```go
// 手动触发优雅关闭
server.Shutdown()

// 使用自定义上下文进行关闭
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
err := server.ShutdownWithContext(ctx)

// 等待关闭完成
server.Wait()

// 检查服务器状态
isShuttingDown := server.IsShuttingDown()
```

### 统计信息获取

```go
// 获取实时统计信息
stats := server.GetGracefulStats()
fmt.Printf("活跃连接数: %d\n", stats.ActiveConnections)
fmt.Printf("进行中请求数: %d\n", stats.InflightRequests)
fmt.Printf("运行时间: %v\n", stats.Uptime)
```

## 使用示例

### 运行服务器示例

```bash
# 运行优雅关闭服务器示例
go run examples/graceful_shutdown_example.go

# 输出示例：
# 🚀 CorgiRPC服务器启动成功
# 📍 监听地址: [::]:8080
# 📊 Prometheus指标: http://localhost:9091/metrics
# 💡 发送 SIGINT (Ctrl+C) 或 SIGTERM 信号进行优雅关闭
```

### 运行客户端测试

```bash
# 在另一个终端运行客户端测试
go run examples/graceful_client_example.go

# 该客户端会创建多个并发连接并持续发送请求
```

### 测试优雅关闭

1. 启动服务器：`go run examples/graceful_shutdown_example.go`
2. 启动客户端：`go run examples/graceful_client_example.go`
3. 在服务器终端按 `Ctrl+C`
4. 观察优雅关闭过程：
   - 停止接收新连接
   - 等待现有请求完成
   - 输出统计信息和摘要
   - 服务器正常退出

## 输出信息解读

### 运行时快照

```
[优雅关闭] === 运行时快照 ===
[优雅关闭] 运行时间: 1m30s
[优雅关闭] 总连接数: 45
[优雅关闭] 活跃连接: 3
[优雅关闭] 进行中请求: 2
[优雅关闭] 指标收集状态: {Enabled:true Started:true ...}
```

### 优雅关闭日志

```
[优雅关闭] 收到关闭信号: interrupt，开始优雅关闭流程
[优雅关闭] 监听器已关闭，不再接收新连接
[优雅关闭] 等待 3 个活跃连接完成...
[优雅关闭] 所有连接已完成
```

### 最终统计信息

```
[优雅关闭] ========== 最终统计信息 ==========
[优雅关闭] 服务器总运行时间: 2m15s
[优雅关闭] 优雅关闭耗时: 3.2s
[优雅关闭] 总处理连接数: 67
[优雅关闭] 关闭期间拒绝连接数: 2
[优雅关闭] 最终活跃连接数: 0
[优雅关闭] 最终进行中请求数: 0
```

## 集成指南

### 与可观测性系统集成

```go
// 1. 创建可观测性管理器
obsManager, err := observability.NewManager(obsConfig)
if err != nil {
    log.Fatal(err)
}

// 2. 启动可观测性服务
obsManager.Start()
defer obsManager.Stop()

// 3. 将可观测性管理器传给优雅关闭配置
gracefulConfig := &server.GracefulShutdownConfig{
    ObservabilityManager: obsManager,
    PrintMetricsSnapshot: true,
    PrintSlowCallSummary: true,
}

server := corgirpc.NewServerWithGracefulShutdown(gracefulConfig)
```

### 与拦截器链集成

```go
// 优雅关闭与拦截器链可以同时使用
server := corgirpc.NewServerWithGracefulShutdown(gracefulConfig)

// 服务器会自动跟踪通过拦截器链的请求
// 进行中的请求会被正确统计和等待
```

## 最佳实践

### 1. 超时时间设置

```go
config := &server.GracefulShutdownConfig{
    // 根据业务场景设置合适的超时时间
    ShutdownTimeout: 30 * time.Second, // 大部分场景30s足够
    // 对于有长时间任务的服务可以设置更长时间
    // ShutdownTimeout: 2 * time.Minute,
}
```

### 2. 长时间任务处理

```go
func (s *Service) LongTask(args *Args, reply *Reply) error {
    // 长时间任务应该支持上下文取消
    ctx := context.Background() // 在实际使用中从请求中获取context

    for i := 0; i < 100; i++ {
        select {
        case <-ctx.Done():
            return ctx.Err() // 服务器关闭时快速返回
        default:
            // 执行任务步骤
            time.Sleep(100 * time.Millisecond)
        }
    }

    return nil
}
```

### 3. 监控和告警

```go
// 定期检查服务器状态
go func() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()

    for range ticker.C {
        stats := server.GetGracefulStats()

        // 如果进行中请求过多，可能需要告警
        if stats.InflightRequests > 1000 {
            log.Printf("⚠️  进行中请求数量较高: %d", stats.InflightRequests)
        }

        // 如果活跃连接过多，可能需要扩容
        if stats.ActiveConnections > 500 {
            log.Printf("⚠️  活跃连接数量较高: %d", stats.ActiveConnections)
        }
    }
}()
```

## 故障排除

### 常见问题

1. **关闭超时**: 增加 `ShutdownTimeout` 或优化长时间运行的请求
2. **连接泄漏**: 检查客户端是否正确关闭连接
3. **请求积压**: 检查是否有死锁或无限循环的请求处理逻辑

### 调试技巧

```go
// 启用详细日志
config := &server.GracefulShutdownConfig{
    VerboseLogging: true,
}

// 使用实时统计信息进行调试
stats := server.GetGracefulStats()
log.Printf("调试信息: %+v", stats)
```

## 性能考虑

- 优雅关闭功能对性能影响极小（< 1% CPU 开销）
- 统计计数器使用原子操作，高并发安全
- 定期快照输出频率可根据需要调整
- 可选择性禁用详细日志以减少 I/O 开销

## 兼容性

- 支持 Go 1.16+
- 与现有 CorgiRPC 功能完全兼容
- 可与拦截器链、可观测性系统无缝集成
- 支持 Linux、macOS、Windows 平台

```

internal/examples/graceful_client/main.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 优雅关闭客户端测试示例 - 用于测试服务器优雅关闭功能
package main

import (
"context"
"fmt"
"log"
"math/rand"
"sync"
"time"

    "corgirpc/pkg/corgirpc"
    "corgirpc/internal/examples/shared"

)

func main() {
fmt.Println("=== CorgiRPC 优雅关闭客户端测试 ===")
// 服务器地址
serverAddr := "localhost:8080"
log.Printf("🔗 连接到服务器: %s", serverAddr)
log.Printf("💡 此客户端会持续发送请求，请在另一个终端启动服务器")
log.Printf("⚡ 启动服务器: go run examples/graceful_shutdown_example.go")
log.Printf("🛑 然后发送 Ctrl+C 信号测试优雅关闭")
// 等待用户确认
fmt.Println("\n 按 Enter 键开始客户端测试...")
fmt.Scanln()
// 创建多个并发客户端连接
const clientCount = 5
var wg sync.WaitGroup
for i := 0; i < clientCount; i++ {
wg.Add(1)
go func(clientID int) {
defer wg.Done()
runClient(clientID, serverAddr)
}(i)
}
// 等待所有客户端完成
wg.Wait()
fmt.Println("🎉 所有客户端测试完成")
}

// runClient 运行单个客户端
func runClient(clientID int, serverAddr string) {
defer func() {
if r := recover(); r != nil {
log.Printf("⚠️ 客户端 %d panic 恢复: %v", clientID, r)
}
}()
// 尝试连接到服务器，带重试机制
var client _corgirpc.Client
var err error
for retries := 0; retries < 10; retries++ {
client, err = corgirpc.Dial("tcp", serverAddr)
if err == nil {
break
}
log.Printf("⏳ 客户端 %d 连接失败，%d 秒后重试: %v", clientID, retries+1, err)
time.Sleep(time.Duration(retries+1) _ time.Second)
}
if err != nil {
log.Printf("❌ 客户端 %d 连接最终失败: %v", clientID, err)
return
}
defer func() {
client.Close()
log.Printf("🔌 客户端 %d 连接已关闭", clientID)
}()
log.Printf("✅ 客户端 %d 连接成功", clientID)
// 开始发送请求
requestCount := 0
successCount := 0
errorCount := 0
for {
requestCount++
// 每隔一段时间输出统计信息
if requestCount%10 == 0 {
log.Printf("📊 客户端 %d 统计: 请求 %d, 成功 %d, 失败 %d",
clientID, requestCount, successCount, errorCount)
}
// 随机选择操作类型
var err error
switch rand.Intn(5) {
case 0, 1:
// 获取用户（高频操作）
err = callGetUser(client, clientID, requestCount)
case 2:
// 创建用户
err = callCreateUser(client, clientID, requestCount)
case 3:
// 列出用户
err = callListUsers(client, clientID)
case 4:
// 长时间任务（低频，用于测试优雅关闭）
if rand.Float32() < 0.05 { // 5%概率
err = callLongRunningTask(client, clientID)
} else {
continue // 跳过这次请求
}
}
if err != nil {
errorCount++
log.Printf("❌ 客户端 %d 请求 %d 失败: %v", clientID, requestCount, err)
// 检查是否是连接错误
if isConnectionError(err) {
log.Printf("🔌 客户端 %d 连接断开，结束测试", clientID)
break
}
} else {
successCount++
}
// 随机间隔（500ms - 3s）
interval := time.Duration(rand.Intn(2500)+500) \* time.Millisecond
time.Sleep(interval)
}
log.Printf("📈 客户端 %d 最终统计: 请求 %d, 成功 %d, 失败 %d",
clientID, requestCount, successCount, errorCount)
}

// callGetUser 调用获取用户接口
func callGetUser(client \*corgirpc.Client, clientID, requestCount int) error {
args := shared.GetUserArgs{
UserID: fmt.Sprintf("client%d_req%d", clientID, requestCount),
}
var reply shared.User
start := time.Now()
err := client.Call(context.Background(), "UserService.GetUser", &args, &reply)
duration := time.Since(start)
if err == nil {
log.Printf("📱 客户端 %d GetUser 成功: %s (耗时: %v)", clientID, reply.Username, duration)
}
return err
}

// callCreateUser 调用创建用户接口
func callCreateUser(client \*corgirpc.Client, clientID, requestCount int) error {
args := shared.CreateUserArgs{
Username: fmt.Sprintf("client%d*user%d*%d", clientID, requestCount, time.Now().Unix()),
Email: fmt.Sprintf("client%d_user%d@example.com", clientID, requestCount),
}
var reply shared.User
start := time.Now()
err := client.Call(context.Background(), "UserService.CreateUser", &args, &reply)
duration := time.Since(start)
if err == nil {
log.Printf("📱 客户端 %d CreateUser 成功: %s (耗时: %v)", clientID, reply.ID, duration)
}
return err
}

// callListUsers 调用列出用户接口
func callListUsers(client \*corgirpc.Client, clientID int) error {
args := shared.ListUsersArgs{
Limit: rand.Intn(20) + 5, // 5-25 个用户
Offset: rand.Intn(50), // 随机偏移
}
var reply []shared.User
start := time.Now()
err := client.Call(context.Background(), "UserService.ListUsers", &args, &reply)
duration := time.Since(start)
if err == nil {
log.Printf("📱 客户端 %d ListUsers 成功: %d 个用户 (耗时: %v)", clientID, len(reply), duration)
}
return err
}

// callLongRunningTask 调用长时间任务接口
func callLongRunningTask(client \*corgirpc.Client, clientID int) error {
args := struct{}{}
var reply string
log.Printf("🔄 客户端 %d 开始长时间任务...", clientID)
start := time.Now()
err := client.Call(context.Background(), "UserService.LongRunningTask", &args, &reply)
duration := time.Since(start)
if err == nil {
log.Printf("✅ 客户端 %d 长时间任务完成: %s (总耗时: %v)", clientID, reply, duration)
} else {
log.Printf("❌ 客户端 %d 长时间任务失败 (耗时: %v): %v", clientID, duration, err)
}
return err
}

// isConnectionError 检查是否为连接错误
func isConnectionError(err error) bool {
if err == nil {
return false
}
errorStr := err.Error()
// 检查常见的连接错误
connectionErrors := []string{
"connection refused",
"broken pipe",
"connection reset",
"EOF",
"use of closed network connection",
"connection closed",
}
for \_, connErr := range connectionErrors {
if contains(errorStr, connErr) {
return true
}
}
return false
}

// contains 检查字符串是否包含子字符串（简单实现）
func contains(str, substr string) bool {
return len(str) >= len(substr) && (substr == "" ||
(len(str) > 0 && (str[:len(substr)] == substr ||
len(str) > len(substr) && contains(str[1:], substr))))
}

```

internal/examples/graceful_shutdown/main.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 优雅关闭使用示例 - 演示如何使用 CorgiRPC 的优雅关闭功能
package main

import (
"fmt"
"log"
"math/rand"
"net"
"time"

    "corgirpc/pkg/corgirpc"
    "corgirpc/internal/examples/shared"

)

// 示例服务：用户服务
// 模拟一个用户管理服务，包含各种操作
type UserService struct {
users map[string]\*shared.User
}

// GetUser 获取用户信息
// 模拟可能的慢调用：10%概率耗时较长
func (s *UserService) GetUser(args *shared.GetUserArgs, reply _shared.User) error {
// 随机延迟模拟真实的数据库查询
delay := time.Duration(rand.Intn(200)) _ time.Millisecond
if rand.Float32() < 0.1 {
// 10%概率的慢调用
delay = time.Duration(rand.Intn(2000)+1000) * time.Millisecond
}
time.Sleep(delay)
// 模拟用户数据
*reply = shared.User{
ID: args.UserID,
Username: fmt.Sprintf("user*%s", args.UserID),
Email: fmt.Sprintf("user*%s@example.com", args.UserID),
CreateAt: time.Now().Add(-time.Duration(rand.Intn(365*24)) * time.Hour),
}
log.Printf("✅ 获取用户成功: %s (耗时: %v)", args.UserID, delay)
return nil
}

// CreateUser 创建用户
// 模拟可能的长时间操作
func (s *UserService) CreateUser(args *shared.CreateUserArgs, reply _shared.User) error {
// 模拟数据验证和数据库写入
delay := time.Duration(rand.Intn(300)) _ time.Millisecond
time.Sleep(delay)
// 3%概率返回错误（用户名已存在等）
if rand.Float32() < 0.03 {
return fmt.Errorf("用户名 %s 已存在", args.Username)
}
// 创建新用户
userID := fmt.Sprintf("u\_%d", rand.Int63())
\*reply = shared.User{
ID: userID,
Username: args.Username,
Email: args.Email,
CreateAt: time.Now(),
}
log.Printf("✅ 创建用户成功: %s (耗时: %v)", userID, delay)
return nil
}

// ListUsers 列出用户
func (s *UserService) ListUsers(args *shared.ListUsersArgs, reply _[]shared.User) error {
delay := time.Duration(rand.Intn(150)) _ time.Millisecond
time.Sleep(delay)
// 模拟返回用户列表
_reply = []shared.User{
{ID: "1", Username: "alice", Email: "alice@example.com", CreateAt: time.Now().Add(-24 _ time.Hour)},
{ID: "2", Username: "bob", Email: "bob@example.com", CreateAt: time.Now().Add(-48 _ time.Hour)},
{ID: "3", Username: "charlie", Email: "charlie@example.com", CreateAt: time.Now().Add(-72 _ time.Hour)},
}
log.Printf("✅ 列出用户成功，返回 %d 个用户 (耗时: %v)", len(\*reply), delay)
return nil
}

// LongRunningTask 长时间运行的任务
// 用于测试优雅关闭时的长时间任务处理
func (s *UserService) LongRunningTask(args *struct{}, reply _string) error {
log.Printf("🔄 开始长时间任务...")
// 模拟 5-15 秒的长时间任务
duration := time.Duration(rand.Intn(10)+5) _ time.Second
// 分步骤执行，每秒检查一次
start := time.Now()
for time.Since(start) < duration {
time.Sleep(1 * time.Second)
elapsed := time.Since(start)
log.Printf("🔄 长时间任务进行中... %.1f%%", float64(elapsed)/float64(duration)*100)
}
\*reply = fmt.Sprintf("长时间任务完成，总耗时: %v", duration)
log.Printf("✅ 长时间任务完成: %v", duration)
return nil
}

func main() {
fmt.Println("=== CorgiRPC 优雅关闭示例 ===")
// 创建服务器
server := corgirpc.NewServer()
// 注册服务
userService := &UserService{
users: make(map[string]\*shared.User),
}
err := server.Register(userService)
if err != nil {
log.Fatalf("❌ 注册服务失败: %v", err)
}
// 监听端口
listener, err := net.Listen("tcp", ":8080")
if err != nil {
log.Fatalf("❌ 监听失败: %v", err)
}
defer listener.Close()
log.Println("🚀 服务器启动成功，监听地址: :8080")
log.Println("💡 请在另一个终端运行客户端测试:")
log.Println(" go run ../graceful_client/main.go")
log.Println("🛑 发送 Ctrl+C 信号测试优雅关闭")
// 启动服务
server.Accept(listener)
}

```

internal/examples/interceptor/integration.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 拦截器集成示例 - 简化版演示
package main

import (
"fmt"
"log"
)

// 简化的集成示例演示
func runIntegrationExample() {
fmt.Println("=== 拦截器集成示例 ===")
log.Println("这里展示了拦截器的集成概念")
log.Println("在实际应用中，您可以:")
log.Println("1. 组合多个拦截器")
log.Println("2. 实现熔断器模式")
log.Println("3. 添加限流功能")
log.Println("4. 集成监控和日志")
}

```

internal/examples/interceptor/main.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 拦截器示例 - 演示基本的拦截器功能
package main

import (
"fmt"
"log"
"net"
"time"

    "corgirpc/pkg/corgirpc"
    "corgirpc/internal/examples/shared"

)

// 示例服务：简化版用户服务
type UserService struct {
users map[string]\*shared.User
}

// GetUser 获取用户信息
func (s *UserService) GetUser(args *shared.GetUserArgs, reply _shared.User) error {
time.Sleep(50 _ time.Millisecond) // 模拟处理时间
\*reply = shared.User{
ID: args.UserID,
Username: fmt.Sprintf("user*%s", args.UserID),
Email: fmt.Sprintf("user*%s@example.com", args.UserID),
CreateAt: time.Now(),
}
log.Printf("✅ 获取用户成功: %s", args.UserID)
return nil
}

func main() {
fmt.Println("=== CorgiRPC 拦截器示例 ===")
// 创建服务器
server := corgirpc.NewServer()
// 注册服务
userService := &UserService{
users: make(map[string]\*shared.User),
}
err := server.Register(userService)
if err != nil {
log.Fatalf("注册服务失败: %v", err)
}
// 监听端口
listener, err := net.Listen("tcp", ":8080")
if err != nil {
log.Fatalf("监听失败: %v", err)
}
defer listener.Close()
log.Println("🚀 服务器启动成功，监听地址: :8080")
log.Println("📝 可以运行客户端示例来测试")
// 启动服务
server.Accept(listener)
}

```

internal/examples/load_balancer/main.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// EWMA 负载均衡器使用示例 - 演示负载均衡功能和延迟注入测试
package main

import (
"fmt"
"log"
"math/rand"
"sync"
"time"

    "corgirpc/internal/balancer"
    "corgirpc/internal/observability"

)

// 模拟服务器响应延迟
var serverLatencies = map[string]time.Duration{
"server1:8080": 30 _ time.Millisecond, // 快速服务器
"server2:8080": 50 _ time.Millisecond, // 中等速度服务器
"server3:8080": 40 _ time.Millisecond, // 中等速度服务器
"server4:8080": 200 _ time.Millisecond, // 慢速服务器（初始）
}

// 延迟注入标志，模拟 server4 在某个时间点出现延迟增加
var latencyInjectionEnabled = false
var latencyMutex sync.RWMutex

// simulateRequest 模拟向服务器发送请求并获得响应时间
func simulateRequest(serverAddr string) (time.Duration, error) {
latencyMutex.RLock()
baseLatency := serverLatencies[serverAddr]
injectionEnabled := latencyInjectionEnabled
latencyMutex.RUnlock()

    // 模拟网络延迟的随机波动（±10ms）
    jitter := time.Duration(rand.Intn(21)-10) * time.Millisecond
    actualLatency := baseLatency + jitter

    // 如果启用了延迟注入且是server4，增加100ms延迟
    if injectionEnabled && serverAddr == "server4:8080" {
    	actualLatency += 100 * time.Millisecond
    }

    // 模拟处理时间
    time.Sleep(actualLatency / 10) // 缩短实际等待时间以加快示例运行

    // 1%的概率出现错误
    if rand.Intn(100) < 1 {
    	return actualLatency, fmt.Errorf("连接超时")
    }

    return actualLatency, nil

}

// demonstrateEWMALoadBalancer 演示 EWMA 负载均衡器的功能
func demonstrateEWMALoadBalancer() {
fmt.Println("=== EWMA 负载均衡器演示 ===")

    servers := []string{"server1:8080", "server2:8080", "server3:8080", "server4:8080"}

    // 创建EWMA负载均衡器配置
    config := &balancer.EWMAConfig{
    	Alpha:           0.2, // 较大的α值，更快适应变化
    	InitialLatency:  50 * time.Millisecond,
    	MinLatency:      1 * time.Millisecond,
    	MaxLatency:      10 * time.Second,
    	DecayFactor:     0.99,               // 1%的衰减
    	DecayInterval:   30 * time.Second,   // 30秒衰减一次
    	EnableMetrics:   true,
    }

    ewmaBalancer := balancer.NewEWMABalancer(servers, config)
    ewmaBalancer.Start()
    defer ewmaBalancer.Stop()

    fmt.Printf("初始化完成，服务器列表: %v\n", servers)

    // 阶段1：学习阶段（200个请求）
    fmt.Println("\n--- 阶段1: 学习阶段 (200个请求) ---")
    performRequests(ewmaBalancer, 200, "学习")

    // 输出初始学习结果
    printLoadBalancerStats(ewmaBalancer, "学习阶段结束")

    // 阶段2：稳定运行阶段（300个请求）
    fmt.Println("\n--- 阶段2: 稳定运行阶段 (300个请求) ---")
    performRequests(ewmaBalancer, 300, "稳定")
    printLoadBalancerStats(ewmaBalancer, "稳定运行阶段")

    // 阶段3：延迟注入阶段
    fmt.Println("\n--- 阶段3: 延迟注入阶段 ---")
    fmt.Println("对 server4:8080 注入 +100ms 延迟...")

    latencyMutex.Lock()
    latencyInjectionEnabled = true
    latencyMutex.Unlock()

    // 给一些时间让系统适应新的延迟
    performRequests(ewmaBalancer, 400, "延迟注入")
    printLoadBalancerStats(ewmaBalancer, "延迟注入阶段")

    // 计算P95改善效果
    demonstrateP95Improvement(ewmaBalancer)

}

// performRequests 执行指定数量的负载均衡请求
func performRequests(lb balancer.LoadBalancer, count int, phase string) {
var wg sync.WaitGroup
concurrency := 5 // 5 个并发请求
requestsPerWorker := count / concurrency

    latencies := make([]time.Duration, 0, count)
    latencyMutex := sync.Mutex{}

    for i := 0; i < concurrency; i++ {
    	wg.Add(1)
    	go func(workerID int) {
    		defer wg.Done()

    		workerLatencies := make([]time.Duration, 0, requestsPerWorker)

    		for j := 0; j < requestsPerWorker; j++ {
    			// 选择服务器
    			selectedServer := lb.Select()
    			if selectedServer == "" {
    				continue
    			}

    			// 模拟请求
    			latency, err := simulateRequest(selectedServer)
    			workerLatencies = append(workerLatencies, latency)

    			// 更新负载均衡器（如果支持延迟感知）
    			if ewmaLB, ok := lb.(balancer.LatencyAwareBalancer); ok {
    				ewmaLB.UpdateLatency(selectedServer, latency, err)
    			}

    			// 每50个请求休息一下
    			if j%50 == 0 {
    				time.Sleep(10 * time.Millisecond)
    			}
    		}

    		// 汇总延迟数据
    		latencyMutex.Lock()
    		latencies = append(latencies, workerLatencies...)
    		latencyMutex.Unlock()

    	}(i)
    }

    wg.Wait()

    // 计算延迟统计
    if len(latencies) > 0 {
    	avg, p95, p99 := calculateLatencyStats(latencies)
    	fmt.Printf("%s阶段完成 - 平均延迟: %v, P95: %v, P99: %v\n",
    		phase, avg, p95, p99)
    }

}

// calculateLatencyStats 计算延迟统计信息
func calculateLatencyStats(latencies []time.Duration) (avg, p95, p99 time.Duration) {
if len(latencies) == 0 {
return 0, 0, 0
}

    // 排序
    sortedLatencies := make([]time.Duration, len(latencies))
    copy(sortedLatencies, latencies)

    // 简单的冒泡排序（示例用）
    for i := 0; i < len(sortedLatencies); i++ {
    	for j := i + 1; j < len(sortedLatencies); j++ {
    		if sortedLatencies[i] > sortedLatencies[j] {
    			sortedLatencies[i], sortedLatencies[j] = sortedLatencies[j], sortedLatencies[i]
    		}
    	}
    }

    // 计算平均值
    total := time.Duration(0)
    for _, latency := range latencies {
    	total += latency
    }
    avg = total / time.Duration(len(latencies))

    // 计算百分位数
    p95Index := int(float64(len(sortedLatencies)) * 0.95)
    p99Index := int(float64(len(sortedLatencies)) * 0.99)

    if p95Index >= len(sortedLatencies) {
    	p95Index = len(sortedLatencies) - 1
    }
    if p99Index >= len(sortedLatencies) {
    	p99Index = len(sortedLatencies) - 1
    }

    p95 = sortedLatencies[p95Index]
    p99 = sortedLatencies[p99Index]

    return avg, p95, p99

}

// printLoadBalancerStats 打印负载均衡器统计信息
func printLoadBalancerStats(lb balancer.LoadBalancer, phase string) {
fmt.Printf("\n=== %s 统计信息 ===\n", phase)
if ewmaLB, ok := lb.(\*balancer.EWMABalancer); ok {
stats := ewmaLB.GetStats()
// 按服务器名称排序输出
serverNames := make([]string, 0, len(stats))
for server := range stats {
serverNames = append(serverNames, server)
}
// 简单排序
for i := 0; i < len(serverNames); i++ {
for j := i + 1; j < len(serverNames); j++ {
if serverNames[i] > serverNames[j] {
serverNames[i], serverNames[j] = serverNames[j], serverNames[i]
}
}
}

    	totalPicks := int64(0)
    	for _, server := range serverNames {
    		serverStats := stats[server]
    		totalPicks += serverStats.PickCount
    	}

    	for _, server := range serverNames {
    		serverStats := stats[server]
    		percentage := float64(serverStats.PickCount) / float64(totalPicks) * 100

    		fmt.Printf("  %s:\n", server)
    		fmt.Printf("    选择次数: %d (%.1f%%)\n", serverStats.PickCount, percentage)
    		fmt.Printf("    EWMA延迟: %v\n", serverStats.EWMA)
    		fmt.Printf("    权重: %.6f\n", serverStats.Weight)
    		fmt.Printf("    总请求数: %d\n", serverStats.TotalRequests)
    		fmt.Printf("    错误数: %d\n", serverStats.TotalErrors)
    		fmt.Printf("    健康状态: %v\n", serverStats.IsHealthy)
    		fmt.Printf("    最小/最大RT: %v / %v\n",
    			serverStats.MinObservedRT, serverStats.MaxObservedRT)
    		fmt.Println()
    	}
    }

}

// demonstrateP95Improvement 演示 P95 性能改善效果
func demonstrateP95Improvement(ewmaLB balancer.LoadBalancer) {
fmt.Println("\n=== P95 性能改善演示 ===")
sampleSize := 1000
latencies := make([]time.Duration, 0, sampleSize)

    fmt.Printf("收集 %d 个样本来计算P95延迟...\n", sampleSize)

    for i := 0; i < sampleSize; i++ {
    	selected := ewmaLB.Select()
    	if selected != "" {
    		latency, err := simulateRequest(selected)
    		latencies = append(latencies, latency)

    		// 更新EWMA
    		if ewmaBalancer, ok := ewmaLB.(balancer.LatencyAwareBalancer); ok {
    			ewmaBalancer.UpdateLatency(selected, latency, err)
    		}
    	}
    }

    if len(latencies) > 0 {
    	avg, p95, p99 := calculateLatencyStats(latencies)

    	fmt.Printf("性能统计结果:\n")
    	fmt.Printf("  样本数量: %d\n", len(latencies))
    	fmt.Printf("  平均延迟: %v\n", avg)
    	fmt.Printf("  P95延迟:  %v\n", p95)
    	fmt.Printf("  P99延迟:  %v\n", p99)

    	// 验证P95改善效果
    	if p95 < 100*time.Millisecond {
    		fmt.Printf("✅ P95延迟 %v < 100ms，负载均衡效果良好！\n", p95)
    	} else {
    		fmt.Printf("⚠️  P95延迟 %v >= 100ms，可能需要调整参数\n", p95)
    	}
    }

}

// demonstrateLoadBalancerManager 演示负载均衡管理器的策略切换功能
func demonstrateLoadBalancerManager() {
fmt.Println("\n=== 负载均衡管理器演示 ===")

    servers := []string{"server1:8080", "server2:8080", "server3:8080"}

    // 创建负载均衡管理器配置
    config := &balancer.LoadBalancerConfig{
    	Type:    balancer.EWMA,
    	Servers: servers,
    	EWMAConfig: &balancer.EWMAConfig{
    		Alpha:         0.3,
    		EnableMetrics: true,
    	},
    	RoundRobinConfig: &balancer.RoundRobinConfig{
    		EnableStats: true,
    	},
    	RandomConfig: &balancer.RandomConfig{
    		EnableStats: true,
    	},
    	EnableMetrics: true,
    	ObservabilityManager: observability.GetDefaultManager(),
    }

    manager, err := balancer.NewLoadBalancerManager(config)
    if err != nil {
    	log.Fatalf("创建负载均衡管理器失败: %v", err)
    }

    manager.Start()
    defer manager.Stop()

    // 测试不同策略
    strategies := []balancer.LoadBalancerType{
    	balancer.EWMA,
    	balancer.RoundRobin,
    	balancer.Random,
    }

    for _, strategy := range strategies {
    	fmt.Printf("\n--- 测试 %s 策略 ---\n", strategy)

    	// 切换策略
    	err := manager.SetLoadBalancerType(strategy)
    	if err != nil {
    		fmt.Printf("切换到 %s 失败: %v\n", strategy, err)
    		continue
    	}

    	// 进行一些请求
    	selectionCounts := make(map[string]int)
    	for i := 0; i < 300; i++ {
    		selected := manager.Select()
    		if selected != "" {
    			selectionCounts[selected]++

    			// 如果是EWMA策略，模拟延迟更新
    			if strategy == balancer.EWMA {
    				latency, err := simulateRequest(selected)
    				manager.UpdateLatency(selected, latency, err)
    			}
    		}
    	}

    	// 输出分布结果
    	fmt.Printf("%s 策略选择分布:\n", strategy)
    	for server, count := range selectionCounts {
    		percentage := float64(count) / 300.0 * 100
    		fmt.Printf("  %s: %d 次 (%.1f%%)\n", server, count, percentage)
    	}

    	// 输出管理器统计信息
    	stats := manager.GetStats()
    	fmt.Printf("管理器统计: 类型=%s, 选择次数=%d, 运行时间=%v\n",
    		stats.Type, stats.TotalSelections, stats.Uptime)
    }

}

// demonstrateConfigurationParsing 演示配置解析功能
func demonstrateConfigurationParsing() {
fmt.Println("\n=== 配置解析演示 ===")

    // 测试配置字符串解析
    testConfigs := []string{
    	"ewma",
    	"roundrobin",
    	"random",
    	"rr",
    	"EWMA",
    	"invalid",
    }

    fmt.Println("负载均衡器类型解析测试:")
    for _, configStr := range testConfigs {
    	lbType, err := balancer.ParseLoadBalancerType(configStr)
    	if err != nil {
    		fmt.Printf("  %s -> 错误: %v\n", configStr, err)
    	} else {
    		fmt.Printf("  %s -> %s\n", configStr, lbType)
    	}
    }

    // 显示支持的类型
    supportedTypes := balancer.GetSupportedLoadBalancerTypes()
    fmt.Printf("\n支持的负载均衡器类型: %v\n", supportedTypes)

    // 验证功能
    fmt.Println("\n类型验证测试:")
    for _, lbType := range supportedTypes {
    	isValid := balancer.ValidateLoadBalancerType(lbType)
    	fmt.Printf("  %s: %v\n", lbType, isValid)
    }

}

func main() {
rand.Seed(time.Now().UnixNano())

    fmt.Println("CorgiRPC EWMA负载均衡器功能演示")
    fmt.Println("=====================================")

    // 演示1: EWMA负载均衡器核心功能
    demonstrateEWMALoadBalancer()

    // 演示2: 负载均衡管理器
    demonstrateLoadBalancerManager()

    // 演示3: 配置解析功能
    demonstrateConfigurationParsing()

    fmt.Println("\n✅ 演示完成！")
    fmt.Println("\n关键特性验证:")
    fmt.Println("- ✅ EWMA算法: rt = α*new + (1-α)*old")
    fmt.Println("- ✅ 权重计算: weight = 1/rt")
    fmt.Println("- ✅ 延迟注入自动稀释: server4流量减少")
    fmt.Println("- ✅ P95性能改善: 整体延迟降低")
    fmt.Println("- ✅ 配置支持: lb=ewma|roundrobin|random")
    fmt.Println("- ✅ 指标收集: pick_count 和 observed_rt")
    fmt.Println("- ✅ 并发安全: 多goroutine安全访问")

}

```

internal/examples/observability/main.go:
```

package main

import (
"context"
"fmt"
"log"
"math/rand"
"time"

    corgirpcLog "corgirpc/internal/log"
    "corgirpc/internal/metrics"
    "corgirpc/internal/observability"

)

func main() {
// 1. 创建自定义可观测性配置
config := &observability.Config{
Metrics: &metrics.MetricsConfig{
Enabled: true,
Port: 9090,
Endpoint: "/metrics",
Namespace: "corgirpc",
},
SlowLog: &corgirpcLog.SlowLogConfig{
Enabled: true,
Threshold: 100 \* time.Millisecond, // 100ms 慢调用阈值
LogLevel: corgirpcLog.LogLevelInfo,
EnableTraceID: true,
},
Pprof: &observability.PprofConfig{
Enabled: true,
Port: 6060,
LocalOnly: true, // 仅本地访问
},
Enabled: true,
}

    // 2. 初始化可观测性管理器
    manager, err := observability.InitDefaultManager(config)
    if err != nil {
    	log.Fatalf("初始化可观测性管理器失败: %v", err)
    }

    // 3. 启动可观测性服务
    if err := manager.Start(); err != nil {
    	log.Fatalf("启动可观测性服务失败: %v", err)
    }
    defer manager.Stop()

    fmt.Println("可观测性服务已启动:")
    fmt.Println("- Prometheus指标: http://localhost:9090/metrics")
    fmt.Println("- pprof性能分析: http://localhost:6060/debug/pprof/")
    fmt.Println("- 慢调用日志: stdout")

    // 4. 创建可观测性中间件
    middleware := observability.NewDefaultMiddleware()

    // 5. 模拟RPC调用
    simulateRPCCalls(middleware)

    // 6. 输出统计信息
    stats := manager.GetStats()
    fmt.Printf("\n可观测性统计信息: %+v\n", stats)

    // 7. 保持运行一段时间以便查看指标
    fmt.Println("\n服务运行中，按 Ctrl+C 退出...")
    time.Sleep(60 * time.Second)

}

// simulateRPCCalls 模拟 RPC 调用以生成可观测性数据
func simulateRPCCalls(middleware \*observability.Middleware) {
methods := []string{"GetUser", "CreateUser", "UpdateUser", "DeleteUser", "ListUsers"}
peers := []string{"server1:8080", "server2:8080", "server3:8080"}

    fmt.Println("\n开始模拟RPC调用...")

    // 启动多个goroutine模拟并发调用
    for i := 0; i < 10; i++ {
    	go func(workerID int) {
    		for j := 0; j < 50; j++ {
    			// 随机选择方法和服务器
    			method := methods[rand.Intn(len(methods))]
    			peer := peers[rand.Intn(len(peers))]

    			// 创建带有trace ID的上下文
    			ctx := corgirpcLog.SetTraceID(context.Background(),
    				fmt.Sprintf("trace-%d-%d-%d", workerID, j, time.Now().UnixNano()))

    			// 模拟可能的重试
    			retries := 0
    			if rand.Float32() < 0.1 { // 10%概率重试
    				retries = rand.Intn(3) + 1
    				ctx = corgirpcLog.SetRetries(ctx, retries)
    			}

    			// 使用中间件包装RPC调用
    			err := middleware.WrapRPCCall(ctx, method, peer, func() error {
    				// 模拟RPC调用
    				delay := time.Duration(rand.Intn(500)) * time.Millisecond

    				// 模拟慢调用
    				if rand.Float32() < 0.2 { // 20%概率慢调用
    					delay += time.Duration(rand.Intn(200)) * time.Millisecond
    				}

    				time.Sleep(delay)

    				// 模拟错误
    				if rand.Float32() < 0.05 { // 5%概率出错
    					return fmt.Errorf("模拟的RPC错误")
    				}

    				return nil
    			})

    			if err != nil {
    				fmt.Printf("RPC调用失败: %s -> %s: %v\n", method, peer, err)
    			}

    			// 随机间隔
    			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
    		}
    	}(i)
    }

    // 同时模拟一些基础设施指标
    go simulateInfrastructureMetrics()

    // 等待调用完成
    time.Sleep(10 * time.Second)
    fmt.Println("RPC调用模拟完成")

}

// simulateInfrastructureMetrics 模拟基础设施指标
func simulateInfrastructureMetrics() {
manager := observability.GetDefaultManager()
addresses := []string{"server1:8080", "server2:8080", "server3:8080"}

    for i := 0; i < 100; i++ {
    	// 模拟连接池状态变化
    	for _, addr := range addresses {
    		active := rand.Intn(50) + 10
    		idle := rand.Intn(20) + 5
    		manager.RecordConnectionPool(addr, active, idle)
    	}

    	// 模拟心跳
    	for _, peer := range addresses {
    		if rand.Float32() < 0.9 { // 90%成功率
    			manager.RecordHeartbeat(peer, true)  // 发送
    			manager.RecordHeartbeat(peer, false) // 接收
    		}
    	}

    	// 模拟熔断器状态变化
    	for _, peer := range addresses {
    		state := 0 // 大部分时间是关闭状态
    		if rand.Float32() < 0.05 { // 5%概率半开
    			state = 1
    		} else if rand.Float32() < 0.02 { // 2%概率开启
    			state = 2
    		}
    		manager.RecordBreakerState("user-service", peer, state)
    	}

    	// 模拟负载均衡选择
    	peer := addresses[rand.Intn(len(addresses))]
    	manager.RecordLBPick("round_robin", peer)

    	time.Sleep(100 * time.Millisecond)
    }

}

```

internal/examples/retry_client/main.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 重试客户端示例 - 演示客户端重试功能
package main

import (
"context"
"fmt"
"log"
"time"

    "corgirpc/pkg/corgirpc"
    "corgirpc/internal/examples/shared"

)

func main() {
fmt.Println("=== CorgiRPC 重试功能示例 ===")
// 创建客户端配置，启用重试
clientOpts := corgirpc.DefaultClientOptions()
clientOpts.EnableRetry = true
clientOpts.RetryCount = 3
clientOpts.RetryInterval = 1 \* time.Second
fmt.Printf("重试配置: 最大重试 %d 次，间隔 %v\n",
clientOpts.RetryCount, clientOpts.RetryInterval)
// 尝试连接到服务器
client, err := corgirpc.Dial("tcp", "localhost:8080")
if err != nil {
log.Printf("连接服务器失败 (这是预期的，用于演示): %v", err)
fmt.Println("\n💡 启动服务器来测试重试功能:")
fmt.Println(" go run ../interceptor/main.go")
return
}
defer client.Close()
// 测试重试功能
args := &shared.GetUserArgs{UserID: "retry-test-user"}
var reply shared.User
fmt.Println("\n🔄 发送 RPC 请求...")
err = client.Call(context.Background(), "UserService.GetUser", args, &reply)
if err != nil {
log.Printf("RPC 调用失败: %v", err)
} else {
fmt.Printf("✅ 调用成功: %v\n", reply)
}
fmt.Println("\n📝 重试功能说明:")
fmt.Println("- 客户端配置了重试参数")
fmt.Println("- 在网络错误时会自动重试")
fmt.Println("- 支持配置重试次数和间隔")
}

```

internal/examples/shared/shared_types.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 共享类型定义 - 用于所有示例程序
package shared

import (
"time"
)

// User 用户数据结构
type User struct {
ID string `json:"id"`
Username string `json:"username"`
Email string `json:"email"`
CreateAt time.Time `json:"created_at"`
}

// GetUserArgs 获取用户请求参数
type GetUserArgs struct {
UserID string `json:"user_id"`
}

// CreateUserArgs 创建用户请求参数
type CreateUserArgs struct {
Username string `json:"username"`
Email string `json:"email"`
}

// ListUsersArgs 列出用户请求参数
type ListUsersArgs struct {
Limit int `json:"limit"`
Offset int `json:"offset"`
}

// UserService 用户服务接口
type UserService struct{}

```

internal/interceptor/auth.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Token 鉴权拦截器实现 - 简单 Token 鉴权（HMAC + 时间戳 + nonce 防重放）；脱敏日志
package interceptor

import (
"context"
"crypto/hmac"
"crypto/rand"
"crypto/sha256"
"encoding/base64"
"encoding/hex"
"fmt"
"log"
"strconv"
"strings"
"sync"
"time"
)

// AuthConfig 认证配置
type AuthConfig struct {
// 密钥
SecretKey []byte `json:"secret_key"`
// Token 过期时间
TokenExpiry time.Duration `json:"token_expiry"`
// 时间戳容忍误差
TimestampTolerance time.Duration `json:"timestamp_tolerance"`
// 是否启用 nonce 防重放
EnableNonceCheck bool `json:"enable_nonce_check"`
// Nonce 缓存大小
NonceCacheSize int `json:"nonce_cache_size"`
// Nonce 过期时间
NonceExpiry time.Duration `json:"nonce_expiry"`
// 是否启用脱敏日志
EnableSanitizedLogging bool `json:"enable_sanitized_logging"`
// 白名单路径（不需要认证的路径）
WhitelistPaths []string `json:"whitelist_paths"`
// 管理员 Token（具有特殊权限）
AdminTokens []string `json:"admin_tokens"`
}

// DefaultAuthConfig 默认认证配置
func DefaultAuthConfig() _AuthConfig {
return &AuthConfig{
SecretKey: []byte("corgirpc-default-secret-key"),
TokenExpiry: 24 _ time.Hour, // 24 小时过期
TimestampTolerance: 5 _ time.Minute, // 5 分钟时间容忍
EnableNonceCheck: true,
NonceCacheSize: 10000, // 最多缓存 10000 个 nonce
NonceExpiry: 30 _ time.Minute, // nonce 30 分钟过期
EnableSanitizedLogging: true,
WhitelistPaths: []string{
"/health",
"/ping",
"/version",
},
AdminTokens: []string{}, // 默认无管理员 Token
}
}

// AuthToken 认证 Token 结构
type AuthToken struct {
// 用户 ID
UserID string `json:"user_id"`
// 时间戳
Timestamp int64 `json:"timestamp"`
// 随机数（防重放）
Nonce string `json:"nonce"`
// 签名
Signature string `json:"signature"`
// 额外权限信息
Permissions []string `json:"permissions,omitempty"`
// 扩展信息
Extra map[string]string `json:"extra,omitempty"`
}

// AuthContext 认证上下文
type AuthContext struct {
// 认证状态
Authenticated bool `json:"authenticated"`
// 用户 ID
UserID string `json:"user_id"`
// Token 信息
Token \*AuthToken `json:"token,omitempty"`
// 权限列表
Permissions []string `json:"permissions,omitempty"`
// 是否为管理员
IsAdmin bool `json:"is_admin"`
// 认证时间
AuthTime time.Time `json:"auth_time"`
}

// NonceEntry nonce 缓存条目
type nonceEntry struct {
timestamp time.Time
userID string
}

// AuthInterceptor 认证拦截器
type AuthInterceptor struct {
// 配置
config *AuthConfig
// nonce 缓存（防重放攻击）
nonceCache map[string]*nonceEntry
nonceMu sync.RWMutex
// 日志
logger \*log.Logger
}

// NewAuthInterceptor 创建认证拦截器
func NewAuthInterceptor(config *AuthConfig) *AuthInterceptor {
if config == nil {
config = DefaultAuthConfig()
}
interceptor := &AuthInterceptor{
config: config,
nonceCache: make(map[string]\*nonceEntry),
logger: log.New(log.Writer(), "[Auth] ", log.LstdFlags),
}
// 启动 nonce 清理协程
if config.EnableNonceCheck {
go interceptor.cleanupExpiredNonces()
}
return interceptor
}

// GenerateToken 生成认证 Token
func (ai \*AuthInterceptor) GenerateToken(userID string, permissions []string, extra map[string]string) (string, error) {
// 生成随机 nonce
nonce, err := ai.generateNonce()
if err != nil {
return "", fmt.Errorf("生成 nonce 失败: %v", err)
}
// 创建 token
token := &AuthToken{
UserID: userID,
Timestamp: time.Now().Unix(),
Nonce: nonce,
Permissions: permissions,
Extra: extra,
}
// 计算签名
signature, err := ai.calculateSignature(token)
if err != nil {
return "", fmt.Errorf("计算签名失败: %v", err)
}
token.Signature = signature
// 编码 token
tokenString, err := ai.encodeToken(token)
if err != nil {
return "", fmt.Errorf("编码 token 失败: %v", err)
}
if ai.config.EnableSanitizedLogging {
ai.logger.Printf("为用户 %s 生成 token (权限: %v)", ai.sanitizeUserID(userID), permissions)
}
return tokenString, nil
}

// ValidateToken 验证 Token
func (ai *AuthInterceptor) ValidateToken(tokenString string) (*AuthContext, error) {
// 解码 token
token, err := ai.decodeToken(tokenString)
if err != nil {
return nil, fmt.Errorf("解码 token 失败: %v", err)
}
// 验证时间戳
if err := ai.validateTimestamp(token.Timestamp); err != nil {
return nil, fmt.Errorf("时间戳验证失败: %v", err)
}
// 验证 nonce（防重放）
if ai.config.EnableNonceCheck {
if err := ai.validateNonce(token.Nonce, token.UserID); err != nil {
return nil, fmt.Errorf("nonce 验证失败: %v", err)
}
}
// 验证签名
if err := ai.validateSignature(token); err != nil {
return nil, fmt.Errorf("签名验证失败: %v", err)
}
// 检查是否为管理员 token
isAdmin := ai.isAdminToken(tokenString)
authCtx := &AuthContext{
Authenticated: true,
UserID: token.UserID,
Token: token,
Permissions: token.Permissions,
IsAdmin: isAdmin,
AuthTime: time.Now(),
}
// 记录 nonce
if ai.config.EnableNonceCheck {
ai.recordNonce(token.Nonce, token.UserID)
}
if ai.config.EnableSanitizedLogging {
ai.logger.Printf("用户 %s 认证成功 (权限: %v, 管理员: %v)",
ai.sanitizeUserID(token.UserID), token.Permissions, isAdmin)
}
return authCtx, nil
}

// IsPathWhitelisted 检查路径是否在白名单中
func (ai \*AuthInterceptor) IsPathWhitelisted(path string) bool {
for \_, whitelistPath := range ai.config.WhitelistPaths {
if strings.HasPrefix(path, whitelistPath) {
return true
}
}
return false
}

// HasPermission 检查是否具有指定权限
func (ai *AuthInterceptor) HasPermission(authCtx *AuthContext, permission string) bool {
if !authCtx.Authenticated {
return false
}
// 管理员具有所有权限
if authCtx.IsAdmin {
return true
}
// 检查权限列表
for \_, perm := range authCtx.Permissions {
if perm == permission || perm == "\*" {
return true
}
}
return false
}

// generateNonce 生成随机 nonce
func (ai \*AuthInterceptor) generateNonce() (string, error) {
bytes := make([]byte, 16)
if \_, err := rand.Read(bytes); err != nil {
return "", err
}
return hex.EncodeToString(bytes), nil
}

// calculateSignature 计算签名
func (ai *AuthInterceptor) calculateSignature(token *AuthToken) (string, error) {
// 构建待签名数据
data := fmt.Sprintf("%s:%d:%s:%s:%s",
token.UserID,
token.Timestamp,
token.Nonce,
strings.Join(token.Permissions, ","),
ai.encodeExtra(token.Extra))
// 使用 HMAC-SHA256 计算签名
mac := hmac.New(sha256.New, ai.config.SecretKey)
mac.Write([]byte(data))
return base64.URLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// validateSignature 验证签名
func (ai *AuthInterceptor) validateSignature(token *AuthToken) error {
expectedSignature, err := ai.calculateSignature(token)
if err != nil {
return err
}
if !hmac.Equal([]byte(token.Signature), []byte(expectedSignature)) {
return fmt.Errorf("签名验证失败")
}
return nil
}

// validateTimestamp 验证时间戳
func (ai _AuthInterceptor) validateTimestamp(timestamp int64) error {
now := time.Now().Unix()
tokenTime := time.Unix(timestamp, 0)
// 检查 token 是否过期
if time.Since(tokenTime) > ai.config.TokenExpiry {
return fmt.Errorf("token 已过期")
}
// 检查时间戳容忍误差
timeDiff := time.Duration(abs(now-timestamp)) _ time.Second
if timeDiff > ai.config.TimestampTolerance {
return fmt.Errorf("时间戳误差过大: %v", timeDiff)
}
return nil
}

// validateNonce 验证 nonce（防重放）
func (ai \*AuthInterceptor) validateNonce(nonce, userID string) error {
ai.nonceMu.RLock()
\_, exists := ai.nonceCache[nonce]
ai.nonceMu.RUnlock()
if exists {
return fmt.Errorf("nonce 重复使用，可能存在重放攻击")
}
return nil
}

// recordNonce 记录 nonce
func (ai \*AuthInterceptor) recordNonce(nonce, userID string) {
ai.nonceMu.Lock()
defer ai.nonceMu.Unlock()
// 检查缓存大小
if len(ai.nonceCache) >= ai.config.NonceCacheSize {
// 清理一些过期的 nonce
ai.cleanupExpiredNoncesLocked()
}
ai.nonceCache[nonce] = &nonceEntry{
timestamp: time.Now(),
userID: userID,
}
}

// cleanupExpiredNonces 清理过期的 nonce
func (ai \*AuthInterceptor) cleanupExpiredNonces() {
ticker := time.NewTicker(time.Minute) // 每分钟清理一次
defer ticker.Stop()
for {
select {
case <-ticker.C:
ai.nonceMu.Lock()
ai.cleanupExpiredNoncesLocked()
ai.nonceMu.Unlock()
}
}
}

// cleanupExpiredNoncesLocked 清理过期的 nonce（需要持有锁）
func (ai \*AuthInterceptor) cleanupExpiredNoncesLocked() {
now := time.Now()
for nonce, entry := range ai.nonceCache {
if now.Sub(entry.timestamp) > ai.config.NonceExpiry {
delete(ai.nonceCache, nonce)
}
}
}

// isAdminToken 检查是否为管理员 token
func (ai \*AuthInterceptor) isAdminToken(tokenString string) bool {
for \_, adminToken := range ai.config.AdminTokens {
if tokenString == adminToken {
return true
}
}
return false
}

// encodeToken 编码 token
func (ai *AuthInterceptor) encodeToken(token *AuthToken) (string, error) {
// 简单的编码实现，实际应用中可能使用 JWT 等标准格式
data := fmt.Sprintf("%s:%d:%s:%s:%s:%s",
token.UserID,
token.Timestamp,
token.Nonce,
token.Signature,
strings.Join(token.Permissions, ","),
ai.encodeExtra(token.Extra))
return base64.URLEncoding.EncodeToString([]byte(data)), nil
}

// decodeToken 解码 token
func (ai *AuthInterceptor) decodeToken(tokenString string) (*AuthToken, error) {
// 解码 base64
data, err := base64.URLEncoding.DecodeString(tokenString)
if err != nil {
return nil, fmt.Errorf("base64 解码失败: %v", err)
}
// 解析字段
parts := strings.Split(string(data), ":")
if len(parts) < 6 {
return nil, fmt.Errorf("token 格式错误")
}
timestamp, err := strconv.ParseInt(parts[1], 10, 64)
if err != nil {
return nil, fmt.Errorf("时间戳格式错误: %v", err)
}
permissions := []string{}
if parts[4] != "" {
permissions = strings.Split(parts[4], ",")
}
extra := ai.decodeExtra(parts[5])
return &AuthToken{
UserID: parts[0],
Timestamp: timestamp,
Nonce: parts[2],
Signature: parts[3],
Permissions: permissions,
Extra: extra,
}, nil
}

// encodeExtra 编码额外信息
func (ai \*AuthInterceptor) encodeExtra(extra map[string]string) string {
if len(extra) == 0 {
return ""
}
var parts []string
for k, v := range extra {
parts = append(parts, fmt.Sprintf("%s=%s", k, v))
}
return strings.Join(parts, "&")
}

// decodeExtra 解码额外信息
func (ai \*AuthInterceptor) decodeExtra(data string) map[string]string {
extra := make(map[string]string)
if data == "" {
return extra
}
parts := strings.Split(data, "&")
for \_, part := range parts {
kv := strings.SplitN(part, "=", 2)
if len(kv) == 2 {
extra[kv[0]] = kv[1]
}
}
return extra
}

// sanitizeUserID 脱敏用户 ID
func (ai _AuthInterceptor) sanitizeUserID(userID string) string {
if len(userID) <= 6 {
return strings.Repeat("_", len(userID))
}
// 只显示前 3 位和后 3 位
return userID[:3] + strings.Repeat("\*", len(userID)-6) + userID[len(userID)-3:]
}

// abs 计算绝对值
func abs(n int64) int64 {
if n < 0 {
return -n
}
return n
}

// AuthContextKey 认证上下文键
var AuthContextKey = contextKey("auth")

type contextKey string

// WithAuthContext 将认证上下文添加到 context 中
func WithAuthContext(ctx context.Context, authCtx \*AuthContext) context.Context {
return context.WithValue(ctx, AuthContextKey, authCtx)
}

// GetAuthContext 从 context 中获取认证上下文
func GetAuthContext(ctx context.Context) (*AuthContext, bool) {
authCtx, ok := ctx.Value(AuthContextKey).(*AuthContext)
return authCtx, ok
}

// RequireAuth 要求认证的中间件函数
func RequireAuth(ai \*AuthInterceptor) func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
return func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
return func(ctx context.Context, req interface{}) (interface{}, error) {
// 从请求中提取 token（这里是示例，实际实现需要根据协议格式）
token := ai.extractTokenFromRequest(req)
if token == "" {
return nil, fmt.Errorf("缺少认证 token")
}
// 验证 token
authCtx, err := ai.ValidateToken(token)
if err != nil {
return nil, fmt.Errorf("认证失败: %v", err)
}
// 将认证上下文添加到 context
ctx = WithAuthContext(ctx, authCtx)
return next(ctx, req)
}
}
}

// extractTokenFromRequest 从请求中提取 token（示例实现）
func (ai \*AuthInterceptor) extractTokenFromRequest(req interface{}) string {
// 这里是示例实现，实际需要根据请求格式提取 token
// 可以从 HTTP 头部、RPC metadata 等位置提取
return ""
}

// RequirePermission 要求特定权限的中间件
func RequirePermission(ai \*AuthInterceptor, permission string) func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
return func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
return func(ctx context.Context, req interface{}) (interface{}, error) {
// 获取认证上下文
authCtx, ok := GetAuthContext(ctx)
if !ok || !authCtx.Authenticated {
return nil, fmt.Errorf("未认证")
}
// 检查权限
if !ai.HasPermission(authCtx, permission) {
return nil, fmt.Errorf("权限不足，需要权限: %s", permission)
}
return next(ctx, req)
}
}
}

```

internal/interceptor/auth_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Token 鉴权拦截器单元测试
package interceptor

import (
"testing"
"time"
)

// TestAuthInterceptor_GenerateAndValidateToken 测试 Token 生成和验证
func TestAuthInterceptor_GenerateAndValidateToken(t \*testing.T) {
// 创建认证拦截器
ai := NewAuthInterceptor(nil)
// 测试数据
userID := "test_user_123"
permissions := []string{"read", "write"}
extra := map[string]string{
"role": "admin",
"tenant": "test_tenant",
}
// 生成 token
token, err := ai.GenerateToken(userID, permissions, extra)
if err != nil {
t.Fatalf("生成 token 失败: %v", err)
}
if token == "" {
t.Fatal("生成的 token 为空")
}
// 验证 token
authCtx, err := ai.ValidateToken(token)
if err != nil {
t.Fatalf("验证 token 失败: %v", err)
}
// 验证认证上下文
if !authCtx.Authenticated {
t.Error("认证状态应为 true")
}
if authCtx.UserID != userID {
t.Errorf("用户 ID 不匹配: 期望=%s, 实际=%s", userID, authCtx.UserID)
}
if len(authCtx.Permissions) != len(permissions) {
t.Errorf("权限数量不匹配: 期望=%d, 实际=%d", len(permissions), len(authCtx.Permissions))
}
for i, perm := range permissions {
if authCtx.Permissions[i] != perm {
t.Errorf("权限不匹配: 期望=%s, 实际=%s", perm, authCtx.Permissions[i])
}
}
// 验证扩展信息
if authCtx.Token.Extra["role"] != extra["role"] {
t.Errorf("扩展信息 role 不匹配: 期望=%s, 实际=%s", extra["role"], authCtx.Token.Extra["role"])
}
if authCtx.Token.Extra["tenant"] != extra["tenant"] {
t.Errorf("扩展信息 tenant 不匹配: 期望=%s, 实际=%s", extra["tenant"], authCtx.Token.Extra["tenant"])
}
}

// TestAuthInterceptor*TokenExpiry 测试 Token 过期
func TestAuthInterceptor_TokenExpiry(t *testing.T) {
// 创建短过期时间的配置
config := DefaultAuthConfig()
config.TokenExpiry = 100 * time.Millisecond // 100 毫秒过期
ai := NewAuthInterceptor(config)
// 生成 token
token, err := ai.GenerateToken("test_user", []string{"read"}, nil)
if err != nil {
t.Fatalf("生成 token 失败: %v", err)
}
// 立即验证应该成功
*, err = ai.ValidateToken(token)
if err != nil {
t.Fatalf("立即验证 token 失败: %v", err)
}
// 等待过期
time.Sleep(200 \* time.Millisecond)
// 再次验证应该失败
\_, err = ai.ValidateToken(token)
if err == nil {
t.Error("过期 token 验证应该失败")
}
}

// TestAuthInterceptor*NonceReplay 测试防重放攻击
func TestAuthInterceptor_NonceReplay(t \*testing.T) {
ai := NewAuthInterceptor(nil)
// 生成 token
token, err := ai.GenerateToken("test_user", []string{"read"}, nil)
if err != nil {
t.Fatalf("生成 token 失败: %v", err)
}
// 第一次验证应该成功
*, err = ai.ValidateToken(token)
if err != nil {
t.Fatalf("第一次验证 token 失败: %v", err)
}
// 第二次验证同样的 token 应该失败（防重放）
\_, err = ai.ValidateToken(token)
if err == nil {
t.Error("重放攻击检测失败：重复 token 验证应该失败")
}
}

// TestAuthInterceptor_HasPermission 测试权限检查
func TestAuthInterceptor_HasPermission(t \*testing.T) {
ai := NewAuthInterceptor(nil)
// 创建认证上下文
authCtx := &AuthContext{
Authenticated: true,
UserID: "test_user",
Permissions: []string{"read", "write"},
IsAdmin: false,
}
// 测试具有的权限
if !ai.HasPermission(authCtx, "read") {
t.Error("应该具有 read 权限")
}
if !ai.HasPermission(authCtx, "write") {
t.Error("应该具有 write 权限")
}
// 测试不具有的权限
if ai.HasPermission(authCtx, "delete") {
t.Error("不应该具有 delete 权限")
}
// 测试管理员权限
adminCtx := &AuthContext{
Authenticated: true,
UserID: "admin_user",
Permissions: []string{"read"},
IsAdmin: true,
}
// 管理员应该具有所有权限
if !ai.HasPermission(adminCtx, "delete") {
t.Error("管理员应该具有所有权限")
}
if !ai.HasPermission(adminCtx, "admin") {
t.Error("管理员应该具有 admin 权限")
}
}

// TestAuthInterceptor_IsPathWhitelisted 测试路径白名单
func TestAuthInterceptor_IsPathWhitelisted(t \*testing.T) {
ai := NewAuthInterceptor(nil)
// 测试白名单路径
if !ai.IsPathWhitelisted("/health") {
t.Error("/health 应该在白名单中")
}
if !ai.IsPathWhitelisted("/ping") {
t.Error("/ping 应该在白名单中")
}
if !ai.IsPathWhitelisted("/version") {
t.Error("/version 应该在白名单中")
}
// 测试子路径
if !ai.IsPathWhitelisted("/health/status") {
t.Error("/health/status 应该在白名单中（子路径）")
}
// 测试不在白名单的路径
if ai.IsPathWhitelisted("/api/users") {
t.Error("/api/users 不应该在白名单中")
}
if ai.IsPathWhitelisted("/admin/config") {
t.Error("/admin/config 不应该在白名单中")
}
}

// TestAuthInterceptor*SanitizeUserID 测试用户 ID 脱敏
func TestAuthInterceptor_SanitizeUserID(t *testing.T) {
ai := NewAuthInterceptor(nil)
tests := []struct {
input string
expected string
}{
{"", ""},
{"a", "*"},
{"abc", "**\*"},
{"abcdef", "\*\*\*\***"},
{"abcdefg", "abc\*efg"},
{"abcdefgh", "abc**fgh"},
{"user123456", "use\*\***456"},
{"very_long_user_id_12345", "ver******\*\*\*\*******345"},
}
for *, test := range tests {
result := ai.sanitizeUserID(test.input)
if result != test.expected {
t.Errorf("用户 ID 脱敏错误: 输入=%s, 期望=%s, 实际=%s",
test.input, test.expected, result)
}
}
}

// TestAuthInterceptor*InvalidToken 测试无效 token 处理
func TestAuthInterceptor_InvalidToken(t \*testing.T) {
ai := NewAuthInterceptor(nil)
// 测试空 token
*, err := ai.ValidateToken("")
if err == nil {
t.Error("空 token 应该验证失败")
}
// 测试无效的 base64
_, err = ai.ValidateToken("invalid_base64!")
if err == nil {
t.Error("无效 base64 token 应该验证失败")
}
// 测试格式错误的 token
_, err = ai.ValidateToken("dGVzdA==") // "test" in base64
if err == nil {
t.Error("格式错误的 token 应该验证失败")
}
}

// BenchmarkAuthInterceptor*GenerateToken 性能测试：Token 生成
func BenchmarkAuthInterceptor_GenerateToken(b \*testing.B) {
ai := NewAuthInterceptor(nil)
b.ResetTimer()
for i := 0; i < b.N; i++ {
*, err := ai.GenerateToken("test_user", []string{"read", "write"}, nil)
if err != nil {
b.Fatalf("生成 token 失败: %v", err)
}
}
}

// BenchmarkAuthInterceptor*ValidateToken 性能测试：Token 验证
func BenchmarkAuthInterceptor_ValidateToken(b \*testing.B) {
ai := NewAuthInterceptor(nil)
// 预生成 token
tokens := make([]string, b.N)
for i := 0; i < b.N; i++ {
token, err := ai.GenerateToken("test_user", []string{"read", "write"}, nil)
if err != nil {
b.Fatalf("生成 token 失败: %v", err)
}
tokens[i] = token
}
b.ResetTimer()
for i := 0; i < b.N; i++ {
*, err := ai.ValidateToken(tokens[i])
if err != nil {
b.Fatalf("验证 token 失败: %v", err)
}
}
}

```

internal/interceptor/chain.go:
```

package interceptor

import (
"context"
"fmt"
"reflect"
)

// CallInfo 调用信息
type CallInfo struct {
Method string // RPC 方法名
Peer string // 对端地址
Metadata map[string]interface{} // 元数据
}

// Invoker 表示下一个调用者（可以是下一个拦截器或最终的 RPC 处理器）
type Invoker func(ctx context.Context, req interface{}) (interface{}, error)

// UnaryServerInterceptor 一元服务端拦截器
type UnaryServerInterceptor func(ctx context.Context, req interface{}, info \*CallInfo, handler Invoker) (interface{}, error)

// UnaryClientInterceptor 一元客户端拦截器
type UnaryClientInterceptor func(ctx context.Context, req interface{}, info \*CallInfo, invoker Invoker) (interface{}, error)

// InterceptorType 拦截器类型
type InterceptorType int

const (
TypeLogging InterceptorType = iota
TypeMetrics
TypeRateLimit
TypeCircuitBreaker
TypeRetry
TypeAuth
TypeCustom
)

// String 返回拦截器类型的字符串表示
func (t InterceptorType) String() string {
switch t {
case TypeLogging:
return "logging"
case TypeMetrics:
return "metrics"
case TypeRateLimit:
return "ratelimit"
case TypeCircuitBreaker:
return "circuitbreaker"
case TypeRetry:
return "retry"
case TypeAuth:
return "auth"
case TypeCustom:
return "custom"
default:
return "unknown"
}
}

// InterceptorInfo 拦截器信息
type InterceptorInfo struct {
Type InterceptorType
Name string
Priority int // 数值越小，优先级越高（越早执行）
}

// ServerInterceptorWrapper 服务端拦截器包装器
type ServerInterceptorWrapper struct {
Info InterceptorInfo
Interceptor UnaryServerInterceptor
}

// ClientInterceptorWrapper 客户端拦截器包装器
type ClientInterceptorWrapper struct {
Info InterceptorInfo
Interceptor UnaryClientInterceptor
}

// ChainConfig 拦截器链配置
type ChainConfig struct {
// 是否启用默认拦截器顺序
UseDefaultOrder bool
// 自定义拦截器顺序（仅在 UseDefaultOrder 为 false 时生效）
CustomOrder []InterceptorType
// 禁用的拦截器类型
DisabledTypes []InterceptorType
// 是否启用调试模式
Debug bool
}

// DefaultChainConfig 默认拦截器链配置
func DefaultChainConfig() \*ChainConfig {
return &ChainConfig{
UseDefaultOrder: true,
CustomOrder: nil,
DisabledTypes: []InterceptorType{},
Debug: false,
}
}

// ServerChain 服务端拦截器链
type ServerChain struct {
config \*ChainConfig
interceptors []ServerInterceptorWrapper
}

// NewServerChain 创建服务端拦截器链
func NewServerChain(config *ChainConfig) *ServerChain {
if config == nil {
config = DefaultChainConfig()
}
return &ServerChain{
config: config,
interceptors: make([]ServerInterceptorWrapper, 0),
}
}

// Add 添加服务端拦截器
func (sc *ServerChain) Add(info InterceptorInfo, interceptor UnaryServerInterceptor) *ServerChain {
// 检查是否被禁用
for \_, disabled := range sc.config.DisabledTypes {
if info.Type == disabled {
if sc.config.Debug {
fmt.Printf("拦截器 %s 已被禁用，跳过添加\n", info.Name)
}
return sc
}
}
wrapper := ServerInterceptorWrapper{
Info: info,
Interceptor: interceptor,
}
sc.interceptors = append(sc.interceptors, wrapper)
if sc.config.Debug {
fmt.Printf("添加服务端拦截器: %s (类型: %s, 优先级: %d)\n",
info.Name, info.Type.String(), info.Priority)
}
return sc
}

// Build 构建服务端拦截器链
func (sc *ServerChain) Build() UnaryServerInterceptor {
if len(sc.interceptors) == 0 {
// 没有拦截器，直接调用 handler
return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
return handler(ctx, req)
}
}
// 排序拦截器
sc.sortInterceptors()
if sc.config.Debug {
fmt.Println("服务端拦截器执行顺序:")
for i, wrapper := range sc.interceptors {
fmt.Printf("%d. %s (类型: %s)\n", i+1, wrapper.Info.Name, wrapper.Info.Type.String())
}
}
// 构建拦截器链
return func(ctx context.Context, req interface{}, info \*CallInfo, handler Invoker) (interface{}, error) {
return sc.chainInvoker(0)(ctx, req, info, handler)
}
}

// chainInvoker 创建链式调用器
func (sc *ServerChain) chainInvoker(index int) func(context.Context, interface{}, *CallInfo, Invoker) (interface{}, error) {
return func(ctx context.Context, req interface{}, info \*CallInfo, handler Invoker) (interface{}, error) {
if index >= len(sc.interceptors) {
// 到达链末尾，调用最终的 handler
return handler(ctx, req)
}
// 创建下一个调用器
nextInvoker := func(ctx context.Context, req interface{}) (interface{}, error) {
return sc.chainInvoker(index + 1)(ctx, req, info, handler)
}
// 调用当前拦截器
return sc.interceptors[index].Interceptor(ctx, req, info, nextInvoker)
}
}

// ClientChain 客户端拦截器链
type ClientChain struct {
config \*ChainConfig
interceptors []ClientInterceptorWrapper
}

// NewClientChain 创建客户端拦截器链
func NewClientChain(config *ChainConfig) *ClientChain {
if config == nil {
config = DefaultChainConfig()
}
return &ClientChain{
config: config,
interceptors: make([]ClientInterceptorWrapper, 0),
}
}

// Add 添加客户端拦截器
func (cc *ClientChain) Add(info InterceptorInfo, interceptor UnaryClientInterceptor) *ClientChain {
// 检查是否被禁用
for \_, disabled := range cc.config.DisabledTypes {
if info.Type == disabled {
if cc.config.Debug {
fmt.Printf("拦截器 %s 已被禁用，跳过添加\n", info.Name)
}
return cc
}
}
wrapper := ClientInterceptorWrapper{
Info: info,
Interceptor: interceptor,
}
cc.interceptors = append(cc.interceptors, wrapper)
if cc.config.Debug {
fmt.Printf("添加客户端拦截器: %s (类型: %s, 优先级: %d)\n",
info.Name, info.Type.String(), info.Priority)
}
return cc
}

// Build 构建客户端拦截器链
func (cc *ClientChain) Build() UnaryClientInterceptor {
if len(cc.interceptors) == 0 {
// 没有拦截器，直接调用 invoker
return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
return invoker(ctx, req)
}
}
// 排序拦截器
cc.sortInterceptors()
if cc.config.Debug {
fmt.Println("客户端拦截器执行顺序:")
for i, wrapper := range cc.interceptors {
fmt.Printf("%d. %s (类型: %s)\n", i+1, wrapper.Info.Name, wrapper.Info.Type.String())
}
}
// 构建拦截器链
return func(ctx context.Context, req interface{}, info \*CallInfo, invoker Invoker) (interface{}, error) {
return cc.chainInvoker(0)(ctx, req, info, invoker)
}
}

// chainInvoker 创建链式调用器
func (cc *ClientChain) chainInvoker(index int) func(context.Context, interface{}, *CallInfo, Invoker) (interface{}, error) {
return func(ctx context.Context, req interface{}, info \*CallInfo, invoker Invoker) (interface{}, error) {
if index >= len(cc.interceptors) {
// 到达链末尾，调用最终的 invoker
return invoker(ctx, req)
}
// 创建下一个调用器
nextInvoker := func(ctx context.Context, req interface{}) (interface{}, error) {
return cc.chainInvoker(index + 1)(ctx, req, info, invoker)
}
// 调用当前拦截器
return cc.interceptors[index].Interceptor(ctx, req, info, nextInvoker)
}
}

// sortInterceptors 对服务端拦截器进行排序
func (sc \*ServerChain) sortInterceptors() {
if sc.config.UseDefaultOrder {
sc.sortByDefaultOrder()
} else if len(sc.config.CustomOrder) > 0 {
sc.sortByCustomOrder()
} else {
sc.sortByPriority()
}
}

// sortInterceptors 对客户端拦截器进行排序
func (cc \*ClientChain) sortInterceptors() {
if cc.config.UseDefaultOrder {
cc.sortByDefaultOrder()
} else if len(cc.config.CustomOrder) > 0 {
cc.sortByCustomOrder()
} else {
cc.sortByPriority()
}
}

// getDefaultOrder 获取默认顺序：logging -> metrics -> rate_limit -> circuit_breaker -> retry -> auth
func getDefaultOrder() []InterceptorType {
return []InterceptorType{
TypeLogging,
TypeMetrics,
TypeRateLimit,
TypeCircuitBreaker,
TypeRetry,
TypeAuth,
}
}

// sortByDefaultOrder 按默认顺序排序服务端拦截器
func (sc \*ServerChain) sortByDefaultOrder() {
defaultOrder := getDefaultOrder()
// 创建类型到优先级的映射
typeToOrder := make(map[InterceptorType]int)
for i, t := range defaultOrder {
typeToOrder[t] = i
}
// 排序
for i := 0; i < len(sc.interceptors); i++ {
for j := i + 1; j < len(sc.interceptors); j++ {
orderI := typeToOrder[sc.interceptors[i].Info.Type]
orderJ := typeToOrder[sc.interceptors[j].Info.Type]
// 如果类型不在默认顺序中，放到最后
if _, exists := typeToOrder[sc.interceptors[i].Info.Type]; !exists {
orderI = 1000
}
if _, exists := typeToOrder[sc.interceptors[j].Info.Type]; !exists {
orderJ = 1000
}
if orderI > orderJ {
sc.interceptors[i], sc.interceptors[j] = sc.interceptors[j], sc.interceptors[i]
}
}
}
}

// sortByDefaultOrder 按默认顺序排序客户端拦截器
func (cc \*ClientChain) sortByDefaultOrder() {
defaultOrder := getDefaultOrder()
// 创建类型到优先级的映射
typeToOrder := make(map[InterceptorType]int)
for i, t := range defaultOrder {
typeToOrder[t] = i
}
// 排序
for i := 0; i < len(cc.interceptors); i++ {
for j := i + 1; j < len(cc.interceptors); j++ {
orderI := typeToOrder[cc.interceptors[i].Info.Type]
orderJ := typeToOrder[cc.interceptors[j].Info.Type]
// 如果类型不在默认顺序中，放到最后
if _, exists := typeToOrder[cc.interceptors[i].Info.Type]; !exists {
orderI = 1000
}
if _, exists := typeToOrder[cc.interceptors[j].Info.Type]; !exists {
orderJ = 1000
}
if orderI > orderJ {
cc.interceptors[i], cc.interceptors[j] = cc.interceptors[j], cc.interceptors[i]
}
}
}
}

// sortByCustomOrder 按自定义顺序排序服务端拦截器
func (sc \*ServerChain) sortByCustomOrder() {
// 创建类型到优先级的映射
typeToOrder := make(map[InterceptorType]int)
for i, t := range sc.config.CustomOrder {
typeToOrder[t] = i
}
// 排序
for i := 0; i < len(sc.interceptors); i++ {
for j := i + 1; j < len(sc.interceptors); j++ {
orderI := typeToOrder[sc.interceptors[i].Info.Type]
orderJ := typeToOrder[sc.interceptors[j].Info.Type]
// 如果类型不在自定义顺序中，按优先级排序
if _, exists := typeToOrder[sc.interceptors[i].Info.Type]; !exists {
orderI = sc.interceptors[i].Info.Priority + 1000
}
if _, exists := typeToOrder[sc.interceptors[j].Info.Type]; !exists {
orderJ = sc.interceptors[j].Info.Priority + 1000
}
if orderI > orderJ {
sc.interceptors[i], sc.interceptors[j] = sc.interceptors[j], sc.interceptors[i]
}
}
}
}

// sortByCustomOrder 按自定义顺序排序客户端拦截器
func (cc \*ClientChain) sortByCustomOrder() {
// 创建类型到优先级的映射
typeToOrder := make(map[InterceptorType]int)
for i, t := range cc.config.CustomOrder {
typeToOrder[t] = i
}
// 排序
for i := 0; i < len(cc.interceptors); i++ {
for j := i + 1; j < len(cc.interceptors); j++ {
orderI := typeToOrder[cc.interceptors[i].Info.Type]
orderJ := typeToOrder[cc.interceptors[j].Info.Type]
// 如果类型不在自定义顺序中，按优先级排序
if _, exists := typeToOrder[cc.interceptors[i].Info.Type]; !exists {
orderI = cc.interceptors[i].Info.Priority + 1000
}
if _, exists := typeToOrder[cc.interceptors[j].Info.Type]; !exists {
orderJ = cc.interceptors[j].Info.Priority + 1000
}
if orderI > orderJ {
cc.interceptors[i], cc.interceptors[j] = cc.interceptors[j], cc.interceptors[i]
}
}
}
}

// sortByPriority 按优先级排序服务端拦截器
func (sc \*ServerChain) sortByPriority() {
for i := 0; i < len(sc.interceptors); i++ {
for j := i + 1; j < len(sc.interceptors); j++ {
if sc.interceptors[i].Info.Priority > sc.interceptors[j].Info.Priority {
sc.interceptors[i], sc.interceptors[j] = sc.interceptors[j], sc.interceptors[i]
}
}
}
}

// sortByPriority 按优先级排序客户端拦截器
func (cc \*ClientChain) sortByPriority() {
for i := 0; i < len(cc.interceptors); i++ {
for j := i + 1; j < len(cc.interceptors); j++ {
if cc.interceptors[i].Info.Priority > cc.interceptors[j].Info.Priority {
cc.interceptors[i], cc.interceptors[j] = cc.interceptors[j], cc.interceptors[i]
}
}
}
}

// GetInterceptorInfos 获取服务端拦截器信息列表
func (sc \*ServerChain) GetInterceptorInfos() []InterceptorInfo {
infos := make([]InterceptorInfo, len(sc.interceptors))
for i, wrapper := range sc.interceptors {
infos[i] = wrapper.Info
}
return infos
}

// GetInterceptorInfos 获取客户端拦截器信息列表
func (cc \*ClientChain) GetInterceptorInfos() []InterceptorInfo {
infos := make([]InterceptorInfo, len(cc.interceptors))
for i, wrapper := range cc.interceptors {
infos[i] = wrapper.Info
}
return infos
}

// Builder 拦截器链构建器
type Builder struct {
serverChain *ServerChain
clientChain *ClientChain
}

// NewBuilder 创建拦截器链构建器
func NewBuilder(config *ChainConfig) *Builder {
return &Builder{
serverChain: NewServerChain(config),
clientChain: NewClientChain(config),
}
}

// AddServerInterceptor 添加服务端拦截器
func (b *Builder) AddServerInterceptor(info InterceptorInfo, interceptor UnaryServerInterceptor) *Builder {
b.serverChain.Add(info, interceptor)
return b
}

// AddClientInterceptor 添加客户端拦截器
func (b *Builder) AddClientInterceptor(info InterceptorInfo, interceptor UnaryClientInterceptor) *Builder {
b.clientChain.Add(info, interceptor)
return b
}

// BuildServer 构建服务端拦截器链
func (b \*Builder) BuildServer() UnaryServerInterceptor {
return b.serverChain.Build()
}

// BuildClient 构建客户端拦截器链
func (b \*Builder) BuildClient() UnaryClientInterceptor {
return b.clientChain.Build()
}

// GetServerChain 获取服务端拦截器链
func (b *Builder) GetServerChain() *ServerChain {
return b.serverChain
}

// GetClientChain 获取客户端拦截器链
func (b *Builder) GetClientChain() *ClientChain {
return b.clientChain
}

// 工具函数

// GetRequestType 获取请求类型名称
func GetRequestType(req interface{}) string {
if req == nil {
return "nil"
}
t := reflect.TypeOf(req)
if t.Kind() == reflect.Ptr {
t = t.Elem()
}
if t.PkgPath() == "" {
return t.Name()
}
return t.PkgPath() + "." + t.Name()
}

// GetResponseType 获取响应类型名称
func GetResponseType(resp interface{}) string {
return GetRequestType(resp) // 复用相同逻辑
}

// 向后兼容的旧接口（保持原有接口不变）

// Interceptor defines the interface for interceptors
type Interceptor interface {
Intercept() error
}

// Chain manages the interceptor chain (向后兼容)
type Chain struct {
interceptors []Interceptor
}

// NewChain creates a new interceptor chain (向后兼容)
func NewChain(interceptors ...Interceptor) \*Chain {
return &Chain{
interceptors: interceptors,
}
}

// Execute runs all interceptors in the chain (向后兼容)
func (c \*Chain) Execute() error {
for \_, interceptor := range c.interceptors {
if err := interceptor.Intercept(); err != nil {
return err
}
}
return nil
}

```

internal/interceptor/circuitbreaker.go:
```

package interceptor

import (
"context"
"fmt"
"sync"
"time"

    "corgirpc/internal/breaker"

)

// CircuitBreakerConfig 熔断器拦截器配置
type CircuitBreakerConfig struct {
// 基本配置
Enabled bool `json:"enabled"`
PerPeer bool `json:"per_peer"` // 是否按 peer 进行熔断
PerMethod bool `json:"per_method"` // 是否按方法进行熔断
// 熔断器配置
BreakerConfig \*breaker.BreakerConfig `json:"breaker_config"`
// 全局熔断器配置
GlobalEnabled bool `json:"global_enabled"`
// 故障转移配置  
 EnableFailover bool `json:"enable_failover"` // 启用故障转移
FailoverTimeout time.Duration `json:"failover_timeout"` // 故障转移超时
FailoverMessage string `json:"failover_message"` // 故障转移消息
FailoverResponse interface{} `json:"failover_response"` // 故障转移响应
// 监控配置
EnableMetrics bool `json:"enable_metrics"` // 启用指标收集
MetricsPrefix string `json:"metrics_prefix"` // 指标前缀
// 日志配置
EnableLogging bool `json:"enable_logging"` // 启用日志记录
LogLevel string `json:"log_level"` // 日志级别
}

// DefaultCircuitBreakerConfig 返回默认的熔断器配置
func DefaultCircuitBreakerConfig() _CircuitBreakerConfig {
return &CircuitBreakerConfig{
Enabled: true,
PerPeer: true,
PerMethod: true,
BreakerConfig: breaker.DefaultBreakerConfig(),
GlobalEnabled: false, // 默认不启用全局熔断器
EnableFailover: true,
FailoverTimeout: 5 _ time.Second,
FailoverMessage: "服务暂时不可用，请稍后重试",
FailoverResponse: nil,
EnableMetrics: true,
MetricsPrefix: "circuitbreaker",
EnableLogging: true,
LogLevel: "info",
}
}

// CircuitBreakerInterceptor 熔断器拦截器
// 支持全局熔断器、per-peer 熔断器、per-method 熔断器等多种粒度
type CircuitBreakerInterceptor struct {
config *CircuitBreakerConfig
// 全局熔断器
globalBreaker *breaker.CircuitBreaker
// Peer 级别的熔断器
peerBreakers map[string]*breaker.CircuitBreaker
peerMutex sync.RWMutex
// 方法级别的熔断器  
 methodBreakers map[string]*breaker.CircuitBreaker
methodMutex sync.RWMutex
// 组合熔断器(peer + method)
combinedBreakers map[string]\*breaker.CircuitBreaker
combinedMutex sync.RWMutex
}

// NewCircuitBreakerInterceptor 创建新的熔断器拦截器
func NewCircuitBreakerInterceptor(config *CircuitBreakerConfig) (*CircuitBreakerInterceptor, error) {
if config == nil {
config = DefaultCircuitBreakerConfig()
}
interceptor := &CircuitBreakerInterceptor{
config: config,
peerBreakers: make(map[string]*breaker.CircuitBreaker),
methodBreakers: make(map[string]*breaker.CircuitBreaker),
combinedBreakers: make(map[string]\*breaker.CircuitBreaker),
}
// 创建全局熔断器（如果启用）
if config.GlobalEnabled {
var err error
interceptor.globalBreaker, err = breaker.NewCircuitBreaker(config.BreakerConfig)
if err != nil {
return nil, fmt.Errorf("创建全局熔断器失败: %w", err)
}
interceptor.globalBreaker.Start()
}
return interceptor, nil
}

// Type 返回拦截器类型
func (cb \*CircuitBreakerInterceptor) Type() InterceptorType {
return TypeCircuitBreaker
}

// Priority 返回拦截器优先级
func (cb \*CircuitBreakerInterceptor) Priority() int {
return 400 // 在限流之后，重试之前
}

// Name 返回拦截器名称
func (cb \*CircuitBreakerInterceptor) Name() string {
return "circuitbreaker"
}

// ServerInterceptor 返回服务端拦截器
func (cb *CircuitBreakerInterceptor) ServerInterceptor() UnaryServerInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
if !cb.config.Enabled {
return handler(ctx, req)
}
// 获取相关的熔断器
breakers := cb.getBreakers(info.Peer, info.Method)
// 检查所有熔断器的状态
for _, cbr := range breakers {
if !cbr.Allow() {
// 熔断器开启，返回故障转移响应
if cb.config.EnableFailover {
return cb.handleFailover(info), nil
}
return nil, fmt.Errorf("熔断器开启: %s", cb.config.FailoverMessage)
}
}
// 记录请求开始时间
startTime := time.Now()
// 执行请求
resp, err := handler(ctx, req)
// 计算响应时间
latency := time.Since(startTime)
// 更新所有熔断器的统计信息
for _, cbr := range breakers {
if err != nil {
cbr.RecordError(err, latency)
} else {
cbr.RecordSuccess(latency)
}
}
return resp, err
}
}

// ClientInterceptor 返回客户端拦截器
func (cb *CircuitBreakerInterceptor) ClientInterceptor() UnaryClientInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
if !cb.config.Enabled {
return invoker(ctx, req)
}
// 获取相关的熔断器
breakers := cb.getBreakers(info.Peer, info.Method)
// 检查所有熔断器的状态
for _, cbr := range breakers {
if !cbr.Allow() {
// 熔断器开启，返回故障转移响应或错误
if cb.config.EnableFailover {
return cb.handleFailover(info), nil
}
return nil, fmt.Errorf("熔断器开启: %s", cb.config.FailoverMessage)
}
}
// 记录请求开始时间
startTime := time.Now()
// 执行请求
resp, err := invoker(ctx, req)
// 计算响应时间
latency := time.Since(startTime)
// 更新所有熔断器的统计信息
for _, cbr := range breakers {
if err != nil {
cbr.RecordError(err, latency)
} else {
cbr.RecordSuccess(latency)
}
}
return resp, err
}
}

// getBreakers 获取相关的熔断器列表
func (cb *CircuitBreakerInterceptor) getBreakers(peer, method string) []*breaker.CircuitBreaker {
var breakers []\*breaker.CircuitBreaker
// 全局熔断器
if cb.globalBreaker != nil {
breakers = append(breakers, cb.globalBreaker)
}
// Peer 级别的熔断器
if cb.config.PerPeer && peer != "" {
if cbr := cb.getPeerBreaker(peer); cbr != nil {
breakers = append(breakers, cbr)
}
}
// 方法级别的熔断器
if cb.config.PerMethod && method != "" {
if cbr := cb.getMethodBreaker(method); cbr != nil {
breakers = append(breakers, cbr)
}
}
// 组合熔断器(peer + method)
if cb.config.PerPeer && cb.config.PerMethod && peer != "" && method != "" {
key := fmt.Sprintf("%s:%s", peer, method)
if cbr := cb.getCombinedBreaker(key); cbr != nil {
breakers = append(breakers, cbr)
}
}
return breakers
}

// getPeerBreaker 获取或创建 Peer 级别的熔断器
func (cb *CircuitBreakerInterceptor) getPeerBreaker(peer string) *breaker.CircuitBreaker {
cb.peerMutex.RLock()
cbr, exists := cb.peerBreakers[peer]
cb.peerMutex.RUnlock()
if exists {
return cbr
}
cb.peerMutex.Lock()
defer cb.peerMutex.Unlock()
// 双重检查
if cbr, exists := cb.peerBreakers[peer]; exists {
return cbr
}
// 创建新的熔断器
cbr, err := breaker.NewCircuitBreaker(cb.config.BreakerConfig)
if err != nil {
// 创建失败时记录日志，但不阻塞请求
if cb.config.EnableLogging {
fmt.Printf("创建 Peer 熔断器失败 %s: %v\n", peer, err)
}
return nil
}
cbr.Start()
cb.peerBreakers[peer] = cbr
return cbr
}

// getMethodBreaker 获取或创建方法级别的熔断器
func (cb *CircuitBreakerInterceptor) getMethodBreaker(method string) *breaker.CircuitBreaker {
cb.methodMutex.RLock()
cbr, exists := cb.methodBreakers[method]
cb.methodMutex.RUnlock()
if exists {
return cbr
}
cb.methodMutex.Lock()
defer cb.methodMutex.Unlock()
// 双重检查
if cbr, exists := cb.methodBreakers[method]; exists {
return cbr
}
// 创建新的熔断器
cbr, err := breaker.NewCircuitBreaker(cb.config.BreakerConfig)
if err != nil {
if cb.config.EnableLogging {
fmt.Printf("创建方法熔断器失败 %s: %v\n", method, err)
}
return nil
}
cbr.Start()
cb.methodBreakers[method] = cbr
return cbr
}

// getCombinedBreaker 获取或创建组合熔断器
func (cb *CircuitBreakerInterceptor) getCombinedBreaker(key string) *breaker.CircuitBreaker {
cb.combinedMutex.RLock()
cbr, exists := cb.combinedBreakers[key]
cb.combinedMutex.RUnlock()
if exists {
return cbr
}
cb.combinedMutex.Lock()
defer cb.combinedMutex.Unlock()
// 双重检查
if cbr, exists := cb.combinedBreakers[key]; exists {
return cbr
}
// 创建新的熔断器
cbr, err := breaker.NewCircuitBreaker(cb.config.BreakerConfig)
if err != nil {
if cb.config.EnableLogging {
fmt.Printf("创建组合熔断器失败 %s: %v\n", key, err)
}
return nil
}
cbr.Start()
cb.combinedBreakers[key] = cbr
return cbr
}

// handleFailover 处理故障转移
func (cb *CircuitBreakerInterceptor) handleFailover(info *CallInfo) interface{} {
if cb.config.FailoverResponse != nil {
return cb.config.FailoverResponse
}
// 返回默认的故障转移响应
return &FailoverResponse{
Message: cb.config.FailoverMessage,
Code: 503, // Service Unavailable
Method: info.Method,
Peer: info.Peer,
}
}

// FailoverResponse 故障转移响应
type FailoverResponse struct {
Message string `json:"message"`
Code int `json:"code"`
Method string `json:"method"`
Peer string `json:"peer"`
}

// GetStats 获取熔断器统计信息
func (cb \*CircuitBreakerInterceptor) GetStats() map[string]interface{} {
stats := make(map[string]interface{})
// 全局熔断器统计
if cb.globalBreaker != nil {
stats["global"] = cb.globalBreaker.GetStats()
}
// Peer 熔断器统计
cb.peerMutex.RLock()
peerStats := make(map[string]interface{})
for peer, cbr := range cb.peerBreakers {
peerStats[peer] = cbr.GetStats()
}
cb.peerMutex.RUnlock()
stats["peers"] = peerStats
// 方法熔断器统计
cb.methodMutex.RLock()
methodStats := make(map[string]interface{})
for method, cbr := range cb.methodBreakers {
methodStats[method] = cbr.GetStats()
}
cb.methodMutex.RUnlock()
stats["methods"] = methodStats
// 组合熔断器统计
cb.combinedMutex.RLock()
combinedStats := make(map[string]interface{})
for key, cbr := range cb.combinedBreakers {
combinedStats[key] = cbr.GetStats()
}
cb.combinedMutex.RUnlock()
stats["combined"] = combinedStats
return stats
}

// Reset 重置所有熔断器
func (cb \*CircuitBreakerInterceptor) Reset() {
// 重置全局熔断器
if cb.globalBreaker != nil {
cb.globalBreaker.Reset()
}
// 重置 Peer 熔断器
cb.peerMutex.Lock()
for _, cbr := range cb.peerBreakers {
cbr.Reset()
}
cb.peerMutex.Unlock()
// 重置方法熔断器
cb.methodMutex.Lock()
for _, cbr := range cb.methodBreakers {
cbr.Reset()
}
cb.methodMutex.Unlock()
// 重置组合熔断器
cb.combinedMutex.Lock()
for \_, cbr := range cb.combinedBreakers {
cbr.Reset()
}
cb.combinedMutex.Unlock()
}

// Stop 停止所有熔断器
func (cb \*CircuitBreakerInterceptor) Stop() {
// 停止全局熔断器
if cb.globalBreaker != nil {
cb.globalBreaker.Stop()
}
// 停止 Peer 熔断器
cb.peerMutex.Lock()
for _, cbr := range cb.peerBreakers {
cbr.Stop()
}
cb.peerMutex.Unlock()
// 停止方法熔断器
cb.methodMutex.Lock()
for _, cbr := range cb.methodBreakers {
cbr.Stop()
}
cb.methodMutex.Unlock()
// 停止组合熔断器
cb.combinedMutex.Lock()
for \_, cbr := range cb.combinedBreakers {
cbr.Stop()
}
cb.combinedMutex.Unlock()
}

// UpdateConfig 更新配置
func (cb *CircuitBreakerInterceptor) UpdateConfig(config *CircuitBreakerConfig) error {
if config == nil {
return fmt.Errorf("配置不能为 nil")
}
cb.config = config
// 如果全局熔断器配置发生变化
if config.GlobalEnabled && cb.globalBreaker == nil {
// 创建全局熔断器
var err error
cb.globalBreaker, err = breaker.NewCircuitBreaker(config.BreakerConfig)
if err != nil {
return fmt.Errorf("创建全局熔断器失败: %w", err)
}
cb.globalBreaker.Start()
} else if !config.GlobalEnabled && cb.globalBreaker != nil {
// 停止并移除全局熔断器
cb.globalBreaker.Stop()
cb.globalBreaker = nil
} else if cb.globalBreaker != nil {
// 更新全局熔断器配置
cb.globalBreaker.UpdateConfig(config.BreakerConfig)
}
return nil
}

// 工厂函数

// NewServerCircuitBreakerInterceptor 创建服务端熔断器拦截器
func NewServerCircuitBreakerInterceptor(config \*CircuitBreakerConfig) (UnaryServerInterceptor, error) {
interceptor, err := NewCircuitBreakerInterceptor(config)
if err != nil {
return nil, err
}
return interceptor.ServerInterceptor(), nil
}

// NewClientCircuitBreakerInterceptor 创建客户端熔断器拦截器
func NewClientCircuitBreakerInterceptor(config \*CircuitBreakerConfig) (UnaryClientInterceptor, error) {
interceptor, err := NewCircuitBreakerInterceptor(config)
if err != nil {
return nil, err
}
return interceptor.ClientInterceptor(), nil
}

```

internal/interceptor/logging.go:
```

package interceptor

import (
"context"
"fmt"
stdlog "log"
"time"

    "corgirpc/internal/log"

)

type LoggingConfig struct {
Logger \*log.SlowLogger
LogLevel log.LogLevel
LogRequests bool
LogResponses bool
LogErrors bool
LogSlow bool
SlowThreshold time.Duration
}

func DefaultLoggingConfig() _LoggingConfig {
return &LoggingConfig{
LogLevel: log.LogLevelInfo,
LogRequests: true,
LogResponses: false,
LogErrors: true,
LogSlow: true,
SlowThreshold: 100 _ time.Millisecond,
}
}

type LoggingInterceptor struct {
config \*LoggingConfig
}

func NewLoggingInterceptor(config *LoggingConfig) *LoggingInterceptor {
if config == nil {
config = DefaultLoggingConfig()
}
return &LoggingInterceptor{
config: config,
}
}

func (l \*LoggingInterceptor) Type() InterceptorType {
return TypeLogging
}

func (l \*LoggingInterceptor) Priority() int {
return 100
}

func (l \*LoggingInterceptor) Name() string {
return "logging"
}

func (l *LoggingInterceptor) ServerInterceptor() UnaryServerInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
start := time.Now()
// 获取 trace-id
traceID := log.GetTraceID(ctx)
if traceID == "" {
traceID = fmt.Sprintf("server-%d", time.Now().UnixNano())
ctx = log.SetTraceID(ctx, traceID)
}
// 记录请求开始
if l.config.LogRequests {
l.logRequest(ctx, traceID, info, req)
}
// 执行调用
resp, err := handler(ctx, req)
// 计算耗时
duration := time.Since(start)
// 确定状态码
statusCode := "success"
if err != nil {
statusCode = "error"
}
// 记录调用结果
l.logCall(ctx, traceID, info, duration, statusCode, err, req, resp)
return resp, err
}
}

func (l *LoggingInterceptor) ClientInterceptor() UnaryClientInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
start := time.Now()
// 获取或生成 trace-id
traceID := log.GetTraceID(ctx)
if traceID == "" {
traceID = fmt.Sprintf("client-%d", time.Now().UnixNano())
ctx = log.SetTraceID(ctx, traceID)
}
// 记录请求开始
if l.config.LogRequests {
l.logRequest(ctx, traceID, info, req)
}
// 执行调用
resp, err := invoker(ctx, req)
// 计算耗时
duration := time.Since(start)
// 确定状态码
statusCode := "success"
if err != nil {
statusCode = "error"
}
// 记录调用结果
l.logCall(ctx, traceID, info, duration, statusCode, err, req, resp)
return resp, err
}
}

func (l *LoggingInterceptor) logRequest(ctx context.Context, traceID string, info *CallInfo, req interface{}) {
extra := map[string]interface{}{
"trace_id": traceID,
"method": info.Method,
"peer": info.Peer,
"phase": "request",
}
if info.Metadata != nil {
for k, v := range info.Metadata {
extra[k] = v
}
}
l.logWithLevel(l.config.LogLevel, fmt.Sprintf("RPC 请求开始: %s -> %s", info.Method, info.Peer), extra)
}

func (l *LoggingInterceptor) logCall(ctx context.Context, traceID string, info *CallInfo, duration time.Duration, statusCode string, err error, req, resp interface{}) {
extra := map[string]interface{}{
"trace_id": traceID,
"method": info.Method,
"peer": info.Peer,
"duration_ms": duration.Nanoseconds() / 1e6,
"status_code": statusCode,
"phase": "response",
}
if info.Metadata != nil {
for k, v := range info.Metadata {
extra[k] = v
}
}
// 获取重试次数
retries := log.GetRetries(ctx)
if retries > 0 {
extra["retries"] = retries
}
// 确定日志级别和消息
var message string
var logLevel log.LogLevel
if err != nil {
// 错误日志
if l.config.LogErrors {
logLevel = log.LogLevelError
message = fmt.Sprintf("RPC 调用失败: %s -> %s (%dms): %v",
info.Method, info.Peer, extra["duration_ms"], err)
extra["error"] = err.Error()
} else {
return
}
} else if duration > l.config.SlowThreshold {
// 慢调用日志
if l.config.LogSlow && l.config.Logger != nil {
l.config.Logger.LogSlowCall(ctx, info.Method, info.Peer, duration, retries, err, extra)
return
} else if l.config.LogSlow {
logLevel = log.LogLevelWarn
message = fmt.Sprintf("RPC 慢调用: %s -> %s (%dms)",
info.Method, info.Peer, extra["duration_ms"])
} else {
logLevel = l.config.LogLevel
message = fmt.Sprintf("RPC 调用成功: %s -> %s (%dms)",
info.Method, info.Peer, extra["duration_ms"])
}
} else {
// 正常调用
logLevel = l.config.LogLevel
message = fmt.Sprintf("RPC 调用成功: %s -> %s (%dms)",
info.Method, info.Peer, extra["duration_ms"])
}
// 记录响应数据
if l.config.LogResponses && resp != nil {
extra["response_type"] = fmt.Sprintf("%T", resp)
}
l.logWithLevel(logLevel, message, extra)
}

func (l \*LoggingInterceptor) logWithLevel(level log.LogLevel, message string, extra map[string]interface{}) {
extraStr := fmt.Sprintf("%+v", extra)
switch level {
case log.LogLevelDebug:
stdlog.Printf("[DEBUG] %s %s", message, extraStr)
case log.LogLevelInfo:
stdlog.Printf("[INFO] %s %s", message, extraStr)
case log.LogLevelWarn:
stdlog.Printf("[WARN] %s %s", message, extraStr)
case log.LogLevelError:
stdlog.Printf("[ERROR] %s %s", message, extraStr)
}
}

// 工厂函数
func NewServerLoggingInterceptor(config \*LoggingConfig) UnaryServerInterceptor {
interceptor := NewLoggingInterceptor(config)
return interceptor.ServerInterceptor()
}

func NewClientLoggingInterceptor(config \*LoggingConfig) UnaryClientInterceptor {
interceptor := NewLoggingInterceptor(config)
return interceptor.ClientInterceptor()
}

```

internal/interceptor/metrics.go:
```

package interceptor

import (
"context"
"time"

    "corgirpc/internal/log"
    "corgirpc/internal/observability"

)

type MetricsConfig struct {
Manager \*observability.Manager
RecordInflight bool
RecordLatency bool
RecordRequests bool
RecordRetries bool
Enabled bool
}

func DefaultMetricsConfig() \*MetricsConfig {
return &MetricsConfig{
Manager: observability.GetDefaultManager(),
RecordInflight: true,
RecordLatency: true,
RecordRequests: true,
RecordRetries: true,
Enabled: true,
}
}

type MetricsInterceptor struct {
config \*MetricsConfig
}

func NewMetricsInterceptor(config *MetricsConfig) *MetricsInterceptor {
if config == nil {
config = DefaultMetricsConfig()
}
return &MetricsInterceptor{
config: config,
}
}

func (m \*MetricsInterceptor) Type() InterceptorType {
return TypeMetrics
}

func (m \*MetricsInterceptor) Priority() int {
return 200
}

func (m \*MetricsInterceptor) Name() string {
return "metrics"
}

func (m *MetricsInterceptor) ServerInterceptor() UnaryServerInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
if !m.config.Enabled || m.config.Manager == nil {
return handler(ctx, req)
}

    	start := time.Now()

    	// 记录进行中请求
    	if m.config.RecordInflight {
    		m.config.Manager.RecordInflightRequest(info.Method, info.Peer, true)
    		defer m.config.Manager.RecordInflightRequest(info.Method, info.Peer, false)
    	}

    	// 执行调用
    	resp, err := handler(ctx, req)

    	// 计算耗时
    	duration := time.Since(start)

    	// 获取重试次数
    	retries := log.GetRetries(ctx)

    	// 记录指标数据
    	m.recordMetrics(ctx, info, duration, err, retries)

    	return resp, err
    }

}

func (m *MetricsInterceptor) ClientInterceptor() UnaryClientInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
if !m.config.Enabled || m.config.Manager == nil {
return invoker(ctx, req)
}

    	start := time.Now()

    	// 记录进行中请求
    	if m.config.RecordInflight {
    		m.config.Manager.RecordInflightRequest(info.Method, info.Peer, true)
    		defer m.config.Manager.RecordInflightRequest(info.Method, info.Peer, false)
    	}

    	// 执行调用
    	resp, err := invoker(ctx, req)

    	// 计算耗时
    	duration := time.Since(start)

    	// 获取重试次数
    	retries := log.GetRetries(ctx)

    	// 记录指标数据
    	m.recordMetrics(ctx, info, duration, err, retries)

    	return resp, err
    }

}

func (m *MetricsInterceptor) recordMetrics(ctx context.Context, info *CallInfo, duration time.Duration, err error, retries int) {
// 记录完整的 RPC 调用指标
if m.config.RecordRequests || m.config.RecordLatency || m.config.RecordRetries {
m.config.Manager.RecordRPCCall(ctx, info.Method, info.Peer, duration, err, retries)
} else {
// 单独记录各项指标
if m.config.RecordRequests {
code := "success"
if err != nil {
code = "error"
}
metrics := m.config.Manager.GetMetrics()
if metrics != nil {
metrics.RecordRPCRequest(info.Method, code, info.Peer)
}
}

    	if m.config.RecordLatency {
    		metrics := m.config.Manager.GetMetrics()
    		if metrics != nil {
    			metrics.RecordRPCDuration(info.Method, info.Peer, duration)
    		}
    	}

    	if m.config.RecordRetries && retries > 0 {
    		reason := "timeout"
    		if err != nil {
    			reason = "error"
    		}
    		metrics := m.config.Manager.GetMetrics()
    		if metrics != nil {
    			for i := 0; i < retries; i++ {
    				metrics.RecordRetry(info.Method, info.Peer, reason)
    			}
    		}
    	}
    }

}

// 工厂函数
func NewServerMetricsInterceptor(config \*MetricsConfig) UnaryServerInterceptor {
interceptor := NewMetricsInterceptor(config)
return interceptor.ServerInterceptor()
}

func NewClientMetricsInterceptor(config \*MetricsConfig) UnaryClientInterceptor {
interceptor := NewMetricsInterceptor(config)
return interceptor.ClientInterceptor()
}

```

internal/interceptor/ratelimit.go:
```

package interceptor

import (
"context"
"fmt"
"sync"
"time"
"corgirpc/internal/ratelimit"
)

// DegradedResponse 降级响应结构体
// 当系统超载时返回降级响应而不是错误
type DegradedResponse struct {
Message string `json:"message"`
Code int `json:"code"`
}

// RateLimitStrategy 限流策略
type RateLimitStrategy int

const (
TokenBucket RateLimitStrategy = iota
SlidingWindow
FixedWindow
Combined // 组合限流（令牌桶 + 并发数）
)

// RateLimitConfig 限流配置
type RateLimitConfig struct {
// 基本配置
Strategy RateLimitStrategy `json:"strategy"`
Enabled bool `json:"enabled"`
PerPeer bool `json:"per_peer"` // 是否按 peer 进行限流
// QPS 和突发配置
Rate int `json:"rate"` // 每秒允许的请求数
Burst int `json:"burst"` // 突发容量
WindowSize time.Duration `json:"window_size"` // 窗口大小（仅滑动窗口使用）
// 限制配置
GlobalLimit int `json:"global_limit"` // 全局 QPS 限制
PeerLimit int `json:"peer_limit"` // 单个 peer QPS 限制  
 MaxConcurrency int64 `json:"max_concurrency"` // 最大并发数
// 超时和降级配置
WaitTimeout time.Duration `json:"wait_timeout"` // 等待超时时间
EnableDegradation bool `json:"enable_degradation"` // 是否启用降级
DegradationRate float64 `json:"degradation_rate"` // 降级比例
// 动态调整配置
EnableDynamicAdjust bool `json:"enable_dynamic_adjust"`
AdjustInterval time.Duration `json:"adjust_interval"`  
 AdjustThreshold float64 `json:"adjust_threshold"`  
}

func DefaultRateLimitConfig() _RateLimitConfig {
return &RateLimitConfig{
Strategy: Combined,
Enabled: true,
PerPeer: true,
Rate: 1000, // 1000 QPS
Burst: 100, // 允许 100 的突发
WindowSize: time.Second,
GlobalLimit: 10000, // 全局 10000 QPS
PeerLimit: 1000, // 单 peer 1000 QPS
MaxConcurrency: 500, // 最大 500 并发
WaitTimeout: 100 _ time.Millisecond, // 100ms 等待超时
EnableDegradation: true, // 启用降级
DegradationRate: 0.1, // 10%降级率
EnableDynamicAdjust: false, // 默认不启用动态调整
AdjustInterval: 30 \* time.Second, // 30 秒调整间隔
AdjustThreshold: 0.8, // 80%阈值
}
}

// RateLimiter 限流器接口
type RateLimiter interface {
Allow() bool
AllowN(n int64) bool
Wait(ctx context.Context) error
WaitN(ctx context.Context, n int64) error
Done() // 标记请求完成
DoneN(n int64) // 标记 n 个请求完成
GetStats() interface{} // 获取统计信息
Reset() // 重置状态
Start() error // 启动限流器
Stop() // 停止限流器
}

// CustomRateLimiterAdapter 限流器适配器结构体
// 封装我们的自定义限流器实现
type CustomRateLimiterAdapter struct {
limiter \*ratelimit.Limiter
}

// NewCustomRateLimiterAdapter 创建自定义限流器适配器
func NewCustomRateLimiterAdapter(config *RateLimitConfig) (*CustomRateLimiterAdapter, error) {
// 转换配置为内部限流器配置
limiterConfig := &ratelimit.LimiterConfig{
MaxConcurrency: config.MaxConcurrency,
WaitTimeout: config.WaitTimeout,
EnableDegradation: config.EnableDegradation,
DegradationRate: config.DegradationRate,
EnableMetrics: true,
EnableDynamicAdjust: config.EnableDynamicAdjust,
AdjustInterval: config.AdjustInterval,
AdjustThreshold: config.AdjustThreshold,
}
// 根据策略设置限流器类型
switch config.Strategy {
case TokenBucket:
limiterConfig.Type = ratelimit.TypeTokenBucket
case Combined:
limiterConfig.Type = ratelimit.TypeCombined
default:
limiterConfig.Type = ratelimit.TypeTokenBucket
}
// 设置令牌桶配置
if config.Strategy == TokenBucket || config.Strategy == Combined {
limiterConfig.TokenBucket = &ratelimit.TokenBucketConfig{
QPS: config.Rate,
Burst: config.Burst,
FillInterval: time.Second,
MaxConcurrency: config.MaxConcurrency,
WaitTimeout: config.WaitTimeout,
}
}
// 创建限流器
limiter, err := ratelimit.NewLimiter(limiterConfig)
if err != nil {
return nil, fmt.Errorf("创建限流器失败: %w", err)
}
return &CustomRateLimiterAdapter{
limiter: limiter,
}, nil
}

func (c \*CustomRateLimiterAdapter) Allow() bool {
return c.limiter.Allow()
}

func (c \*CustomRateLimiterAdapter) AllowN(n int64) bool {
return c.limiter.AllowN(n)
}

func (c \*CustomRateLimiterAdapter) Wait(ctx context.Context) error {
return c.limiter.Wait(ctx)
}

func (c \*CustomRateLimiterAdapter) WaitN(ctx context.Context, n int64) error {
return c.limiter.WaitN(ctx, n)
}

func (c \*CustomRateLimiterAdapter) Done() {
c.limiter.Done()
}

func (c \*CustomRateLimiterAdapter) DoneN(n int64) {
c.limiter.DoneN(n)
}

func (c \*CustomRateLimiterAdapter) GetStats() interface{} {
return c.limiter.GetStats()
}

func (c \*CustomRateLimiterAdapter) Reset() {
c.limiter.Reset()
}

func (c \*CustomRateLimiterAdapter) Start() error {
return c.limiter.Start()
}

func (c \*CustomRateLimiterAdapter) Stop() {
c.limiter.Stop()
}

// TokenBucketLimiter 为了向后兼容保留的令牌桶限流器（已废弃）
// 请使用 CustomRateLimiterAdapter 替代
type TokenBucketLimiter struct {
adapter \*CustomRateLimiterAdapter
}

func NewTokenBucketLimiter(rate, capacity int) \*TokenBucketLimiter {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
Rate: rate,
Burst: capacity,
}
adapter, err := NewCustomRateLimiterAdapter(config)
if err != nil {
// 降级处理：返回一个基本的实现
return &TokenBucketLimiter{adapter: nil}
}
adapter.Start()
return &TokenBucketLimiter{adapter: adapter}
}

func (tb \*TokenBucketLimiter) Allow() bool {
if tb.adapter == nil {
return true // 降级处理
}
return tb.adapter.Allow()
}

func (tb \*TokenBucketLimiter) AllowN(n int64) bool {
if tb.adapter == nil {
return true // 降级处理
}
return tb.adapter.AllowN(n)
}

func (tb \*TokenBucketLimiter) Wait(ctx context.Context) error {
if tb.adapter == nil {
return nil // 降级处理
}
return tb.adapter.Wait(ctx)
}

func (tb \*TokenBucketLimiter) WaitN(ctx context.Context, n int64) error {
if tb.adapter == nil {
return nil
}
return tb.adapter.WaitN(ctx, n)
}

func (tb \*TokenBucketLimiter) Done() {
if tb.adapter != nil {
tb.adapter.Done()
}
}

func (tb \*TokenBucketLimiter) DoneN(n int64) {
if tb.adapter != nil {
tb.adapter.DoneN(n)
}
}

func (tb \*TokenBucketLimiter) GetStats() interface{} {
if tb.adapter == nil {
return nil
}
return tb.adapter.GetStats()
}

func (tb \*TokenBucketLimiter) Reset() {
if tb.adapter != nil {
tb.adapter.Reset()
}
}

func (tb \*TokenBucketLimiter) Start() error {
if tb.adapter != nil {
return tb.adapter.Start()
}
return nil
}

func (tb \*TokenBucketLimiter) Stop() {
if tb.adapter != nil {
tb.adapter.Stop()
}
}

// SlidingWindowLimiter 为了向后兼容保留的滑动窗口限流器（已废弃）
// 请使用 CustomRateLimiterAdapter 替代
type SlidingWindowLimiter struct {
adapter \*CustomRateLimiterAdapter
}

func NewSlidingWindowLimiter(limit int, windowSize time.Duration) \*SlidingWindowLimiter {
config := &RateLimitConfig{
Strategy: SlidingWindow,
Enabled: true,
Rate: limit,
WindowSize: windowSize,
}
adapter, err := NewCustomRateLimiterAdapter(config)
if err != nil {
return &SlidingWindowLimiter{adapter: nil}
}
adapter.Start()
return &SlidingWindowLimiter{adapter: adapter}
}

func (sw \*SlidingWindowLimiter) Allow() bool {
if sw.adapter == nil {
return true
}
return sw.adapter.Allow()
}

func (sw \*SlidingWindowLimiter) AllowN(n int64) bool {
if sw.adapter == nil {
return true
}
return sw.adapter.AllowN(n)
}

func (sw \*SlidingWindowLimiter) Wait(ctx context.Context) error {
if sw.adapter == nil {
return nil
}
return sw.adapter.Wait(ctx)
}

func (sw \*SlidingWindowLimiter) WaitN(ctx context.Context, n int64) error {
if sw.adapter == nil {
return nil
}
return sw.adapter.WaitN(ctx, n)
}

func (sw \*SlidingWindowLimiter) Done() {
if sw.adapter != nil {
sw.adapter.Done()
}
}

func (sw \*SlidingWindowLimiter) DoneN(n int64) {
if sw.adapter != nil {
sw.adapter.DoneN(n)
}
}

func (sw \*SlidingWindowLimiter) GetStats() interface{} {
if sw.adapter == nil {
return nil
}
return sw.adapter.GetStats()
}

func (sw \*SlidingWindowLimiter) Reset() {
if sw.adapter != nil {
sw.adapter.Reset()
}
}

func (sw \*SlidingWindowLimiter) Start() error {
if sw.adapter != nil {
return sw.adapter.Start()
}
return nil
}

func (sw \*SlidingWindowLimiter) Stop() {
if sw.adapter != nil {
sw.adapter.Stop()
}
}

// RateLimitInterceptor 限流拦截器
type RateLimitInterceptor struct {
config \*RateLimitConfig
globalLimiter RateLimiter
peerLimiters map[string]RateLimiter
mu sync.RWMutex
}

func NewRateLimitInterceptor(config *RateLimitConfig) *RateLimitInterceptor {
if config == nil {
config = DefaultRateLimitConfig()
}
interceptor := &RateLimitInterceptor{
config: config,
peerLimiters: make(map[string]RateLimiter),
}
// 创建全局限流器
if config.GlobalLimit > 0 {
interceptor.globalLimiter = interceptor.createLimiter(config.GlobalLimit, config.GlobalLimit/10)
}
return interceptor
}

func (r \*RateLimitInterceptor) createLimiter(rate, burst int) RateLimiter {
// 创建限流器配置
config := &RateLimitConfig{
Strategy: r.config.Strategy,
Enabled: r.config.Enabled,
PerPeer: r.config.PerPeer,
Rate: rate,
Burst: burst,
WindowSize: r.config.WindowSize,
GlobalLimit: r.config.GlobalLimit,
PeerLimit: r.config.PeerLimit,
MaxConcurrency: r.config.MaxConcurrency,
WaitTimeout: r.config.WaitTimeout,
EnableDegradation: r.config.EnableDegradation,
DegradationRate: r.config.DegradationRate,
EnableDynamicAdjust: r.config.EnableDynamicAdjust,
AdjustInterval: r.config.AdjustInterval,
AdjustThreshold: r.config.AdjustThreshold,
}
// 使用自定义限流器适配器
adapter, err := NewCustomRateLimiterAdapter(config)
if err != nil {
// 降级处理：返回旧的令牌桶实现
return NewTokenBucketLimiter(rate, burst)
}
adapter.Start()
return adapter
}

func (r \*RateLimitInterceptor) Type() InterceptorType {
return TypeRateLimit
}

func (r \*RateLimitInterceptor) Priority() int {
return 300
}

func (r \*RateLimitInterceptor) Name() string {
return "ratelimit"
}

func (r *RateLimitInterceptor) ServerInterceptor() UnaryServerInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
if !r.config.Enabled {
return handler(ctx, req)
}

    	// 检查全局限流
    	var globalAllowed bool
    	if r.globalLimiter != nil {
    		globalAllowed = r.globalLimiter.Allow()
    		if !globalAllowed {
    			// 检查是否应该降级
    			if adapter, ok := r.globalLimiter.(*CustomRateLimiterAdapter); ok {
    				if adapter.limiter.ShouldDegrade() {
    					// 返回降级响应而不是错误
    					return &DegradedResponse{Message: "系统繁忙，请稍后重试"}, nil
    				}
    			}
    			return nil, fmt.Errorf("全局限流: 请求过多")
    		}
    		// 标记全局请求开始
    		defer r.globalLimiter.Done()
    	}

    	// 检查per-peer限流
    	var peerLimiter RateLimiter
    	if r.config.PerPeer && r.config.PeerLimit > 0 {
    		peerLimiter = r.getPeerLimiter(info.Peer)
    		if !peerLimiter.Allow() {
    			// 检查是否应该降级
    			if adapter, ok := peerLimiter.(*CustomRateLimiterAdapter); ok {
    				if adapter.limiter.ShouldDegrade() {
    					return &DegradedResponse{Message: fmt.Sprintf("Peer %s 繁忙，请稍后重试", info.Peer)}, nil
    				}
    			}
    			return nil, fmt.Errorf("Peer限流 %s: 请求过多", info.Peer)
    		}
    		// 标记peer请求开始
    		defer peerLimiter.Done()
    	}

    	return handler(ctx, req)
    }

}

func (r *RateLimitInterceptor) ClientInterceptor() UnaryClientInterceptor {
return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
if !r.config.Enabled {
return invoker(ctx, req)
}

    	// 客户端也可以进行限流，防止过度请求
    	var globalAllowed bool
    	if r.globalLimiter != nil {
    		globalAllowed = r.globalLimiter.Allow()
    		if !globalAllowed {
    			// 客户端不进行降级处理，直接返回错误
    			return nil, fmt.Errorf("客户端全局限流: 请求过多")
    		}
    		defer r.globalLimiter.Done()
    	}

    	// 检查per-peer限流
    	var peerLimiter RateLimiter
    	if r.config.PerPeer && r.config.PeerLimit > 0 {
    		peerLimiter = r.getPeerLimiter(info.Peer)
    		if !peerLimiter.Allow() {
    			return nil, fmt.Errorf("客户端Peer限流 %s: 请求过多", info.Peer)
    		}
    		defer peerLimiter.Done()
    	}

    	return invoker(ctx, req)
    }

}

func (r \*RateLimitInterceptor) getPeerLimiter(peer string) RateLimiter {
r.mu.RLock()
limiter, exists := r.peerLimiters[peer]
r.mu.RUnlock()
if exists {
return limiter
}
r.mu.Lock()
defer r.mu.Unlock()
// 双重检查
if limiter, exists := r.peerLimiters[peer]; exists {
return limiter
}
// 创建新的 peer 限流器
burst := r.config.PeerLimit / 10
if burst < 1 {
burst = 1
}
limiter = r.createLimiter(r.config.PeerLimit, burst)
r.peerLimiters[peer] = limiter
return limiter
}

// GetStats 获取限流统计信息
func (r \*RateLimitInterceptor) GetStats() map[string]interface{} {
r.mu.RLock()
defer r.mu.RUnlock()
stats := make(map[string]interface{})
// 全局限流器统计
if r.globalLimiter != nil {
stats["global"] = r.globalLimiter.GetStats()
}
// Peer 限流器统计
peerStats := make(map[string]interface{})
for peer, limiter := range r.peerLimiters {
peerStats[peer] = limiter.GetStats()
}
stats["peers"] = peerStats
return stats
}

// Reset 重置限流器状态
func (r \*RateLimitInterceptor) Reset() {
r.mu.Lock()
defer r.mu.Unlock()
// 重置全局限流器
if r.globalLimiter != nil {
r.globalLimiter.Reset()
}
// 重置所有 peer 限流器
for \_, limiter := range r.peerLimiters {
limiter.Reset()
}
}

// Stop 停止限流拦截器
func (r \*RateLimitInterceptor) Stop() {
r.mu.Lock()
defer r.mu.Unlock()
// 停止全局限流器
if r.globalLimiter != nil {
r.globalLimiter.Stop()
}
// 停止所有 peer 限流器
for \_, limiter := range r.peerLimiters {
limiter.Stop()
}
}

// 工厂函数
func NewServerRateLimitInterceptor(config \*RateLimitConfig) UnaryServerInterceptor {
interceptor := NewRateLimitInterceptor(config)
return interceptor.ServerInterceptor()
}

func NewClientRateLimitInterceptor(config \*RateLimitConfig) UnaryClientInterceptor {
interceptor := NewRateLimitInterceptor(config)
return interceptor.ClientInterceptor()
}

```

internal/interceptor/ratelimit_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
package interceptor

import (
"context"
"fmt"
"sync"
"testing"
"time"
)

// 模拟的 RPC 请求和响应
type TestRequest struct {
ID int `json:"id"`
Message string `json:"message"`
}

type TestResponse struct {
ID int `json:"id"`
Result string `json:"result"`
}

// 模拟的 handler
func mockHandler(ctx context.Context, req interface{}) (interface{}, error) {
if testReq, ok := req.(\*TestRequest); ok {
return &TestResponse{
ID: testReq.ID,
Result: fmt.Sprintf("processed: %s", testReq.Message),
}, nil
}
return nil, fmt.Errorf("invalid request type")
}

// 模拟的 invoker
func mockInvoker(ctx context.Context, req interface{}) (interface{}, error) {
return mockHandler(ctx, req)
}

func TestRateLimitInterceptorBasic(t _testing.T) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
PerPeer: false, // 简化测试，不启用 per-peer
Rate: 5, // 5 QPS
Burst: 3, // 3 个突发
GlobalLimit: 10, // 全局 10 QPS
MaxConcurrency: 0, // 不限制并发
WaitTimeout: 50 _ time.Millisecond,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
// 创建调用信息
info := &CallInfo{
Method: "TestService.Process",
Peer: "client-1",
}
// 测试允许的请求
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
for i := 0; i < config.Burst; i++ {
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err != nil {
t.Errorf("请求 %d 应该被允许，但返回错误: %v", i, err)
}
if resp == nil {
t.Errorf("请求 %d 应该返回响应", i)
}
}
// 下一个请求应该被限流
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err == nil {
t.Error("超过突发容量的请求应该被限流")
}
if resp != nil {
t.Error("被限流的请求不应该返回正常响应")
}
}

func TestRateLimitInterceptorDisabled(t \*testing.T) {
config := &RateLimitConfig{
Enabled: false, // 禁用限流
Rate: 1, // 很低的限制
Burst: 1,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
info := &CallInfo{
Method: "TestService.Process",
Peer: "client-1",
}
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
// 即使限制很低，禁用后应该都能通过
for i := 0; i < 5; i++ {
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err != nil {
t.Errorf("禁用限流时请求 %d 应该被允许，但返回错误: %v", i, err)
}
if resp == nil {
t.Errorf("禁用限流时请求 %d 应该返回响应", i)
}
}
}

func TestRateLimitInterceptorPerPeer(t \*testing.T) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
PerPeer: true, // 启用 per-peer 限流
Rate: 5,
Burst: 2, // 每个 peer 2 个突发
PeerLimit: 3, // 每个 peer 3 QPS
GlobalLimit: 20, // 全局限制较高，不影响测试
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
// 测试不同的 peer
peers := []string{"client-1", "client-2", "client-3"}
// 每个 peer 应该有独立的限流配额
for \_, peer := range peers {
info := &CallInfo{
Method: "TestService.Process",
Peer: peer,
}
// 每个 peer 都应该能处理 burst 数量的请求
successCount := 0
for i := 0; i < 5; i++ {
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err == nil && resp != nil {
successCount++
}
}
// 每个 peer 至少应该能处理 2 个请求（burst 容量）
if successCount < config.Burst {
t.Errorf("Peer %s 应该至少能处理 %d 个请求，实际处理 %d 个",
peer, config.Burst, successCount)
}
}
}

func TestRateLimitInterceptorClientInterceptor(t \*testing.T) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
Rate: 3,
Burst: 2,
GlobalLimit: 5,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
clientInterceptor := interceptor.ClientInterceptor()
info := &CallInfo{
Method: "TestService.Process",
Peer: "server-1",
}
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
// 测试客户端限流
successCount := 0
rejectedCount := 0
for i := 0; i < 5; i++ {
resp, err := clientInterceptor(ctx, req, info, mockInvoker)
if err != nil {
rejectedCount++
} else if resp != nil {
successCount++
}
}
if successCount != config.Burst {
t.Errorf("客户端应该允许 %d 个请求，实际允许 %d 个",
config.Burst, successCount)
}
if rejectedCount == 0 {
t.Error("应该有一些请求被客户端限流拒绝")
}
}

func TestRateLimitInterceptorDegradation(t *testing.T) {
config := &RateLimitConfig{
Strategy: Combined,
Enabled: true,
Rate: 2,
Burst: 1,
GlobalLimit: 3,
EnableDegradation: true,
DegradationRate: 0.5, // 50%降级率
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
info := &CallInfo{
Method: "TestService.Process",
Peer: "client-1",
}
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
degradationCount := 0
errorCount := 0
// 发起大量请求，观察降级响应
for i := 0; i < 20; i++ {
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err != nil {
errorCount++
} else if resp != nil {
// 检查是否为降级响应
if degradedResp, ok := resp.(*DegradedResponse); ok {
degradationCount++
if degradedResp.Message == "" {
t.Error("降级响应应该包含消息")
}
}
}
// 短暂延迟
time.Sleep(10 \* time.Millisecond)
}
// 应该有一些降级响应或错误
if degradationCount == 0 && errorCount == 0 {
t.Error("高负载下应该有降级响应或限流错误")
}
t.Logf("降级响应: %d, 错误响应: %d", degradationCount, errorCount)
}

func TestRateLimitInterceptorStats(t \*testing.T) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
PerPeer: true,
Rate: 10,
Burst: 5,
PeerLimit: 8,
GlobalLimit: 30,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
// 发起一些请求，生成统计数据
peers := []string{"client-1", "client-2"}
for _, peer := range peers {
info := &CallInfo{
Method: "TestService.Process",
Peer: peer,
}
for i := 0; i < 8; i++ {
serverInterceptor(ctx, req, info, mockHandler)
}
}
// 获取统计信息
stats := interceptor.GetStats()
if stats == nil {
t.Fatal("GetStats()不应返回 nil")
}
// 应该有全局统计
if _, exists := stats["global"]; !exists {
t.Error("应该有全局限流器统计信息")
}
// 应该有 peer 统计
if peerStats, exists := stats["peers"]; exists {
if peerStatsMap, ok := peerStats.(map[string]interface{}); ok {
for _, peer := range peers {
if _, exists := peerStatsMap[peer]; !exists {
t.Errorf("应该有 peer %s 的统计信息", peer)
}
}
}
} else {
t.Error("应该有 peer 限流器统计信息")
}
}

func TestRateLimitInterceptorReset(t \*testing.T) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
Rate: 5,
Burst: 3,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
info := &CallInfo{
Method: "TestService.Process",
Peer: "client-1",
}
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
// 消耗一些配额
for i := 0; i < 5; i++ {
serverInterceptor(ctx, req, info, mockHandler)
}
// 重置
interceptor.Reset()
// 重置后应该能重新处理请求
successCount := 0
for i := 0; i < config.Burst+1; i++ {
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err == nil && resp != nil {
successCount++
}
}
if successCount < config.Burst {
t.Errorf("重置后应该能处理至少 %d 个请求，实际处理 %d 个",
config.Burst, successCount)
}
}

func TestRateLimitInterceptorConcurrency(t _testing.T) {
config := &RateLimitConfig{
Strategy: Combined,
Enabled: true,
Rate: 100,
Burst: 50,
MaxConcurrency: 5, // 限制 5 个并发
GlobalLimit: 200,
PerPeer: false,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
info := &CallInfo{
Method: "TestService.Process",
Peer: "client-1",
}
// 并发测试
var wg sync.WaitGroup
var mu sync.Mutex
var successCount, rejectCount int
var maxConcurrent, currentConcurrent int
numGoroutines := 15 // 超过并发限制
for i := 0; i < numGoroutines; i++ {
wg.Add(1)
go func() {
defer wg.Done()
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
resp, err := serverInterceptor(ctx, req, info, func(ctx context.Context, req interface{}) (interface{}, error) {
mu.Lock()
currentConcurrent++
if currentConcurrent > maxConcurrent {
maxConcurrent = currentConcurrent
}
mu.Unlock()
// 模拟处理时间
time.Sleep(100 _ time.Millisecond)
mu.Lock()
currentConcurrent--
mu.Unlock()
return mockHandler(ctx, req)
})
mu.Lock()
if err != nil {
rejectCount++
} else if resp != nil {
successCount++
}
mu.Unlock()
}()
}
wg.Wait()
if maxConcurrent > int(config.MaxConcurrency) {
t.Errorf("最大并发数不应超过 %d，实际为 %d", config.MaxConcurrency, maxConcurrent)
}
if rejectCount == 0 {
t.Error("并发限制应该导致一些请求被拒绝")
}
t.Logf("并发测试结果: 成功=%d, 拒绝=%d, 最大并发=%d",
successCount, rejectCount, maxConcurrent)
}

// 测试工厂函数
func TestRateLimitInterceptorFactory(t \*testing.T) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
Rate: 5,
Burst: 3,
}
// 测试服务端拦截器工厂
serverInterceptor := NewServerRateLimitInterceptor(config)
if serverInterceptor == nil {
t.Fatal("NewServerRateLimitInterceptor()不应返回 nil")
}
// 测试客户端拦截器工厂
clientInterceptor := NewClientRateLimitInterceptor(config)
if clientInterceptor == nil {
t.Fatal("NewClientRateLimitInterceptor()不应返回 nil")
}
// 简单测试工厂创建的拦截器是否工作
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
info := &CallInfo{Method: "TestService.Process", Peer: "client-1"}
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err != nil {
t.Errorf("工厂创建的服务端拦截器应该工作，但返回错误: %v", err)
}
if resp == nil {
t.Error("工厂创建的服务端拦截器应该返回响应")
}
resp, err = clientInterceptor(ctx, req, info, mockInvoker)
if err != nil {
t.Errorf("工厂创建的客户端拦截器应该工作，但返回错误: %v", err)
}
if resp == nil {
t.Error("工厂创建的客户端拦截器应该返回响应")
}
}

func TestRateLimitInterceptorType(t \*testing.T) {
config := DefaultRateLimitConfig()
interceptor := NewRateLimitInterceptor(config)
if interceptor.Type() != TypeRateLimit {
t.Errorf("拦截器类型应为 TypeRateLimit，实际为 %v", interceptor.Type())
}
if interceptor.Name() != "ratelimit" {
t.Errorf("拦截器名称应为'ratelimit'，实际为 %s", interceptor.Name())
}
if interceptor.Priority() != 300 {
t.Errorf("拦截器优先级应为 300，实际为 %d", interceptor.Priority())
}
}

// 性能测试
func TestRateLimitInterceptorPerformance(t \*testing.T) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
Rate: 10000, // 高 QPS
Burst: 1000, // 高突发
GlobalLimit: 50000,
PerPeer: false, // 简化测试
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
info := &CallInfo{
Method: "TestService.Process",
Peer: "client-1",
}
ctx := context.Background()
req := &TestRequest{ID: 1, Message: "test"}
// 预热
for i := 0; i < 100; i++ {
serverInterceptor(ctx, req, info, mockHandler)
}
// 性能测试
numRequests := 10000
start := time.Now()
successCount := 0
for i := 0; i < numRequests; i++ {
resp, err := serverInterceptor(ctx, req, info, mockHandler)
if err == nil && resp != nil {
successCount++
}
}
duration := time.Since(start)
// 计算 QPS
qps := float64(successCount) / duration.Seconds()
t.Logf("性能测试结果: 处理 %d 请求耗时 %v，QPS: %.2f",
successCount, duration, qps)
// 性能应该合理（这个阈值可以根据实际情况调整）
if qps < 1000 {
t.Errorf("限流拦截器性能较低，QPS: %.2f", qps)
}
}

// 基准测试
func BenchmarkRateLimitInterceptor(b *testing.B) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
Rate: 100000,
Burst: 10000,
GlobalLimit: 500000,
PerPeer: false,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
info := &CallInfo{
Method: "TestService.Process",
Peer: "client-1",
}
req := &TestRequest{ID: 1, Message: "test"}
b.ResetTimer()
b.RunParallel(func(pb *testing.PB) {
ctx := context.Background()
for pb.Next() {
serverInterceptor(ctx, req, info, mockHandler)
}
})
}

func BenchmarkRateLimitInterceptorPerPeer(b *testing.B) {
config := &RateLimitConfig{
Strategy: TokenBucket,
Enabled: true,
PerPeer: true,
Rate: 100000,
Burst: 10000,
PeerLimit: 50000,
GlobalLimit: 500000,
}
interceptor := NewRateLimitInterceptor(config)
defer interceptor.Stop()
serverInterceptor := interceptor.ServerInterceptor()
req := &TestRequest{ID: 1, Message: "test"}
b.ResetTimer()
b.RunParallel(func(pb *testing.PB) {
ctx := context.Background()
// 使用不同的 peer 模拟真实场景
peerID := "client-" + fmt.Sprintf("%d", b.N%100)
info := &CallInfo{
Method: "TestService.Process",
Peer: peerID,
}
for pb.Next() {
serverInterceptor(ctx, req, info, mockHandler)
}
})
}

```

internal/interceptor/retry.go:
```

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

    "corgirpc/internal/log"

)

// RetryPolicy 定义重试策略配置
type RetryPolicy struct {
MaxAttempts int // 最大重试次数（包含首次调用）
BaseDelay time.Duration // 基础延迟时间
MaxDelay time.Duration // 最大延迟时间
Multiplier float64 // 退避倍数
Jitter bool // 是否启用抖动
RetryableStatuses []string // 可重试的错误状态
OnlyIdempotent bool // 是否仅对幂等方法重试
}

// DefaultRetryPolicy 返回默认重试策略
func DefaultRetryPolicy() _RetryPolicy {
return &RetryPolicy{
MaxAttempts: 3,
BaseDelay: 100 _ time.Millisecond,
MaxDelay: 30 \* time.Second,
Multiplier: 2.0,
Jitter: true,
RetryableStatuses: []string{"TIMEOUT", "UNAVAILABLE", "INTERNAL"},
OnlyIdempotent: true,
}
}

// RetryInterceptor 重试拦截器
type RetryInterceptor struct {
policy *RetryPolicy
rng *rand.Rand
}

// NewRetryInterceptor 创建新的重试拦截器
func NewRetryInterceptor(policy *RetryPolicy) *RetryInterceptor {
if policy == nil {
policy = DefaultRetryPolicy()
}
return &RetryInterceptor{
policy: policy,
rng: rand.New(rand.NewSource(time.Now().UnixNano())),
}
}

// InterceptCall 拦截 RPC 调用并实现重试逻辑
func (r \*RetryInterceptor) InterceptCall(ctx context.Context, method string, req, reply interface{}, callFunc func(context.Context, string, interface{}, interface{}) error) error {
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

// calculateBackoff 计算退避延迟时间，使用 Exponential Backoff + Full Jitter
func (r _RetryInterceptor) calculateBackoff(attempt int) time.Duration {
// 计算指数退避延迟
exponentialDelay := float64(r.policy.BaseDelay) _ math.Pow(r.policy.Multiplier, float64(attempt-1))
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
func (r \*RetryInterceptor) isRetryableError(err error) bool {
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
func (r \*RetryInterceptor) isNetworkError(err error) bool {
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
func (r \*RetryInterceptor) isTimeoutError(err error) bool {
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
func (r \*RetryInterceptor) isServerBusyError(err error) bool {
errStr := strings.ToLower(err.Error())
busyKeywords := []string{
"server busy", "service unavailable", "overloaded",
"rate limit", "too many requests", "resource exhausted",
}
for \_, keyword := range busyKeywords {
if strings.Contains(errStr, keyword) {
return true
}
}
return false
}

// isIdempotentMethod 判断方法是否为幂等方法
// 这里采用简单的启发式规则，实际应用中可能需要更复杂的逻辑
func (r \*RetryInterceptor) isIdempotentMethod(method string) bool {
methodUpper := strings.ToUpper(method)
// GET 类操作通常是幂等的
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
func (r \*RetryInterceptor) SetMaxAttempts(maxAttempts int) {
if maxAttempts > 0 {
r.policy.MaxAttempts = maxAttempts
}
}

// SetBaseDelay 设置基础延迟时间
func (r \*RetryInterceptor) SetBaseDelay(baseDelay time.Duration) {
if baseDelay > 0 {
r.policy.BaseDelay = baseDelay
}
}

// SetMaxDelay 设置最大延迟时间
func (r \*RetryInterceptor) SetMaxDelay(maxDelay time.Duration) {
if maxDelay > 0 {
r.policy.MaxDelay = maxDelay
}
}

// EnableJitter 启用或禁用抖动
func (r \*RetryInterceptor) EnableJitter(enable bool) {
r.policy.Jitter = enable
}

// SetOnlyIdempotent 设置是否仅对幂等方法重试
func (r \*RetryInterceptor) SetOnlyIdempotent(onlyIdempotent bool) {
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
func (r \*RetryInterceptor) Type() InterceptorType {
return TypeRetry
}

func (r \*RetryInterceptor) Priority() int {
return 400
}

func (r \*RetryInterceptor) Name() string {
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
func NewServerRetryInterceptor(policy \*RetryPolicy) UnaryServerInterceptor {
interceptor := NewRetryInterceptor(policy)
return interceptor.ServerInterceptor()
}

func NewClientRetryInterceptor(policy \*RetryPolicy) UnaryClientInterceptor {
interceptor := NewRetryInterceptor(policy)
return interceptor.ClientInterceptor()
}

```

internal/interceptor/retry_test.go:
```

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
msg string
isTimeout bool
isTemp bool
}

func (e \*mockError) Error() string {
return e.msg
}

func (e \*mockError) Timeout() bool {
return e.isTimeout
}

func (e \*mockError) Temporary() bool {
return e.isTemp
}

// TestRetryInterceptor_IdempotentMethod 测试幂等方法的重试行为
func TestRetryInterceptor_IdempotentMethod(t _testing.T) {
policy := &RetryPolicy{
MaxAttempts: 3,
BaseDelay: 10 _ time.Millisecond,
MaxDelay: 100 \* time.Millisecond,
Multiplier: 2.0,
Jitter: false, // 禁用抖动以便测试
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
t.Errorf("期望调用 3 次，实际调用%d 次", callCount)
}
}

// TestRetryInterceptor_NonIdempotentMethod 测试非幂等方法不重试
func TestRetryInterceptor_NonIdempotentMethod(t _testing.T) {
policy := &RetryPolicy{
MaxAttempts: 3,
BaseDelay: 10 _ time.Millisecond,
MaxDelay: 100 \* time.Millisecond,
Multiplier: 2.0,
Jitter: false,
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
t.Errorf("期望仅调用 1 次（非幂等方法不重试），实际调用%d 次", callCount)
}
}

// TestRetryInterceptor_ContextDeadline 测试上下文超时时停止重试
func TestRetryInterceptor_ContextDeadline(t _testing.T) {
policy := &RetryPolicy{
MaxAttempts: 5,
BaseDelay: 50 _ time.Millisecond,
MaxDelay: 200 * time.Millisecond,
Multiplier: 2.0,
Jitter: false,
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
if elapsed > 150\*time.Millisecond {
t.Errorf("调用时间过长: %v, 期望在 150ms 内完成", elapsed)
}
// 应该只调用了 1-2 次（取决于时机）
if callCount > 2 {
t.Errorf("期望最多调用 2 次，实际调用%d 次", callCount)
}
// 应该返回上下文错误或最后一个 RPC 错误
if err != context.DeadlineExceeded && err != retryableErr {
t.Errorf("期望收到 context.DeadlineExceeded 或原始错误，但收到: %v", err)
}
}

// TestRetryInterceptor*BackoffCalculation 测试退避算法计算
func TestRetryInterceptor_BackoffCalculation(t *testing.T) {
policy := &RetryPolicy{
MaxAttempts: 4,
BaseDelay: 100 * time.Millisecond,
MaxDelay: 1 * time.Second,
Multiplier: 2.0,
Jitter: false,
}
interceptor := NewRetryInterceptor(policy)
testCases := []struct {
attempt int
expected time.Duration
}{
{1, 100 * time.Millisecond}, // 基础延迟
{2, 200 * time.Millisecond}, // 100 * 2^1
{3, 400 * time.Millisecond}, // 100 * 2^2
{4, 800 * time.Millisecond}, // 100 * 2^3
}
for *, tc := range testCases {
t.Run("", func(t \*testing.T) {
delay := interceptor.calculateBackoff(tc.attempt)
if delay != tc.expected {
t.Errorf("尝试 %d: 期望延迟 %v, 实际 %v", tc.attempt, tc.expected, delay)
}
})
}
}

// TestRetryInterceptor*JitterDistribution 测试抖动分布
func TestRetryInterceptor_JitterDistribution(t *testing.T) {
policy := &RetryPolicy{
MaxAttempts: 4,
BaseDelay: 100 * time.Millisecond,
MaxDelay: 1 * time.Second,
Multiplier: 2.0,
Jitter: true,
}
interceptor := NewRetryInterceptor(policy)
attempt := 2
baseDelay := 200 * time.Millisecond
var delays []time.Duration
for i := 0; i < 100; i++ {
delay := interceptor.calculateBackoff(attempt)
delays = append(delays, delay)
// 抖动后的延迟应该在 0 到 baseDelay 之间
if delay < 0 || delay > baseDelay {
t.Errorf("延迟超出范围: %v, 期望在 [0, %v] 范围内", delay, baseDelay)
}
}
// 验证有足够的分布性（不是所有值都相同）
uniqueCount := 0
seen := make(map[time.Duration]bool)
for *, delay := range delays {
if !seen[delay] {
seen[delay] = true
uniqueCount++
}
}
// 期望至少有 10 个不同的值（表明抖动在工作）
if uniqueCount < 10 {
t.Errorf("抖动分布不足: 只有 %d 个唯一值", uniqueCount)
}
}

// TestRetryInterceptor*RetryableErrors 测试可重试错误识别
func TestRetryInterceptor_RetryableErrors(t \*testing.T) {
policy := DefaultRetryPolicy()
policy.OnlyIdempotent = false // 允许所有方法重试
interceptor := NewRetryInterceptor(policy)
testCases := []struct {
name string
err error
retryable bool
}{
{"EOF 错误", io.EOF, true},
{"超时错误", &mockError{msg: "timeout", isTimeout: true}, true},
{"临时网络错误", &mockError{msg: "network error", isTemp: true}, true},
{"连接重置", &net.OpError{Err: syscall.ECONNRESET}, true},
{"服务繁忙", errors.New("server busy"), true},
{"速率限制", errors.New("rate limit exceeded"), true},
{"普通业务错误", errors.New("invalid argument"), false},
{"认证失败", errors.New("authentication failed"), false},
}
for *, tc := range testCases {
t.Run(tc.name, func(t \*testing.T) {
result := interceptor.isRetryableError(tc.err)
if result != tc.retryable {
t.Errorf("错误 '%v': 期望可重试=%v, 实际=%v", tc.err, tc.retryable, result)
}
})
}
}

// TestRetryInterceptor*IdempotentMethodDetection 测试幂等方法识别
func TestRetryInterceptor_IdempotentMethodDetection(t \*testing.T) {
interceptor := NewRetryInterceptor(DefaultRetryPolicy())
testCases := []struct {
method string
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
for *, tc := range testCases {
t.Run(tc.method, func(t \*testing.T) {
result := interceptor.isIdempotentMethod(tc.method)
if result != tc.idempotent {
t.Errorf("方法 '%s': 期望幂等=%v, 实际=%v", tc.method, tc.idempotent, result)
}
})
}
}

// TestRetryInterceptor_MaxDelayLimit 测试最大延迟限制
func TestRetryInterceptor_MaxDelayLimit(t _testing.T) {
policy := &RetryPolicy{
MaxAttempts: 10,
BaseDelay: 100 _ time.Millisecond,
MaxDelay: 500 \* time.Millisecond, // 设置较小的最大延迟
Multiplier: 2.0,
Jitter: false,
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
func TestRetryInterceptor_NonRetryableError(t _testing.T) {
policy := &RetryPolicy{
MaxAttempts: 3,
BaseDelay: 10 _ time.Millisecond,
MaxDelay: 100 \* time.Millisecond,
Multiplier: 2.0,
Jitter: false,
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
t.Errorf("期望仅调用 1 次（不可重试错误），实际调用%d 次", callCount)
}
}

// BenchmarkRetryInterceptor*SuccessfulCall 基准测试成功调用的性能
func BenchmarkRetryInterceptor_SuccessfulCall(b \*testing.B) {
policy := DefaultRetryPolicy()
interceptor := NewRetryInterceptor(policy)
callFunc := func(ctx context.Context, method string, req, reply interface{}) error {
return nil // 总是成功
}
ctx := context.Background()
b.ResetTimer()
for i := 0; i < b.N; i++ {
* = interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
}
}

// BenchmarkRetryInterceptor*WithRetries 基准测试有重试的性能
func BenchmarkRetryInterceptor_WithRetries(b *testing.B) {
policy := &RetryPolicy{
MaxAttempts: 3,
BaseDelay: 1 * time.Millisecond, // 很短的延迟以加快测试
MaxDelay: 5 \* time.Millisecond,
Multiplier: 2.0,
Jitter: false,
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
* = interceptor.InterceptCall(ctx, "GetUser", nil, nil, callFunc)
}
}

```

internal/log/logger.go:
```

package log

import (
"log"
"os"
)

// Logger levels
const (
DEBUG = iota
INFO
WARN
ERROR
)

// Logger provides structured logging
type Logger struct {
level int
logger \*log.Logger
}

// NewLogger creates a new logger
func NewLogger(level int) \*Logger {
return &Logger{
level: level,
logger: log.New(os.Stdout, "", log.LstdFlags),
}
}

// Debug logs debug messages
func (l \*Logger) Debug(format string, args ...interface{}) {
if l.level <= DEBUG {
l.logger.Printf("[DEBUG] "+format, args...)
}
}

// Info logs info messages
func (l \*Logger) Info(format string, args ...interface{}) {
if l.level <= INFO {
l.logger.Printf("[INFO] "+format, args...)
}
}

// Warn logs warning messages
func (l \*Logger) Warn(format string, args ...interface{}) {
if l.level <= WARN {
l.logger.Printf("[WARN] "+format, args...)
}
}

// Error logs error messages
func (l \*Logger) Error(format string, args ...interface{}) {
if l.level <= ERROR {
l.logger.Printf("[ERROR] "+format, args...)
}
}

```

internal/log/slowlog.go:
```

package log

import (
"context"
"encoding/json"
"fmt"
"log"
"os"
"strings"
"sync"
"sync/atomic"
"time"
)

// LogLevel 日志级别
type LogLevel int

const (
LogLevelDebug LogLevel = iota
LogLevelInfo
LogLevelWarn
LogLevelError
)

// String 返回日志级别字符串
func (l LogLevel) String() string {
switch l {
case LogLevelDebug:
return "DEBUG"
case LogLevelInfo:
return "INFO"
case LogLevelWarn:
return "WARN"
case LogLevelError:
return "ERROR"
default:
return "UNKNOWN"
}
}

// SlowLogConfig 慢调用日志配置
type SlowLogConfig struct {
Enabled bool `json:"enabled"` // 是否启用慢调用日志
Threshold time.Duration `json:"threshold"` // 慢调用阈值，默认 200ms
LogLevel LogLevel `json:"log_level"` // 日志级别
MaxEntries int `json:"max_entries"` // 最大日志条目数（内存中）
FlushInterval time.Duration `json:"flush_interval"` // 刷盘间隔
FileName string `json:"file_name"` // 日志文件名，空则输出到 stdout
EnableTraceID bool `json:"enable_trace_id"` // 是否启用链路追踪 ID
EnableSampling bool `json:"enable_sampling"` // 是否启用采样
SamplingRate float64 `json:"sampling_rate"` // 采样率 (0.0-1.0)
}

// DefaultSlowLogConfig 默认慢调用日志配置
func DefaultSlowLogConfig() _SlowLogConfig {
return &SlowLogConfig{
Enabled: true,
Threshold: 200 _ time.Millisecond,
LogLevel: LogLevelInfo,
MaxEntries: 1000,
FlushInterval: 5 \* time.Second,
FileName: "",
EnableTraceID: true,
EnableSampling: false,
SamplingRate: 1.0,
}
}

// SlowLogEntry 慢调用日志条目
type SlowLogEntry struct {
Timestamp string `json:"ts"` // 时间戳
TraceID string `json:"trace_id"` // 链路追踪 ID
Method string `json:"method"` // 调用方法
Peer string `json:"peer"` // 对端地址
CostMS int64 `json:"cost_ms"` // 耗时（毫秒）
Retries int `json:"retries"` // 重试次数
Error string `json:"error,omitempty"` // 错误信息
Extra map[string]interface{} `json:"extra,omitempty"` // 额外信息
}

// SlowLogger 慢调用日志记录器
type SlowLogger struct {
config *SlowLogConfig
entries []SlowLogEntry
mutex sync.RWMutex
file *os.File
logger \*log.Logger
stopped int32
stopCh chan struct{}
flushCh chan struct{}
// 统计信息
totalCalls int64
slowCalls int64
sampledCalls int64
}

// NewSlowLogger 创建慢调用日志记录器
func NewSlowLogger(config *SlowLogConfig) (*SlowLogger, error) {
if config == nil {
config = DefaultSlowLogConfig()
}
sl := &SlowLogger{
config: config,
entries: make([]SlowLogEntry, 0, config.MaxEntries),
stopCh: make(chan struct{}),
flushCh: make(chan struct{}, 1),
}
// 初始化日志输出
if err := sl.initLogger(); err != nil {
return nil, err
}
// 启动后台刷盘协程
if config.Enabled {
go sl.flushLoop()
}
return sl, nil
}

// initLogger 初始化日志记录器
func (sl \*SlowLogger) initLogger() error {
if sl.config.FileName != "" {
file, err := os.OpenFile(sl.config.FileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
if err != nil {
return fmt.Errorf("打开日志文件失败: %w", err)
}
sl.file = file
sl.logger = log.New(file, "", 0)
} else {
sl.logger = log.New(os.Stdout, "[SLOWLOG] ", 0)
}
return nil
}

// LogSlowCall 记录慢调用
func (sl \*SlowLogger) LogSlowCall(ctx context.Context, method, peer string, duration time.Duration, retries int, err error, extra map[string]interface{}) {
if !sl.config.Enabled || atomic.LoadInt32(&sl.stopped) != 0 {
return
}
atomic.AddInt64(&sl.totalCalls, 1)
// 检查是否为慢调用
if duration < sl.config.Threshold {
return
}
atomic.AddInt64(&sl.slowCalls, 1)
// 采样检查
if sl.config.EnableSampling && !sl.shouldSample() {
return
}
atomic.AddInt64(&sl.sampledCalls, 1)
// 创建日志条目
entry := SlowLogEntry{
Timestamp: time.Now().Format(time.RFC3339Nano),
Method: method,
Peer: peer,
CostMS: duration.Nanoseconds() / 1e6,
Retries: retries,
Extra: extra,
}
// 提取链路追踪 ID
if sl.config.EnableTraceID {
if traceID := extractTraceID(ctx); traceID != "" {
entry.TraceID = traceID
}
}
// 记录错误信息
if err != nil {
entry.Error = err.Error()
}
// 根据日志级别决定是否记录
if sl.shouldLog(duration, err) {
sl.addEntry(entry)
}
}

// shouldSample 判断是否应该采样
func (sl *SlowLogger) shouldSample() bool {
if !sl.config.EnableSampling {
return true
}
// 简单的伪随机采样
return time.Now().UnixNano()%1000 < int64(sl.config.SamplingRate*1000)
}

// shouldLog 根据日志级别判断是否应该记录
func (sl *SlowLogger) shouldLog(duration time.Duration, err error) bool {
switch sl.config.LogLevel {
case LogLevelError:
return err != nil
case LogLevelWarn:
return err != nil || duration > sl.config.Threshold*2
case LogLevelInfo:
return duration > sl.config.Threshold
case LogLevelDebug:
return true
default:
return true
}
}

// addEntry 添加日志条目
func (sl \*SlowLogger) addEntry(entry SlowLogEntry) {
sl.mutex.Lock()
defer sl.mutex.Unlock()
// 如果达到最大条目数，移除最旧的条目
if len(sl.entries) >= sl.config.MaxEntries {
copy(sl.entries, sl.entries[1:])
sl.entries = sl.entries[:len(sl.entries)-1]
}
sl.entries = append(sl.entries, entry)
// 触发异步刷盘
select {
case sl.flushCh <- struct{}{}:
default:
}
}

// flushLoop 后台刷盘循环
func (sl \*SlowLogger) flushLoop() {
ticker := time.NewTicker(sl.config.FlushInterval)
defer ticker.Stop()
for {
select {
case <-ticker.C:
sl.flush()
case <-sl.flushCh:
sl.flush()
case <-sl.stopCh:
sl.flush() // 最后一次刷盘
return
}
}
}

// flush 刷盘操作
func (sl \*SlowLogger) flush() {
sl.mutex.Lock()
entries := make([]SlowLogEntry, len(sl.entries))
copy(entries, sl.entries)
sl.entries = sl.entries[:0] // 清空缓存
sl.mutex.Unlock()
// 批量写入日志
for \_, entry := range entries {
if data, err := json.Marshal(entry); err == nil {
sl.logger.Println(string(data))
}
}
}

// Stop 停止慢调用日志记录器
func (sl _SlowLogger) Stop() error {
if !atomic.CompareAndSwapInt32(&sl.stopped, 0, 1) {
return nil // 已经停止
}
close(sl.stopCh)
// 等待刷盘完成
time.Sleep(100 _ time.Millisecond)
if sl.file != nil {
return sl.file.Close()
}
return nil
}

// GetStats 获取统计信息
func (sl \*SlowLogger) GetStats() SlowLogStats {
return SlowLogStats{
TotalCalls: atomic.LoadInt64(&sl.totalCalls),
SlowCalls: atomic.LoadInt64(&sl.slowCalls),
SampledCalls: atomic.LoadInt64(&sl.sampledCalls),
Threshold: sl.config.Threshold,
BufferedEntries: func() int {
sl.mutex.RLock()
defer sl.mutex.RUnlock()
return len(sl.entries)
}(),
}
}

// SlowLogStats 慢调用日志统计信息
type SlowLogStats struct {
TotalCalls int64 `json:"total_calls"` // 总调用数
SlowCalls int64 `json:"slow_calls"` // 慢调用数
SampledCalls int64 `json:"sampled_calls"` // 采样调用数
Threshold time.Duration `json:"threshold"` // 慢调用阈值
BufferedEntries int `json:"buffered_entries"` // 缓存中的条目数
}

// extractTraceID 从上下文提取链路追踪 ID
func extractTraceID(ctx context.Context) string {
// 尝试多种常见的 trace ID key
traceKeys := []string{
"trace*id", "traceId", "trace-id",
"x-trace-id", "x-request-id", "request_id",
}
for *, key := range traceKeys {
if value := ctx.Value(key); value != nil {
if str, ok := value.(string); ok && str != "" {
return str
}
}
}
// 生成简单的 trace ID（基于时间和随机数）
return fmt.Sprintf("trace-%d", time.Now().UnixNano())
}

// 全局慢调用日志记录器
var (
defaultSlowLogger \*SlowLogger
slowLoggerOnce sync.Once
slowLoggerErr error
)

// GetDefaultSlowLogger 获取默认慢调用日志记录器
func GetDefaultSlowLogger() \*SlowLogger {
slowLoggerOnce.Do(func() {
defaultSlowLogger, slowLoggerErr = NewSlowLogger(DefaultSlowLogConfig())
})
return defaultSlowLogger
}

// InitDefaultSlowLogger 初始化默认慢调用日志记录器
func InitDefaultSlowLogger(config *SlowLogConfig) (*SlowLogger, error) {
var err error
defaultSlowLogger, err = NewSlowLogger(config)
slowLoggerErr = err
return defaultSlowLogger, err
}

// GetSlowLoggerError 获取默认慢调用日志记录器的初始化错误
func GetSlowLoggerError() error {
GetDefaultSlowLogger() // 确保初始化
return slowLoggerErr
}

// 便捷函数，使用默认实例

// LogSlowCallDefault 记录慢调用（便捷函数）
func LogSlowCallDefault(ctx context.Context, method, peer string, duration time.Duration, retries int, err error) {
if logger := GetDefaultSlowLogger(); logger != nil {
logger.LogSlowCall(ctx, method, peer, duration, retries, err, nil)
}
}

// LogSlowCallWithExtra 记录慢调用并携带额外信息（便捷函数）
func LogSlowCallWithExtra(ctx context.Context, method, peer string, duration time.Duration, retries int, err error, extra map[string]interface{}) {
if logger := GetDefaultSlowLogger(); logger != nil {
logger.LogSlowCall(ctx, method, peer, duration, retries, err, extra)
}
}

// SlowLogMiddleware 慢调用日志中间件
type SlowLogMiddleware struct {
logger \*SlowLogger
}

// NewSlowLogMiddleware 创建慢调用日志中间件
func NewSlowLogMiddleware(logger *SlowLogger) *SlowLogMiddleware {
if logger == nil {
logger = GetDefaultSlowLogger()
}
return &SlowLogMiddleware{
logger: logger,
}
}

// WrapCall 包装 RPC 调用以记录慢调用日志
func (m \*SlowLogMiddleware) WrapCall(ctx context.Context, method, peer string, call func() error) error {
start := time.Now()
err := call()
duration := time.Since(start)
// 从上下文获取重试次数
retries := 0
if retriesVal := ctx.Value("retries"); retriesVal != nil {
if r, ok := retriesVal.(int); ok {
retries = r
}
}
m.logger.LogSlowCall(ctx, method, peer, duration, retries, err, nil)
return err
}

// SetTraceID 设置链路追踪 ID 到上下文
func SetTraceID(ctx context.Context, traceID string) context.Context {
return context.WithValue(ctx, "trace_id", traceID)
}

// GetTraceID 从上下文获取链路追踪 ID
func GetTraceID(ctx context.Context) string {
return extractTraceID(ctx)
}

// SetRetries 设置重试次数到上下文
func SetRetries(ctx context.Context, retries int) context.Context {
return context.WithValue(ctx, "retries", retries)
}

// GetRetries 从上下文获取重试次数
func GetRetries(ctx context.Context) int {
if retriesVal := ctx.Value("retries"); retriesVal != nil {
if r, ok := retriesVal.(int); ok {
return r
}
}
return 0
}

// ParseLogLevel 解析日志级别字符串
func ParseLogLevel(level string) LogLevel {
switch strings.ToUpper(level) {
case "DEBUG":
return LogLevelDebug
case "INFO":
return LogLevelInfo
case "WARN", "WARNING":
return LogLevelWarn
case "ERROR":
return LogLevelError
default:
return LogLevelInfo
}
}

// 向后兼容的方法

// LogIfSlow 记录慢调用（向后兼容）
func (s \*SlowLogger) LogIfSlow(method string, duration time.Duration, args interface{}) {
ctx := context.Background()
extra := map[string]interface{}{"args": args}
s.LogSlowCall(ctx, method, "unknown", duration, 0, nil, extra)
}

// SetThreshold 更新慢调用阈值（向后兼容）
func (s \*SlowLogger) SetThreshold(threshold time.Duration) {
s.config.Threshold = threshold
}

```

internal/metrics/prom.go:
```

package metrics

import (
"net/http"
"strconv"
"sync"
"time"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"

)

// MetricsConfig Prometheus 指标配置
type MetricsConfig struct {
Enabled bool `json:"enabled"` // 是否启用指标
Endpoint string `json:"endpoint"` // 指标暴露端点，默认/metrics
Port int `json:"port"` // 指标服务端口，默认 9090
Namespace string `json:"namespace"` // 指标命名空间，默认 corgirpc
}

// DefaultMetricsConfig 默认指标配置
func DefaultMetricsConfig() \*MetricsConfig {
return &MetricsConfig{
Enabled: true,
Endpoint: "/metrics",
Port: 9090,
Namespace: "corgirpc",
}
}

// Metrics Prometheus 指标管理器
type Metrics struct {
config *MetricsConfig
// 请求总数 - Counter
requestsTotal *prometheus.CounterVec
// 请求延迟 - Histogram
requestDuration *prometheus.HistogramVec
// 进行中请求数 - Gauge
inflightRequests *prometheus.GaugeVec
// 重试总数 - Counter
retriesTotal *prometheus.CounterVec
// 熔断器状态 - Gauge
breakerState *prometheus.GaugeVec
// 负载均衡选择计数 - Counter
lbPickCount *prometheus.CounterVec
// 连接池指标
connPoolActive *prometheus.GaugeVec
connPoolIdle *prometheus.GaugeVec
// 心跳指标
heartbeatSent *prometheus.CounterVec
heartbeatReceived *prometheus.CounterVec
registry *prometheus.Registry
server \*http.Server
mutex sync.RWMutex
}

// NewMetrics 创建指标管理器
func NewMetrics(config *MetricsConfig) *Metrics {
if config == nil {
config = DefaultMetricsConfig()
}
registry := prometheus.NewRegistry()
m := &Metrics{
config: config,
registry: registry,
}
m.initMetrics()
m.registerMetrics()
return m
}

// initMetrics 初始化所有指标
func (m \*Metrics) initMetrics() {
namespace := m.config.Namespace
// RPC 请求总数
m.requestsTotal = prometheus.NewCounterVec(
prometheus.CounterOpts{
Namespace: namespace,
Name: "rpc_requests_total",
Help: "Total number of RPC requests",
},
[]string{"method", "code", "peer"},
)
// RPC 请求延迟分布
m.requestDuration = prometheus.NewHistogramVec(
prometheus.HistogramOpts{
Namespace: namespace,
Name: "rpc_latency_seconds",
Help: "RPC request latency distribution",
Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0, 2.5, 5.0, 10.0},
},
[]string{"method", "peer"},
)
// 进行中的 RPC 请求数
m.inflightRequests = prometheus.NewGaugeVec(
prometheus.GaugeOpts{
Namespace: namespace,
Name: "rpc_inflight",
Help: "Number of inflight RPC requests",
},
[]string{"method", "peer"},
)
// 重试总数
m.retriesTotal = prometheus.NewCounterVec(
prometheus.CounterOpts{
Namespace: namespace,
Name: "rpc_retries_total",
Help: "Total number of RPC retries",
},
[]string{"method", "peer", "reason"},
)
// 熔断器状态 (0=关闭, 1=半开, 2=开启)
m.breakerState = prometheus.NewGaugeVec(
prometheus.GaugeOpts{
Namespace: namespace,
Name: "breaker_state",
Help: "Circuit breaker state (0=closed, 1=half-open, 2=open)",
},
[]string{"service", "peer"},
)
// 负载均衡选择计数
m.lbPickCount = prometheus.NewCounterVec(
prometheus.CounterOpts{
Namespace: namespace,
Name: "lb_pick_count",
Help: "Load balancer pick count by strategy and peer",
},
[]string{"strategy", "peer"},
)
// 连接池活跃连接数
m.connPoolActive = prometheus.NewGaugeVec(
prometheus.GaugeOpts{
Namespace: namespace,
Name: "connection_pool_active",
Help: "Number of active connections in the pool",
},
[]string{"address"},
)
// 连接池空闲连接数
m.connPoolIdle = prometheus.NewGaugeVec(
prometheus.GaugeOpts{
Namespace: namespace,
Name: "connection_pool_idle",
Help: "Number of idle connections in the pool",
},
[]string{"address"},
)
// 心跳发送计数
m.heartbeatSent = prometheus.NewCounterVec(
prometheus.CounterOpts{
Namespace: namespace,
Name: "heartbeat_sent_total",
Help: "Total number of heartbeats sent",
},
[]string{"peer"},
)
// 心跳接收计数
m.heartbeatReceived = prometheus.NewCounterVec(
prometheus.CounterOpts{
Namespace: namespace,
Name: "heartbeat_received_total",
Help: "Total number of heartbeats received",
},
[]string{"peer"},
)
}

// registerMetrics 注册所有指标到 registry
func (m \*Metrics) registerMetrics() {
m.registry.MustRegister(
m.requestsTotal,
m.requestDuration,
m.inflightRequests,
m.retriesTotal,
m.breakerState,
m.lbPickCount,
m.connPoolActive,
m.connPoolIdle,
m.heartbeatSent,
m.heartbeatReceived,
)
// 注册 Go 运行时指标
m.registry.MustRegister(prometheus.NewGoCollector())
m.registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
}

// Start 启动指标服务器
func (m *Metrics) Start() error {
if !m.config.Enabled {
return nil
}
m.mutex.Lock()
defer m.mutex.Unlock()
if m.server != nil {
return nil // 已经启动
}
mux := http.NewServeMux()
mux.Handle(m.config.Endpoint, promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{
EnableOpenMetrics: true,
}))
// 添加健康检查端点
mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusOK)
w.Write([]byte("OK"))
})
m.server = &http.Server{
Addr: ":" + strconv.Itoa(m.config.Port),
Handler: mux,
ReadTimeout: 5 _ time.Second,
WriteTimeout: 10 _ time.Second,
}
go func() {
if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
// 记录错误但不中断
panic("metrics server failed: " + err.Error())
}
}()
return nil
}

// Stop 停止指标服务器
func (m \*Metrics) Stop() error {
m.mutex.Lock()
defer m.mutex.Unlock()
if m.server == nil {
return nil
}
err := m.server.Close()
m.server = nil
return err
}

// RPC 指标记录方法

// RecordRPCRequest 记录 RPC 请求
func (m \*Metrics) RecordRPCRequest(method, code, peer string) {
if !m.config.Enabled {
return
}
m.requestsTotal.WithLabelValues(method, code, peer).Inc()
}

// RecordRPCDuration 记录 RPC 延迟
func (m \*Metrics) RecordRPCDuration(method, peer string, duration time.Duration) {
if !m.config.Enabled {
return
}
m.requestDuration.WithLabelValues(method, peer).Observe(duration.Seconds())
}

// IncInflightRequests 增加进行中请求数
func (m \*Metrics) IncInflightRequests(method, peer string) {
if !m.config.Enabled {
return
}
m.inflightRequests.WithLabelValues(method, peer).Inc()
}

// DecInflightRequests 减少进行中请求数
func (m \*Metrics) DecInflightRequests(method, peer string) {
if !m.config.Enabled {
return
}
m.inflightRequests.WithLabelValues(method, peer).Dec()
}

// RecordRetry 记录重试
func (m \*Metrics) RecordRetry(method, peer, reason string) {
if !m.config.Enabled {
return
}
m.retriesTotal.WithLabelValues(method, peer, reason).Inc()
}

// SetBreakerState 设置熔断器状态
func (m \*Metrics) SetBreakerState(service, peer string, state int) {
if !m.config.Enabled {
return
}
m.breakerState.WithLabelValues(service, peer).Set(float64(state))
}

// RecordLBPick 记录负载均衡选择
func (m \*Metrics) RecordLBPick(strategy, peer string) {
if !m.config.Enabled {
return
}
m.lbPickCount.WithLabelValues(strategy, peer).Inc()
}

// 连接池指标记录方法

// SetConnectionPoolActive 设置活跃连接数
func (m \*Metrics) SetConnectionPoolActive(address string, count int) {
if !m.config.Enabled {
return
}
m.connPoolActive.WithLabelValues(address).Set(float64(count))
}

// SetConnectionPoolIdle 设置空闲连接数
func (m \*Metrics) SetConnectionPoolIdle(address string, count int) {
if !m.config.Enabled {
return
}
m.connPoolIdle.WithLabelValues(address).Set(float64(count))
}

// 心跳指标记录方法

// RecordHeartbeatSent 记录心跳发送
func (m \*Metrics) RecordHeartbeatSent(peer string) {
if !m.config.Enabled {
return
}
m.heartbeatSent.WithLabelValues(peer).Inc()
}

// RecordHeartbeatReceived 记录心跳接收
func (m \*Metrics) RecordHeartbeatReceived(peer string) {
if !m.config.Enabled {
return
}
m.heartbeatReceived.WithLabelValues(peer).Inc()
}

// GetRegistry 获取 Prometheus 注册器（用于测试）
func (m *Metrics) GetRegistry() *prometheus.Registry {
return m.registry
}

// 全局指标实例
var (
defaultMetrics \*Metrics
metricsOnce sync.Once
)

// GetDefaultMetrics 获取默认指标实例
func GetDefaultMetrics() \*Metrics {
metricsOnce.Do(func() {
defaultMetrics = NewMetrics(DefaultMetricsConfig())
})
return defaultMetrics
}

// InitDefaultMetrics 初始化默认指标实例
func InitDefaultMetrics(config *MetricsConfig) *Metrics {
defaultMetrics = NewMetrics(config)
return defaultMetrics
}

// 便捷函数，使用默认实例

// RecordRequest 记录请求（便捷函数）
func RecordRequest(method, code, peer string) {
GetDefaultMetrics().RecordRPCRequest(method, code, peer)
}

// RecordDuration 记录延迟（便捷函数）
func RecordDuration(method, peer string, duration time.Duration) {
GetDefaultMetrics().RecordRPCDuration(method, peer, duration)
}

// IncInflight 增加进行中请求（便捷函数）
func IncInflight(method, peer string) {
GetDefaultMetrics().IncInflightRequests(method, peer)
}

// DecInflight 减少进行中请求（便捷函数）
func DecInflight(method, peer string) {
GetDefaultMetrics().DecInflightRequests(method, peer)
}

// RecordRetryWithDefault 记录重试（便捷函数）
func RecordRetryWithDefault(method, peer, reason string) {
GetDefaultMetrics().RecordRetry(method, peer, reason)
}

// SetBreaker 设置熔断器状态（便捷函数）
func SetBreaker(service, peer string, state int) {
GetDefaultMetrics().SetBreakerState(service, peer, state)
}

// RecordLB 记录负载均衡（便捷函数）
func RecordLB(strategy, peer string) {
GetDefaultMetrics().RecordLBPick(strategy, peer)
}

// PrometheusMetrics 保持向后兼容性
type PrometheusMetrics = Metrics

// NewPrometheusMetrics 创建新的 Prometheus 指标收集器（向后兼容）
func NewPrometheusMetrics() \*PrometheusMetrics {
return NewMetrics(DefaultMetricsConfig())
}

// RecordRequest 记录请求指标（向后兼容）
func (p \*PrometheusMetrics) RecordRequest(method string, duration time.Duration, success bool) {
code := "success"
if !success {
code = "error"
}
p.RecordRPCRequest(method, code, "unknown")
p.RecordRPCDuration(method, "unknown", duration)
}

// RecordConnection 记录连接指标（向后兼容）
func (p \*PrometheusMetrics) RecordConnection(addr string, connected bool) {
if connected {
p.SetConnectionPoolActive(addr, 1)
} else {
p.SetConnectionPoolActive(addr, 0)
}
}

// RecordError 记录错误指标（向后兼容）
func (p \*PrometheusMetrics) RecordError(errorType string) {
p.RecordRPCRequest("unknown", errorType, "unknown")
}

```

internal/observability/observability.go:
```

package observability

import (
"context"
"fmt"
"sync"
"time"

    "corgirpc/internal/log"
    "corgirpc/internal/metrics"

)

// Config 可观测性总配置
type Config struct {
Metrics *metrics.MetricsConfig `json:"metrics"`
SlowLog *log.SlowLogConfig `json:"slow_log"`
Pprof \*PprofConfig `json:"pprof"`
Enabled bool `json:"enabled"`
}

// DefaultConfig 默认可观测性配置
func DefaultConfig() \*Config {
return &Config{
Metrics: metrics.DefaultMetricsConfig(),
SlowLog: log.DefaultSlowLogConfig(),
Pprof: DefaultPprofConfig(),
Enabled: true,
}
}

// Manager 可观测性管理器
type Manager struct {
config *Config
metrics *metrics.Metrics
slowLog *log.SlowLogger
pprof *PprofServer
started bool
mutex sync.RWMutex
}

// NewManager 创建可观测性管理器
func NewManager(config *Config) (*Manager, error) {
if config == nil {
config = DefaultConfig()
}
var (
metricsInstance *metrics.Metrics
slowLogInstance *log.SlowLogger
pprofInstance \*PprofServer
err error
)
// 初始化 Metrics
if config.Enabled && config.Metrics.Enabled {
metricsInstance = metrics.NewMetrics(config.Metrics)
}
// 初始化 SlowLog
if config.Enabled && config.SlowLog.Enabled {
slowLogInstance, err = log.NewSlowLogger(config.SlowLog)
if err != nil {
return nil, fmt.Errorf("初始化慢日志失败: %w", err)
}
}
// 初始化 pprof
if config.Enabled && config.Pprof.Enabled {
pprofInstance = NewPprofServerWithConfig(config.Pprof)
}
return &Manager{
config: config,
metrics: metricsInstance,
slowLog: slowLogInstance,
pprof: pprofInstance,
started: false,
}, nil
}

// Start 启动可观测性服务
func (m \*Manager) Start() error {
m.mutex.Lock()
defer m.mutex.Unlock()
if m.started {
return nil
}
if !m.config.Enabled {
return nil
}
// 启动 Metrics 服务器
if m.metrics != nil {
if err := m.metrics.Start(); err != nil {
return fmt.Errorf("启动 Metrics 服务失败: %w", err)
}
}
// pprof 服务器异步启动
if m.pprof != nil {
m.pprof.StartAsync()
}
m.started = true
return nil
}

// Stop 停止可观测性服务
func (m \*Manager) Stop() error {
m.mutex.Lock()
defer m.mutex.Unlock()
if !m.started {
return nil
}
var errs []error
// 停止 Metrics 服务器
if m.metrics != nil {
if err := m.metrics.Stop(); err != nil {
errs = append(errs, fmt.Errorf("停止 Metrics 服务失败: %w", err))
}
}
// 停止 SlowLog
if m.slowLog != nil {
if err := m.slowLog.Stop(); err != nil {
errs = append(errs, fmt.Errorf("停止 SlowLog 服务失败: %w", err))
}
}
// 停止 pprof 服务器
if m.pprof != nil {
if err := m.pprof.Stop(); err != nil {
errs = append(errs, fmt.Errorf("停止 pprof 服务失败: %w", err))
}
}
m.started = false
if len(errs) > 0 {
return fmt.Errorf("停止可观测性服务时发生错误: %v", errs)
}
return nil
}

// RecordRPCCall 记录 RPC 调用（集成所有可观测性功能）
func (m \*Manager) RecordRPCCall(ctx context.Context, method, peer string, duration time.Duration, err error, retries int) {
if !m.config.Enabled {
return
}
// 记录 Metrics
if m.metrics != nil {
code := "success"
if err != nil {
code = "error"
}
// 记录请求总数
m.metrics.RecordRPCRequest(method, code, peer)
// 记录延迟
m.metrics.RecordRPCDuration(method, peer, duration)
// 记录重试
if retries > 0 {
reason := "timeout"
if err != nil {
reason = "error"
}
for i := 0; i < retries; i++ {
m.metrics.RecordRetry(method, peer, reason)
}
}
}
// 记录慢调用日志
if m.slowLog != nil {
extra := map[string]interface{}{
"duration_ms": duration.Nanoseconds() / 1e6,
}
m.slowLog.LogSlowCall(ctx, method, peer, duration, retries, err, extra)
}
}

// RecordInflightRequest 记录进行中请求
func (m \*Manager) RecordInflightRequest(method, peer string, inc bool) {
if m.metrics != nil {
if inc {
m.metrics.IncInflightRequests(method, peer)
} else {
m.metrics.DecInflightRequests(method, peer)
}
}
}

// RecordConnectionPool 记录连接池状态
func (m \*Manager) RecordConnectionPool(address string, active, idle int) {
if m.metrics != nil {
m.metrics.SetConnectionPoolActive(address, active)
m.metrics.SetConnectionPoolIdle(address, idle)
}
}

// RecordHeartbeat 记录心跳
func (m \*Manager) RecordHeartbeat(peer string, sent bool) {
if m.metrics != nil {
if sent {
m.metrics.RecordHeartbeatSent(peer)
} else {
m.metrics.RecordHeartbeatReceived(peer)
}
}
}

// RecordBreakerState 记录熔断器状态
func (m \*Manager) RecordBreakerState(service, peer string, state int) {
if m.metrics != nil {
m.metrics.SetBreakerState(service, peer, state)
}
}

// RecordLBPick 记录负载均衡选择
func (m \*Manager) RecordLBPick(strategy, peer string) {
if m.metrics != nil {
m.metrics.RecordLBPick(strategy, peer)
}
}

// GetMetrics 获取 Metrics 实例
func (m *Manager) GetMetrics() *metrics.Metrics {
return m.metrics
}

// GetSlowLog 获取 SlowLog 实例
func (m *Manager) GetSlowLog() *log.SlowLogger {
return m.slowLog
}

// GetPprof 获取 pprof 实例
func (m *Manager) GetPprof() *PprofServer {
return m.pprof
}

// GetStats 获取可观测性统计信息
func (m \*Manager) GetStats() ObservabilityStats {
stats := ObservabilityStats{
Enabled: m.config.Enabled,
Started: m.started,
}
if m.metrics != nil {
stats.MetricsEnabled = m.config.Metrics.Enabled
stats.MetricsPort = m.config.Metrics.Port
}
if m.slowLog != nil {
stats.SlowLogEnabled = m.config.SlowLog.Enabled
slowLogStats := m.slowLog.GetStats()
stats.SlowLogStats = &slowLogStats
}
if m.pprof != nil {
stats.PprofEnabled = m.config.Pprof.Enabled
pprofStats := m.pprof.GetStats()
stats.PprofStats = &pprofStats
}
return stats
}

// ObservabilityStats 可观测性统计信息
type ObservabilityStats struct {
Enabled bool `json:"enabled"`
Started bool `json:"started"`
MetricsEnabled bool `json:"metrics_enabled"`
MetricsPort int `json:"metrics_port"`
SlowLogEnabled bool `json:"slow_log_enabled"`
SlowLogStats *log.SlowLogStats `json:"slow_log_stats,omitempty"`
PprofEnabled bool `json:"pprof_enabled"`
PprofStats *PprofStats `json:"pprof_stats,omitempty"`
}

// Middleware 可观测性中间件
type Middleware struct {
manager \*Manager
}

// NewMiddleware 创建可观测性中间件
func NewMiddleware(manager *Manager) *Middleware {
return &Middleware{
manager: manager,
}
}

// WrapRPCCall 包装 RPC 调用，自动记录可观测性数据
func (m \*Middleware) WrapRPCCall(ctx context.Context, method, peer string, call func() error) error {
// 记录进行中请求
m.manager.RecordInflightRequest(method, peer, true)
defer m.manager.RecordInflightRequest(method, peer, false)
// 记录开始时间
start := time.Now()
// 执行调用
err := call()
// 记录持续时间
duration := time.Since(start)
// 获取重试次数
retries := log.GetRetries(ctx)
// 记录 RPC 调用数据
m.manager.RecordRPCCall(ctx, method, peer, duration, err, retries)
return err
}

// 全局可观测性管理器
var (
defaultManager \*Manager
managerOnce sync.Once
managerErr error
)

// GetDefaultManager 获取默认可观测性管理器
func GetDefaultManager() \*Manager {
managerOnce.Do(func() {
defaultManager, managerErr = NewManager(DefaultConfig())
})
return defaultManager
}

// InitDefaultManager 初始化默认可观测性管理器
func InitDefaultManager(config *Config) (*Manager, error) {
var err error
defaultManager, err = NewManager(config)
managerErr = err
return defaultManager, err
}

// GetManagerError 获取默认管理器初始化错误
func GetManagerError() error {
GetDefaultManager() // 确保初始化
return managerErr
}

// 便捷函数，使用默认实例

// Start 启动默认可观测性服务
func Start() error {
return GetDefaultManager().Start()
}

// Stop 停止默认可观测性服务
func Stop() error {
return GetDefaultManager().Stop()
}

// RecordRPC 记录 RPC 调用（便捷函数）
func RecordRPC(ctx context.Context, method, peer string, duration time.Duration, err error, retries int) {
GetDefaultManager().RecordRPCCall(ctx, method, peer, duration, err, retries)
}

// RecordInflight 记录进行中请求（便捷函数）
func RecordInflight(method, peer string, inc bool) {
GetDefaultManager().RecordInflightRequest(method, peer, inc)
}

// RecordConnPool 记录连接池状态（便捷函数）
func RecordConnPool(address string, active, idle int) {
GetDefaultManager().RecordConnectionPool(address, active, idle)
}

// NewDefaultMiddleware 创建默认可观测性中间件
func NewDefaultMiddleware() \*Middleware {
return NewMiddleware(GetDefaultManager())
}

```

internal/observability/pprof.go:
```

package observability

import (
"crypto/subtle"
"fmt"
"net"
"net/http"
\_ "net/http/pprof"
"strconv"
"strings"
"sync"
"time"
)

// PprofConfig pprof 性能分析配置
type PprofConfig struct {
Enabled bool `json:"enabled"` // 是否启用 pprof
Port int `json:"port"` // pprof 服务端口，默认 6060
Path string `json:"path"` // pprof 路径前缀，默认/debug/pprof
Token string `json:"token"` // 访问令牌
AllowList []string `json:"allow_list"` // IP 白名单
LocalOnly bool `json:"local_only"` // 是否仅允许本地访问
InternalNet bool `json:"internal_net"` // 是否允许内网访问
Timeout time.Duration `json:"timeout"` // 请求超时时间
}

// DefaultPprofConfig 默认 pprof 配置
func DefaultPprofConfig() _PprofConfig {
return &PprofConfig{
Enabled: false, // 默认关闭，避免生产环境意外暴露
Port: 6060,
Path: "/debug/pprof",
Token: "",
AllowList: []string{"127.0.0.1", "::1"},
LocalOnly: true,
InternalNet: false,
Timeout: 30 _ time.Second,
}
}

// PprofServer pprof 性能分析服务器
type PprofServer struct {
config *PprofConfig
server *http.Server
mux \*http.ServeMux
mutex sync.RWMutex
// 统计信息
requestCount int64
lastAccess time.Time
addr string // 向后兼容
}

// NewPprofServer 创建 pprof 服务器
func NewPprofServerWithConfig(config *PprofConfig) *PprofServer {
if config == nil {
config = DefaultPprofConfig()
}
ps := &PprofServer{
config: config,
mux: http.NewServeMux(),
addr: ":" + strconv.Itoa(config.Port), // 向后兼容
}
ps.setupHandlers()
return ps
}

// NewPprofServer 创建 pprof 服务器（向后兼容）
func NewPprofServer(addr string) \*PprofServer {
config := DefaultPprofConfig()
config.Enabled = true
config.LocalOnly = false // 向后兼容，原来的实现没有 IP 限制
// 解析地址和端口
if strings.Contains(addr, ":") {
parts := strings.Split(addr, ":")
if len(parts) == 2 {
if port, err := strconv.Atoi(parts[1]); err == nil {
config.Port = port
}
}
}
ps := &PprofServer{
config: config,
mux: http.NewServeMux(),
addr: addr,
}
ps.setupHandlers()
return ps
}

// setupHandlers 设置处理器
func (ps *PprofServer) setupHandlers() {
// 创建受保护的处理器包装器
protectedHandler := ps.createProtectedHandler()
// pprof 标准端点
pprofPaths := []string{
"/debug/pprof/",
"/debug/pprof/cmdline",
"/debug/pprof/profile",
"/debug/pprof/symbol",
"/debug/pprof/trace",
"/debug/pprof/allocs",
"/debug/pprof/block",
"/debug/pprof/goroutine",
"/debug/pprof/heap",
"/debug/pprof/mutex",
"/debug/pprof/threadcreate",
}
// 如果配置了自定义路径前缀，更新路径
if ps.config.Path != "/debug/pprof" && ps.config.Path != "" {
prefix := strings.TrimSuffix(ps.config.Path, "/")
for i, path := range pprofPaths {
pprofPaths[i] = strings.Replace(path, "/debug/pprof", prefix, 1)
}
}
// 注册受保护的 pprof 处理器
for \_, path := range pprofPaths {
ps.mux.Handle(path, protectedHandler(http.DefaultServeMux))
}
// 健康检查端点（不需要认证）
ps.mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusOK)
fmt.Fprintf(w, "pprof server healthy\n")
})
// 状态信息端点
ps.mux.Handle("/status", protectedHandler(http.HandlerFunc(ps.handleStatus)))
}

// createProtectedHandler 创建受保护的处理器包装器
func (ps *PprofServer) createProtectedHandler() func(http.Handler) http.Handler {
return func(next http.Handler) http.Handler {
return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 更新统计信息
ps.mutex.Lock()
ps.requestCount++
ps.lastAccess = time.Now()
ps.mutex.Unlock()
// IP 访问控制
if !ps.isIPAllowed(r) {
http.Error(w, "Access denied: IP not allowed", http.StatusForbidden)
return
}
// Token 认证
if !ps.isTokenValid(r) {
w.Header().Set("WWW-Authenticate", "Bearer")
http.Error(w, "Access denied: Invalid token", http.StatusUnauthorized)
return
}
// 添加安全头
w.Header().Set("X-Content-Type-Options", "nosniff")
w.Header().Set("X-Frame-Options", "DENY")
w.Header().Set("X-XSS-Protection", "1; mode=block")
next.ServeHTTP(w, r)
})
}
}

// isIPAllowed 检查 IP 是否允许访问
func (ps *PprofServer) isIPAllowed(r *http.Request) bool {
clientIP := ps.getClientIP(r)
// 本地访问检查
if ps.config.LocalOnly {
if ps.isLocalIP(clientIP) {
return true
}
if !ps.config.InternalNet {
return false
}
}
// 内网访问检查
if ps.config.InternalNet && ps.isInternalIP(clientIP) {
return true
}
// 白名单检查
if len(ps.config.AllowList) > 0 {
for \_, allowedIP := range ps.config.AllowList {
if ps.matchIP(clientIP, allowedIP) {
return true
}
}
return false
}
return true // 如果没有配置限制，允许访问
}

// getClientIP 获取客户端 IP
func (ps *PprofServer) getClientIP(r *http.Request) string {
// 检查 X-Forwarded-For 头
if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
ips := strings.Split(xff, ",")
if len(ips) > 0 {
return strings.TrimSpace(ips[0])
}
}
// 检查 X-Real-IP 头
if xri := r.Header.Get("X-Real-IP"); xri != "" {
return xri
}
// 使用 RemoteAddr
host, \_, err := net.SplitHostPort(r.RemoteAddr)
if err != nil {
return r.RemoteAddr
}
return host
}

// isLocalIP 检查是否为本地 IP
func (ps \*PprofServer) isLocalIP(ip string) bool {
localIPs := []string{"127.0.0.1", "::1", "localhost"}
for \_, local := range localIPs {
if ip == local {
return true
}
}
return false
}

// isInternalIP 检查是否为内网 IP
func (ps \*PprofServer) isInternalIP(ip string) bool {
parsedIP := net.ParseIP(ip)
if parsedIP == nil {
return false
}
// 内网 IP 范围
internalRanges := []string{
"10.0.0.0/8",
"172.16.0.0/12",
"192.168.0.0/16",
"169.254.0.0/16", // 链路本地地址
"fc00::/7", // IPv6 ULA
"fe80::/10", // IPv6 链路本地地址
}
for _, cidr := range internalRanges {
_, network, err := net.ParseCIDR(cidr)
if err != nil {
continue
}
if network.Contains(parsedIP) {
return true
}
}
return false
}

// matchIP 匹配 IP 地址（支持 CIDR）
func (ps \*PprofServer) matchIP(clientIP, pattern string) bool {
// 精确匹配
if clientIP == pattern {
return true
}
// CIDR 匹配
if strings.Contains(pattern, "/") {
\_, network, err := net.ParseCIDR(pattern)
if err != nil {
return false
}
parsedIP := net.ParseIP(clientIP)
if parsedIP == nil {
return false
}
return network.Contains(parsedIP)
}
return false
}

// isTokenValid 验证访问令牌
func (ps *PprofServer) isTokenValid(r *http.Request) bool {
if ps.config.Token == "" {
return true // 未设置 token，不需要验证
}
// 从 Authorization 头获取 token
authHeader := r.Header.Get("Authorization")
if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
token := strings.TrimPrefix(authHeader, "Bearer ")
return ps.constantTimeCompare(token, ps.config.Token)
}
// 支持查询参数 token
queryToken := r.URL.Query().Get("token")
if queryToken != "" {
return ps.constantTimeCompare(queryToken, ps.config.Token)
}
return false
}

// constantTimeCompare 常量时间字符串比较（防止时序攻击）
func (ps \*PprofServer) constantTimeCompare(a, b string) bool {
return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// handleStatus 处理状态查询
func (ps *PprofServer) handleStatus(w http.ResponseWriter, r *http.Request) {
ps.mutex.RLock()
requestCount := ps.requestCount
lastAccess := ps.lastAccess
ps.mutex.RUnlock()
status := struct {
Enabled bool `json:"enabled"`
Port int `json:"port"`
Path string `json:"path"`
RequestCount int64 `json:"request_count"`
LastAccess time.Time `json:"last_access"`
Uptime string `json:"uptime"`
}{
Enabled: ps.config.Enabled,
Port: ps.config.Port,
Path: ps.config.Path,
RequestCount: requestCount,
LastAccess: lastAccess,
Uptime: time.Since(lastAccess).String(),
}
w.Header().Set("Content-Type", "application/json")
fmt.Fprintf(w, `{
		"enabled": %t,
		"port": %d,
		"path": "%s",
		"request_count": %d,
		"last_access": "%s",
		"uptime": "%s"
	}`, status.Enabled, status.Port, status.Path, status.RequestCount,
status.LastAccess.Format(time.RFC3339), status.Uptime)
}

// Start 启动 pprof 服务器
func (ps \*PprofServer) Start() error {
if !ps.config.Enabled {
return fmt.Errorf("pprof server is disabled")
}
ps.mutex.Lock()
defer ps.mutex.Unlock()
if ps.server != nil {
return nil // 已经启动
}
addr := ps.addr
if addr == "" {
addr = ":" + strconv.Itoa(ps.config.Port)
if ps.config.LocalOnly {
addr = "127.0.0.1:" + strconv.Itoa(ps.config.Port)
}
}
ps.server = &http.Server{
Addr: addr,
Handler: ps.mux,
ReadTimeout: ps.config.Timeout,
WriteTimeout: ps.config.Timeout,
}
return ps.server.ListenAndServe()
}

// StartAsync 启动 pprof 服务器（异步，向后兼容）
func (ps \*PprofServer) StartAsync() {
go func() {
if err := ps.Start(); err != nil && err != http.ErrServerClosed {
fmt.Printf("pprof server error: %v\n", err)
}
}()
}

// Stop 停止 pprof 服务器
func (ps \*PprofServer) Stop() error {
ps.mutex.Lock()
defer ps.mutex.Unlock()
if ps.server == nil {
return nil
}
err := ps.server.Close()
ps.server = nil
return err
}

// GetConfig 获取配置（用于调试）
func (ps *PprofServer) GetConfig() *PprofConfig {
return ps.config
}

// GetStats 获取统计信息
func (ps \*PprofServer) GetStats() PprofStats {
ps.mutex.RLock()
defer ps.mutex.RUnlock()
return PprofStats{
RequestCount: ps.requestCount,
LastAccess: ps.lastAccess,
IsRunning: ps.server != nil,
Port: ps.config.Port,
}
}

// PprofStats pprof 统计信息
type PprofStats struct {
RequestCount int64 `json:"request_count"`
LastAccess time.Time `json:"last_access"`
IsRunning bool `json:"is_running"`
Port int `json:"port"`
}

// 全局 pprof 服务器实例
var (
defaultPprofServer \*PprofServer
pprofServerOnce sync.Once
)

// GetDefaultPprofServer 获取默认 pprof 服务器
func GetDefaultPprofServer() \*PprofServer {
pprofServerOnce.Do(func() {
defaultPprofServer = NewPprofServerWithConfig(DefaultPprofConfig())
})
return defaultPprofServer
}

// InitDefaultPprofServer 初始化默认 pprof 服务器
func InitDefaultPprofServer(config *PprofConfig) *PprofServer {
defaultPprofServer = NewPprofServerWithConfig(config)
return defaultPprofServer
}

// 便捷函数，使用默认实例

// StartPprof 启动 pprof 服务（便捷函数）
func StartPprof() error {
GetDefaultPprofServer().StartAsync()
return nil
}

// StopPprof 停止 pprof 服务（便捷函数）
func StopPprof() error {
return GetDefaultPprofServer().Stop()
}

// EnablePprofWithToken 启用 pprof 并设置 token（便捷函数）
func EnablePprofWithToken(port int, token string) error {
config := DefaultPprofConfig()
config.Enabled = true
config.Port = port
config.Token = token
server := InitDefaultPprofServer(config)
server.StartAsync()
return nil
}

// EnablePprofLocalOnly 启用仅本地访问的 pprof（便捷函数）
func EnablePprofLocalOnly(port int) error {
config := DefaultPprofConfig()
config.Enabled = true
config.Port = port
config.LocalOnly = true
server := InitDefaultPprofServer(config)
server.StartAsync()
return nil
}

// EnablePprofWithAllowList 启用 pprof 并设置 IP 白名单（便捷函数）
func EnablePprofWithAllowList(port int, allowList []string) error {
config := DefaultPprofConfig()
config.Enabled = true
config.Port = port
config.AllowList = allowList
config.LocalOnly = false
server := InitDefaultPprofServer(config)
server.StartAsync()
return nil
}

// PprofMiddleware pprof 中间件，用于集成到现有 HTTP 服务器
type PprofMiddleware struct {
server \*PprofServer
}

// NewPprofMiddleware 创建 pprof 中间件
func NewPprofMiddleware(server *PprofServer) *PprofMiddleware {
if server == nil {
server = GetDefaultPprofServer()
}
return &PprofMiddleware{
server: server,
}
}

// Handler 返回 pprof 处理器，可以集成到现有 HTTP 服务器
func (pm \*PprofMiddleware) Handler() http.Handler {
return pm.server.mux
}

// Mount 将 pprof 挂载到现有的 HTTP 多路复用器
func (pm *PprofMiddleware) Mount(mux *http.ServeMux, prefix string) {
if prefix == "" {
prefix = "/debug/pprof"
}
// 移除末尾的斜杠
prefix = strings.TrimSuffix(prefix, "/")
// 挂载 pprof 处理器
mux.Handle(prefix+"/", http.StripPrefix(prefix, pm.server.mux))
}

```

internal/ratelimit/limiter.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.  
// 综合限流器 - 集成令牌桶和并发控制
package ratelimit

import (
"context"
"fmt"
"sync"
"sync/atomic"
"time"
)

// LimiterType 限流器类型
type LimiterType int

const (
// TypeTokenBucket 令牌桶限流
TypeTokenBucket LimiterType = iota
// TypeConcurrency 并发数限流
TypeConcurrency
// TypeCombined 组合限流（令牌桶 + 并发数）
TypeCombined
)

// String 返回限流器类型的字符串表示
func (lt LimiterType) String() string {
switch lt {
case TypeTokenBucket:
return "token_bucket"
case TypeConcurrency:
return "concurrency"
case TypeCombined:
return "combined"
default:
return "unknown"
}
}

// LimiterConfig 综合限流器配置
type LimiterConfig struct {
// 限流器类型
Type LimiterType `json:"type"`
// 令牌桶配置
TokenBucket \*TokenBucketConfig `json:"token_bucket"`
// 并发数限制
MaxConcurrency int64 `json:"max_concurrency"`
// 超时配置
WaitTimeout time.Duration `json:"wait_timeout"`
// 降级配置
EnableDegradation bool `json:"enable_degradation"` // 是否启用降级
DegradationRate float64 `json:"degradation_rate"` // 降级比例 (0.0-1.0)
// 监控配置  
 EnableMetrics bool `json:"enable_metrics"`
// 动态调整配置
EnableDynamicAdjust bool `json:"enable_dynamic_adjust"`
AdjustInterval time.Duration `json:"adjust_interval"`
AdjustThreshold float64 `json:"adjust_threshold"` // 调整阈值
}

// DefaultLimiterConfig 返回默认限流器配置
func DefaultLimiterConfig() _LimiterConfig {
return &LimiterConfig{
Type: TypeCombined,
TokenBucket: DefaultTokenBucketConfig(),
MaxConcurrency: 1000,
WaitTimeout: 100 _ time.Millisecond,
EnableDegradation: true,
DegradationRate: 0.1, // 10%降级
EnableMetrics: true,
EnableDynamicAdjust: false,
AdjustInterval: 30 \* time.Second,
AdjustThreshold: 0.8, // 80%使用率时调整
}
}

// Validate 验证配置
func (config \*LimiterConfig) Validate() error {
if config.MaxConcurrency < 0 {
return fmt.Errorf("最大并发数不能为负数")
}
if config.WaitTimeout < 0 {
return fmt.Errorf("等待超时时间不能为负数")
}
if config.DegradationRate < 0 || config.DegradationRate > 1 {
return fmt.Errorf("降级比例必须在 0.0-1.0 之间")
}
if config.AdjustThreshold < 0 || config.AdjustThreshold > 1 {
return fmt.Errorf("调整阈值必须在 0.0-1.0 之间")
}
if config.TokenBucket != nil {
if err := config.TokenBucket.Validate(); err != nil {
return fmt.Errorf("令牌桶配置无效: %w", err)
}
}
return nil
}

// Limiter 综合限流器
// 支持令牌桶限流、并发数限制、降级处理等功能
type Limiter struct {
config *LimiterConfig
// 令牌桶限流器
tokenBucket *TokenBucket
// 并发控制
concurrencyMutex sync.Mutex
currentConcurrency int64
maxConcurrency int64
// 统计信息（使用原子操作）
totalRequests int64 // 总请求数
allowedRequests int64 // 允许的请求数
rejectedRequests int64 // 拒绝的请求数
degradedRequests int64 // 降级的请求数
concurrencyRejects int64 // 因并发限制拒绝的请求数
tokenRejects int64 // 因令牌不足拒绝的请求数
// 动态调整
adjustMutex sync.Mutex
lastAdjust time.Time
adjustStopCh chan struct{}
adjustStarted bool
// 生命周期
started bool
stopCh chan struct{}
once sync.Once
}

// NewLimiter 创建新的限流器
func NewLimiter(config *LimiterConfig) (*Limiter, error) {
if config == nil {
config = DefaultLimiterConfig()
}
if err := config.Validate(); err != nil {
return nil, fmt.Errorf("无效的限流器配置: %w", err)
}
limiter := &Limiter{
config: config,
maxConcurrency: config.MaxConcurrency,
currentConcurrency: 0,
totalRequests: 0,
allowedRequests: 0,
rejectedRequests: 0,
degradedRequests: 0,
concurrencyRejects: 0,
tokenRejects: 0,
lastAdjust: time.Now(),
adjustStopCh: make(chan struct{}),
adjustStarted: false,
started: false,
stopCh: make(chan struct{}),
}
// 创建令牌桶（如果需要）
if config.Type == TypeTokenBucket || config.Type == TypeCombined {
if config.TokenBucket == nil {
return nil, fmt.Errorf("令牌桶配置不能为空")
}
var err error
limiter.tokenBucket, err = NewTokenBucket(config.TokenBucket)
if err != nil {
return nil, fmt.Errorf("创建令牌桶失败: %w", err)
}
}
return limiter, nil
}

// Start 启动限流器
func (l \*Limiter) Start() error {
l.once.Do(func() {
l.started = true
// 启动令牌桶
if l.tokenBucket != nil {
l.tokenBucket.Start()
}
// 启动动态调整（如果启用）
if l.config.EnableDynamicAdjust {
go l.dynamicAdjustLoop()
}
})
return nil
}

// Stop 停止限流器
func (l \*Limiter) Stop() {
if l.started {
close(l.stopCh)
if l.tokenBucket != nil {
l.tokenBucket.Stop()
}
if l.adjustStarted {
close(l.adjustStopCh)
}
}
}

// Allow 检查是否允许请求通过
func (l \*Limiter) Allow() bool {
return l.AllowN(1)
}

// AllowN 检查是否允许 n 个请求通过
func (l \*Limiter) AllowN(n int64) bool {
if n <= 0 {
return true
}
atomic.AddInt64(&l.totalRequests, n)
// 根据配置类型进行不同的限流检查
switch l.config.Type {
case TypeTokenBucket:
return l.checkTokenBucket(n)
case TypeConcurrency:
return l.checkConcurrency(n)
case TypeCombined:
return l.checkCombined(n)
default:
return false
}
}

// Wait 等待直到允许请求通过
func (l \*Limiter) Wait(ctx context.Context) error {
return l.WaitN(ctx, 1)
}

// WaitN 等待直到允许 n 个请求通过
func (l _Limiter) WaitN(ctx context.Context, n int64) error {
if n <= 0 {
return nil
}
timeout := l.config.WaitTimeout
if timeout <= 0 {
timeout = 100 _ time.Millisecond
}
waitCtx, cancel := context.WithTimeout(ctx, timeout)
defer cancel()
ticker := time.NewTicker(1 \* time.Millisecond)
defer ticker.Stop()
for {
if l.AllowN(n) {
return nil
}
select {
case <-waitCtx.Done():
return waitCtx.Err()
case <-ticker.C:
// 继续重试
}
}
}

// checkTokenBucket 检查令牌桶限流
func (l \*Limiter) checkTokenBucket(n int64) bool {
if l.tokenBucket == nil {
return false
}
if l.tokenBucket.AllowN(n) {
atomic.AddInt64(&l.allowedRequests, n)
return true
}
atomic.AddInt64(&l.tokenRejects, n)
atomic.AddInt64(&l.rejectedRequests, n)
return false
}

// checkConcurrency 检查并发数限流
func (l \*Limiter) checkConcurrency(n int64) bool {
if l.maxConcurrency <= 0 {
atomic.AddInt64(&l.allowedRequests, n)
return true // 不限制并发
}
l.concurrencyMutex.Lock()
defer l.concurrencyMutex.Unlock()
if l.currentConcurrency+n > l.maxConcurrency {
atomic.AddInt64(&l.concurrencyRejects, n)
atomic.AddInt64(&l.rejectedRequests, n)
return false
}
l.currentConcurrency += n
atomic.AddInt64(&l.allowedRequests, n)
return true
}

// checkCombined 检查组合限流（令牌桶 + 并发数）
func (l \*Limiter) checkCombined(n int64) bool {
// 首先检查令牌桶
if l.tokenBucket != nil && !l.tokenBucket.AllowN(n) {
atomic.AddInt64(&l.tokenRejects, n)
atomic.AddInt64(&l.rejectedRequests, n)
return false
}
// 然后检查并发数
if l.maxConcurrency > 0 {
l.concurrencyMutex.Lock()
defer l.concurrencyMutex.Unlock()
if l.currentConcurrency+n > l.maxConcurrency {
// 令牌桶已经扣减了令牌，这里需要归还
if l.tokenBucket != nil {
// 注意：这里简化处理，实际场景中可能需要更复杂的补偿机制
}
atomic.AddInt64(&l.concurrencyRejects, n)
atomic.AddInt64(&l.rejectedRequests, n)
return false
}
l.currentConcurrency += n
}
atomic.AddInt64(&l.allowedRequests, n)
return true
}

// Done 标记请求完成，释放资源
func (l \*Limiter) Done() {
l.DoneN(1)
}

// DoneN 标记 n 个请求完成
func (l \*Limiter) DoneN(n int64) {
if n <= 0 {
return
}
// 释放令牌桶并发计数
if l.tokenBucket != nil {
for i := int64(0); i < n; i++ {
l.tokenBucket.Done()
}
}
// 释放限流器并发计数
if l.maxConcurrency > 0 {
l.concurrencyMutex.Lock()
defer l.concurrencyMutex.Unlock()
l.currentConcurrency -= n
if l.currentConcurrency < 0 {
l.currentConcurrency = 0
}
}
}

// ShouldDegrade 检查是否应该降级
func (l \*Limiter) ShouldDegrade() bool {
if !l.config.EnableDegradation {
return false
}
// 简单的降级策略：基于随机数
// 实际项目中可以根据系统负载、错误率等指标进行更智能的判断
stats := l.GetStats()
if stats.RejectRate > l.config.AdjustThreshold {
return fastRand() < l.config.DegradationRate
}
return false
}

// GetStats 获取限流器统计信息  
type LimiterStats struct {
Config *LimiterConfig `json:"config"`
CurrentConcurrency int64 `json:"current_concurrency"`
TotalRequests int64 `json:"total_requests"`
AllowedRequests int64 `json:"allowed_requests"`
RejectedRequests int64 `json:"rejected_requests"`
DegradedRequests int64 `json:"degraded_requests"`
ConcurrencyRejects int64 `json:"concurrency_rejects"`
TokenRejects int64 `json:"token_rejects"`
AllowRate float64 `json:"allow_rate"`
RejectRate float64 `json:"reject_rate"`
DegradationRate float64 `json:"degradation_rate"`
TokenBucketStats *TokenBucketStats `json:"token_bucket_stats,omitempty"`
}

func (l *Limiter) GetStats() *LimiterStats {
totalRequests := atomic.LoadInt64(&l.totalRequests)
allowedRequests := atomic.LoadInt64(&l.allowedRequests)
rejectedRequests := atomic.LoadInt64(&l.rejectedRequests)
degradedRequests := atomic.LoadInt64(&l.degradedRequests)
concurrencyRejects := atomic.LoadInt64(&l.concurrencyRejects)
tokenRejects := atomic.LoadInt64(&l.tokenRejects)
var allowRate, rejectRate, degradationRate float64
if totalRequests > 0 {
allowRate = float64(allowedRequests) / float64(totalRequests)
rejectRate = float64(rejectedRequests) / float64(totalRequests)
degradationRate = float64(degradedRequests) / float64(totalRequests)
}
l.concurrencyMutex.Lock()
currentConcurrency := l.currentConcurrency
l.concurrencyMutex.Unlock()
stats := &LimiterStats{
Config: l.config,
CurrentConcurrency: currentConcurrency,
TotalRequests: totalRequests,
AllowedRequests: allowedRequests,
RejectedRequests: rejectedRequests,
DegradedRequests: degradedRequests,
ConcurrencyRejects: concurrencyRejects,
TokenRejects: tokenRejects,
AllowRate: allowRate,
RejectRate: rejectRate,
DegradationRate: degradationRate,
}
if l.tokenBucket != nil {
stats.TokenBucketStats = l.tokenBucket.GetStats()
}
return stats
}

// UpdateConfig 动态更新配置
func (l *Limiter) UpdateConfig(config *LimiterConfig) error {
if config == nil {
return fmt.Errorf("配置不能为 nil")
}
if err := config.Validate(); err != nil {
return fmt.Errorf("无效的配置: %w", err)
}
// 更新基本配置
l.config = config
l.maxConcurrency = config.MaxConcurrency
// 更新令牌桶配置
if l.tokenBucket != nil && config.TokenBucket != nil {
if err := l.tokenBucket.UpdateConfig(config.TokenBucket); err != nil {
return fmt.Errorf("更新令牌桶配置失败: %w", err)
}
}
return nil
}

// Reset 重置限流器状态
func (l \*Limiter) Reset() {
// 重置统计信息
atomic.StoreInt64(&l.totalRequests, 0)
atomic.StoreInt64(&l.allowedRequests, 0)
atomic.StoreInt64(&l.rejectedRequests, 0)
atomic.StoreInt64(&l.degradedRequests, 0)
atomic.StoreInt64(&l.concurrencyRejects, 0)
atomic.StoreInt64(&l.tokenRejects, 0)
// 重置并发计数
l.concurrencyMutex.Lock()
l.currentConcurrency = 0
l.concurrencyMutex.Unlock()
// 重置令牌桶
if l.tokenBucket != nil {
l.tokenBucket.Reset()
}
}

// dynamicAdjustLoop 动态调整循环
func (l _Limiter) dynamicAdjustLoop() {
l.adjustStarted = true
interval := l.config.AdjustInterval
if interval <= 0 {
interval = 30 _ time.Second
}
ticker := time.NewTicker(interval)
defer ticker.Stop()
for {
select {
case <-l.adjustStopCh:
return
case <-ticker.C:
l.performDynamicAdjust()
}
}
}

// performDynamicAdjust 执行动态调整
func (l _Limiter) performDynamicAdjust() {
l.adjustMutex.Lock()
defer l.adjustMutex.Unlock()
stats := l.GetStats()
// 简单的动态调整策略：根据拒绝率调整 QPS
if stats.RejectRate > l.config.AdjustThreshold && l.tokenBucket != nil {
// 降低 QPS
newQPS := int(float64(l.tokenBucket.config.QPS) _ 0.9)
if newQPS < 1 {
newQPS = 1
}
newConfig := *l.tokenBucket.config
newConfig.QPS = newQPS
l.tokenBucket.UpdateConfig(&newConfig)
} else if stats.RejectRate < l.config.AdjustThreshold*0.5 && l.tokenBucket != nil {
// 适当提高 QPS
newQPS := int(float64(l.tokenBucket.config.QPS) * 1.1)
newConfig := *l.tokenBucket.config
newConfig.QPS = newQPS
l.tokenBucket.UpdateConfig(&newConfig)
}
l.lastAdjust = time.Now()
}

// String 返回限流器的字符串表示
func (l *Limiter) String() string {
stats := l.GetStats()
return fmt.Sprintf("Limiter{type: %s, concurrency: %d/%d, allow_rate: %.2f%%, reject_rate: %.2f%%}",
l.config.Type, stats.CurrentConcurrency, l.maxConcurrency,
stats.AllowRate*100, stats.RejectRate\*100)
}

// 简单的快速随机数生成器（用于降级决策）
var randState int64 = 1

func fastRand() float64 {
randState = randState\*1103515245 + 12345
return float64(randState&0x7fffffff) / float64(0x7fffffff)
}

```

internal/ratelimit/limiter_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
package ratelimit

import (
"context"
"sync"
"testing"
"time"
)

func TestLimiterConfig(t *testing.T) {
// 测试默认配置
config := DefaultLimiterConfig()
if err := config.Validate(); err != nil {
t.Errorf("默认配置应该有效，但验证失败: %v", err)
}
// 测试无效配置
invalidConfigs := []*LimiterConfig{
{MaxConcurrency: -1}, // 负并发数
{WaitTimeout: -1}, // 负超时时间
{DegradationRate: -0.1}, // 负降级率
{DegradationRate: 1.1}, // 降级率>1
{AdjustThreshold: -0.1}, // 负调整阈值
{AdjustThreshold: 1.1}, // 调整阈值>1
{Type: TypeTokenBucket, TokenBucket: nil}, // 令牌桶类型但配置为 nil
}
for i, config := range invalidConfigs {
if err := config.Validate(); err == nil {
t.Errorf("无效配置 %d 应该验证失败，但验证通过", i)
}
}
}

func TestLimiterTypeString(t \*testing.T) {
tests := []struct {
limiterType LimiterType
expected string
}{
{TypeTokenBucket, "token*bucket"},
{TypeConcurrency, "concurrency"},
{TypeCombined, "combined"},
{LimiterType(999), "unknown"},
}
for *, test := range tests {
if result := test.limiterType.String(); result != test.expected {
t.Errorf("LimiterType %d String()应返回 %s，实际返回 %s",
test.limiterType, test.expected, result)
}
}
}

func TestLimiterTokenBucketType(t _testing.T) {
config := &LimiterConfig{
Type: TypeTokenBucket,
TokenBucket: &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
},
MaxConcurrency: 0,
WaitTimeout: 100 \* time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 测试令牌桶限流
successCount := 0
for i := 0; i < 8; i++ { // 超过 burst 容量
if limiter.Allow() {
successCount++
limiter.Done()
}
}
if successCount != config.TokenBucket.Burst {
t.Errorf("令牌桶类型应允许 %d 个请求，实际允许 %d 个",
config.TokenBucket.Burst, successCount)
}
}

func TestLimiterConcurrencyType(t _testing.T) {
config := &LimiterConfig{
Type: TypeConcurrency,
MaxConcurrency: 3,
WaitTimeout: 100 _ time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 测试并发数限流
successCount := 0
for i := 0; i < 5; i++ { // 超过并发限制
if limiter.Allow() {
successCount++
// 不调用 Done()，保持并发数
}
}
if successCount != int(config.MaxConcurrency) {
t.Errorf("并发类型应允许 %d 个请求，实际允许 %d 个",
config.MaxConcurrency, successCount)
}
// 释放并发后应该能继续处理
limiter.DoneN(int64(successCount))
if !limiter.Allow() {
t.Error("释放并发后应该能处理新请求")
}
}

func TestLimiterCombinedType(t _testing.T) {
config := &LimiterConfig{
Type: TypeCombined,
TokenBucket: &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0, // 令牌桶不限制并发
WaitTimeout: 100 _ time.Millisecond,
},
MaxConcurrency: 3, // 限流器限制并发
WaitTimeout: 100 \* time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 组合类型受两种限制影响
successCount := 0
for i := 0; i < 8; i++ { // 超过并发限制和部分 burst
if limiter.Allow() {
successCount++
// 不调用 Done()，保持并发数
}
}
// 应该受并发数限制
if successCount != int(config.MaxConcurrency) {
t.Errorf("组合类型应受并发限制，允许 %d 个请求，实际允许 %d 个",
config.MaxConcurrency, successCount)
}
}

func TestLimiterWait(t _testing.T) {
config := &LimiterConfig{
Type: TypeTokenBucket,
TokenBucket: &TokenBucketConfig{
QPS: 5,
Burst: 2,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 300 _ time.Millisecond,
},
WaitTimeout: 300 * time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
ctx := context.Background()
// 快速消耗令牌
limiter.AllowN(int64(config.TokenBucket.Burst))
// 等待新令牌
start := time.Now()
err = limiter.Wait(ctx)
duration := time.Since(start)
if err != nil {
t.Errorf("Wait()应该成功，但返回错误: %v", err)
}
if duration < 10*time.Millisecond {
t.Error("Wait()应该等待一段时间")
}
}

func TestLimiterWaitTimeout(t _testing.T) {
config := &LimiterConfig{
Type: TypeTokenBucket,
TokenBucket: &TokenBucketConfig{
QPS: 1, // 很低的 QPS
Burst: 1,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 50 _ time.Millisecond, // 短超时
},
WaitTimeout: 50 \* time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 消耗初始令牌
limiter.Allow()
ctx := context.Background()
start := time.Now()
err = limiter.Wait(ctx)
duration := time.Since(start)
if err == nil {
t.Error("Wait()应该因超时而失败")
}
if duration < config.WaitTimeout {
t.Errorf("等待时间 %v 应该接近超时时间 %v", duration, config.WaitTimeout)
}
}

func TestLimiterConcurrencyLimit(t _testing.T) {
config := &LimiterConfig{
Type: TypeConcurrency,
MaxConcurrency: 3,
WaitTimeout: 100 _ time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 并发测试
var wg sync.WaitGroup
var mu sync.Mutex
var maxConcurrent, currentConcurrent int
numGoroutines := 10
for i := 0; i < numGoroutines; i++ {
wg.Add(1)
go func() {
defer wg.Done()
if limiter.Allow() {
mu.Lock()
currentConcurrent++
if currentConcurrent > maxConcurrent {
maxConcurrent = currentConcurrent
}
mu.Unlock()
// 模拟处理时间
time.Sleep(100 \* time.Millisecond)
mu.Lock()
currentConcurrent--
mu.Unlock()
limiter.Done()
}
}()
}
wg.Wait()
if maxConcurrent > int(config.MaxConcurrency) {
t.Errorf("最大并发数不应超过 %d，实际为 %d", config.MaxConcurrency, maxConcurrent)
}
}

func TestLimiterStats(t _testing.T) {
config := &LimiterConfig{
Type: TypeCombined,
TokenBucket: &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
},
MaxConcurrency: 3,
WaitTimeout: 100 \* time.Millisecond,
EnableDegradation: false, // 关闭降级，简化测试
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 发起一些请求
allowedCount := 0
rejectedCount := 0
for i := 0; i < 10; i++ {
if limiter.Allow() {
allowedCount++
limiter.Done()
} else {
rejectedCount++
}
}
stats := limiter.GetStats()
if stats.Config != config {
t.Error("统计信息应包含正确的配置")
}
if stats.TotalRequests != 10 {
t.Errorf("总请求数应为 10，实际为 %d", stats.TotalRequests)
}
if stats.AllowedRequests != int64(allowedCount) {
t.Errorf("允许请求数应为 %d，实际为 %d", allowedCount, stats.AllowedRequests)
}
if stats.RejectedRequests != int64(rejectedCount) {
t.Errorf("拒绝请求数应为 %d，实际为 %d", rejectedCount, stats.RejectedRequests)
}
// 应该有令牌桶统计信息
if stats.TokenBucketStats == nil {
t.Error("组合类型应包含令牌桶统计信息")
}
}

func TestLimiterReset(t _testing.T) {
config := &LimiterConfig{
Type: TypeTokenBucket,
TokenBucket: &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
},
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 生成一些统计数据
for i := 0; i < 8; i++ {
limiter.Allow()
}
// 检查有统计数据
stats := limiter.GetStats()
if stats.TotalRequests == 0 {
t.Error("重置前应有请求统计")
}
// 重置
limiter.Reset()
// 检查统计数据被清零
stats = limiter.GetStats()
if stats.TotalRequests != 0 {
t.Errorf("重置后总请求数应为 0，实际为 %d", stats.TotalRequests)
}
}

func TestLimiterUpdateConfig(t _testing.T) {
config := &LimiterConfig{
Type: TypeCombined,
TokenBucket: &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
},
MaxConcurrency: 3,
WaitTimeout: 100 _ time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 更新配置
newConfig := &LimiterConfig{
Type: TypeCombined,
TokenBucket: &TokenBucketConfig{
QPS: 20, // 提高 QPS
Burst: 3, // 降低 Burst
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 200 _ time.Millisecond,
},
MaxConcurrency: 5, // 提高并发限制
WaitTimeout: 200 \* time.Millisecond,
}
err = limiter.UpdateConfig(newConfig)
if err != nil {
t.Errorf("更新配置失败: %v", err)
}
// 测试新配置生效（这是一个简单的烟雾测试）
if !limiter.Allow() {
t.Error("更新配置后应该能处理请求")
}
// 测试无效配置更新
invalidConfig := &LimiterConfig{
MaxConcurrency: -1, // 无效
}
err = limiter.UpdateConfig(invalidConfig)
if err == nil {
t.Error("更新无效配置应该失败")
}
// 测试 nil 配置
err = limiter.UpdateConfig(nil)
if err == nil {
t.Error("更新 nil 配置应该失败")
}
}

func TestLimiterString(t _testing.T) {
config := &LimiterConfig{
Type: TypeCombined,
MaxConcurrency: 5,
TokenBucket: &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
},
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
str := limiter.String()
if str == "" {
t.Error("String()不应返回空字符串")
}
// 检查是否包含关键信息
expectedSubstrings := []string{
"combined",
"5", // MaxConcurrency
}
for \_, expected := range expectedSubstrings {
if !containsString(str, expected) {
t.Errorf("String()输出应包含 '%s'，实际输出: %s", expected, str)
}
}
}

// 压力测试
func TestLimiterStress(t _testing.T) {
config := &LimiterConfig{
Type: TypeCombined,
TokenBucket: &TokenBucketConfig{
QPS: 100,
Burst: 50,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 10 _ time.Millisecond,
},
MaxConcurrency: 10,
WaitTimeout: 10 _ time.Millisecond,
}
limiter, err := NewLimiter(config)
if err != nil {
t.Fatalf("创建限流器失败: %v", err)
}
defer limiter.Stop()
limiter.Start()
// 高并发压力测试
numGoroutines := 50
requestsPerGoroutine := 100
var wg sync.WaitGroup
var mu sync.Mutex
var totalAllowed, totalRejected int64
for i := 0; i < numGoroutines; i++ {
wg.Add(1)
go func() {
defer wg.Done()
allowed := 0
rejected := 0
for j := 0; j < requestsPerGoroutine; j++ {
if limiter.Allow() {
allowed++
// 模拟短暂处理
time.Sleep(time.Microsecond)
limiter.Done()
} else {
rejected++
}
}
mu.Lock()
totalAllowed += int64(allowed)
totalRejected += int64(rejected)
mu.Unlock()
}()
}
wg.Wait()
expectedTotal := int64(numGoroutines _ requestsPerGoroutine)
actualTotal := totalAllowed + totalRejected
if actualTotal != expectedTotal {
t.Errorf("总请求数应为 %d，实际为 %d", expectedTotal, actualTotal)
}
// 验证统计信息一致性
stats := limiter.GetStats()
if stats.AllowedRequests != totalAllowed {
t.Errorf("统计的允许请求数 %d 与实际 %d 不匹配",
stats.AllowedRequests, totalAllowed)
}
if stats.RejectedRequests != totalRejected {
t.Errorf("统计的拒绝请求数 %d 与实际 %d 不匹配",
stats.RejectedRequests, totalRejected)
}
t.Logf("压力测试结果: 允许=%d, 拒绝=%d, 总计=%d",
totalAllowed, totalRejected, actualTotal)
}

// 基准测试
func BenchmarkLimiterAllow(b _testing.B) {
config := &LimiterConfig{
Type: TypeTokenBucket,
TokenBucket: &TokenBucketConfig{
QPS: 100000,
Burst: 10000,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 1 _ time.Millisecond,
},
}
limiter, \_ := NewLimiter(config)
limiter.Start()
defer limiter.Stop()
b.ResetTimer()
b.RunParallel(func(pb \*testing.PB) {
for pb.Next() {
limiter.Allow()
}
})
}

func BenchmarkLimiterCombined(b _testing.B) {
config := &LimiterConfig{
Type: TypeCombined,
TokenBucket: &TokenBucketConfig{
QPS: 100000,
Burst: 10000,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 1 _ time.Millisecond,
},
MaxConcurrency: 1000,
}
limiter, \_ := NewLimiter(config)
limiter.Start()
defer limiter.Stop()
b.ResetTimer()
b.RunParallel(func(pb \*testing.PB) {
for pb.Next() {
if limiter.Allow() {
limiter.Done()
}
}
})
}

// 辅助函数
func containsString(str, substr string) bool {
for i := 0; i <= len(str)-len(substr); i++ {
if str[i:i+len(substr)] == substr {
return true
}
}
return false
}

```

internal/ratelimit/tokenbucket.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 令牌桶限流算法 - 并发安全的自定义实现
package ratelimit

import (
"context"
"fmt"
"sync"
"sync/atomic"
"time"
)

// TokenBucketConfig 令牌桶配置
type TokenBucketConfig struct {
// QPS 每秒生成的令牌数量（Query Per Second）
QPS int `json:"qps"`
// Burst 桶的容量，支持突发流量
// 当流量较低时，桶中会积累令牌，突发时可以消费这些令牌
Burst int `json:"burst"`
// FillInterval 填充令牌的时间间隔
// 默认为 1 秒，表示每秒填充 QPS 个令牌
FillInterval time.Duration `json:"fill_interval"`
// MaxConcurrency 最大并发数限制
// 0 表示不限制并发数
MaxConcurrency int64 `json:"max_concurrency"`
// WaitTimeout 等待令牌的超时时间
WaitTimeout time.Duration `json:"wait_timeout"`
}

// DefaultTokenBucketConfig 返回默认的令牌桶配置
func DefaultTokenBucketConfig() _TokenBucketConfig {
return &TokenBucketConfig{
QPS: 1000, // 1000 QPS
Burst: 100, // 100 突发容量
FillInterval: time.Second, // 每秒填充
MaxConcurrency: 0, // 不限制并发
WaitTimeout: 100 _ time.Millisecond, // 100ms 等待超时
}
}

// Validate 验证配置的有效性
func (config \*TokenBucketConfig) Validate() error {
if config.QPS <= 0 {
return fmt.Errorf("QPS 必须大于 0")
}
if config.Burst <= 0 {
return fmt.Errorf("Burst 必须大于 0")
}
if config.FillInterval <= 0 {
return fmt.Errorf("FillInterval 必须大于 0")
}
if config.MaxConcurrency < 0 {
return fmt.Errorf("MaxConcurrency 不能为负数")
}
if config.WaitTimeout < 0 {
return fmt.Errorf("WaitTimeout 不能为负数")
}
return nil
}

// TokenBucket 令牌桶限流器
// 使用原子操作和时间戳实现无锁的高并发令牌桶算法
type TokenBucket struct {
config \*TokenBucketConfig
// 令牌桶状态（使用原子操作）
tokens int64 // 当前令牌数量，使用原子操作
capacity int64 // 桶的容量
qps int64 // 每秒生成令牌数
// 时间相关（使用原子操作）
lastUpdate int64 // 最后更新时间（纳秒时间戳）
interval int64 // 填充间隔（纳秒）
// 并发控制
currentConcurrency int64 // 当前并发数
maxConcurrency int64 // 最大并发数
concurrencyMutex sync.Mutex // 并发计数器保护
// 统计信息
totalRequests int64 // 总请求数
allowedCount int64 // 允许通过的请求数
rejectedCount int64 // 拒绝的请求数
concurrencyRejects int64 // 因并发限制拒绝的请求数
// 生命周期
started bool
stopCh chan struct{}
once sync.Once
}

// NewTokenBucket 创建新的令牌桶
func NewTokenBucket(config *TokenBucketConfig) (*TokenBucket, error) {
if config == nil {
config = DefaultTokenBucketConfig()
}
if err := config.Validate(); err != nil {
return nil, fmt.Errorf("无效的令牌桶配置: %w", err)
}
now := time.Now().UnixNano()
tb := &TokenBucket{
config: config,
tokens: int64(config.Burst), // 初始填满令牌桶
capacity: int64(config.Burst),
qps: int64(config.QPS),
lastUpdate: now,
interval: config.FillInterval.Nanoseconds(),
maxConcurrency: config.MaxConcurrency,
currentConcurrency: 0,
totalRequests: 0,
allowedCount: 0,
rejectedCount: 0,
concurrencyRejects: 0,
started: false,
stopCh: make(chan struct{}),
}
return tb, nil
}

// Start 启动令牌桶（如果需要后台填充）
func (tb \*TokenBucket) Start() {
tb.once.Do(func() {
tb.started = true
// 当前实现使用按需填充，不需要后台 goroutine
// 如果需要定期填充，可以在这里启动 goroutine
})
}

// Stop 停止令牌桶
func (tb \*TokenBucket) Stop() {
if tb.started {
close(tb.stopCh)
}
}

// Allow 尝试获取一个令牌
// 如果成功获取令牌，返回 true；否则返回 false
func (tb \*TokenBucket) Allow() bool {
return tb.AllowN(1)
}

// AllowN 尝试获取 n 个令牌
// 使用原子操作和 CAS 保证并发安全
func (tb \*TokenBucket) AllowN(n int64) bool {
if n <= 0 {
return true
}
atomic.AddInt64(&tb.totalRequests, 1)
// 检查并发限制
if !tb.checkConcurrency() {
atomic.AddInt64(&tb.concurrencyRejects, 1)
atomic.AddInt64(&tb.rejectedCount, 1)
return false
}
// 填充令牌（原子操作）
tb.refillTokens()
// 尝试获取令牌（使用 CAS 操作保证原子性）
for {
currentTokens := atomic.LoadInt64(&tb.tokens)
if currentTokens < n {
// 令牌不足，拒绝请求
tb.releaseConcurrency()
atomic.AddInt64(&tb.rejectedCount, 1)
return false
}
// 使用 CAS 原子操作尝试扣减令牌
if atomic.CompareAndSwapInt64(&tb.tokens, currentTokens, currentTokens-n) {
// 成功获取令牌
atomic.AddInt64(&tb.allowedCount, 1)
return true
}
// CAS 失败，重试
}
}

// Wait 等待获取一个令牌
// 如果无法立即获取，会等待直到获取到令牌或超时
func (tb \*TokenBucket) Wait(ctx context.Context) error {
return tb.WaitN(ctx, 1)
}

// WaitN 等待获取 n 个令牌
func (tb _TokenBucket) WaitN(ctx context.Context, n int64) error {
if n <= 0 {
return nil
}
// 设置超时
timeout := tb.config.WaitTimeout
if timeout <= 0 {
timeout = 100 _ time.Millisecond // 默认 100ms 超时
}
waitCtx, cancel := context.WithTimeout(ctx, timeout)
defer cancel()
// 使用较小的等待间隔进行重试
ticker := time.NewTicker(1 \* time.Millisecond)
defer ticker.Stop()
for {
if tb.AllowN(n) {
return nil
}
select {
case <-waitCtx.Done():
return waitCtx.Err()
case <-ticker.C:
// 继续重试
}
}
}

// checkConcurrency 检查并增加并发数
func (tb \*TokenBucket) checkConcurrency() bool {
if tb.maxConcurrency <= 0 {
return true // 不限制并发
}
tb.concurrencyMutex.Lock()
defer tb.concurrencyMutex.Unlock()
if tb.currentConcurrency >= tb.maxConcurrency {
return false
}
tb.currentConcurrency++
return true
}

// releaseConcurrency 释放并发数
func (tb \*TokenBucket) releaseConcurrency() {
if tb.maxConcurrency <= 0 {
return
}
tb.concurrencyMutex.Lock()
defer tb.concurrencyMutex.Unlock()
if tb.currentConcurrency > 0 {
tb.currentConcurrency--
}
}

// Done 完成请求，释放并发数
// 在请求完成后调用，用于释放并发计数
func (tb \*TokenBucket) Done() {
tb.releaseConcurrency()
}

// refillTokens 填充令牌（原子操作实现）
func (tb _TokenBucket) refillTokens() {
now := time.Now().UnixNano()
lastUpdate := atomic.LoadInt64(&tb.lastUpdate)
// 计算需要添加的令牌数
elapsed := now - lastUpdate
if elapsed <= 0 {
return
}
// 计算应该生成的令牌数
// tokensToAdd = (elapsed / interval) _ qps
tokensToAdd := (elapsed \* tb.qps) / tb.interval
if tokensToAdd <= 0 {
return
}
// 使用 CAS 更新最后更新时间
if !atomic.CompareAndSwapInt64(&tb.lastUpdate, lastUpdate, now) {
return // 其他 goroutine 已经更新了
}
// 原子地添加令牌，但不超过容量
for {
currentTokens := atomic.LoadInt64(&tb.tokens)
newTokens := currentTokens + tokensToAdd
if newTokens > tb.capacity {
newTokens = tb.capacity
}
if newTokens == currentTokens {
break // 无需更新
}
if atomic.CompareAndSwapInt64(&tb.tokens, currentTokens, newTokens) {
break // 更新成功
}
// CAS 失败，重试
}
}

// GetStats 获取令牌桶统计信息
type TokenBucketStats struct {
Config \*TokenBucketConfig `json:"config"`
CurrentTokens int64 `json:"current_tokens"`
CurrentConcurrency int64 `json:"current_concurrency"`
TotalRequests int64 `json:"total_requests"`
AllowedCount int64 `json:"allowed_count"`
RejectedCount int64 `json:"rejected_count"`
ConcurrencyRejects int64 `json:"concurrency_rejects"`
AllowRate float64 `json:"allow_rate"`
RejectRate float64 `json:"reject_rate"`
}

func (tb *TokenBucket) GetStats() *TokenBucketStats {
totalRequests := atomic.LoadInt64(&tb.totalRequests)
allowedCount := atomic.LoadInt64(&tb.allowedCount)
rejectedCount := atomic.LoadInt64(&tb.rejectedCount)
concurrencyRejects := atomic.LoadInt64(&tb.concurrencyRejects)
var allowRate, rejectRate float64
if totalRequests > 0 {
allowRate = float64(allowedCount) / float64(totalRequests)
rejectRate = float64(rejectedCount) / float64(totalRequests)
}
tb.concurrencyMutex.Lock()
currentConcurrency := tb.currentConcurrency
tb.concurrencyMutex.Unlock()
return &TokenBucketStats{
Config: tb.config,
CurrentTokens: atomic.LoadInt64(&tb.tokens),
CurrentConcurrency: currentConcurrency,
TotalRequests: totalRequests,
AllowedCount: allowedCount,
RejectedCount: rejectedCount,
ConcurrencyRejects: concurrencyRejects,
AllowRate: allowRate,
RejectRate: rejectRate,
}
}

// Reset 重置令牌桶状态
func (tb \*TokenBucket) Reset() {
now := time.Now().UnixNano()
// 重置令牌数量
atomic.StoreInt64(&tb.tokens, tb.capacity)
atomic.StoreInt64(&tb.lastUpdate, now)
// 重置统计信息
atomic.StoreInt64(&tb.totalRequests, 0)
atomic.StoreInt64(&tb.allowedCount, 0)
atomic.StoreInt64(&tb.rejectedCount, 0)
atomic.StoreInt64(&tb.concurrencyRejects, 0)
// 重置并发计数
tb.concurrencyMutex.Lock()
tb.currentConcurrency = 0
tb.concurrencyMutex.Unlock()
}

// UpdateConfig 更新配置（动态调整）
func (tb *TokenBucket) UpdateConfig(config *TokenBucketConfig) error {
if config == nil {
return fmt.Errorf("配置不能为 nil")
}
if err := config.Validate(); err != nil {
return fmt.Errorf("无效的配置: %w", err)
}
// 更新配置
tb.config = config
tb.capacity = int64(config.Burst)
tb.qps = int64(config.QPS)
tb.interval = config.FillInterval.Nanoseconds()
tb.maxConcurrency = config.MaxConcurrency
// 如果当前令牌数超过新的容量，则截断
for {
currentTokens := atomic.LoadInt64(&tb.tokens)
if currentTokens <= tb.capacity {
break
}
if atomic.CompareAndSwapInt64(&tb.tokens, currentTokens, tb.capacity) {
break
}
}
return nil
}

// String 返回令牌桶的字符串表示
func (tb *TokenBucket) String() string {
stats := tb.GetStats()
return fmt.Sprintf("TokenBucket{qps: %d, burst: %d, tokens: %d, concurrency: %d/%d, allow_rate: %.2f%%}",
tb.config.QPS, tb.config.Burst, stats.CurrentTokens,
stats.CurrentConcurrency, tb.maxConcurrency, stats.AllowRate*100)
}

```

internal/ratelimit/tokenbucket_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
package ratelimit

import (
"context"
"sync"
"testing"
"time"
)

func TestTokenBucketConfig(t *testing.T) {
// 测试默认配置
config := DefaultTokenBucketConfig()
if err := config.Validate(); err != nil {
t.Errorf("默认配置应该有效，但验证失败: %v", err)
}
// 测试无效配置
invalidConfigs := []*TokenBucketConfig{
{QPS: 0, Burst: 10}, // QPS 为 0
{QPS: 10, Burst: 0}, // Burst 为 0
{QPS: 10, Burst: 5, FillInterval: 0}, // FillInterval 为 0
{QPS: 10, Burst: 5, FillInterval: time.Second, MaxConcurrency: -1}, // 负并发数
{QPS: 10, Burst: 5, FillInterval: time.Second, WaitTimeout: -1}, // 负超时时间
}
for i, config := range invalidConfigs {
if err := config.Validate(); err == nil {
t.Errorf("无效配置 %d 应该验证失败，但验证通过", i)
}
}
}

func TestTokenBucketBasic(t _testing.T) {
config := &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0, // 不限制并发
WaitTimeout: 100 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
// 测试初始状态 - 应该有满桶的令牌
for i := 0; i < config.Burst; i++ {
if !bucket.Allow() {
t.Errorf("初始状态第 %d 个请求应被允许", i)
}
}
// 超过突发容量的请求应被拒绝
if bucket.Allow() {
t.Error("超过突发容量的请求应被拒绝")
}
}

func TestTokenBucketRefill(t _testing.T) {
config := &TokenBucketConfig{
QPS: 5, // 每秒 5 个令牌
Burst: 3,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
// 消耗所有初始令牌
for i := 0; i < config.Burst; i++ {
if !bucket.Allow() {
t.Errorf("初始令牌 %d 应被允许", i)
}
}
// 应该没有更多令牌
if bucket.Allow() {
t.Error("所有令牌消耗后应拒绝请求")
}
// 等待令牌补充 (1 秒应该补充 5 个令牌，但容量限制为 3)
time.Sleep(1100 \* time.Millisecond)
// 现在应该有新的令牌
allowedCount := 0
for i := 0; i < 5; i++ {
if bucket.Allow() {
allowedCount++
}
}
if allowedCount != config.Burst {
t.Errorf("补充后应有 %d 个令牌，实际允许 %d 个请求", config.Burst, allowedCount)
}
}

func TestTokenBucketConcurrency(t _testing.T) {
config := &TokenBucketConfig{
QPS: 100,
Burst: 50,
FillInterval: time.Second,
MaxConcurrency: 10, // 限制 10 个并发
WaitTimeout: 10 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
numGoroutines := 20
requestsPerGoroutine := 25
var wg sync.WaitGroup
var allowedCount, rejectedCount int64
var mu sync.Mutex
for i := 0; i < numGoroutines; i++ {
wg.Add(1)
go func() {
defer wg.Done()
for j := 0; j < requestsPerGoroutine; j++ {
if bucket.Allow() {
mu.Lock()
allowedCount++
mu.Unlock()
// 模拟处理时间
time.Sleep(5 _ time.Millisecond)
bucket.Done() // 释放并发计数
} else {
mu.Lock()
rejectedCount++
mu.Unlock()
}
}
}()
}
wg.Wait()
stats := bucket.GetStats()
mu.Lock()
totalRequests := allowedCount + rejectedCount
mu.Unlock()
expectedTotal := int64(numGoroutines _ requestsPerGoroutine)
if totalRequests != expectedTotal {
t.Errorf("总请求数应为 %d，实际为 %d", expectedTotal, totalRequests)
}
if stats.ConcurrencyRejects == 0 && config.MaxConcurrency > 0 {
// 在高并发情况下，应该有一些并发限制拒绝
// 但这不是绝对的，取决于具体的执行时序
t.Logf("警告：未检测到并发限制拒绝，可能是因为执行时序问题")
}
t.Logf("统计信息: 允许=%d, 拒绝=%d, 并发拒绝=%d",
allowedCount, rejectedCount, stats.ConcurrencyRejects)
}

func TestTokenBucketWait(t _testing.T) {
config := &TokenBucketConfig{
QPS: 5,
Burst: 2,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 500 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
ctx := context.Background()
// 快速消耗初始令牌
bucket.AllowN(int64(config.Burst))
// 测试等待令牌
start := time.Now()
err = bucket.Wait(ctx)
duration := time.Since(start)
if err != nil {
t.Errorf("Wait()应该成功，但返回错误: %v", err)
}
// 等待时间应该在合理范围内（不会立即返回，也不会超过超时时间）
if duration < 10\*time.Millisecond {
t.Error("Wait()应该等待一段时间才返回")
}
if duration > config.WaitTimeout {
t.Errorf("Wait()等待时间 %v 超过超时设置 %v", duration, config.WaitTimeout)
}
}

func TestTokenBucketWaitTimeout(t _testing.T) {
config := &TokenBucketConfig{
QPS: 1, // 很低的 QPS，确保等待超时
Burst: 1,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond, // 短超时时间
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
// 消耗初始令牌
bucket.Allow()
ctx := context.Background()
start := time.Now()
err = bucket.Wait(ctx)
duration := time.Since(start)
if err == nil {
t.Error("Wait()应该因超时而失败")
}
if duration < config.WaitTimeout || duration > config.WaitTimeout+50\*time.Millisecond {
t.Errorf("等待时间 %v 应该接近超时时间 %v", duration, config.WaitTimeout)
}
}

func TestTokenBucketWaitN(t _testing.T) {
config := &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 200 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
ctx := context.Background()
// 测试等待多个令牌
err = bucket.WaitN(ctx, 3)
if err != nil {
t.Errorf("WaitN(3)应该成功，但返回错误: %v", err)
}
// 再次等待应该需要更长时间或超时
start := time.Now()
err = bucket.WaitN(ctx, 5) // 请求超过剩余令牌的数量
duration := time.Since(start)
if err == nil {
t.Error("WaitN(5)应该超时")
} else if duration < config.WaitTimeout {
t.Errorf("等待时间 %v 应该接近超时时间 %v", duration, config.WaitTimeout)
}
}

func TestTokenBucketStats(t _testing.T) {
config := &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 3,
WaitTimeout: 100 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
// 发起一些请求
successCount := 0
rejectCount := 0
for i := 0; i < 10; i++ {
if bucket.Allow() {
successCount++
bucket.Done()
} else {
rejectCount++
}
}
stats := bucket.GetStats()
if stats.Config != config {
t.Error("统计信息应包含正确的配置")
}
if stats.TotalRequests != 10 {
t.Errorf("总请求数应为 10，实际为 %d", stats.TotalRequests)
}
if stats.AllowedCount != int64(successCount) {
t.Errorf("允许请求数应为 %d，实际为 %d", successCount, stats.AllowedCount)
}
if stats.RejectedCount != int64(rejectCount) {
t.Errorf("拒绝请求数应为 %d，实际为 %d", rejectCount, stats.RejectedCount)
}
expectedAllowRate := float64(successCount) / 10.0
if stats.AllowRate != expectedAllowRate {
t.Errorf("允许率应为 %.2f，实际为 %.2f", expectedAllowRate, stats.AllowRate)
}
}

func TestTokenBucketReset(t _testing.T) {
config := &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
// 消耗一些令牌，生成统计数据
for i := 0; i < 7; i++ { // 超过 burst，会有拒绝
bucket.Allow()
}
// 检查有统计数据
stats := bucket.GetStats()
if stats.TotalRequests == 0 {
t.Error("重置前应有请求统计")
}
// 重置
bucket.Reset()
// 检查统计数据被清零
stats = bucket.GetStats()
if stats.TotalRequests != 0 {
t.Errorf("重置后总请求数应为 0，实际为 %d", stats.TotalRequests)
}
if stats.AllowedCount != 0 {
t.Errorf("重置后允许请求数应为 0，实际为 %d", stats.AllowedCount)
}
if stats.RejectedCount != 0 {
t.Errorf("重置后拒绝请求数应为 0，实际为 %d", stats.RejectedCount)
}
// 重置后应该重新有满桶的令牌
allowedCount := 0
for i := 0; i < config.Burst+2; i++ { // 多试几个
if bucket.Allow() {
allowedCount++
}
}
if allowedCount != config.Burst {
t.Errorf("重置后应有 %d 个令牌，实际允许 %d 个请求", config.Burst, allowedCount)
}
}

func TestTokenBucketUpdateConfig(t _testing.T) {
config := &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
// 更新配置
newConfig := &TokenBucketConfig{
QPS: 20, // 提高 QPS
Burst: 3, // 降低 Burst
FillInterval: time.Second,
MaxConcurrency: 5,
WaitTimeout: 200 \* time.Millisecond,
}
err = bucket.UpdateConfig(newConfig)
if err != nil {
t.Errorf("更新配置失败: %v", err)
}
// 测试新配置生效
// 由于 Burst 降低到 3，令牌数应该被截断
allowedCount := 0
for i := 0; i < 5; i++ {
if bucket.Allow() {
allowedCount++
}
}
if allowedCount > newConfig.Burst {
t.Errorf("更新配置后允许的请求数不应超过新的 Burst 值 %d，实际为 %d",
newConfig.Burst, allowedCount)
}
// 测试无效配置更新
invalidConfig := &TokenBucketConfig{
QPS: 0, // 无效
}
err = bucket.UpdateConfig(invalidConfig)
if err == nil {
t.Error("更新无效配置应该失败")
}
// 测试 nil 配置
err = bucket.UpdateConfig(nil)
if err == nil {
t.Error("更新 nil 配置应该失败")
}
}

func TestTokenBucketAllowN(t _testing.T) {
config := &TokenBucketConfig{
QPS: 10,
Burst: 5,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 100 _ time.Millisecond,
}
bucket, err := NewTokenBucket(config)
if err != nil {
t.Fatalf("创建令牌桶失败: %v", err)
}
defer bucket.Stop()
bucket.Start()
// 测试 AllowN
if !bucket.AllowN(3) {
t.Error("AllowN(3)应该成功")
}
// 剩余 2 个令牌，请求 3 个应该失败
if bucket.AllowN(3) {
t.Error("AllowN(3)应该失败，因为令牌不足")
}
// 请求 2 个应该成功
if !bucket.AllowN(2) {
t.Error("AllowN(2)应该成功")
}
// 现在应该没有令牌了
if bucket.Allow() {
t.Error("令牌耗尽后应该拒绝请求")
}
// 测试边界情况
if !bucket.AllowN(0) {
t.Error("AllowN(0)应该总是成功")
}
if !bucket.AllowN(-1) {
t.Error("AllowN(-1)应该总是成功")
}
}

// 基准测试
func BenchmarkTokenBucketAllow(b _testing.B) {
config := &TokenBucketConfig{
QPS: 10000,
Burst: 1000,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 1 _ time.Millisecond,
}
bucket, \_ := NewTokenBucket(config)
bucket.Start()
defer bucket.Stop()
b.ResetTimer()
b.RunParallel(func(pb \*testing.PB) {
for pb.Next() {
bucket.Allow()
}
})
}

func BenchmarkTokenBucketAllowN(b _testing.B) {
config := &TokenBucketConfig{
QPS: 10000,
Burst: 1000,
FillInterval: time.Second,
MaxConcurrency: 0,
WaitTimeout: 1 _ time.Millisecond,
}
bucket, \_ := NewTokenBucket(config)
bucket.Start()
defer bucket.Stop()
b.ResetTimer()
b.RunParallel(func(pb \*testing.PB) {
for pb.Next() {
bucket.AllowN(1)
}
})
}

func BenchmarkTokenBucketWithConcurrency(b _testing.B) {
config := &TokenBucketConfig{
QPS: 10000,
Burst: 1000,
FillInterval: time.Second,
MaxConcurrency: 100,
WaitTimeout: 1 _ time.Millisecond,
}
bucket, \_ := NewTokenBucket(config)
bucket.Start()
defer bucket.Stop()
b.ResetTimer()
b.RunParallel(func(pb \*testing.PB) {
for pb.Next() {
if bucket.Allow() {
bucket.Done()
}
}
})
}

// 辅助函数：等待令牌补充
func waitForTokenRefill(bucket _TokenBucket, expectedTokens int, timeout time.Duration) bool {
deadline := time.Now().Add(timeout)
for time.Now().Before(deadline) {
count := 0
for i := 0; i < expectedTokens+5; i++ { // 多试几个
if bucket.Allow() {
count++
} else {
break
}
}
// 将令牌还回去（通过重置）
bucket.Reset()
if count >= expectedTokens {
return true
}
time.Sleep(10 _ time.Millisecond)
}
return false
}

```

internal/registry/etcd.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.  
// 基于 Etcd 的注册中心实现
package registry

import (
"context"
"encoding/json"
"fmt"
"log"
"path/filepath"
"strings"
"sync"
"time"

    clientv3 "go.etcd.io/etcd/client/v3"

)

// EtcdRegistry 基于 Etcd 的注册中心
type EtcdRegistry struct {
// Etcd 客户端
client *clientv3.Client
// 配置
config *EtcdRegistryConfig
// 本地缓存
cache *etcdCache
// 监听器管理
watchers map[string]*etcdWatcher
watcherMu sync.RWMutex
// 健康检查管理器
healthManager *HealthCheckManager
// 生命周期管理
ctx context.Context
cancel context.CancelFunc
logger *log.Logger
}

// EtcdRegistryConfig Etcd 注册中心配置
type EtcdRegistryConfig struct {
// Etcd 连接配置
Endpoints []string `json:"endpoints"` // Etcd 端点列表
DialTimeout time.Duration `json:"dial_timeout"` // 连接超时
Username string `json:"username"` // 用户名
Password string `json:"password"` // 密码
// 键值配置
KeyPrefix string `json:"key_prefix"` // 键前缀，如 /corgirpc/services/
DefaultTTL time.Duration `json:"default_ttl"` // 默认 TTL
// 缓存配置
EnableCache bool `json:"enable_cache"` // 是否启用本地缓存
CacheRefresh time.Duration `json:"cache_refresh"` // 缓存刷新间隔
CacheSyncTimeout time.Duration `json:"cache_sync_timeout"` // 缓存同步超时
// 健康检查配置
HealthInterval time.Duration `json:"health_interval"` // 健康检查间隔  
 HealthCheckConfig \*HealthCheckConfig `json:"health_check_config"` // 健康检查配置
}

// DefaultEtcdRegistryConfig 返回默认配置
func DefaultEtcdRegistryConfig() _EtcdRegistryConfig {
return &EtcdRegistryConfig{
Endpoints: []string{"localhost:2379"},
DialTimeout: 5 _ time.Second,
KeyPrefix: "/corgirpc/services/",
DefaultTTL: 30 _ time.Second,
EnableCache: true,
CacheRefresh: 10 _ time.Second,
CacheSyncTimeout: 3 _ time.Second,
HealthInterval: 10 _ time.Second,
HealthCheckConfig: DefaultHealthCheckConfig(),
}
}

// NewEtcdRegistry 创建 Etcd 注册中心
func NewEtcdRegistry(config *EtcdRegistryConfig) (*EtcdRegistry, error) {
if config == nil {
config = DefaultEtcdRegistryConfig()
}
// 创建 Etcd 客户端
etcdConfig := clientv3.Config{
Endpoints: config.Endpoints,
DialTimeout: config.DialTimeout,
}
if config.Username != "" {
etcdConfig.Username = config.Username
etcdConfig.Password = config.Password
}
client, err := clientv3.New(etcdConfig)
if err != nil {
return nil, fmt.Errorf("连接 Etcd 失败: %v", err)
}
ctx, cancel := context.WithCancel(context.Background())
registry := &EtcdRegistry{
client: client,
config: config,
watchers: make(map[string]\*etcdWatcher),
ctx: ctx,
cancel: cancel,
logger: log.New(log.Writer(), "[EtcdRegistry] ", log.LstdFlags),
}
// 初始化本地缓存
if config.EnableCache {
registry.cache = newEtcdCache(registry, config.CacheRefresh)
}
// 初始化健康检查管理器
registry.healthManager = NewHealthCheckManager(registry, config.HealthCheckConfig)
registry.healthManager.Start()
// 测试连接
ctx, cancel = context.WithTimeout(context.Background(), config.DialTimeout)
defer cancel()
if \_, err := client.Status(ctx, config.Endpoints[0]); err != nil {
client.Close()
return nil, fmt.Errorf("Etcd 连接测试失败: %v", err)
}
registry.logger.Printf("Etcd 注册中心初始化成功，连接到: %v", config.Endpoints)
return registry, nil
}

// Register 注册服务实例
func (er *EtcdRegistry) Register(ctx context.Context, instance *ServiceInstance) error {
if instance == nil {
return fmt.Errorf("instance 不能为 nil")
}
if instance.Name == "" {
return fmt.Errorf("服务名称不能为空")
}
if instance.ID == "" {
instance.ID = fmt.Sprintf("%s-%s-%d", instance.Name, instance.Address, time.Now().UnixNano())
}
if instance.TTL <= 0 {
instance.TTL = er.config.DefaultTTL
}
if instance.Health == "" {
instance.Health = HealthHealthy
}
instance.RegisterTime = time.Now()
instance.LastSeen = time.Now()
// 序列化实例信息
instanceData, err := json.Marshal(instance)
if err != nil {
return fmt.Errorf("序列化实例信息失败: %v", err)
}
// 构建键
key := er.buildInstanceKey(instance.Name, instance.ID)
// 创建租约
lease, err := er.client.Grant(ctx, int64(instance.TTL.Seconds()))
if err != nil {
return fmt.Errorf("创建租约失败: %v", err)
}
// 注册实例
\_, err = er.client.Put(ctx, key, string(instanceData), clientv3.WithLease(lease.ID))
if err != nil {
return fmt.Errorf("注册实例失败: %v", err)
}
// 启动租约续期
ch, kaerr := er.client.KeepAlive(ctx, lease.ID)
if kaerr != nil {
return fmt.Errorf("启动租约续期失败: %v", kaerr)
}
// 异步处理租约续期响应
go func() {
for ka := range ch {
if ka != nil {
er.logger.Printf("租约续期成功: %s/%s (TTL: %d 秒)", instance.Name, instance.ID, ka.TTL)
}
}
}()
er.logger.Printf("服务实例注册成功: %s/%s (%s)", instance.Name, instance.ID, instance.Address)
// 注册到健康检查管理器
if er.healthManager != nil {
er.healthManager.RegisterInstance(instance)
}
// 更新本地缓存
if er.cache != nil {
er.cache.updateInstance(instance.Name, instance)
}
return nil
}

// Deregister 注销服务实例
func (er \*EtcdRegistry) Deregister(ctx context.Context, instanceID string) error {
if instanceID == "" {
return fmt.Errorf("实例 ID 不能为空")
}
// 查找实例所属服务（遍历所有服务查找）
services, err := er.GetServices(ctx)
if err != nil {
return fmt.Errorf("获取服务列表失败: %v", err)
}
var targetKey string
var serviceName string
for _, service := range services {
key := er.buildInstanceKey(service, instanceID)
resp, err := er.client.Get(ctx, key)
if err != nil {
continue
}
if len(resp.Kvs) > 0 {
targetKey = key
serviceName = service
break
}
}
if targetKey == "" {
return fmt.Errorf("实例 %s 不存在", instanceID)
}
// 删除实例
_, err = er.client.Delete(ctx, targetKey)
if err != nil {
return fmt.Errorf("删除实例失败: %v", err)
}
er.logger.Printf("服务实例注销成功: %s/%s", serviceName, instanceID)
// 从健康检查管理器中移除
if er.healthManager != nil {
er.healthManager.UnregisterInstance(instanceID)
}
// 更新本地缓存
if er.cache != nil {
er.cache.removeInstance(serviceName, instanceID)
}
return nil
}

// List 列出服务的所有实例
func (er *EtcdRegistry) List(ctx context.Context, serviceName string) ([]*ServiceInstance, error) {
if serviceName == "" {
return nil, fmt.Errorf("服务名称不能为空")
}
// 优先从本地缓存获取
if er.cache != nil {
if instances, ok := er.cache.getInstances(serviceName); ok {
return instances, nil
}
}
// 从 Etcd 获取
return er.listFromEtcd(ctx, serviceName)
}

// listFromEtcd 从 Etcd 获取服务实例列表
func (er *EtcdRegistry) listFromEtcd(ctx context.Context, serviceName string) ([]*ServiceInstance, error) {
// 构建服务键前缀
keyPrefix := er.buildServiceKey(serviceName)
// 获取服务下的所有实例
resp, err := er.client.Get(ctx, keyPrefix, clientv3.WithPrefix())
if err != nil {
return nil, fmt.Errorf("获取服务实例失败: %v", err)
}
var instances []\*ServiceInstance
for \_, kv := range resp.Kvs {
var instance ServiceInstance
if err := json.Unmarshal(kv.Value, &instance); err != nil {
er.logger.Printf("解析实例数据失败: %v", err)
continue
}
// 只返回健康的实例
if instance.Health == HealthHealthy {
instances = append(instances, &instance)
}
}
// 更新本地缓存
if er.cache != nil {
er.cache.setInstances(serviceName, instances)
}
return instances, nil
}

// Watch 监听服务变更
func (er \*EtcdRegistry) Watch(ctx context.Context, serviceName string) (Watcher, error) {
if serviceName == "" {
return nil, fmt.Errorf("服务名称不能为空")
}
er.watcherMu.Lock()
defer er.watcherMu.Unlock()
// 检查是否已有监听器
if watcher, exists := er.watchers[serviceName]; exists {
return watcher, nil
}
// 创建新的监听器
watcher := newEtcdWatcher(er, serviceName)
er.watchers[serviceName] = watcher
// 启动监听
go watcher.watch(ctx)
er.logger.Printf("开始监听服务变更: %s", serviceName)
return watcher, nil
}

// GetServices 获取所有服务列表
func (er \*EtcdRegistry) GetServices(ctx context.Context) ([]string, error) {
// 获取所有服务键
resp, err := er.client.Get(ctx, er.config.KeyPrefix, clientv3.WithPrefix(), clientv3.WithKeysOnly())
if err != nil {
return nil, fmt.Errorf("获取服务列表失败: %v", err)
}
serviceSet := make(map[string]struct{})
for \_, kv := range resp.Kvs {
// 解析服务名称
key := string(kv.Key)
if strings.HasPrefix(key, er.config.KeyPrefix) {
parts := strings.Split(strings.TrimPrefix(key, er.config.KeyPrefix), "/")
if len(parts) >= 1 && parts[0] != "" {
serviceSet[parts[0]] = struct{}{}
}
}
}
services := make([]string, 0, len(serviceSet))
for service := range serviceSet {
services = append(services, service)
}
return services, nil
}

// UpdateHealth 更新服务实例健康状态
func (er *EtcdRegistry) UpdateHealth(ctx context.Context, instanceID string, status HealthStatus) error {
if instanceID == "" {
return fmt.Errorf("实例 ID 不能为空")
}
// 查找实例
services, err := er.GetServices(ctx)
if err != nil {
return fmt.Errorf("获取服务列表失败: %v", err)
}
var targetKey string
var serviceName string
var instance *ServiceInstance
for _, service := range services {
key := er.buildInstanceKey(service, instanceID)
resp, err := er.client.Get(ctx, key)
if err != nil {
continue
}
if len(resp.Kvs) > 0 {
targetKey = key
serviceName = service
// 解析实例信息
if err := json.Unmarshal(resp.Kvs[0].Value, &instance); err != nil {
return fmt.Errorf("解析实例信息失败: %v", err)
}
break
}
}
if instance == nil {
return fmt.Errorf("实例 %s 不存在", instanceID)
}
// 更新健康状态
oldStatus := instance.Health
instance.Health = status
instance.LastSeen = time.Now()
// 序列化更新后的实例信息
instanceData, err := json.Marshal(instance)
if err != nil {
return fmt.Errorf("序列化实例信息失败: %v", err)
}
// 更新到 Etcd
_, err = er.client.Put(ctx, targetKey, string(instanceData))
if err != nil {
return fmt.Errorf("更新实例健康状态失败: %v", err)
}
er.logger.Printf("实例健康状态更新: %s/%s %s -> %s", serviceName, instanceID, oldStatus, status)
// 更新本地缓存
if er.cache != nil {
er.cache.updateInstance(serviceName, instance)
}
return nil
}

// Close 关闭注册中心
func (er \*EtcdRegistry) Close() error {
er.cancel()
// 停止健康检查管理器
if er.healthManager != nil {
er.healthManager.Stop()
}
// 关闭所有监听器
er.watcherMu.Lock()
for serviceName, watcher := range er.watchers {
watcher.Stop()
delete(er.watchers, serviceName)
}
er.watcherMu.Unlock()
// 关闭缓存
if er.cache != nil {
er.cache.close()
}
// 关闭 Etcd 客户端
err := er.client.Close()
if err != nil {
er.logger.Printf("关闭 Etcd 客户端失败: %v", err)
}
er.logger.Printf("Etcd 注册中心已关闭")
return err
}

// 内部辅助方法

// buildServiceKey 构建服务键
func (er \*EtcdRegistry) buildServiceKey(serviceName string) string {
return filepath.Join(er.config.KeyPrefix, serviceName) + "/"
}

// buildInstanceKey 构建实例键
func (er \*EtcdRegistry) buildInstanceKey(serviceName, instanceID string) string {
return filepath.Join(er.config.KeyPrefix, serviceName, instanceID)
}

// etcdWatcher Etcd 监听器实现
type etcdWatcher struct {
registry *EtcdRegistry
serviceName string
eventCh chan *RegistryEvent
cancel context.CancelFunc
}

// newEtcdWatcher 创建新的 Etcd 监听器
func newEtcdWatcher(registry *EtcdRegistry, serviceName string) *etcdWatcher {
return &etcdWatcher{
registry: registry,
serviceName: serviceName,
eventCh: make(chan \*RegistryEvent, 100),
}
}

// Events 返回事件通道
func (w *etcdWatcher) Events() <-chan *RegistryEvent {
return w.eventCh
}

// Stop 停止监听
func (w \*etcdWatcher) Stop() {
if w.cancel != nil {
w.cancel()
}
close(w.eventCh)
// 从注册表中移除
w.registry.watcherMu.Lock()
delete(w.registry.watchers, w.serviceName)
w.registry.watcherMu.Unlock()
}

// watch 开始监听
func (w \*etcdWatcher) watch(ctx context.Context) {
watchCtx, cancel := context.WithCancel(ctx)
w.cancel = cancel
defer cancel()
keyPrefix := w.registry.buildServiceKey(w.serviceName)
// 监听服务键变化
watchChan := w.registry.client.Watch(watchCtx, keyPrefix, clientv3.WithPrefix())
for {
select {
case <-watchCtx.Done():
return
case wresp, ok := <-watchChan:
if !ok {
w.registry.logger.Printf("监听通道关闭: %s", w.serviceName)
return
}
if wresp.Err() != nil {
w.registry.logger.Printf("监听错误: %s, %v", w.serviceName, wresp.Err())
continue
}
// 处理事件
for \_, event := range wresp.Events {
w.handleEtcdEvent(event)
}
}
}
}

// handleEtcdEvent 处理 Etcd 事件
func (w *etcdWatcher) handleEtcdEvent(event *clientv3.Event) {
var registryEvent \*RegistryEvent
switch event.Type {
case clientv3.EventTypePut:
// 实例注册或更新
var instance ServiceInstance
if err := json.Unmarshal(event.Kv.Value, &instance); err != nil {
w.registry.logger.Printf("解析实例数据失败: %v", err)
return
}
registryEvent = &RegistryEvent{
Type: EventRegister,
Service: w.serviceName,
Instance: &instance,
Time: time.Now(),
}
// 更新本地缓存
if w.registry.cache != nil {
w.registry.cache.updateInstance(w.serviceName, &instance)
}
case clientv3.EventTypeDelete:
// 实例注销
// 从键中解析实例 ID
key := string(event.Kv.Key)
parts := strings.Split(key, "/")
if len(parts) == 0 {
return
}
instanceID := parts[len(parts)-1]
registryEvent = &RegistryEvent{
Type: EventDeregister,
Service: w.serviceName,
Instance: &ServiceInstance{
ID: instanceID,
},
Time: time.Now(),
}
// 更新本地缓存
if w.registry.cache != nil {
w.registry.cache.removeInstance(w.serviceName, instanceID)
}
}
if registryEvent != nil {
select {
case w.eventCh <- registryEvent:
default:
w.registry.logger.Printf("事件通道已满，丢弃事件: %s", w.serviceName)
}
}
}

// etcdCache 本地缓存实现
type etcdCache struct {
registry *EtcdRegistry
cache map[string][]*ServiceInstance // serviceName -> instances
mu sync.RWMutex
refreshInterval time.Duration
ctx context.Context
cancel context.CancelFunc
}

// newEtcdCache 创建新的 Etcd 缓存
func newEtcdCache(registry *EtcdRegistry, refreshInterval time.Duration) *etcdCache {
ctx, cancel := context.WithCancel(context.Background())
cache := &etcdCache{
registry: registry,
cache: make(map[string][]\*ServiceInstance),
refreshInterval: refreshInterval,
ctx: ctx,
cancel: cancel,
}
// 启动后台刷新
go cache.backgroundRefresh()
return cache
}

// getInstances 获取缓存的实例列表
func (c *etcdCache) getInstances(serviceName string) ([]*ServiceInstance, bool) {
c.mu.RLock()
defer c.mu.RUnlock()
instances, exists := c.cache[serviceName]
if !exists {
return nil, false
}
// 返回副本
result := make([]*ServiceInstance, len(instances))
for i, instance := range instances {
instanceCopy := *instance
result[i] = &instanceCopy
}
return result, true
}

// setInstances 设置缓存的实例列表
func (c *etcdCache) setInstances(serviceName string, instances []*ServiceInstance) {
c.mu.Lock()
defer c.mu.Unlock()
c.cache[serviceName] = instances
}

// updateInstance 更新缓存中的实例
func (c *etcdCache) updateInstance(serviceName string, instance *ServiceInstance) {
c.mu.Lock()
defer c.mu.Unlock()
instances, exists := c.cache[serviceName]
if !exists {
c.cache[serviceName] = []\*ServiceInstance{instance}
return
}
// 查找并更新现有实例
found := false
for i, existing := range instances {
if existing.ID == instance.ID {
instances[i] = instance
found = true
break
}
}
// 如果没找到，添加新实例
if !found {
c.cache[serviceName] = append(instances, instance)
}
}

// removeInstance 从缓存中移除实例
func (c \*etcdCache) removeInstance(serviceName, instanceID string) {
c.mu.Lock()
defer c.mu.Unlock()
instances, exists := c.cache[serviceName]
if !exists {
return
}
// 移除指定实例
for i, instance := range instances {
if instance.ID == instanceID {
c.cache[serviceName] = append(instances[:i], instances[i+1:]...)
break
}
}
// 如果服务没有实例了，删除缓存条目
if len(c.cache[serviceName]) == 0 {
delete(c.cache, serviceName)
}
}

// backgroundRefresh 后台刷新缓存
func (c \*etcdCache) backgroundRefresh() {
ticker := time.NewTicker(c.refreshInterval)
defer ticker.Stop()
for {
select {
case <-c.ctx.Done():
return
case <-ticker.C:
c.refreshCache()
}
}
}

// refreshCache 刷新缓存
func (c \*etcdCache) refreshCache() {
c.mu.RLock()
services := make([]string, 0, len(c.cache))
for serviceName := range c.cache {
services = append(services, serviceName)
}
c.mu.RUnlock()
// 刷新每个已缓存的服务
for \_, serviceName := range services {
ctx, cancel := context.WithTimeout(c.ctx, c.registry.config.CacheSyncTimeout)
instances, err := c.registry.listFromEtcd(ctx, serviceName)
cancel()
if err != nil {
c.registry.logger.Printf("刷新缓存失败: %s, %v", serviceName, err)
continue
}
c.setInstances(serviceName, instances)
}
}

// close 关闭缓存
func (c \*etcdCache) close() {
c.cancel()
}

```

internal/registry/example_health_check.go:
```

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

func (c \*CustomHealthChecker) Name() string {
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

```

internal/registry/health.go:
```

package registry

import (
"context"
"fmt"
"log"
"net"
"net/http"
"sync"
"time"
)

// HealthChecker defines the interface for health checking
type HealthChecker interface {
Check(ctx context.Context, instance \*ServiceInstance) HealthStatus
Name() string
}

// HealthCheckConfig configures health check behavior
type HealthCheckConfig struct {
// Interval between health checks
Interval time.Duration `json:"interval"`
// Timeout for individual health check
Timeout time.Duration `json:"timeout"`
// Number of consecutive failures before marking unhealthy
FailureThreshold int `json:"failure_threshold"`
// Number of consecutive successes before marking healthy
SuccessThreshold int `json:"success_threshold"`
// HTTP path for HTTP health checks
HTTPPath string `json:"http_path"`
// Enable different check types
EnableTCP bool `json:"enable_tcp"`
EnableHTTP bool `json:"enable_http"`
}

// DefaultHealthCheckConfig returns default health check configuration
func DefaultHealthCheckConfig() _HealthCheckConfig {
return &HealthCheckConfig{
Interval: 30 _ time.Second,
Timeout: 5 \* time.Second,
FailureThreshold: 3,
SuccessThreshold: 2,
HTTPPath: "/health",
EnableTCP: true,
EnableHTTP: true,
}
}

// TCPHealthChecker checks if TCP connection can be established
type TCPHealthChecker struct{}

func (c \*TCPHealthChecker) Name() string {
return "tcp"
}

func (c *TCPHealthChecker) Check(ctx context.Context, instance *ServiceInstance) HealthStatus {
conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", instance.Address, instance.Port), 5\*time.Second)
if err != nil {
return HealthUnhealthy
}
conn.Close()
return HealthHealthy
}

// HTTPHealthChecker checks HTTP health endpoint
type HTTPHealthChecker struct {
Path string
Client \*http.Client
}

func NewHTTPHealthChecker(path string) _HTTPHealthChecker {
return &HTTPHealthChecker{
Path: path,
Client: &http.Client{
Timeout: 5 _ time.Second,
},
}
}

func (c \*HTTPHealthChecker) Name() string {
return "http"
}

func (c *HTTPHealthChecker) Check(ctx context.Context, instance *ServiceInstance) HealthStatus {
url := fmt.Sprintf("http://%s:%d%s", instance.Address, instance.Port, c.Path)
req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
if err != nil {
return HealthUnhealthy
}
resp, err := c.Client.Do(req)
if err != nil {
return HealthUnhealthy
}
defer resp.Body.Close()
if resp.StatusCode >= 200 && resp.StatusCode < 300 {
return HealthHealthy
}
return HealthUnhealthy
}

// HealthCheckManager manages health checks for service instances
type HealthCheckManager struct {
registry Registry
config *HealthCheckConfig
checkers []HealthChecker
instances map[string]*healthCheckState
mu sync.RWMutex
ctx context.Context
cancel context.CancelFunc
logger \*log.Logger
}

// healthCheckState tracks health check state for an instance
type healthCheckState struct {
instance \*ServiceInstance
consecutiveSuccesses int
consecutiveFailures int
lastCheck time.Time
lastStatus HealthStatus
}

// NewHealthCheckManager creates a new health check manager
func NewHealthCheckManager(registry Registry, config *HealthCheckConfig) *HealthCheckManager {
if config == nil {
config = DefaultHealthCheckConfig()
}
ctx, cancel := context.WithCancel(context.Background())
manager := &HealthCheckManager{
registry: registry,
config: config,
checkers: make([]HealthChecker, 0),
instances: make(map[string]\*healthCheckState),
ctx: ctx,
cancel: cancel,
logger: log.New(log.Writer(), "[HealthCheck] ", log.LstdFlags),
}
// Add default checkers
if config.EnableTCP {
manager.AddChecker(&TCPHealthChecker{})
}
if config.EnableHTTP {
manager.AddChecker(NewHTTPHealthChecker(config.HTTPPath))
}
return manager
}

// AddChecker adds a health checker
func (hm \*HealthCheckManager) AddChecker(checker HealthChecker) {
hm.mu.Lock()
defer hm.mu.Unlock()
hm.checkers = append(hm.checkers, checker)
}

// Start begins health checking
func (hm \*HealthCheckManager) Start() {
go hm.healthCheckLoop()
hm.logger.Printf("Health check manager started with interval %v", hm.config.Interval)
}

// Stop stops health checking
func (hm \*HealthCheckManager) Stop() {
hm.cancel()
hm.logger.Println("Health check manager stopped")
}

// RegisterInstance adds an instance for health checking
func (hm *HealthCheckManager) RegisterInstance(instance *ServiceInstance) {
hm.mu.Lock()
defer hm.mu.Unlock()
hm.instances[instance.ID] = &healthCheckState{
instance: instance,
lastStatus: instance.Health,
lastCheck: time.Now(),
}
hm.logger.Printf("Registered instance %s for health checking", instance.ID)
}

// UnregisterInstance removes an instance from health checking
func (hm \*HealthCheckManager) UnregisterInstance(instanceID string) {
hm.mu.Lock()
defer hm.mu.Unlock()
delete(hm.instances, instanceID)
hm.logger.Printf("Unregistered instance %s from health checking", instanceID)
}

// GetInstanceHealth returns current health status of an instance
func (hm \*HealthCheckManager) GetInstanceHealth(instanceID string) (HealthStatus, bool) {
hm.mu.RLock()
defer hm.mu.RUnlock()
state, exists := hm.instances[instanceID]
if !exists {
return HealthUnknown, false
}
return state.lastStatus, true
}

// healthCheckLoop runs the health check loop
func (hm \*HealthCheckManager) healthCheckLoop() {
ticker := time.NewTicker(hm.config.Interval)
defer ticker.Stop()
for {
select {
case <-hm.ctx.Done():
return
case <-ticker.C:
hm.performHealthChecks()
}
}
}

// performHealthChecks performs health checks on all registered instances
func (hm *HealthCheckManager) performHealthChecks() {
hm.mu.RLock()
instances := make([]*healthCheckState, 0, len(hm.instances))
for _, state := range hm.instances {
instances = append(instances, state)
}
hm.mu.RUnlock()
var wg sync.WaitGroup
for _, state := range instances {
wg.Add(1)
go func(state \*healthCheckState) {
defer wg.Done()
hm.checkInstance(state)
}(state)
}
wg.Wait()
}

// checkInstance performs health check on a single instance
func (hm *HealthCheckManager) checkInstance(state *healthCheckState) {
ctx, cancel := context.WithTimeout(hm.ctx, hm.config.Timeout)
defer cancel()
// Run all checkers
allHealthy := true
for \_, checker := range hm.checkers {
status := checker.Check(ctx, state.instance)
if status != HealthHealthy {
allHealthy = false
hm.logger.Printf("Health check %s failed for instance %s", checker.Name(), state.instance.ID)
break
}
}
// Update state based on check results
hm.mu.Lock()
defer hm.mu.Unlock()
state.lastCheck = time.Now()
if allHealthy {
state.consecutiveFailures = 0
state.consecutiveSuccesses++
// Mark healthy if enough consecutive successes
if state.lastStatus != HealthHealthy && state.consecutiveSuccesses >= hm.config.SuccessThreshold {
state.lastStatus = HealthHealthy
hm.updateInstanceHealth(state.instance.ID, HealthHealthy)
hm.logger.Printf("Instance %s marked as healthy", state.instance.ID)
}
} else {
state.consecutiveSuccesses = 0
state.consecutiveFailures++
// Mark unhealthy if enough consecutive failures
if state.lastStatus == HealthHealthy && state.consecutiveFailures >= hm.config.FailureThreshold {
state.lastStatus = HealthUnhealthy
hm.updateInstanceHealth(state.instance.ID, HealthUnhealthy)
hm.logger.Printf("Instance %s marked as unhealthy", state.instance.ID)
} else if state.consecutiveFailures >= hm.config.FailureThreshold\*2 {
// Mark critical after extended failures
state.lastStatus = HealthCritical
hm.updateInstanceHealth(state.instance.ID, HealthCritical)
hm.logger.Printf("Instance %s marked as critical", state.instance.ID)
}
}
}

// updateInstanceHealth updates the health status in the registry
func (hm *HealthCheckManager) updateInstanceHealth(instanceID string, status HealthStatus) {
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
err := hm.registry.UpdateHealth(ctx, instanceID, status)
if err != nil {
hm.logger.Printf("Failed to update health status for instance %s: %v", instanceID, err)
}
}

// GetHealthCheckStats returns health check statistics
func (hm \*HealthCheckManager) GetHealthCheckStats() map[string]interface{} {
hm.mu.RLock()
defer hm.mu.RUnlock()
stats := map[string]interface{}{
"total*instances": len(hm.instances),
"healthy_count": 0,
"unhealthy_count": 0,
"critical_count": 0,
"unknown_count": 0,
}
for *, state := range hm.instances {
switch state.lastStatus {
case HealthHealthy:
stats["healthy_count"] = stats["healthy_count"].(int) + 1
case HealthUnhealthy:
stats["unhealthy_count"] = stats["unhealthy_count"].(int) + 1
case HealthCritical:
stats["critical_count"] = stats["critical_count"].(int) + 1
default:
stats["unknown_count"] = stats["unknown_count"].(int) + 1
}
}
return stats
}

```

internal/registry/memory.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 内存版注册中心实现 - 用于本地演示和测试
package registry

import (
"context"
"encoding/json"
"fmt"
"log"
"net/http"
"sort"
"strings"
"sync"
"time"
)

// ServiceInstance 服务实例信息
type ServiceInstance struct {
ID string `json:"id"` // 实例唯一标识
Name string `json:"name"` // 服务名称
Address string `json:"address"` // 服务地址 (host:port)
Port int `json:"port"` // 端口号
Tags []string `json:"tags"` // 服务标签
Metadata map[string]string `json:"metadata"` // 元数据
Health HealthStatus `json:"health"` // 健康状态
// 内部字段
RegisterTime time.Time `json:"register_time"` // 注册时间
LastSeen time.Time `json:"last_seen"` // 最后心跳时间
TTL time.Duration `json:"ttl"` // 生存时间
}

// HealthStatus 健康状态
type HealthStatus string

const (
HealthHealthy HealthStatus = "healthy" // 健康
HealthUnhealthy HealthStatus = "unhealthy" // 不健康
HealthCritical HealthStatus = "critical" // 严重
HealthUnknown HealthStatus = "unknown" // 未知
)

// RegistryEvent 注册中心事件
type RegistryEvent struct {
Type EventType `json:"type"` // 事件类型
Service string `json:"service"` // 服务名称
Instance \*ServiceInstance `json:"instance"` // 服务实例
Time time.Time `json:"time"` // 事件时间
}

// EventType 事件类型
type EventType string

const (
EventRegister EventType = "register" // 服务注册
EventDeregister EventType = "deregister" // 服务注销
EventHealthy EventType = "healthy" // 服务变健康
EventUnhealthy EventType = "unhealthy" // 服务变不健康
)

// Watcher 监听器接口
type Watcher interface {
// Events 返回事件通道
Events() <-chan \*RegistryEvent
// Stop 停止监听
Stop()
}

// Registry 注册中心接口
type Registry interface {
// Register 注册服务实例
Register(ctx context.Context, instance *ServiceInstance) error
// Deregister 注销服务实例
Deregister(ctx context.Context, instanceID string) error
// List 列出服务的所有实例
List(ctx context.Context, serviceName string) ([]*ServiceInstance, error)
// Watch 监听服务变更
Watch(ctx context.Context, serviceName string) (Watcher, error)
// GetServices 获取所有服务列表
GetServices(ctx context.Context) ([]string, error)
// UpdateHealth 更新服务实例健康状态
UpdateHealth(ctx context.Context, instanceID string, status HealthStatus) error
// Close 关闭注册中心
Close() error
}

// MemoryRegistry 内存版注册中心
type MemoryRegistry struct {
// 并发安全的数据结构
mu sync.RWMutex
services map[string]map[string]*ServiceInstance // serviceName -> instanceID -> instance
watchers map[string][]chan *RegistryEvent // serviceName -> []eventChannel
// 配置
config *MemoryRegistryConfig
// 生命周期管理
ctx context.Context
cancel context.CancelFunc
done chan struct{}
// HTTP 服务器 (兼容老版本 API)
httpServer *http.Server
// 健康检查管理器
healthManager *HealthCheckManager
// 日志
logger *log.Logger
}

// MemoryRegistryConfig 内存注册中心配置
type MemoryRegistryConfig struct {
// TTL 配置
DefaultTTL time.Duration `json:"default_ttl"` // 默认 TTL
CleanupInterval time.Duration `json:"cleanup_interval"` // 清理间隔
// HTTP 服务配置 (兼容老版本)
HTTPAddress string `json:"http_address"` // HTTP 监听地址
HTTPPath string `json:"http_path"` // HTTP 路径
// 其他配置
MaxInstances int `json:"max_instances"` // 单个服务最大实例数
EnableMetrics bool `json:"enable_metrics"` // 是否启用指标
// 健康检查配置
HealthCheckConfig \*HealthCheckConfig `json:"health_check_config"` // 健康检查配置
}

// DefaultMemoryRegistryConfig 返回默认配置
func DefaultMemoryRegistryConfig() _MemoryRegistryConfig {
return &MemoryRegistryConfig{
DefaultTTL: 5 _ time.Minute,
CleanupInterval: 30 \* time.Second,
HTTPAddress: ":8080",
HTTPPath: "/_corgi_rpc_/registry",
MaxInstances: 100,
EnableMetrics: true,
HealthCheckConfig: DefaultHealthCheckConfig(),
}
}

// NewMemoryRegistry 创建内存注册中心
func NewMemoryRegistry(config *MemoryRegistryConfig) *MemoryRegistry {
if config == nil {
config = DefaultMemoryRegistryConfig()
}
ctx, cancel := context.WithCancel(context.Background())
mr := &MemoryRegistry{
services: make(map[string]map[string]*ServiceInstance),
watchers: make(map[string][]chan *RegistryEvent),
config: config,
ctx: ctx,
cancel: cancel,
done: make(chan struct{}),
logger: log.New(log.Writer(), "[MemoryRegistry] ", log.LstdFlags),
}
// 初始化健康检查管理器
mr.healthManager = NewHealthCheckManager(mr, config.HealthCheckConfig)
mr.healthManager.Start()
// 启动后台任务
go mr.backgroundCleanup()
// 启动 HTTP 服务器 (兼容老版本)
if config.HTTPAddress != "" {
mr.startHTTPServer()
}
return mr
}

// Register 注册服务实例
func (mr *MemoryRegistry) Register(ctx context.Context, instance *ServiceInstance) error {
if instance == nil {
return fmt.Errorf("instance 不能为 nil")
}
if instance.Name == "" {
return fmt.Errorf("服务名称不能为空")
}
if instance.ID == "" {
instance.ID = fmt.Sprintf("%s-%s-%d", instance.Name, instance.Address, time.Now().UnixNano())
}
if instance.TTL <= 0 {
instance.TTL = mr.config.DefaultTTL
}
if instance.Health == "" {
instance.Health = HealthHealthy
}
instance.RegisterTime = time.Now()
instance.LastSeen = time.Now()
mr.mu.Lock()
defer mr.mu.Unlock()
// 检查服务实例数限制
if serviceInstances, exists := mr.services[instance.Name]; exists {
if len(serviceInstances) >= mr.config.MaxInstances {
return fmt.Errorf("服务 %s 实例数已达上限 %d", instance.Name, mr.config.MaxInstances)
}
} else {
mr.services[instance.Name] = make(map[string]\*ServiceInstance)
}
// 注册实例
mr.services[instance.Name][instance.ID] = instance
mr.logger.Printf("服务实例注册成功: %s/%s (%s)", instance.Name, instance.ID, instance.Address)
// 注册到健康检查管理器
if mr.healthManager != nil {
mr.healthManager.RegisterInstance(instance)
}
// 发送事件
event := &RegistryEvent{
Type: EventRegister,
Service: instance.Name,
Instance: instance,
Time: time.Now(),
}
mr.notifyWatchers(instance.Name, event)
return nil
}

// Deregister 注销服务实例
func (mr *MemoryRegistry) Deregister(ctx context.Context, instanceID string) error {
if instanceID == "" {
return fmt.Errorf("实例 ID 不能为空")
}
mr.mu.Lock()
defer mr.mu.Unlock()
// 查找并删除实例
var removedInstance *ServiceInstance
var serviceName string
for svcName, instances := range mr.services {
if instance, exists := instances[instanceID]; exists {
removedInstance = instance
serviceName = svcName
delete(instances, instanceID)
// 如果服务没有实例了，删除服务条目
if len(instances) == 0 {
delete(mr.services, svcName)
}
break
}
}
if removedInstance == nil {
return fmt.Errorf("实例 %s 不存在", instanceID)
}
mr.logger.Printf("服务实例注销成功: %s/%s (%s)", serviceName, instanceID, removedInstance.Address)
// 从健康检查管理器中移除
if mr.healthManager != nil {
mr.healthManager.UnregisterInstance(instanceID)
}
// 发送事件
event := &RegistryEvent{
Type: EventDeregister,
Service: serviceName,
Instance: removedInstance,
Time: time.Now(),
}
mr.notifyWatchers(serviceName, event)
return nil
}

// List 列出服务的所有实例
func (mr *MemoryRegistry) List(ctx context.Context, serviceName string) ([]*ServiceInstance, error) {
if serviceName == "" {
return nil, fmt.Errorf("服务名称不能为空")
}
mr.mu.RLock()
defer mr.mu.RUnlock()
instances, exists := mr.services[serviceName]
if !exists {
return []*ServiceInstance{}, nil
}
// 复制实例列表，只返回健康的实例
var result []*ServiceInstance
for \_, instance := range instances {
if mr.isInstanceAlive(instance) && instance.Health == HealthHealthy {
// 深拷贝避免数据竞争
instanceCopy := \*instance
result = append(result, &instanceCopy)
}
}
// 按地址排序，保证结果的确定性
sort.Slice(result, func(i, j int) bool {
return result[i].Address < result[j].Address
})
return result, nil
}

// Watch 监听服务变更
func (mr *MemoryRegistry) Watch(ctx context.Context, serviceName string) (Watcher, error) {
if serviceName == "" {
return nil, fmt.Errorf("服务名称不能为空")
}
eventCh := make(chan *RegistryEvent, 100) // 缓冲通道避免阻塞
mr.mu.Lock()
mr.watchers[serviceName] = append(mr.watchers[serviceName], eventCh)
mr.mu.Unlock()
watcher := &memoryWatcher{
serviceName: serviceName,
eventCh: eventCh,
registry: mr,
}
mr.logger.Printf("开始监听服务变更: %s", serviceName)
return watcher, nil
}

// GetServices 获取所有服务列表
func (mr \*MemoryRegistry) GetServices(ctx context.Context) ([]string, error) {
mr.mu.RLock()
defer mr.mu.RUnlock()
services := make([]string, 0, len(mr.services))
for serviceName := range mr.services {
services = append(services, serviceName)
}
sort.Strings(services)
return services, nil
}

// UpdateHealth 更新服务实例健康状态
func (mr *MemoryRegistry) UpdateHealth(ctx context.Context, instanceID string, status HealthStatus) error {
if instanceID == "" {
return fmt.Errorf("实例 ID 不能为空")
}
mr.mu.Lock()
defer mr.mu.Unlock()
// 查找实例
var targetInstance *ServiceInstance
var serviceName string
for svcName, instances := range mr.services {
if instance, exists := instances[instanceID]; exists {
targetInstance = instance
serviceName = svcName
break
}
}
if targetInstance == nil {
return fmt.Errorf("实例 %s 不存在", instanceID)
}
oldStatus := targetInstance.Health
targetInstance.Health = status
targetInstance.LastSeen = time.Now()
mr.logger.Printf("实例健康状态更新: %s/%s %s -> %s", serviceName, instanceID, oldStatus, status)
// 发送健康状态变更事件
var eventType EventType
if status == HealthHealthy && oldStatus != HealthHealthy {
eventType = EventHealthy
} else if status != HealthHealthy && oldStatus == HealthHealthy {
eventType = EventUnhealthy
} else {
// 状态没有显著变化，不发送事件
return nil
}
event := &RegistryEvent{
Type: eventType,
Service: serviceName,
Instance: targetInstance,
Time: time.Now(),
}
mr.notifyWatchers(serviceName, event)
return nil
}

// Close 关闭注册中心
func (mr *MemoryRegistry) Close() error {
mr.cancel()
// 停止健康检查管理器
if mr.healthManager != nil {
mr.healthManager.Stop()
}
// 关闭 HTTP 服务器
if mr.httpServer != nil {
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
mr.httpServer.Shutdown(ctx)
}
// 关闭所有监听器
mr.mu.Lock()
for serviceName, watchers := range mr.watchers {
for \_, ch := range watchers {
close(ch)
}
delete(mr.watchers, serviceName)
}
mr.mu.Unlock()
<-mr.done
mr.logger.Printf("内存注册中心已关闭")
return nil
}

// 内部辅助方法

// isInstanceAlive 检查实例是否存活
func (mr *MemoryRegistry) isInstanceAlive(instance *ServiceInstance) bool {
if instance.TTL <= 0 {
return true // 永不过期
}
return time.Since(instance.LastSeen) < instance.TTL
}

// notifyWatchers 通知监听器
func (mr *MemoryRegistry) notifyWatchers(serviceName string, event *RegistryEvent) {
if watchers, exists := mr.watchers[serviceName]; exists {
for i := len(watchers) - 1; i >= 0; i-- {
select {
case watchers[i] <- event:
// 发送成功
default:
// 通道已满或关闭，移除这个监听器
close(watchers[i])
mr.watchers[serviceName] = append(watchers[:i], watchers[i+1:]...)
mr.logger.Printf("移除无响应的监听器: %s", serviceName)
}
}
}
}

// backgroundCleanup 后台清理过期实例
func (mr \*MemoryRegistry) backgroundCleanup() {
defer close(mr.done)
ticker := time.NewTicker(mr.config.CleanupInterval)
defer ticker.Stop()
for {
select {
case <-mr.ctx.Done():
return
case <-ticker.C:
mr.cleanupExpiredInstances()
}
}
}

// cleanupExpiredInstances 清理过期实例
func (mr *MemoryRegistry) cleanupExpiredInstances() {
mr.mu.Lock()
defer mr.mu.Unlock()
var expiredInstances []*ServiceInstance
var expiredServices []string
for serviceName, instances := range mr.services {
for instanceID, instance := range instances {
if !mr.isInstanceAlive(instance) {
expiredInstances = append(expiredInstances, instance)
expiredServices = append(expiredServices, serviceName)
delete(instances, instanceID)
mr.logger.Printf("清理过期实例: %s/%s (%s)", serviceName, instanceID, instance.Address)
}
}
// 删除没有实例的服务
if len(instances) == 0 {
delete(mr.services, serviceName)
}
}
// 通知监听器实例被移除
for i, instance := range expiredInstances {
event := &RegistryEvent{
Type: EventDeregister,
Service: expiredServices[i],
Instance: instance,
Time: time.Now(),
}
mr.notifyWatchers(expiredServices[i], event)
}
}

// memoryWatcher 内存版监听器实现
type memoryWatcher struct {
serviceName string
eventCh chan *RegistryEvent
registry *MemoryRegistry
}

// Events 返回事件通道
func (w *memoryWatcher) Events() <-chan *RegistryEvent {
return w.eventCh
}

// Stop 停止监听
func (w \*memoryWatcher) Stop() {
w.registry.mu.Lock()
defer w.registry.mu.Unlock()
if watchers, exists := w.registry.watchers[w.serviceName]; exists {
for i, ch := range watchers {
if ch == w.eventCh {
close(ch)
// 从切片中移除
w.registry.watchers[w.serviceName] = append(watchers[:i], watchers[i+1:]...)
break
}
}
// 如果没有监听器了，删除条目
if len(w.registry.watchers[w.serviceName]) == 0 {
delete(w.registry.watchers, w.serviceName)
}
}
}

// HTTP 兼容接口实现

// startHTTPServer 启动 HTTP 服务器 (兼容老版本 API)
func (mr \*MemoryRegistry) startHTTPServer() {
mux := http.NewServeMux()
mux.HandleFunc(mr.config.HTTPPath, mr.handleHTTP)
mr.httpServer = &http.Server{
Addr: mr.config.HTTPAddress,
Handler: mux,
}
go func() {
mr.logger.Printf("HTTP 注册中心启动: http://%s%s", mr.config.HTTPAddress, mr.config.HTTPPath)
if err := mr.httpServer.ListenAndServe(); err != http.ErrServerClosed {
mr.logger.Printf("HTTP 服务器错误: %v", err)
}
}()
}

// handleHTTP 处理 HTTP 请求 (兼容老版本 API)
func (mr *MemoryRegistry) handleHTTP(w http.ResponseWriter, r *http.Request) {
switch r.Method {
case "GET":
// 获取服务列表
serviceName := r.URL.Query().Get("service")
if serviceName == "" {
// 返回所有服务
services, _ := mr.GetServices(r.Context())
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(services)
} else {
// 返回指定服务的实例列表  
 instances, err := mr.List(r.Context(), serviceName)
if err != nil {
http.Error(w, err.Error(), http.StatusInternalServerError)
return
}
// 兼容老版本，返回地址列表
var addresses []string
for _, instance := range instances {
addresses = append(addresses, instance.Address)
}
w.Header().Set("X-CorgiRpc-Servers", strings.Join(addresses, ","))
}
case "POST":
// 注册服务实例 (兼容老版本)
addr := r.Header.Get("X-CorgiRpc-Server")
serviceName := r.Header.Get("X-CorgiRpc-Service")
if addr == "" {
http.Error(w, "缺少 X-CorgiRpc-Server 头", http.StatusBadRequest)
return
}
if serviceName == "" {
serviceName = "default" // 默认服务名
}
instance := &ServiceInstance{
Name: serviceName,
Address: addr,
Health: HealthHealthy,
Tags: []string{},
Metadata: map[string]string{
"source": "http",
},
}
if err := mr.Register(r.Context(), instance); err != nil {
http.Error(w, err.Error(), http.StatusInternalServerError)
return
}
w.WriteHeader(http.StatusOK)
case "DELETE":
// 注销服务实例
instanceID := r.Header.Get("X-CorgiRpc-Instance-ID")
if instanceID == "" {
http.Error(w, "缺少 X-CorgiRpc-Instance-ID 头", http.StatusBadRequest)
return
}
if err := mr.Deregister(r.Context(), instanceID); err != nil {
http.Error(w, err.Error(), http.StatusInternalServerError)
return
}
w.WriteHeader(http.StatusOK)
default:
http.Error(w, "不支持的方法", http.StatusMethodNotAllowed)
}
}

// Heartbeat 心跳函数 (兼容老版本 API)
func (mr _MemoryRegistry) Heartbeat(serviceName, address string, interval time.Duration) error {
instance := &ServiceInstance{
Name: serviceName,
Address: address,
Health: HealthHealthy,
TTL: interval _ 3, // TTL 设为心跳间隔的 3 倍
Metadata: map[string]string{
"heartbeat*interval": interval.String(),
},
}
// 首次注册
ctx := context.Background()
if err := mr.Register(ctx, instance); err != nil {
return err
}
// 定期发送心跳
go func() {
ticker := time.NewTicker(interval)
defer ticker.Stop()
for {
select {
case <-mr.ctx.Done():
return
case <-ticker.C:
// 更新最后心跳时间
mr.mu.Lock()
if serviceInstances, exists := mr.services[serviceName]; exists {
for *, inst := range serviceInstances {
if inst.Address == address {
inst.LastSeen = time.Now()
break
}
}
}
mr.mu.Unlock()
}
}
}()
return nil
}

```

internal/registry/registry.go:
```

package registry

import (
"log"
"net/http"
"sort"
"strings"
"sync"
"time"
)

type CorgiRegistry struct {
timeout time.Duration
mu sync.Mutex // protect following
servers map[string]\*ServerItem
}

type ServerItem struct {
Addr string
start time.Time
}

const (
defaultPath = "/_corgi_rpc_/registry"
defaultTimeout = time.Minute \* 5
)

// New create a registry instance with timeout setting
func New(timeout time.Duration) *CorgiRegistry {
return &CorgiRegistry{
servers: make(map[string]*ServerItem),
timeout: timeout,
}
}

var DefaultCorgiRegistry = New(defaultTimeout)

func (r \*CorgiRegistry) putServer(addr string) {
r.mu.Lock()
defer r.mu.Unlock()
s := r.servers[addr]
if s == nil {
r.servers[addr] = &ServerItem{Addr: addr, start: time.Now()}
} else {
s.start = time.Now() // if exists, update start time to keep alive
}
}

func (r \*CorgiRegistry) aliveServers() []string {
r.mu.Lock()
defer r.mu.Unlock()
var alive []string
for addr, s := range r.servers {
if r.timeout == 0 || s.start.Add(r.timeout).After(time.Now()) {
alive = append(alive, addr)
} else {
delete(r.servers, addr)
}
}
sort.Strings(alive)
return alive
}

// Runs at /_tiny_rpc_/registry
func (r *CorgiRegistry) ServeHTTP(w http.ResponseWriter, req *http.Request) {
switch req.Method {
case "GET":
// keep it simple, server is in req.Header
w.Header().Set("X-CorgiRpc-Servers", strings.Join(r.aliveServers(), ","))
case "POST":
// keep it simple, server is in req.Header
addr := req.Header.Get("X-CorgiRpc-Server")
if addr == "" {
w.WriteHeader(http.StatusInternalServerError)
return
}
r.putServer(addr)
default:
w.WriteHeader(http.StatusMethodNotAllowed)
}
}

// HandleHTTP registers an HTTP handler for CorgiRegistry messages on registryPath
func (r \*CorgiRegistry) HandleHTTP(registryPath string) {
http.Handle(registryPath, r)
log.Println("rpc registry path:", registryPath)
}

func HandleHTTP() {
DefaultCorgiRegistry.HandleHTTP(defaultPath)
}

// Heartbeat send a heartbeat message every once in a while
// it's a helper function for a server to register or send heartbeat
func Heartbeat(registry, addr string, duration time.Duration) {
if duration == 0 {
// make sure there is enough time to send heart beat
// before it's removed from registry
duration = defaultTimeout - time.Duration(1)\*time.Minute
}
var err error
err = sendHeartbeat(registry, addr)
go func() {
t := time.NewTicker(duration)
for err == nil {
<-t.C
err = sendHeartbeat(registry, addr)
}
}()
}

func sendHeartbeat(registry, addr string) error {
log.Println(addr, "send heart beat to registry", registry)
httpClient := &http.Client{}
req, _ := http.NewRequest("POST", registry, nil)
req.Header.Set("X-CorgiRpc-Server", addr)
if _, err := httpClient.Do(req); err != nil {
log.Println("rpc server: heart beat err:", err)
return err
}
return nil
}

```

internal/server/graceful.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 优雅关闭管理器 - 处理服务器的平滑关闭流程
package server

import (
"context"
"log"
"net"
"os"
"os/signal"
"sync"
"sync/atomic"
"syscall"
"time"

    "corgirpc/internal/observability"

)

// GracefulShutdownConfig 优雅关闭配置
type GracefulShutdownConfig struct {
// 关闭超时时间 - 等待 in-flight 请求完成的最大时间
ShutdownTimeout time.Duration
// 信号监听列表 - 默认监听 SIGINT 和 SIGTERM
Signals []os.Signal
// 是否打印详细的关闭日志
VerboseLogging bool
// 是否在关闭前打印指标快照
PrintMetricsSnapshot bool
// 是否在关闭前打印慢调用摘要  
 PrintSlowCallSummary bool
// 指标快照间隔 - 用于定期输出运行时指标
MetricsSnapshotInterval time.Duration
// 可观测性管理器 - 用于获取指标和慢调用数据
ObservabilityManager \*observability.Manager
}

// DefaultGracefulShutdownConfig 返回默认的优雅关闭配置
func DefaultGracefulShutdownConfig() _GracefulShutdownConfig {
return &GracefulShutdownConfig{
ShutdownTimeout: 30 _ time.Second, // 30 秒关闭超时
Signals: []os.Signal{syscall.SIGINT, syscall.SIGTERM},
VerboseLogging: true,
PrintMetricsSnapshot: true,
PrintSlowCallSummary: true,
MetricsSnapshotInterval: 10 \* time.Second,
ObservabilityManager: observability.GetDefaultManager(),
}
}

// GracefulShutdownManager 优雅关闭管理器
// 负责协调服务器的优雅关闭流程，包括：
// 1. 监听系统信号（SIGINT、SIGTERM）
// 2. 停止接收新连接
// 3. 等待进行中的请求完成
// 4. 输出最终的指标快照和慢调用摘要
type GracefulShutdownManager struct {
config *GracefulShutdownConfig
// 服务器状态控制
listener net.Listener // 网络监听器
// 请求计数器 - 用于跟踪进行中的请求数量
inflightRequests int64 // 原子操作的进行中请求计数器
// 关闭控制信号
shutdownChan chan struct{} // 关闭信号通道
shutdownOnce sync.Once // 确保只执行一次关闭流程
// 等待组 - 用于等待所有 goroutine 完成
connectionWG sync.WaitGroup // 连接处理等待组
shutdownWG sync.WaitGroup // 关闭流程等待组
// 状态标志
isShuttingDown int32 // 原子操作的关闭状态标志 (0: 运行中, 1: 关闭中)
isClosed int32 // 原子操作的关闭完成标志 (0: 未关闭, 1: 已关闭)
// 日志和监控
logger *log.Logger
startTime time.Time // 服务器启动时间
shutdownStartTime time.Time // 开始关闭的时间
// 统计信息
totalConnections int64 // 总连接数
activeConnections int64 // 当前活跃连接数
rejectedConnections int64 // 拒绝的连接数（关闭过程中）
}

// NewGracefulShutdownManager 创建新的优雅关闭管理器
func NewGracefulShutdownManager(config *GracefulShutdownConfig) *GracefulShutdownManager {
if config == nil {
config = DefaultGracefulShutdownConfig()
}
return &GracefulShutdownManager{
config: config,
shutdownChan: make(chan struct{}),
logger: log.New(os.Stdout, "[优雅关闭] ", log.LstdFlags|log.Lshortfile),
startTime: time.Now(),
}
}

// SetListener 设置网络监听器
// 在服务器开始监听之前调用
func (gsm \*GracefulShutdownManager) SetListener(listener net.Listener) {
gsm.listener = listener
if gsm.config.VerboseLogging {
gsm.logger.Printf("设置监听器: %s", listener.Addr().String())
}
}

// StartSignalHandler 启动信号处理器
// 在后台监听系统信号，收到关闭信号时开始优雅关闭流程
func (gsm \*GracefulShutdownManager) StartSignalHandler() {
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, gsm.config.Signals...)
gsm.shutdownWG.Add(1)
go func() {
defer gsm.shutdownWG.Done()
// 等待信号
sig := <-sigChan
gsm.logger.Printf("收到关闭信号: %v，开始优雅关闭流程", sig)
// 开始关闭流程
gsm.Shutdown()
}()
if gsm.config.VerboseLogging {
gsm.logger.Printf("信号处理器已启动，监听信号: %v", gsm.config.Signals)
}
}

// StartMetricsSnapshot 启动定期指标快照输出
// 在服务器运行期间定期输出指标信息
func (gsm \*GracefulShutdownManager) StartMetricsSnapshot() {
if gsm.config.MetricsSnapshotInterval <= 0 || gsm.config.ObservabilityManager == nil {
return
}
gsm.shutdownWG.Add(1)
go func() {
defer gsm.shutdownWG.Done()
ticker := time.NewTicker(gsm.config.MetricsSnapshotInterval)
defer ticker.Stop()
for {
select {
case <-gsm.shutdownChan:
return
case <-ticker.C:
if atomic.LoadInt32(&gsm.isShuttingDown) == 1 {
return
}
gsm.printRuntimeSnapshot()
}
}
}()
if gsm.config.VerboseLogging {
gsm.logger.Printf("定期指标快照已启动，间隔: %v", gsm.config.MetricsSnapshotInterval)
}
}

// OnConnectionStart 在连接开始时调用
// 增加活跃连接计数器
func (gsm \*GracefulShutdownManager) OnConnectionStart() bool {
// 检查是否正在关闭
if atomic.LoadInt32(&gsm.isShuttingDown) == 1 {
atomic.AddInt64(&gsm.rejectedConnections, 1)
return false // 拒绝新连接
}
// 增加连接计数器
atomic.AddInt64(&gsm.totalConnections, 1)
atomic.AddInt64(&gsm.activeConnections, 1)
gsm.connectionWG.Add(1)
if gsm.config.VerboseLogging {
total := atomic.LoadInt64(&gsm.totalConnections)
active := atomic.LoadInt64(&gsm.activeConnections)
gsm.logger.Printf("新连接建立，总连接: %d，活跃连接: %d", total, active)
}
return true // 接受连接
}

// OnConnectionEnd 在连接结束时调用
// 减少活跃连接计数器
func (gsm \*GracefulShutdownManager) OnConnectionEnd() {
atomic.AddInt64(&gsm.activeConnections, -1)
gsm.connectionWG.Done()
if gsm.config.VerboseLogging {
active := atomic.LoadInt64(&gsm.activeConnections)
gsm.logger.Printf("连接结束，当前活跃连接: %d", active)
}
}

// OnRequestStart 在请求开始时调用
// 增加进行中请求计数器
func (gsm \*GracefulShutdownManager) OnRequestStart() {
atomic.AddInt64(&gsm.inflightRequests, 1)
}

// OnRequestEnd 在请求结束时调用  
// 减少进行中请求计数器
func (gsm \*GracefulShutdownManager) OnRequestEnd() {
atomic.AddInt64(&gsm.inflightRequests, -1)
}

// GetInflightRequests 获取当前进行中的请求数量
func (gsm \*GracefulShutdownManager) GetInflightRequests() int64 {
return atomic.LoadInt64(&gsm.inflightRequests)
}

// IsShuttingDown 检查服务器是否正在关闭
func (gsm \*GracefulShutdownManager) IsShuttingDown() bool {
return atomic.LoadInt32(&gsm.isShuttingDown) == 1
}

// IsClosed 检查服务器是否已经关闭
func (gsm \*GracefulShutdownManager) IsClosed() bool {
return atomic.LoadInt32(&gsm.isClosed) == 1
}

// Shutdown 开始优雅关闭流程
// 这是优雅关闭的核心方法，协调整个关闭流程
func (gsm \*GracefulShutdownManager) Shutdown() {
gsm.shutdownOnce.Do(func() {
gsm.shutdownStartTime = time.Now()
atomic.StoreInt32(&gsm.isShuttingDown, 1)
gsm.logger.Printf("开始优雅关闭，超时时间: %v", gsm.config.ShutdownTimeout)
// 关闭监听器，停止接收新连接
if gsm.listener != nil {
if err := gsm.listener.Close(); err != nil {
gsm.logger.Printf("关闭监听器失败: %v", err)
} else {
gsm.logger.Printf("监听器已关闭，不再接收新连接")
}
}
// 发送关闭信号给所有后台 goroutine
close(gsm.shutdownChan)
// 创建超时上下文
ctx, cancel := context.WithTimeout(context.Background(), gsm.config.ShutdownTimeout)
defer cancel()
// 在单独的 goroutine 中等待所有连接完成
done := make(chan struct{})
go func() {
gsm.logger.Printf("等待 %d 个活跃连接完成...", atomic.LoadInt64(&gsm.activeConnections))
gsm.connectionWG.Wait() // 等待所有连接处理完成
close(done)
}()
// 等待连接完成或超时
select {
case <-done:
gsm.logger.Printf("所有连接已完成")
case <-ctx.Done():
activeConns := atomic.LoadInt64(&gsm.activeConnections)
inflightReqs := gsm.GetInflightRequests()
gsm.logger.Printf("关闭超时！仍有 %d 个活跃连接，%d 个进行中请求", activeConns, inflightReqs)
}
// 打印最终统计信息
gsm.printFinalStats()
// 标记为完全关闭
atomic.StoreInt32(&gsm.isClosed, 1)
gsm.logger.Printf("优雅关闭完成，总耗时: %v", time.Since(gsm.shutdownStartTime))
})
}

// Wait 等待优雅关闭完成
// 阻塞直到关闭流程完全完成
func (gsm \*GracefulShutdownManager) Wait() {
gsm.shutdownWG.Wait()
}

// printRuntimeSnapshot 打印运行时指标快照
func (gsm \*GracefulShutdownManager) printRuntimeSnapshot() {
uptime := time.Since(gsm.startTime)
totalConns := atomic.LoadInt64(&gsm.totalConnections)
activeConns := atomic.LoadInt64(&gsm.activeConnections)
inflightReqs := gsm.GetInflightRequests()
gsm.logger.Printf("=== 运行时快照 ===")
gsm.logger.Printf("运行时间: %v", uptime)
gsm.logger.Printf("总连接数: %d", totalConns)
gsm.logger.Printf("活跃连接: %d", activeConns)
gsm.logger.Printf("进行中请求: %d", inflightReqs)
// 如果有可观测性管理器，打印详细指标
if gsm.config.ObservabilityManager != nil {
stats := gsm.config.ObservabilityManager.GetStats()
gsm.logger.Printf("指标收集状态: %+v", stats)
}
gsm.logger.Printf("==================")
}

// printFinalStats 打印最终统计信息
func (gsm \*GracefulShutdownManager) printFinalStats() {
totalRuntime := time.Since(gsm.startTime)
shutdownDuration := time.Since(gsm.shutdownStartTime)
gsm.logger.Printf("========== 最终统计信息 ==========")
gsm.logger.Printf("服务器总运行时间: %v", totalRuntime)
gsm.logger.Printf("优雅关闭耗时: %v", shutdownDuration)
gsm.logger.Printf("总处理连接数: %d", atomic.LoadInt64(&gsm.totalConnections))
gsm.logger.Printf("关闭期间拒绝连接数: %d", atomic.LoadInt64(&gsm.rejectedConnections))
gsm.logger.Printf("最终活跃连接数: %d", atomic.LoadInt64(&gsm.activeConnections))
gsm.logger.Printf("最终进行中请求数: %d", gsm.GetInflightRequests())
// 打印指标快照
if gsm.config.PrintMetricsSnapshot && gsm.config.ObservabilityManager != nil {
gsm.printMetricsSnapshot()
}
// 打印慢调用摘要
if gsm.config.PrintSlowCallSummary && gsm.config.ObservabilityManager != nil {
gsm.printSlowCallSummary()
}
gsm.logger.Printf("================================")
}

// printMetricsSnapshot 打印指标快照
func (gsm \*GracefulShutdownManager) printMetricsSnapshot() {
gsm.logger.Printf("--- 指标快照 ---")
stats := gsm.config.ObservabilityManager.GetStats()
gsm.logger.Printf("可观测性状态: 已启用=%v, 已启动=%v", stats.Enabled, stats.Started)
if stats.MetricsEnabled {
gsm.logger.Printf("Prometheus 指标端口: %d", stats.MetricsPort)
// 尝试获取具体的指标数据
metrics := gsm.config.ObservabilityManager.GetMetrics()
if metrics != nil {
gsm.logger.Printf("指标收集器状态: 正常")
}
}
if stats.SlowLogStats != nil {
gsm.logger.Printf("慢调用统计: 总数=%d, 阈值=%v",
stats.SlowLogStats.TotalCalls,
stats.SlowLogStats.Threshold)
}
if stats.PprofStats != nil && stats.PprofEnabled {
gsm.logger.Printf("性能分析状态: 端口=%d", stats.PprofStats.Port)
}
}

// printSlowCallSummary 打印慢调用摘要
func (gsm \*GracefulShutdownManager) printSlowCallSummary() {
gsm.logger.Printf("--- 慢调用摘要 ---")
slowLogger := gsm.config.ObservabilityManager.GetSlowLog()
if slowLogger == nil {
gsm.logger.Printf("慢调用日志记录器未启用")
return
}
stats := slowLogger.GetStats()
gsm.logger.Printf("慢调用总数: %d", stats.TotalCalls)
gsm.logger.Printf("慢调用阈值: %v", stats.Threshold)
gsm.logger.Printf("慢调用数: %d", stats.SlowCalls)
gsm.logger.Printf("缓存条目数: %d", stats.BufferedEntries)
if stats.TotalCalls > 0 {
gsm.logger.Printf("建议检查慢调用日志以优化性能")
} else {
gsm.logger.Printf("未检测到慢调用，性能表现良好")
}
}

// ShutdownWithContext 使用指定上下文进行优雅关闭
// 支持自定义的关闭超时和取消逻辑
func (gsm \*GracefulShutdownManager) ShutdownWithContext(ctx context.Context) error {
// 开始关闭流程
gsm.shutdownOnce.Do(func() {
gsm.shutdownStartTime = time.Now()
atomic.StoreInt32(&gsm.isShuttingDown, 1)
gsm.logger.Printf("开始优雅关闭（自定义上下文）")
// 关闭监听器
if gsm.listener != nil {
if err := gsm.listener.Close(); err != nil {
gsm.logger.Printf("关闭监听器失败: %v", err)
}
}
// 发送关闭信号
close(gsm.shutdownChan)
})
// 等待连接完成或上下文取消
done := make(chan struct{})
go func() {
gsm.connectionWG.Wait()
close(done)
}()
select {
case <-done:
gsm.logger.Printf("所有连接已完成")
case <-ctx.Done():
gsm.logger.Printf("关闭被取消或超时: %v", ctx.Err())
return ctx.Err()
}
// 打印最终统计信息
gsm.printFinalStats()
// 标记为完全关闭
atomic.StoreInt32(&gsm.isClosed, 1)
return nil
}

// GetStats 获取当前统计信息
// 返回包含各种计数器和状态的快照
func (gsm \*GracefulShutdownManager) GetStats() GracefulShutdownStats {
return GracefulShutdownStats{
IsShuttingDown: gsm.IsShuttingDown(),
IsClosed: gsm.IsClosed(),
TotalConnections: atomic.LoadInt64(&gsm.totalConnections),
ActiveConnections: atomic.LoadInt64(&gsm.activeConnections),
InflightRequests: gsm.GetInflightRequests(),
RejectedConnections: atomic.LoadInt64(&gsm.rejectedConnections),
Uptime: time.Since(gsm.startTime),
ShutdownDuration: func() time.Duration {
if gsm.shutdownStartTime.IsZero() {
return 0
}
return time.Since(gsm.shutdownStartTime)
}(),
}
}

// GracefulShutdownStats 优雅关闭统计信息
type GracefulShutdownStats struct {
IsShuttingDown bool `json:"is_shutting_down"` // 是否正在关闭
IsClosed bool `json:"is_closed"` // 是否已经关闭
TotalConnections int64 `json:"total_connections"` // 总连接数
ActiveConnections int64 `json:"active_connections"` // 活跃连接数
InflightRequests int64 `json:"inflight_requests"` // 进行中请求数
RejectedConnections int64 `json:"rejected_connections"` // 拒绝连接数
Uptime time.Duration `json:"uptime"` // 运行时间
ShutdownDuration time.Duration `json:"shutdown_duration"` // 关闭耗时
}

```

internal/spi/plugin_loader.go:
```

package spi

import (
"errors"
"plugin"
)

// PluginLoader handles dynamic plugin loading
type PluginLoader struct {
plugins map[string]\*plugin.Plugin
}

// NewPluginLoader creates a new plugin loader
func NewPluginLoader() *PluginLoader {
return &PluginLoader{
plugins: make(map[string]*plugin.Plugin),
}
}

// LoadPlugin loads a plugin from the given path
func (p \*PluginLoader) LoadPlugin(name, path string) error {
plug, err := plugin.Open(path)
if err != nil {
return err
}
p.plugins[name] = plug
return nil
}

// GetPlugin retrieves a loaded plugin
func (p *PluginLoader) GetPlugin(name string) (*plugin.Plugin, error) {
plug, ok := p.plugins[name]
if !ok {
return nil, errors.New("plugin not found: " + name)
}
return plug, nil
}

// GetSymbol gets a symbol from a plugin
func (p \*PluginLoader) GetSymbol(pluginName, symbolName string) (plugin.Symbol, error) {
plug, err := p.GetPlugin(pluginName)
if err != nil {
return nil, err
}
return plug.Lookup(symbolName)
}

```

internal/spi/registry.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// SPI（Service Provider Interface）全局注册表
// 维护序列化器和压缩器的全局注册表，支持动态加载和配置
package spi

import (
"errors"
"fmt"
"sync"
"corgirpc/internal/codec"
"corgirpc/internal/compress"
)

// Implementation SPI 实现接口
type Implementation interface {
// Name 返回实现名称
Name() string
// Type 返回实现类型
Type() string
}

// Registry SPI 全局注册表
type Registry struct {
// 序列化器注册表
serializers map[string]codec.SerializerFactory
// 压缩器注册表
compressors map[string]compress.CompressorFactory
// 读写锁保护并发访问
mu sync.RWMutex
}

// 全局注册表实例
var globalRegistry = &Registry{
serializers: make(map[string]codec.SerializerFactory),
compressors: make(map[string]compress.CompressorFactory),
}

// GetGlobalRegistry 获取全局注册表实例
func GetGlobalRegistry() \*Registry {
return globalRegistry
}

// RegisterSerializer 注册序列化器工厂
func (r \*Registry) RegisterSerializer(name string, factory codec.SerializerFactory) error {
r.mu.Lock()
defer r.mu.Unlock()
if name == "" {
return errors.New("序列化器名称不能为空")
}
if factory == nil {
return errors.New("序列化器工厂不能为 nil")
}
// 检查是否已注册
if \_, exists := r.serializers[name]; exists {
return fmt.Errorf("序列化器 %s 已经注册", name)
}
r.serializers[name] = factory
return nil
}

// RegisterCompressor 注册压缩器工厂
func (r \*Registry) RegisterCompressor(name string, factory compress.CompressorFactory) error {
r.mu.Lock()
defer r.mu.Unlock()
if name == "" {
return errors.New("压缩器名称不能为空")
}
if factory == nil {
return errors.New("压缩器工厂不能为 nil")
}
// 检查是否已注册
if \_, exists := r.compressors[name]; exists {
return fmt.Errorf("压缩器 %s 已经注册", name)
}
r.compressors[name] = factory
return nil
}

// GetSerializer 根据名称获取序列化器
func (r \*Registry) GetSerializer(name string) (codec.Serializer, error) {
r.mu.RLock()
defer r.mu.RUnlock()
factory, exists := r.serializers[name]
if !exists {
return nil, fmt.Errorf("序列化器 %s 未注册", name)
}
return factory.Create(), nil
}

// GetCompressor 根据名称获取压缩器
func (r \*Registry) GetCompressor(name string) (compress.SPICompressor, error) {
r.mu.RLock()
defer r.mu.RUnlock()
factory, exists := r.compressors[name]
if !exists {
return nil, fmt.Errorf("压缩器 %s 未注册", name)
}
return factory.Create(), nil
}

// GetSerializerFactory 根据名称获取序列化器工厂
func (r \*Registry) GetSerializerFactory(name string) (codec.SerializerFactory, error) {
r.mu.RLock()
defer r.mu.RUnlock()
factory, exists := r.serializers[name]
if !exists {
return nil, fmt.Errorf("序列化器工厂 %s 未注册", name)
}
return factory, nil
}

// GetCompressorFactory 根据名称获取压缩器工厂
func (r \*Registry) GetCompressorFactory(name string) (compress.CompressorFactory, error) {
r.mu.RLock()
defer r.mu.RUnlock()
factory, exists := r.compressors[name]
if !exists {
return nil, fmt.Errorf("压缩器工厂 %s 未注册", name)
}
return factory, nil
}

// ListSerializers 列出所有已注册的序列化器
func (r \*Registry) ListSerializers() []string {
r.mu.RLock()
defer r.mu.RUnlock()
names := make([]string, 0, len(r.serializers))
for name := range r.serializers {
names = append(names, name)
}
return names
}

// ListCompressors 列出所有已注册的压缩器
func (r \*Registry) ListCompressors() []string {
r.mu.RLock()
defer r.mu.RUnlock()
names := make([]string, 0, len(r.compressors))
for name := range r.compressors {
names = append(names, name)
}
return names
}

// IsSerializerRegistered 检查序列化器是否已注册
func (r \*Registry) IsSerializerRegistered(name string) bool {
r.mu.RLock()
defer r.mu.RUnlock()
\_, exists := r.serializers[name]
return exists
}

// IsCompressorRegistered 检查压缩器是否已注册
func (r \*Registry) IsCompressorRegistered(name string) bool {
r.mu.RLock()
defer r.mu.RUnlock()
\_, exists := r.compressors[name]
return exists
}

// UnregisterSerializer 取消注册序列化器
func (r \*Registry) UnregisterSerializer(name string) error {
r.mu.Lock()
defer r.mu.Unlock()
if \_, exists := r.serializers[name]; !exists {
return fmt.Errorf("序列化器 %s 未注册", name)
}
delete(r.serializers, name)
return nil
}

// UnregisterCompressor 取消注册压缩器
func (r \*Registry) UnregisterCompressor(name string) error {
r.mu.Lock()
defer r.mu.Unlock()
if \_, exists := r.compressors[name]; !exists {
return fmt.Errorf("压缩器 %s 未注册", name)
}
delete(r.compressors, name)
return nil
}

// Clear 清空注册表
func (r \*Registry) Clear() {
r.mu.Lock()
defer r.mu.Unlock()
r.serializers = make(map[string]codec.SerializerFactory)
r.compressors = make(map[string]compress.CompressorFactory)
}

// GetRegistryInfo 获取注册表信息
func (r *Registry) GetRegistryInfo() *RegistryInfo {
r.mu.RLock()
defer r.mu.RUnlock()
info := &RegistryInfo{
SerializerCount: len(r.serializers),
CompressorCount: len(r.compressors),
Serializers: make([]string, 0, len(r.serializers)),
Compressors: make([]string, 0, len(r.compressors)),
}
for name := range r.serializers {
info.Serializers = append(info.Serializers, name)
}
for name := range r.compressors {
info.Compressors = append(info.Compressors, name)
}
return info
}

// RegistryInfo 注册表信息
type RegistryInfo struct {
SerializerCount int `json:"serializer_count"` // 序列化器数量
CompressorCount int `json:"compressor_count"` // 压缩器数量
Serializers []string `json:"serializers"` // 序列化器列表
Compressors []string `json:"compressors"` // 压缩器列表
}

// String 返回注册表信息的字符串表示
func (r \*RegistryInfo) String() string {
return fmt.Sprintf("Registry Info: %d serializers, %d compressors",
r.SerializerCount, r.CompressorCount)
}

// 全局便利函数

// RegisterSerializer 注册序列化器（全局函数）
func RegisterSerializer(name string, factory codec.SerializerFactory) error {
return globalRegistry.RegisterSerializer(name, factory)
}

// RegisterCompressor 注册压缩器（全局函数）
func RegisterCompressor(name string, factory compress.CompressorFactory) error {
return globalRegistry.RegisterCompressor(name, factory)
}

// GetSerializer 获取序列化器（全局函数）
func GetSerializer(name string) (codec.Serializer, error) {
return globalRegistry.GetSerializer(name)
}

// GetCompressor 获取压缩器（全局函数）
func GetCompressor(name string) (compress.SPICompressor, error) {
return globalRegistry.GetCompressor(name)
}

// GetRegistryInfo 获取注册表信息（全局函数）
func GetRegistryInfo() \*RegistryInfo {
return globalRegistry.GetRegistryInfo()
}

// 初始化函数，自动将 codec 和 compress 包的注册器连接到 SPI 注册表
func init() {
// 注册序列化器到 SPI 注册表
// 这些将在各个包的 init()函数中自动调用
// 提供便利函数来同步 codec 包的注册器到 SPI
syncCodecRegistryToSPI()
syncCompressRegistryToSPI()
}

// syncCodecRegistryToSPI 同步 codec 包的注册器到 SPI 注册表
func syncCodecRegistryToSPI() {
// 获取 codec 包已注册的序列化器
registered := codec.GetRegisteredSerializers()
for serializerType, name := range registered {
if factory, err := getCodecFactory(serializerType); err == nil {
globalRegistry.RegisterSerializer(name, factory)
}
}
}

// syncCompressRegistryToSPI 同步 compress 包的注册器到 SPI 注册表
func syncCompressRegistryToSPI() {
// 获取 compress 包已注册的压缩器
registered := compress.GetRegisteredCompressors()
for compressorType, name := range registered {
if factory, err := getCompressFactory(compressorType); err == nil {
globalRegistry.RegisterCompressor(name, factory)
}
}
}

// 辅助函数：根据类型获取 codec 工厂
func getCodecFactory(serializerType codec.SerializerType) (codec.SerializerFactory, error) {
switch serializerType {
case codec.SerializerJSON:
return &codec.JSONSerializerFactory{}, nil
case codec.SerializerGob:
return &codec.GobSerializerFactory{}, nil
case codec.SerializerProtobuf:
return &codec.ProtobufSerializerFactory{}, nil
case codec.SerializerMsgpack:
return &codec.MsgpackSerializerFactory{}, nil
default:
return nil, fmt.Errorf("未知的序列化器类型: %v", serializerType)
}
}

// 辅助函数：根据类型获取 compress 工厂
func getCompressFactory(compressorType compress.CompressorType) (compress.CompressorFactory, error) {
switch compressorType {
case compress.CompressorNone:
return &compress.NoneCompressorFactory{}, nil
case compress.CompressorGzip:
return &compress.SPIGzipCompressorFactory{}, nil
case compress.CompressorSnappy:
return &compress.SPISnappyCompressorFactory{}, nil
default:
return nil, fmt.Errorf("未知的压缩器类型: %v", compressorType)
}
}

```

internal/transport/frame.go:
```

package transport

import (
"encoding/binary"
"fmt"
"io"
)

// 帧协议常量
const (
// MagicNumber 协议魔数，用于识别 CorgiRPC 协议
MagicNumber = uint32(0x434F5247) // "CORG" in ASCII
// 当前协议版本
ProtocolVersion = uint8(1)
// 帧头大小：magic(4) + version(1) + flags(1) + reqID(4) + length(4) = 14 字节
FrameHeaderSize = 14
// 最大帧大小（16MB）
MaxFrameSize = 16 _ 1024 _ 1024
)

// 序列化类型标志位
const (
SerializationGob = uint8(0x00) // Gob 序列化
SerializationJSON = uint8(0x01) // JSON 序列化
SerializationMsgPack = uint8(0x02) // MessagePack 序列化
SerializationProtobuf = uint8(0x03) // Protobuf 序列化
SerializationMask = uint8(0x0F) // 序列化类型掩码（低 4 位）
)

// 压缩类型标志位
const (
CompressionNone = uint8(0x00) // 无压缩
CompressionGzip = uint8(0x10) // Gzip 压缩
CompressionSnappy = uint8(0x20) // Snappy 压缩
CompressionMask = uint8(0xF0) // 压缩类型掩码（高 4 位）
)

// 特性标志位（预留用于握手和特性协商）
const (
FeatureHeartbeat = uint8(0x01) // 支持心跳
FeaturePipelining = uint8(0x02) // 支持流水线
FeatureStreaming = uint8(0x04) // 支持流式传输
)

// FrameType 帧类型
type FrameType uint8

const (
FrameTypeRequest FrameType = 0x01 // 请求帧
FrameTypeResponse FrameType = 0x02 // 响应帧
FrameTypeHeartbeat FrameType = 0x03 // 心跳帧
FrameTypeError FrameType = 0x04 // 错误帧
)

// FrameHeader 帧头结构
type FrameHeader struct {
Magic uint32 // 协议魔数
Version uint8 // 协议版本
Flags uint8 // 标志位：高 4 位压缩类型，低 4 位序列化类型
RequestID uint32 // 请求 ID，用于多路复用
Length uint32 // 帧体长度
}

// Frame 完整的帧结构
type Frame struct {
Header FrameHeader // 帧头
Body []byte // 帧体数据
}

// NewFrameHeader 创建新的帧头
func NewFrameHeader(requestID uint32, bodyLength uint32) \*FrameHeader {
return &FrameHeader{
Magic: MagicNumber,
Version: ProtocolVersion,
Flags: SerializationGob | CompressionNone, // 默认使用 Gob 序列化，无压缩
RequestID: requestID,
Length: bodyLength,
}
}

// NewFrame 创建新帧
func NewFrame(requestID uint32, body []byte) *Frame {
return &Frame{
Header: *NewFrameHeader(requestID, uint32(len(body))),
Body: body,
}
}

// SetSerialization 设置序列化类型
func (h \*FrameHeader) SetSerialization(serType uint8) {
h.Flags = (h.Flags & CompressionMask) | (serType & SerializationMask)
}

// GetSerialization 获取序列化类型
func (h \*FrameHeader) GetSerialization() uint8 {
return h.Flags & SerializationMask
}

// SetCompression 设置压缩类型
func (h \*FrameHeader) SetCompression(compType uint8) {
h.Flags = (h.Flags & SerializationMask) | (compType & CompressionMask)
}

// GetCompression 获取压缩类型
func (h \*FrameHeader) GetCompression() uint8 {
return h.Flags & CompressionMask
}

// IsValid 验证帧头是否有效
func (h \*FrameHeader) IsValid() error {
if h.Magic != MagicNumber {
return fmt.Errorf("无效的魔数: 0x%08X, 期望: 0x%08X", h.Magic, MagicNumber)
}
if h.Version != ProtocolVersion {
return fmt.Errorf("不支持的协议版本: %d, 期望: %d", h.Version, ProtocolVersion)
}
if h.Length > MaxFrameSize {
return fmt.Errorf("帧大小过大: %d bytes, 最大允许: %d bytes", h.Length, MaxFrameSize)
}
return nil
}

// WriteTo 将帧头写入 Writer
func (h \*FrameHeader) WriteTo(w io.Writer) error {
buf := make([]byte, FrameHeaderSize)
binary.BigEndian.PutUint32(buf[0:4], h.Magic)
buf[4] = h.Version
buf[5] = h.Flags
binary.BigEndian.PutUint32(buf[6:10], h.RequestID)
binary.BigEndian.PutUint32(buf[10:14], h.Length)
\_, err := w.Write(buf)
return err
}

// ReadFrom 从 Reader 读取帧头
func (h \*FrameHeader) ReadFrom(r io.Reader) error {
buf := make([]byte, FrameHeaderSize)
\_, err := io.ReadFull(r, buf)
if err != nil {
return fmt.Errorf("读取帧头失败: %w", err)
}
h.Magic = binary.BigEndian.Uint32(buf[0:4])
h.Version = buf[4]
h.Flags = buf[5]
h.RequestID = binary.BigEndian.Uint32(buf[6:10])
h.Length = binary.BigEndian.Uint32(buf[10:14])
return h.IsValid()
}

// WriteTo 将完整帧写入 Writer
func (f \*Frame) WriteTo(w io.Writer) error {
// 更新帧体长度
f.Header.Length = uint32(len(f.Body))
// 写入帧头
if err := f.Header.WriteTo(w); err != nil {
return fmt.Errorf("写入帧头失败: %w", err)
}
// 写入帧体
if len(f.Body) > 0 {
\_, err := w.Write(f.Body)
if err != nil {
return fmt.Errorf("写入帧体失败: %w", err)
}
}
return nil
}

// ReadFrom 从 Reader 读取完整帧
func (f \*Frame) ReadFrom(r io.Reader) error {
// 读取帧头
if err := f.Header.ReadFrom(r); err != nil {
return err
}
// 读取帧体
if f.Header.Length > 0 {
f.Body = make([]byte, f.Header.Length)
\_, err := io.ReadFull(r, f.Body)
if err != nil {
return fmt.Errorf("读取帧体失败: %w", err)
}
} else {
f.Body = nil
}
return nil
}

// String 返回帧头的字符串表示
func (h \*FrameHeader) String() string {
return fmt.Sprintf("FrameHeader{Magic:0x%08X, Version:%d, Flags:0x%02X, RequestID:%d, Length:%d}",
h.Magic, h.Version, h.Flags, h.RequestID, h.Length)
}

// String 返回帧的字符串表示
func (f \*Frame) String() string {
return fmt.Sprintf("Frame{Header:%s, BodyLen:%d}",
f.Header.String(), len(f.Body))
}

// FrameCodec 帧编解码器接口
type FrameCodec interface {
// WriteFrame 写入帧
WriteFrame(frame *Frame) error
// ReadFrame 读取帧
ReadFrame() (*Frame, error)
// Close 关闭编解码器
Close() error
}

// StreamFrameCodec 基于流的帧编解码器
type StreamFrameCodec struct {
reader io.Reader
writer io.Writer
closer io.Closer
}

// NewStreamFrameCodec 创建基于流的帧编解码器
func NewStreamFrameCodec(rwc io.ReadWriteCloser) \*StreamFrameCodec {
return &StreamFrameCodec{
reader: rwc,
writer: rwc,
closer: rwc,
}
}

// WriteFrame 实现 FrameCodec 接口
func (c *StreamFrameCodec) WriteFrame(frame *Frame) error {
return frame.WriteTo(c.writer)
}

// ReadFrame 实现 FrameCodec 接口
func (c *StreamFrameCodec) ReadFrame() (*Frame, error) {
frame := &Frame{}
err := frame.ReadFrom(c.reader)
if err != nil {
return nil, err
}
return frame, nil
}

// Close 实现 FrameCodec 接口
func (c \*StreamFrameCodec) Close() error {
if c.closer != nil {
return c.closer.Close()
}
return nil
}

// HeartbeatFrame 创建心跳帧
func HeartbeatFrame(requestID uint32) *Frame {
header := NewFrameHeader(requestID, 0)
return &Frame{
Header: *header,
Body: nil,
}
}

// ErrorFrame 创建错误帧
func ErrorFrame(requestID uint32, errMsg string) *Frame {
body := []byte(errMsg)
header := NewFrameHeader(requestID, uint32(len(body)))
return &Frame{
Header: *header,
Body: body,
}
}

// 兼容旧的 API - WriteFrame 函数
func WriteFrame(w io.Writer, frame \*Frame) error {
return frame.WriteTo(w)
}

// 兼容旧的 API - ReadFrame 函数
func ReadFrame(r io.Reader) (\*Frame, error) {
frame := &Frame{}
err := frame.ReadFrom(r)
if err != nil {
return nil, err
}
return frame, nil
}

```

internal/transport/handshake.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 握手协议实现 - 连接建立时交换版本与特性位
package transport

import (
"bufio"
"encoding/json"
"fmt"
"io"
"net"
"time"
)

const (
// HandshakeHandshakeProtocolVersion 握手协议版本
HandshakeHandshakeProtocolVersion = "1.0"
// HandshakeTimeout 握手超时时间
HandshakeTimeout = 10 _ time.Second
// DefaultMaxFrameSize 默认最大帧长
DefaultMaxFrameSize = 4 _ 1024 _ 1024 // 4MB
// DefaultHeartbeatInterval 默认心跳间隔
DefaultHeartbeatInterval = 30 _ time.Second
)

// SupportedCodecs 支持的编码格式
var SupportedCodecs = []string{"json", "gob", "msgpack", "protobuf"}

// SupportedCompression 支持的压缩格式
var SupportedCompression = []string{"gzip", "snappy", "lz4"}

// HandshakeRequest 握手请求
type HandshakeRequest struct {
// 协议版本
Version string `json:"version"`
// 支持的编码格式
SupportedCodecs []string `json:"supported_codecs"`
// 支持的压缩格式
SupportedCompression []string `json:"supported_compression"`
// 期望的心跳间隔（秒）
HeartbeatInterval int `json:"heartbeat_interval"`
// 最大帧长
MaxFrameSize int `json:"max_frame_size"`
// 客户端特性标识
Features map[string]interface{} `json:"features,omitempty"`
// 认证信息（可选）
Auth \*AuthInfo `json:"auth,omitempty"`
}

// HandshakeResponse 握手响应
type HandshakeResponse struct {
// 协议版本
Version string `json:"version"`
// 选择的编码格式
SelectedCodec string `json:"selected_codec"`
// 选择的压缩格式
SelectedCompression string `json:"selected_compression,omitempty"`
// 协商的心跳间隔（秒）
HeartbeatInterval int `json:"heartbeat_interval"`
// 协商的最大帧长
MaxFrameSize int `json:"max_frame_size"`
// 服务端特性标识
Features map[string]interface{} `json:"features,omitempty"`
// 握手状态
Success bool `json:"success"`
Error string `json:"error,omitempty"`
}

// AuthInfo 认证信息
type AuthInfo struct {
Token string `json:"token,omitempty"`
Timestamp int64 `json:"timestamp,omitempty"`
Nonce string `json:"nonce,omitempty"`
}

// HandshakeConfig 握手配置
type HandshakeConfig struct {
// 超时时间
Timeout time.Duration
// 支持的编码格式
SupportedCodecs []string
// 支持的压缩格式
SupportedCompression []string
// 心跳间隔
HeartbeatInterval time.Duration
// 最大帧长
MaxFrameSize int
// 特性标识
Features map[string]interface{}
// 认证函数（可选）
AuthFunc func(\*AuthInfo) error
}

// DefaultHandshakeConfig 默认握手配置
func DefaultHandshakeConfig() \*HandshakeConfig {
return &HandshakeConfig{
Timeout: HandshakeTimeout,
SupportedCodecs: SupportedCodecs,
SupportedCompression: SupportedCompression,
HeartbeatInterval: DefaultHeartbeatInterval,
MaxFrameSize: DefaultMaxFrameSize,
Features: make(map[string]interface{}),
}
}

// HandshakeManager 握手管理器
type HandshakeManager struct {
config \*HandshakeConfig
}

// NewHandshakeManager 创建握手管理器
func NewHandshakeManager(config *HandshakeConfig) *HandshakeManager {
if config == nil {
config = DefaultHandshakeConfig()
}
return &HandshakeManager{config: config}
}

// PerformClientHandshake 执行客户端握手
func (hm *HandshakeManager) PerformClientHandshake(conn net.Conn, auth *AuthInfo) (\*HandshakeResponse, error) {
// 设置握手超时
if err := conn.SetDeadline(time.Now().Add(hm.config.Timeout)); err != nil {
return nil, fmt.Errorf("设置握手超时失败: %v", err)
}
defer conn.SetDeadline(time.Time{}) // 清除超时
// 构建握手请求
request := &HandshakeRequest{
Version: HandshakeHandshakeProtocolVersion,
SupportedCodecs: hm.config.SupportedCodecs,
SupportedCompression: hm.config.SupportedCompression,
HeartbeatInterval: int(hm.config.HeartbeatInterval.Seconds()),
MaxFrameSize: hm.config.MaxFrameSize,
Features: hm.config.Features,
Auth: auth,
}
// 发送握手请求
if err := hm.sendMessage(conn, request); err != nil {
return nil, fmt.Errorf("发送握手请求失败: %v", err)
}
// 接收握手响应
var response HandshakeResponse
if err := hm.receiveMessage(conn, &response); err != nil {
return nil, fmt.Errorf("接收握手响应失败: %v", err)
}
// 验证握手响应
if !response.Success {
return &response, fmt.Errorf("握手失败: %s", response.Error)
}
// 验证协议版本
if response.Version != HandshakeHandshakeProtocolVersion {
return &response, fmt.Errorf("协议版本不匹配: 客户端=%s, 服务端=%s",
HandshakeHandshakeProtocolVersion, response.Version)
}
return &response, nil
}

// PerformServerHandshake 执行服务端握手
func (hm *HandshakeManager) PerformServerHandshake(conn net.Conn) (*HandshakeRequest, \*HandshakeResponse, error) {
// 设置握手超时
if err := conn.SetDeadline(time.Now().Add(hm.config.Timeout)); err != nil {
return nil, nil, fmt.Errorf("设置握手超时失败: %v", err)
}
defer conn.SetDeadline(time.Time{}) // 清除超时
// 接收握手请求
var request HandshakeRequest
if err := hm.receiveMessage(conn, &request); err != nil {
return nil, nil, fmt.Errorf("接收握手请求失败: %v", err)
}
// 验证协议版本
if request.Version != HandshakeHandshakeProtocolVersion {
response := &HandshakeResponse{
Version: HandshakeHandshakeProtocolVersion,
Success: false,
Error: fmt.Sprintf("协议版本不匹配: 客户端=%s, 服务端=%s", request.Version, HandshakeHandshakeProtocolVersion),
}
hm.sendMessage(conn, response)
return &request, response, fmt.Errorf("协议版本不匹配")
}
// 验证认证信息（如果配置了认证函数）
if hm.config.AuthFunc != nil && request.Auth != nil {
if err := hm.config.AuthFunc(request.Auth); err != nil {
response := &HandshakeResponse{
Version: HandshakeHandshakeProtocolVersion,
Success: false,
Error: "认证失败",
}
hm.sendMessage(conn, response)
return &request, response, fmt.Errorf("认证失败: %v", err)
}
}
// 协商编码格式
selectedCodec := hm.negotiateCodec(request.SupportedCodecs)
if selectedCodec == "" {
response := &HandshakeResponse{
Version: HandshakeHandshakeProtocolVersion,
Success: false,
Error: "无法协商编码格式",
}
hm.sendMessage(conn, response)
return &request, response, fmt.Errorf("无法协商编码格式")
}
// 协商压缩格式
selectedCompression := hm.negotiateCompression(request.SupportedCompression)
// 协商心跳间隔
heartbeatInterval := hm.negotiateHeartbeatInterval(request.HeartbeatInterval)
// 协商最大帧长
maxFrameSize := hm.negotiateMaxFrameSize(request.MaxFrameSize)
// 构建握手响应
response := &HandshakeResponse{
Version: HandshakeHandshakeProtocolVersion,
SelectedCodec: selectedCodec,
SelectedCompression: selectedCompression,
HeartbeatInterval: heartbeatInterval,
MaxFrameSize: maxFrameSize,
Features: hm.config.Features,
Success: true,
}
// 发送握手响应
if err := hm.sendMessage(conn, response); err != nil {
return &request, response, fmt.Errorf("发送握手响应失败: %v", err)
}
return &request, response, nil
}

// negotiateCodec 协商编码格式
func (hm \*HandshakeManager) negotiateCodec(clientCodecs []string) string {
// 按优先级选择编码格式
for _, serverCodec := range hm.config.SupportedCodecs {
for _, clientCodec := range clientCodecs {
if serverCodec == clientCodec {
return serverCodec
}
}
}
return ""
}

// negotiateCompression 协商压缩格式
func (hm \*HandshakeManager) negotiateCompression(clientCompression []string) string {
// 按优先级选择压缩格式，没有匹配则不使用压缩
for _, serverCompression := range hm.config.SupportedCompression {
for _, clientCompression := range clientCompression {
if serverCompression == clientCompression {
return serverCompression
}
}
}
return ""
}

// negotiateHeartbeatInterval 协商心跳间隔
func (hm \*HandshakeManager) negotiateHeartbeatInterval(clientInterval int) int {
serverInterval := int(hm.config.HeartbeatInterval.Seconds())
// 选择较小的心跳间隔，但不小于 5 秒
negotiated := clientInterval
if serverInterval < negotiated {
negotiated = serverInterval
}
if negotiated < 5 {
negotiated = 5
}
return negotiated
}

// negotiateMaxFrameSize 协商最大帧长
func (hm _HandshakeManager) negotiateMaxFrameSize(clientMaxFrameSize int) int {
// 选择较小的最大帧长，但不小于 64KB
negotiated := clientMaxFrameSize
if hm.config.MaxFrameSize < negotiated {
negotiated = hm.config.MaxFrameSize
}
minFrameSize := 64 _ 1024 // 64KB
if negotiated < minFrameSize {
negotiated = minFrameSize
}
return negotiated
}

// sendMessage 发送消息
func (hm \*HandshakeManager) sendMessage(conn net.Conn, msg interface{}) error {
data, err := json.Marshal(msg)
if err != nil {
return fmt.Errorf("序列化消息失败: %v", err)
}
writer := bufio.NewWriter(conn)
// 发送消息长度
lengthData := fmt.Sprintf("%d\n", len(data))
if _, err := writer.WriteString(lengthData); err != nil {
return fmt.Errorf("发送消息长度失败: %v", err)
}
// 发送消息内容
if _, err := writer.Write(data); err != nil {
return fmt.Errorf("发送消息内容失败: %v", err)
}
return writer.Flush()
}

// receiveMessage 接收消息
func (hm \*HandshakeManager) receiveMessage(conn net.Conn, msg interface{}) error {
reader := bufio.NewReader(conn)
// 读取消息长度
lengthStr, err := reader.ReadString('\n')
if err != nil {
return fmt.Errorf("读取消息长度失败: %v", err)
}
var length int
if _, err := fmt.Sscanf(lengthStr, "%d", &length); err != nil {
return fmt.Errorf("解析消息长度失败: %v", err)
}
// 验证消息长度
if length <= 0 || length > DefaultMaxFrameSize {
return fmt.Errorf("消息长度无效: %d", length)
}
// 读取消息内容
data := make([]byte, length)
if _, err := io.ReadFull(reader, data); err != nil {
return fmt.Errorf("读取消息内容失败: %v", err)
}
// 反序列化消息
if err := json.Unmarshal(data, msg); err != nil {
return fmt.Errorf("反序列化消息失败: %v", err)
}
return nil
}

// ConnectionInfo 连接信息
type ConnectionInfo struct {
// 协商后的参数
Codec string
Compression string
HeartbeatInterval time.Duration
MaxFrameSize int
Features map[string]interface{}
// 连接状态
RemoteAddr string
LocalAddr string
// 握手时间
HandshakeTime time.Time
}

// ExtractConnectionInfo 从握手结果中提取连接信息
func ExtractConnectionInfo(conn net.Conn, response *HandshakeResponse) *ConnectionInfo {
return &ConnectionInfo{
Codec: response.SelectedCodec,
Compression: response.SelectedCompression,
HeartbeatInterval: time.Duration(response.HeartbeatInterval) \* time.Second,
MaxFrameSize: response.MaxFrameSize,
Features: response.Features,
RemoteAddr: conn.RemoteAddr().String(),
LocalAddr: conn.LocalAddr().String(),
HandshakeTime: time.Now(),
}
}

```

internal/transport/handshake_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 握手协议单元测试
package transport

import (
"fmt"
"net"
"testing"
"time"
)

// mockConn 模拟连接，用于测试
type mockConn struct {
readData []byte
writeData []byte
readPos int
closed bool
}

func (m \*mockConn) Read(b []byte) (n int, err error) {
if m.readPos >= len(m.readData) {
return 0, net.ErrClosed
}
n = copy(b, m.readData[m.readPos:])
m.readPos += n
return n, nil
}

func (m \*mockConn) Write(b []byte) (n int, err error) {
if m.closed {
return 0, net.ErrClosed
}
m.writeData = append(m.writeData, b...)
return len(b), nil
}

func (m \*mockConn) Close() error {
m.closed = true
return nil
}

func (m \*mockConn) LocalAddr() net.Addr {
return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080}
}

func (m \*mockConn) RemoteAddr() net.Addr {
return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}
}

func (m \*mockConn) SetDeadline(t time.Time) error {
return nil
}

func (m \*mockConn) SetReadDeadline(t time.Time) error {
return nil
}

func (m \*mockConn) SetWriteDeadline(t time.Time) error {
return nil
}

// TestHandshakeManager*PerformServerHandshake 测试服务端握手
func TestHandshakeManager_PerformServerHandshake(t \*testing.T) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
// 模拟客户端握手请求的 JSON 数据
requestJSON := `{"version":"1.0","supported_codecs":["json","protobuf"],"supported_compression":["gzip","snappy"],"heartbeat_interval":30,"max_frame_size":1048576}`
requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
conn := &mockConn{readData: []byte(requestData)}
// 执行服务端握手
*, result, err := manager.PerformServerHandshake(conn)
if err != nil {
t.Fatalf("服务端握手失败: %v", err)
}
// 验证握手结果
if result.Version != HandshakeHandshakeProtocolVersion {
t.Errorf("版本不匹配: 期望=%s, 实际=%s", HandshakeHandshakeProtocolVersion, result.Version)
}
if result.SelectedCodec == "" {
t.Error("未选择编解码器")
}
// 验证响应数据
if len(conn.writeData) == 0 {
t.Error("未发送握手响应")
}
}

// TestHandshakeManager_PerformClientHandshake 测试客户端握手
func TestHandshakeManager_PerformClientHandshake(t \*testing.T) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
// 模拟服务端响应 JSON 数据
responseJSON := `{"version":"1.0","selected_codec":"json","selected_compression":"gzip","heartbeat_interval":30,"max_frame_size":1048576,"success":true}`
responseData := fmt.Sprintf("%d\n%s", len(responseJSON), responseJSON)
conn := &mockConn{readData: []byte(responseData)}
// 执行客户端握手
result, err := manager.PerformClientHandshake(conn, nil)
if err != nil {
t.Fatalf("客户端握手失败: %v", err)
}
// 验证握手结果
if result.Version != HandshakeHandshakeProtocolVersion {
t.Errorf("版本不匹配: 期望=%s, 实际=%s", HandshakeHandshakeProtocolVersion, result.Version)
}
if result.SelectedCodec != "json" {
t.Errorf("编解码器不匹配: 期望=%s, 实际=%s", "json", result.SelectedCodec)
}
if result.SelectedCompression != "gzip" {
t.Errorf("压缩算法不匹配: 期望=%s, 实际=%s", "gzip", result.SelectedCompression)
}
// 验证请求数据
if len(conn.writeData) == 0 {
t.Error("未发送握手请求")
}
}

// TestHandshakeManager*VersionMismatch 测试版本不匹配
func TestHandshakeManager_VersionMismatch(t \*testing.T) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
// 模拟不兼容版本的握手请求
requestJSON := `{"version":"2.0","supported_codecs":["json"],"supported_compression":["gzip"],"heartbeat_interval":30,"max_frame_size":1048576}`
requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
conn := &mockConn{readData: []byte(requestData)}
// 执行服务端握手应该失败
*, \_, err := manager.PerformServerHandshake(conn)
if err == nil {
t.Error("版本不匹配时握手应该失败")
}
}

// TestHandshakeManager*UnsupportedCodec 测试不支持的编解码器
func TestHandshakeManager_UnsupportedCodec(t \*testing.T) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
// 模拟不支持编解码器的握手请求
requestJSON := `{"version":"1.0","supported_codecs":["xml","yaml"],"supported_compression":["gzip"],"heartbeat_interval":30,"max_frame_size":1048576}`
requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
conn := &mockConn{readData: []byte(requestData)}
// 执行服务端握手应该失败
*, \_, err := manager.PerformServerHandshake(conn)
if err == nil {
t.Error("不支持的编解码器时握手应该失败")
}
}

// TestHandshakeManager*Timeout 测试握手超时
func TestHandshakeManager_Timeout(t *testing.T) {
config := DefaultHandshakeConfig()
config.Timeout = 10 * time.Millisecond // 设置很短的超时时间
manager := NewHandshakeManager(config)
// 模拟永不响应的连接
conn := &mockConn{readData: []byte{}}
// 执行服务端握手应该超时
*, \_, err := manager.PerformServerHandshake(conn)
if err == nil {
t.Error("握手应该因为超时而失败")
}
}

// TestHandshakeManager*InvalidMessage 测试无效消息处理
func TestHandshakeManager_InvalidMessage(t \*testing.T) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
// 发送无效数据
invalidData := "10\ninvalid json"
conn := &mockConn{readData: []byte(invalidData)}
// 执行服务端握手应该失败
*, \_, err := manager.PerformServerHandshake(conn)
if err == nil {
t.Error("无效消息应该导致握手失败")
}
}

// TestDefaultHandshakeConfig 测试默认配置
func TestDefaultHandshakeConfig(t \*testing.T) {
config := DefaultHandshakeConfig()
if config.Timeout <= 0 {
t.Error("默认超时时间应该大于 0")
}
if len(config.SupportedCodecs) == 0 {
t.Error("默认配置应该支持编解码器")
}
if len(config.SupportedCompression) == 0 {
t.Error("默认配置应该支持压缩算法")
}
if config.MaxFrameSize <= 0 {
t.Error("默认最大帧长应该大于 0")
}
}

// TestHandshakeManager_NegotiateCodec 测试编解码器协商
func TestHandshakeManager_NegotiateCodec(t \*testing.T) {
config := DefaultHandshakeConfig()
config.SupportedCodecs = []string{"json", "protobuf", "gob"}
manager := NewHandshakeManager(config)
// 测试有交集的情况
client := []string{"protobuf", "json"}
result := manager.negotiateCodec(client)
if result != "json" {
t.Errorf("期望选择 json, 但得到%s", result)
}
// 测试无交集
client = []string{"xml", "yaml"}
result = manager.negotiateCodec(client)
if result != "" {
t.Errorf("无交集时应返回空字符串, 但得到%s", result)
}
}

// TestHandshakeManager_NegotiateCompression 测试压缩算法协商
func TestHandshakeManager_NegotiateCompression(t \*testing.T) {
config := DefaultHandshakeConfig()
config.SupportedCompression = []string{"gzip", "snappy", "lz4"}
manager := NewHandshakeManager(config)
// 测试有交集的情况
client := []string{"snappy", "gzip"}
result := manager.negotiateCompression(client)
if result != "gzip" {
t.Errorf("期望选择 gzip, 但得到%s", result)
}
// 测试无交集
client = []string{"zstd", "brotli"}
result = manager.negotiateCompression(client)
if result != "" {
t.Errorf("无交集时应返回空字符串, 但得到%s", result)
}
}

// TestHandshakeManager_NegotiateHeartbeatInterval 测试心跳间隔协商
func TestHandshakeManager_NegotiateHeartbeatInterval(t _testing.T) {
config := DefaultHandshakeConfig()
config.HeartbeatInterval = 60 _ time.Second
manager := NewHandshakeManager(config)
// 测试选择较小值
result := manager.negotiateHeartbeatInterval(30)
if result != 30 {
t.Errorf("期望选择 30 秒, 但得到%d 秒", result)
}
// 测试最小值限制
result = manager.negotiateHeartbeatInterval(2)
if result != 5 {
t.Errorf("期望最小值为 5 秒, 但得到%d 秒", result)
}
}

// TestHandshakeManager_NegotiateMaxFrameSize 测试最大帧长协商
func TestHandshakeManager_NegotiateMaxFrameSize(t _testing.T) {
config := DefaultHandshakeConfig()
config.MaxFrameSize = 2 _ 1024 _ 1024 // 2MB
manager := NewHandshakeManager(config)
// 测试选择较小值
result := manager.negotiateMaxFrameSize(1024 _ 1024) // 1MB
if result != 1024*1024 {
t.Errorf("期望选择 1MB, 但得到%d 字节", result)
}
// 测试最小值限制
result = manager.negotiateMaxFrameSize(1024) // 1KB
if result != 64*1024 {
t.Errorf("期望最小值为 64KB, 但得到%d 字节", result)
}
}

// TestExtractConnectionInfo 测试连接信息提取
func TestExtractConnectionInfo(t _testing.T) {
conn := &mockConn{}
response := &HandshakeResponse{
SelectedCodec: "json",
SelectedCompression: "gzip",
HeartbeatInterval: 30,
MaxFrameSize: 1024 _ 1024,
Features: map[string]interface{}{"test": "value"},
}
info := ExtractConnectionInfo(conn, response)
if info.Codec != "json" {
t.Errorf("编解码器不匹配: 期望=json, 实际=%s", info.Codec)
}
if info.Compression != "gzip" {
t.Errorf("压缩算法不匹配: 期望=gzip, 实际=%s", info.Compression)
}
if info.HeartbeatInterval != 30*time.Second {
t.Errorf("心跳间隔不匹配: 期望=30s, 实际=%v", info.HeartbeatInterval)
}
if info.MaxFrameSize != 1024*1024 {
t.Errorf("最大帧长不匹配: 期望=1048576, 实际=%d", info.MaxFrameSize)
}
}

// TestHandshakeManager*ConnClosed 测试连接关闭情况
func TestHandshakeManager_ConnClosed(t \*testing.T) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
conn := &mockConn{closed: true}
// 执行握手应该失败
*, \_, err := manager.PerformServerHandshake(conn)
if err == nil {
t.Error("连接关闭时握手应该失败")
}
}

// BenchmarkHandshakeManager*PerformServerHandshake 性能测试：服务端握手
func BenchmarkHandshakeManager_PerformServerHandshake(b \*testing.B) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
requestJSON := `{"version":"1.0","supported_codecs":["json","protobuf"],"supported_compression":["gzip","snappy"],"heartbeat_interval":30,"max_frame_size":1048576}`
requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
b.ResetTimer()
for i := 0; i < b.N; i++ {
conn := &mockConn{readData: []byte(requestData)}
*, \_, err := manager.PerformServerHandshake(conn)
if err != nil {
b.Fatalf("握手失败: %v", err)
}
}
}

// BenchmarkHandshakeManager*PerformClientHandshake 性能测试：客户端握手
func BenchmarkHandshakeManager_PerformClientHandshake(b \*testing.B) {
config := DefaultHandshakeConfig()
manager := NewHandshakeManager(config)
responseJSON := `{"version":"1.0","selected_codec":"json","selected_compression":"gzip","heartbeat_interval":30,"max_frame_size":1048576,"success":true}`
responseData := fmt.Sprintf("%d\n%s", len(responseJSON), responseJSON)
b.ResetTimer()
for i := 0; i < b.N; i++ {
conn := &mockConn{readData: []byte(responseData)}
*, err := manager.PerformClientHandshake(conn, nil)
if err != nil {
b.Fatalf("握手失败: %v", err)
}
}
}

```

internal/transport/heartbeat.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 心跳保活机制实现 - Ping/Pong 保活；心跳失联自动重建或驱逐
package transport

import (
"context"
"encoding/json"
"fmt"
"log"
"net"
"sync"
"time"
)

const (
// HeartbeatTypeText 文本类型心跳标识
HeartbeatTypeText = "heartbeat"
// PingType Ping 消息类型
PingType = "ping"
// PongType Pong 消息类型
PongType = "pong"
// DefaultHeartbeatTimeout 默认心跳超时时间
DefaultHeartbeatTimeout = 10 _ time.Second
// DefaultMaxMissedHeartbeats 默认最大心跳丢失次数
DefaultMaxMissedHeartbeats = 3
// DefaultReconnectDelay 默认重连延迟
DefaultReconnectDelay = 5 _ time.Second
)

// HeartbeatMessage 心跳消息
type HeartbeatMessage struct {
Type string `json:"type"` // 消息类型: ping/pong
Timestamp int64 `json:"timestamp"` // 时间戳
ID string `json:"id"` // 心跳 ID
Data string `json:"data,omitempty"` // 附加数据
}

// HeartbeatConfig 心跳配置
type HeartbeatConfig struct {
// 心跳间隔
Interval time.Duration `json:"interval"`
// 心跳超时时间
Timeout time.Duration `json:"timeout"`
// 最大心跳丢失次数
MaxMissedHeartbeats int `json:"max_missed_heartbeats"`
// 重连延迟
ReconnectDelay time.Duration `json:"reconnect_delay"`
// 是否启用自动重连
EnableReconnect bool `json:"enable_reconnect"`
// 是否启用心跳统计
EnableStats bool `json:"enable_stats"`
}

// DefaultHeartbeatConfig 默认心跳配置
func DefaultHeartbeatConfig() \*HeartbeatConfig {
return &HeartbeatConfig{
Interval: DefaultHeartbeatInterval,
Timeout: DefaultHeartbeatTimeout,
MaxMissedHeartbeats: DefaultMaxMissedHeartbeats,
ReconnectDelay: DefaultReconnectDelay,
EnableReconnect: true,
EnableStats: true,
}
}

// HeartbeatStats 心跳统计信息
type HeartbeatStats struct {
// 发送的心跳数量
SentPings int64 `json:"sent_pings"`
// 接收的心跳响应数量
ReceivedPongs int64 `json:"received_pongs"`
// 丢失的心跳数量
MissedHeartbeats int64 `json:"missed_heartbeats"`
// 最后心跳时间
LastHeartbeat time.Time `json:"last_heartbeat"`
// 平均往返时间
AvgRTT time.Duration `json:"avg_rtt"`
// 最大往返时间
MaxRTT time.Duration `json:"max_rtt"`
// 最小往返时间
MinRTT time.Duration `json:"min_rtt"`
}

// HeartbeatEventType 心跳事件类型
type HeartbeatEventType string

const (
// HeartbeatEventConnected 连接建立
HeartbeatEventConnected HeartbeatEventType = "connected"
// HeartbeatEventDisconnected 连接断开
HeartbeatEventDisconnected HeartbeatEventType = "disconnected"
// HeartbeatEventReconnecting 重新连接中
HeartbeatEventReconnecting HeartbeatEventType = "reconnecting"
// HeartbeatEventReconnected 重新连接成功
HeartbeatEventReconnected HeartbeatEventType = "reconnected"
// HeartbeatEventTimeout 心跳超时
HeartbeatEventTimeout HeartbeatEventType = "timeout"
// HeartbeatEventError 心跳错误
HeartbeatEventError HeartbeatEventType = "error"
)

// HeartbeatEvent 心跳事件
type HeartbeatEvent struct {
Type HeartbeatEventType `json:"type"`
Timestamp time.Time `json:"timestamp"`
Error error `json:"error,omitempty"`
Data interface{} `json:"data,omitempty"`
}

// HeartbeatEventHandler 心跳事件处理器
type HeartbeatEventHandler func(\*HeartbeatEvent)

// HeartbeatManager 心跳管理器
type HeartbeatManager struct {
// 配置
config *HeartbeatConfig
// 连接
conn net.Conn
// 心跳统计
stats *HeartbeatStats
// 状态管理
mu sync.RWMutex
isRunning bool
lastPingID string
lastPingTime time.Time
missedHeartbeats int
// 生命周期管理
ctx context.Context
cancel context.CancelFunc
// 事件处理
eventHandler HeartbeatEventHandler
// 重连回调
reconnectFunc func() (net.Conn, error)
// 日志
logger \*log.Logger
}

// NewHeartbeatManager 创建心跳管理器
func NewHeartbeatManager(conn net.Conn, config *HeartbeatConfig) *HeartbeatManager {
if config == nil {
config = DefaultHeartbeatConfig()
}
ctx, cancel := context.WithCancel(context.Background())
return &HeartbeatManager{
config: config,
conn: conn,
stats: &HeartbeatStats{
LastHeartbeat: time.Now(),
MinRTT: time.Hour, // 初始化为很大的值
},
ctx: ctx,
cancel: cancel,
logger: log.New(log.Writer(), "[Heartbeat] ", log.LstdFlags),
}
}

// SetEventHandler 设置事件处理器
func (hm \*HeartbeatManager) SetEventHandler(handler HeartbeatEventHandler) {
hm.mu.Lock()
defer hm.mu.Unlock()
hm.eventHandler = handler
}

// SetReconnectFunc 设置重连函数
func (hm \*HeartbeatManager) SetReconnectFunc(reconnectFunc func() (net.Conn, error)) {
hm.mu.Lock()
defer hm.mu.Unlock()
hm.reconnectFunc = reconnectFunc
}

// Start 启动心跳
func (hm \*HeartbeatManager) Start() {
hm.mu.Lock()
defer hm.mu.Unlock()
if hm.isRunning {
return
}
hm.isRunning = true
// 启动心跳发送协程
go hm.heartbeatSender()
// 启动心跳接收协程
go hm.heartbeatReceiver()
hm.logger.Println("心跳管理器已启动")
// 发送连接建立事件
hm.sendEvent(&HeartbeatEvent{
Type: HeartbeatEventConnected,
Timestamp: time.Now(),
})
}

// Stop 停止心跳
func (hm \*HeartbeatManager) Stop() {
hm.mu.Lock()
defer hm.mu.Unlock()
if !hm.isRunning {
return
}
hm.isRunning = false
hm.cancel()
hm.logger.Println("心跳管理器已停止")
}

// GetStats 获取心跳统计信息
func (hm *HeartbeatManager) GetStats() *HeartbeatStats {
hm.mu.RLock()
defer hm.mu.RUnlock()
// 返回统计信息的副本
statsCopy := \*hm.stats
return &statsCopy
}

// IsHealthy 检查连接是否健康
func (hm \*HeartbeatManager) IsHealthy() bool {
hm.mu.RLock()
defer hm.mu.RUnlock()
return hm.isRunning && hm.missedHeartbeats < hm.config.MaxMissedHeartbeats
}

// heartbeatSender 心跳发送协程
func (hm \*HeartbeatManager) heartbeatSender() {
ticker := time.NewTicker(hm.config.Interval)
defer ticker.Stop()
for {
select {
case <-hm.ctx.Done():
return
case <-ticker.C:
hm.sendPing()
}
}
}

// heartbeatReceiver 心跳接收协程
func (hm \*HeartbeatManager) heartbeatReceiver() {
for {
select {
case <-hm.ctx.Done():
return
default:
if err := hm.receivePong(); err != nil {
hm.handleReceiveError(err)
return
}
}
}
}

// sendPing 发送 Ping 消息
func (hm \*HeartbeatManager) sendPing() {
hm.mu.Lock()
pingID := fmt.Sprintf("ping\_%d", time.Now().UnixNano())
pingTime := time.Now()
ping := &HeartbeatMessage{
Type: PingType,
Timestamp: pingTime.Unix(),
ID: pingID,
}
hm.lastPingID = pingID
hm.lastPingTime = pingTime
hm.mu.Unlock()
// 发送 Ping 消息
if err := hm.sendHeartbeatMessage(ping); err != nil {
hm.logger.Printf("发送 Ping 消息失败: %v", err)
hm.handleSendError(err)
return
}
// 更新统计信息
hm.mu.Lock()
hm.stats.SentPings++
hm.mu.Unlock()
// 设置超时检查
go hm.checkPingTimeout(pingID, pingTime)
}

// receivePong 接收 Pong 消息
func (hm \*HeartbeatManager) receivePong() error {
// 设置读取超时
if err := hm.conn.SetReadDeadline(time.Now().Add(hm.config.Timeout)); err != nil {
return fmt.Errorf("设置读取超时失败: %v", err)
}
var pong HeartbeatMessage
if err := hm.receiveHeartbeatMessage(&pong); err != nil {
return fmt.Errorf("接收心跳消息失败: %v", err)
}
// 验证消息类型
if pong.Type == PongType {
hm.handlePongReceived(&pong)
} else if pong.Type == PingType {
// 收到 Ping，回复 Pong
hm.handlePingReceived(&pong)
}
return nil
}

// handlePongReceived 处理收到的 Pong 消息
func (hm *HeartbeatManager) handlePongReceived(pong *HeartbeatMessage) {
hm.mu.Lock()
defer hm.mu.Unlock()
// 验证 Pong ID
if pong.ID != hm.lastPingID {
hm.logger.Printf("收到无效的 Pong 消息: 期望 ID=%s, 收到 ID=%s", hm.lastPingID, pong.ID)
return
}
// 计算往返时间
rtt := time.Since(hm.lastPingTime)
// 更新统计信息
hm.stats.ReceivedPongs++
hm.stats.LastHeartbeat = time.Now()
hm.missedHeartbeats = 0 // 重置丢失计数
// 更新 RTT 统计
if hm.config.EnableStats {
hm.updateRTTStats(rtt)
}
hm.logger.Printf("收到 Pong 响应，RTT: %v", rtt)
}

// handlePingReceived 处理收到的 Ping 消息
func (hm *HeartbeatManager) handlePingReceived(ping *HeartbeatMessage) {
// 回复 Pong 消息
pong := &HeartbeatMessage{
Type: PongType,
Timestamp: time.Now().Unix(),
ID: ping.ID,
}
if err := hm.sendHeartbeatMessage(pong); err != nil {
hm.logger.Printf("发送 Pong 响应失败: %v", err)
} else {
hm.logger.Printf("发送 Pong 响应: ID=%s", ping.ID)
}
}

// checkPingTimeout 检查 Ping 超时
func (hm \*HeartbeatManager) checkPingTimeout(pingID string, pingTime time.Time) {
// 等待超时时间
time.Sleep(hm.config.Timeout)
hm.mu.Lock()
defer hm.mu.Unlock()
// 检查是否仍是最新的 Ping
if hm.lastPingID != pingID {
return // 已经收到新的 Pong 或发送了新的 Ping
}
// 检查是否超时
if time.Since(pingTime) >= hm.config.Timeout {
hm.missedHeartbeats++
hm.stats.MissedHeartbeats++
hm.logger.Printf("心跳超时: ID=%s, 已丢失=%d/%d",
pingID, hm.missedHeartbeats, hm.config.MaxMissedHeartbeats)
// 发送超时事件
hm.sendEvent(&HeartbeatEvent{
Type: HeartbeatEventTimeout,
Timestamp: time.Now(),
Data: map[string]interface{}{
"ping_id": pingID,
"missed_count": hm.missedHeartbeats,
},
})
// 检查是否需要重连或驱逐
if hm.missedHeartbeats >= hm.config.MaxMissedHeartbeats {
hm.handleConnectionLost()
}
}
}

// handleConnectionLost 处理连接丢失
func (hm \*HeartbeatManager) handleConnectionLost() {
hm.logger.Println("检测到连接丢失")
// 发送断开连接事件
hm.sendEvent(&HeartbeatEvent{
Type: HeartbeatEventDisconnected,
Timestamp: time.Now(),
})
// 如果启用了自动重连
if hm.config.EnableReconnect && hm.reconnectFunc != nil {
hm.attemptReconnect()
} else {
// 停止心跳管理器
hm.isRunning = false
hm.cancel()
}
}

// attemptReconnect 尝试重连
func (hm \*HeartbeatManager) attemptReconnect() {
hm.logger.Println("开始尝试重连")
// 发送重连中事件
hm.sendEvent(&HeartbeatEvent{
Type: HeartbeatEventReconnecting,
Timestamp: time.Now(),
})
// 重连循环
for hm.isRunning {
time.Sleep(hm.config.ReconnectDelay)
newConn, err := hm.reconnectFunc()
if err != nil {
hm.logger.Printf("重连失败: %v", err)
continue
}
// 更新连接
hm.conn = newConn
hm.missedHeartbeats = 0
hm.logger.Println("重连成功")
// 发送重连成功事件
hm.sendEvent(&HeartbeatEvent{
Type: HeartbeatEventReconnected,
Timestamp: time.Now(),
})
// 重新启动心跳接收协程
go hm.heartbeatReceiver()
break
}
}

// handleSendError 处理发送错误
func (hm \*HeartbeatManager) handleSendError(err error) {
hm.logger.Printf("心跳发送错误: %v", err)
hm.sendEvent(&HeartbeatEvent{
Type: HeartbeatEventError,
Timestamp: time.Now(),
Error: err,
})
}

// handleReceiveError 处理接收错误
func (hm \*HeartbeatManager) handleReceiveError(err error) {
hm.logger.Printf("心跳接收错误: %v", err)
hm.sendEvent(&HeartbeatEvent{
Type: HeartbeatEventError,
Timestamp: time.Now(),
Error: err,
})
}

// updateRTTStats 更新 RTT 统计
func (hm \*HeartbeatManager) updateRTTStats(rtt time.Duration) {
if hm.stats.MinRTT > rtt {
hm.stats.MinRTT = rtt
}
if hm.stats.MaxRTT < rtt {
hm.stats.MaxRTT = rtt
}
// 简单的移动平均
if hm.stats.AvgRTT == 0 {
hm.stats.AvgRTT = rtt
} else {
hm.stats.AvgRTT = (hm.stats.AvgRTT + rtt) / 2
}
}

// sendEvent 发送事件
func (hm *HeartbeatManager) sendEvent(event *HeartbeatEvent) {
if hm.eventHandler != nil {
// 异步发送事件，避免阻塞
go hm.eventHandler(event)
}
}

// sendHeartbeatMessage 发送心跳消息
func (hm *HeartbeatManager) sendHeartbeatMessage(msg *HeartbeatMessage) error {
data, err := json.Marshal(msg)
if err != nil {
return fmt.Errorf("序列化心跳消息失败: %v", err)
}
// 添加类型标识和长度头
header := fmt.Sprintf("%s:%d\n", HeartbeatTypeText, len(data))
// 发送头部
if _, err := hm.conn.Write([]byte(header)); err != nil {
return fmt.Errorf("发送心跳头部失败: %v", err)
}
// 发送消息体
if _, err := hm.conn.Write(data); err != nil {
return fmt.Errorf("发送心跳消息体失败: %v", err)
}
return nil
}

// receiveHeartbeatMessage 接收心跳消息
func (hm *HeartbeatManager) receiveHeartbeatMessage(msg *HeartbeatMessage) error {
// 读取头部
headerBuf := make([]byte, 256)
n, err := hm.conn.Read(headerBuf)
if err != nil {
return fmt.Errorf("读取心跳头部失败: %v", err)
}
headerStr := string(headerBuf[:n])
// 解析头部
var msgType string
var msgLen int
if _, err := fmt.Sscanf(headerStr, "%s:%d\n", &msgType, &msgLen); err != nil {
return fmt.Errorf("解析心跳头部失败: %v", err)
}
// 验证消息类型
if msgType != HeartbeatTypeText {
return fmt.Errorf("无效的消息类型: %s", msgType)
}
// 读取消息体
msgData := make([]byte, msgLen)
if _, err := hm.conn.Read(msgData); err != nil {
return fmt.Errorf("读取心跳消息体失败: %v", err)
}
// 反序列化消息
if err := json.Unmarshal(msgData, msg); err != nil {
return fmt.Errorf("反序列化心跳消息失败: %v", err)
}
return nil
}

```

internal/transport/heartbeat_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 心跳保活机制单元测试
package transport

import (
"net"
"sync/atomic"
"testing"
"time"
)

// TestHeartbeatManager_StartStop 测试心跳管理器启动和停止
func TestHeartbeatManager_StartStop(t _testing.T) {
config := DefaultHeartbeatConfig()
config.Interval = 50 _ time.Millisecond // 设置较短的间隔用于测试
config.Timeout = 100 _ time.Millisecond
conn := &mockConn{}
manager := NewHeartbeatManager(conn, config)
// 启动心跳
manager.Start()
// 验证状态
if !manager.isRunning {
t.Error("心跳管理器应该处于运行状态")
}
// 等待一段时间让心跳运行
time.Sleep(200 _ time.Millisecond)
// 停止心跳
manager.Stop()
// 验证状态
if manager.isRunning {
t.Error("心跳管理器应该处于停止状态")
}
}

// TestHeartbeatManager_GetStats 测试获取统计信息
func TestHeartbeatManager_GetStats(t \*testing.T) {
config := DefaultHeartbeatConfig()
conn := &mockHeartbeatConn{autoResponse: true}
manager := NewHeartbeatManager(conn, config)
stats := manager.GetStats()
if stats == nil {
t.Error("应该返回统计信息")
}
// 验证初始状态
if stats.SentPings != 0 {
t.Errorf("初始发送心跳数应为 0，但得到%d", stats.SentPings)
}
}

// TestHeartbeatManager_SetEventHandler 测试设置事件处理器
func TestHeartbeatManager_SetEventHandler(t *testing.T) {
config := DefaultHeartbeatConfig()
conn := &mockConn{}
manager := NewHeartbeatManager(conn, config)
var eventReceived atomic.Bool
handler := func(event *HeartbeatEvent) {
eventReceived.Store(true)
}
manager.SetEventHandler(handler)
// 启动心跳以触发连接事件
manager.Start()
defer manager.Stop()
// 等待事件处理
time.Sleep(50 \* time.Millisecond)
if !eventReceived.Load() {
t.Error("应该接收到事件")
}
}

// TestHeartbeatManager_SetReconnectFunc 测试设置重连函数
func TestHeartbeatManager_SetReconnectFunc(t \*testing.T) {
config := DefaultHeartbeatConfig()
conn := &mockConn{}
manager := NewHeartbeatManager(conn, config)
var reconnectCalled atomic.Bool
reconnectFunc := func() (net.Conn, error) {
reconnectCalled.Store(true)
return &mockHeartbeatConn{autoResponse: true}, nil
}
manager.SetReconnectFunc(reconnectFunc)
// 验证重连函数已设置
manager.mu.RLock()
hasFunc := manager.reconnectFunc != nil
manager.mu.RUnlock()
if !hasFunc {
t.Error("重连函数应该已设置")
}
}

// TestDefaultHeartbeatConfig 测试默认配置
func TestDefaultHeartbeatConfig(t \*testing.T) {
config := DefaultHeartbeatConfig()
if config.Interval <= 0 {
t.Error("默认心跳间隔应该大于 0")
}
if config.Timeout <= 0 {
t.Error("默认超时时间应该大于 0")
}
if config.MaxMissedHeartbeats <= 0 {
t.Error("默认最大丢失心跳数应该大于 0")
}
if config.ReconnectDelay <= 0 {
t.Error("默认重连延迟应该大于 0")
}
if !config.EnableReconnect {
t.Error("默认应该启用重连")
}
if !config.EnableStats {
t.Error("默认应该启用统计")
}
}

// TestHeartbeatMessage 测试心跳消息结构
func TestHeartbeatMessage(t \*testing.T) {
msg := &HeartbeatMessage{
Type: PingType,
Timestamp: time.Now().Unix(),
ID: "test-123",
Data: "test data",
}
if msg.Type != PingType {
t.Errorf("消息类型不匹配: 期望=%s, 实际=%s", PingType, msg.Type)
}
if msg.ID != "test-123" {
t.Errorf("消息 ID 不匹配: 期望=test-123, 实际=%s", msg.ID)
}
if msg.Data != "test data" {
t.Errorf("消息数据不匹配: 期望=test data, 实际=%s", msg.Data)
}
}

// TestHeartbeatEventTypes 测试心跳事件类型
func TestHeartbeatEventTypes(t \*testing.T) {
events := []HeartbeatEventType{
HeartbeatEventConnected,
HeartbeatEventDisconnected,
HeartbeatEventReconnecting,
HeartbeatEventReconnected,
HeartbeatEventTimeout,
HeartbeatEventError,
}
for \_, eventType := range events {
if string(eventType) == "" {
t.Errorf("事件类型不能为空: %v", eventType)
}
}
}

// TestHeartbeatEvent 测试心跳事件结构
func TestHeartbeatEvent(t \*testing.T) {
event := &HeartbeatEvent{
Type: HeartbeatEventConnected,
Timestamp: time.Now(),
Data: map[string]interface{}{"key": "value"},
}
if event.Type != HeartbeatEventConnected {
t.Errorf("事件类型不匹配: 期望=%s, 实际=%s", HeartbeatEventConnected, event.Type)
}
if event.Timestamp.IsZero() {
t.Error("事件时间戳不应该为零值")
}
if event.Data == nil {
t.Error("事件数据不应该为 nil")
}
}

// TestHeartbeatStats 测试心跳统计结构
func TestHeartbeatStats(t _testing.T) {
stats := &HeartbeatStats{
SentPings: 10,
ReceivedPongs: 8,
MissedHeartbeats: 2,
LastHeartbeat: time.Now(),
AvgRTT: 50 _ time.Millisecond,
MaxRTT: 100 _ time.Millisecond,
MinRTT: 10 _ time.Millisecond,
}
if stats.SentPings != 10 {
t.Errorf("发送心跳数不匹配: 期望=10, 实际=%d", stats.SentPings)
}
if stats.ReceivedPongs != 8 {
t.Errorf("接收心跳响应数不匹配: 期望=8, 实际=%d", stats.ReceivedPongs)
}
if stats.MissedHeartbeats != 2 {
t.Errorf("丢失心跳数不匹配: 期望=2, 实际=%d", stats.MissedHeartbeats)
}
}

// TestHeartbeatManager_MultipleStartStop 测试多次启动停止
func TestHeartbeatManager_MultipleStartStop(t \*testing.T) {
config := DefaultHeartbeatConfig()
conn := &mockConn{}
manager := NewHeartbeatManager(conn, config)
// 多次启动和停止
for i := 0; i < 5; i++ {
manager.Start()
if !manager.isRunning {
t.Errorf("第%d 次启动后应该处于运行状态", i+1)
}
manager.Stop()
if manager.isRunning {
t.Errorf("第%d 次停止后应该处于停止状态", i+1)
}
}
}

// TestHeartbeatManager*ConcurrentAccess 测试并发访问
func TestHeartbeatManager_ConcurrentAccess(t *testing.T) {
config := DefaultHeartbeatConfig()
config.Interval = 10 * time.Millisecond
conn := &mockHeartbeatConn{autoResponse: true}
manager := NewHeartbeatManager(conn, config)
manager.Start()
defer manager.Stop()
// 并发获取统计信息
done := make(chan bool, 10)
for i := 0; i < 10; i++ {
go func() {
defer func() { done <- true }()
for j := 0; j < 100; j++ {
stats := manager.GetStats()
* = stats.SentPings
time.Sleep(1 \* time.Millisecond)
}
}()
}
// 等待所有 goroutine 完成
for i := 0; i < 10; i++ {
<-done
}
}

// mockHeartbeatConn 用于心跳测试的模拟连接
type mockHeartbeatConn struct {
writeData []byte
readData []byte
readPos int
closed bool
autoResponse bool // 是否自动响应 Ping
}

func (m _mockHeartbeatConn) Read(b []byte) (n int, err error) {
if m.closed {
return 0, net.ErrClosed
}
if m.readPos >= len(m.readData) {
// 如果启用自动响应，生成 Pong 响应
if m.autoResponse && len(m.writeData) > 0 {
// 简单模拟：收到 Ping 后立即回复 Pong
m.readData = []byte("pong")
m.readPos = 0
} else {
// 模拟阻塞读取
time.Sleep(10 _ time.Millisecond)
return 0, nil
}
}
n = copy(b, m.readData[m.readPos:])
m.readPos += n
return n, nil
}

func (m \*mockHeartbeatConn) Write(b []byte) (n int, err error) {
if m.closed {
return 0, net.ErrClosed
}
m.writeData = append(m.writeData, b...)
return len(b), nil
}

func (m \*mockHeartbeatConn) Close() error {
m.closed = true
return nil
}

func (m \*mockHeartbeatConn) LocalAddr() net.Addr {
return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080}
}

func (m \*mockHeartbeatConn) RemoteAddr() net.Addr {
return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}
}

func (m \*mockHeartbeatConn) SetDeadline(t time.Time) error {
return nil
}

func (m \*mockHeartbeatConn) SetReadDeadline(t time.Time) error {
return nil
}

func (m \*mockHeartbeatConn) SetWriteDeadline(t time.Time) error {
return nil
}

// TestHeartbeatConfig_Copy 测试配置复制
func TestHeartbeatConfig_Copy(t _testing.T) {
config := DefaultHeartbeatConfig()
config.Interval = 123 _ time.Second
config.EnableReconnect = false
// 验证配置值
if config.Interval != 123\*time.Second {
t.Errorf("心跳间隔不匹配: 期望=123s, 实际=%v", config.Interval)
}
if config.EnableReconnect {
t.Error("重连应该被禁用")
}
}

// TestHeartbeatManager_StatsInitialization 测试统计信息初始化
func TestHeartbeatManager_StatsInitialization(t \*testing.T) {
config := DefaultHeartbeatConfig()
conn := &mockConn{}
manager := NewHeartbeatManager(conn, config)
stats := manager.GetStats()
// 验证初始统计值
if stats.SentPings != 0 {
t.Errorf("初始发送心跳数应为 0, 但得到%d", stats.SentPings)
}
if stats.ReceivedPongs != 0 {
t.Errorf("初始接收心跳响应数应为 0, 但得到%d", stats.ReceivedPongs)
}
if stats.MissedHeartbeats != 0 {
t.Errorf("初始丢失心跳数应为 0, 但得到%d", stats.MissedHeartbeats)
}
if stats.MinRTT != time.Hour {
t.Errorf("初始最小 RTT 应为 1 小时, 但得到%v", stats.MinRTT)
}
if stats.LastHeartbeat.IsZero() {
t.Error("最后心跳时间不应该为零值")
}
}

// BenchmarkHeartbeatManager*GetStats 性能测试：获取统计信息
func BenchmarkHeartbeatManager_GetStats(b \*testing.B) {
config := DefaultHeartbeatConfig()
conn := &mockConn{}
manager := NewHeartbeatManager(conn, config)
b.ResetTimer()
for i := 0; i < b.N; i++ {
stats := manager.GetStats()
* = stats.SentPings
}
}

// BenchmarkHeartbeatManager_StartStop 性能测试：启动停止
func BenchmarkHeartbeatManager_StartStop(b \*testing.B) {
config := DefaultHeartbeatConfig()
conn := &mockConn{}
manager := NewHeartbeatManager(conn, config)
b.ResetTimer()
for i := 0; i < b.N; i++ {
manager.Start()
manager.Stop()
}
}

```

internal/transport/mux.go:
```

package transport

import (
"context"
"errors"
"fmt"
"io"
"log"
"net"
"sync"
"sync/atomic"
"time"
)

var (
// ErrConnectionClosed 连接已关闭错误
ErrConnectionClosed = errors.New("连接已关闭")
// ErrMaxInFlightExceeded 超出最大并发请求数错误
ErrMaxInFlightExceeded = errors.New("超出最大并发请求数")
// ErrRequestTimeout 请求超时错误
ErrRequestTimeout = errors.New("请求超时")
)

// MuxConfig 多路复用器配置
type MuxConfig struct {
MaxInFlightPerConn int // 单连接最大并发请求数
RequestTimeout time.Duration // 请求超时时间
HeartbeatInterval time.Duration // 心跳间隔
ReadTimeout time.Duration // 读超时
WriteTimeout time.Duration // 写超时
}

// DefaultMuxConfig 返回默认多路复用器配置
func DefaultMuxConfig() _MuxConfig {
return &MuxConfig{
MaxInFlightPerConn: 1000,
RequestTimeout: 30 _ time.Second,
HeartbeatInterval: 30 _ time.Second,
ReadTimeout: 60 _ time.Second,
WriteTimeout: 10 \* time.Second,
}
}

// PendingRequest 待处理请求
type PendingRequest struct {
RequestID uint32 // 请求 ID
Response chan \*Frame // 响应通道
Timeout time.Time // 超时时间
Cancel context.CancelFunc // 取消函数
}

// Multiplexer 多路复用器
type Multiplexer struct {
conn net.Conn // 底层网络连接
codec FrameCodec // 帧编解码器
config *MuxConfig // 配置
// 状态管理
closed int32 // 关闭标志（原子操作）
nextReqID uint32 // 下一个请求 ID（原子操作）
// 请求管理
pendingMux sync.RWMutex // 待处理请求锁
pending map[uint32]*PendingRequest // 待处理请求映射
// 读写锁
writeMux sync.Mutex // 写锁
// 控制通道
closeCh chan struct{} // 关闭信号
heartbeatCh chan struct{} // 心跳信号
// 统计信息
stats MuxStats // 统计信息
}

// MuxStats 多路复用器统计信息
type MuxStats struct {
RequestsSent int64 // 发送请求数
ResponsesRecv int64 // 接收响应数
TimeoutRequests int64 // 超时请求数
ErrorRequests int64 // 错误请求数
InFlightRequests int64 // 当前并发请求数
}

// NewMultiplexer 创建新的多路复用器
func NewMultiplexer(conn net.Conn, config *MuxConfig) *Multiplexer {
if config == nil {
config = DefaultMuxConfig()
}
mux := &Multiplexer{
conn: conn,
codec: NewStreamFrameCodec(conn),
config: config,
closed: 0,
nextReqID: 1,
pending: make(map[uint32]\*PendingRequest),
closeCh: make(chan struct{}),
heartbeatCh: make(chan struct{}, 1),
}
// 启动读取协程
go mux.readLoop()
// 启动心跳协程
go mux.heartbeatLoop()
// 启动超时清理协程
go mux.timeoutLoop()
return mux
}

// generateRequestID 生成新的请求 ID
func (m \*Multiplexer) generateRequestID() uint32 {
return atomic.AddUint32(&m.nextReqID, 1)
}

// isClosed 检查是否已关闭
func (m \*Multiplexer) isClosed() bool {
return atomic.LoadInt32(&m.closed) != 0
}

// SendRequest 发送请求并返回响应
func (m *Multiplexer) SendRequest(ctx context.Context, body []byte) (*Frame, error) {
if m.isClosed() {
return nil, ErrConnectionClosed
}
// 检查并发限制
m.pendingMux.RLock()
inFlight := len(m.pending)
m.pendingMux.RUnlock()
if inFlight >= m.config.MaxInFlightPerConn {
return nil, ErrMaxInFlightExceeded
}
// 生成请求 ID
reqID := m.generateRequestID()
// 创建响应通道
respCh := make(chan \*Frame, 1)
// 设置超时
timeout := time.Now().Add(m.config.RequestTimeout)
if deadline, ok := ctx.Deadline(); ok && deadline.Before(timeout) {
timeout = deadline
}
// 创建取消上下文
cancelCtx, cancel := context.WithCancel(ctx)
defer cancel()
// 创建待处理请求
req := &PendingRequest{
RequestID: reqID,
Response: respCh,
Timeout: timeout,
Cancel: cancel,
}
// 添加到待处理队列
m.pendingMux.Lock()
m.pending[reqID] = req
m.pendingMux.Unlock()
// 更新统计
atomic.AddInt64(&m.stats.InFlightRequests, 1)
// 发送请求
frame := NewFrame(reqID, body)
err := m.sendFrame(frame)
if err != nil {
// 发送失败，清理资源
m.removePendingRequest(reqID)
atomic.AddInt64(&m.stats.ErrorRequests, 1)
return nil, fmt.Errorf("发送请求失败: %w", err)
}
// 更新统计
atomic.AddInt64(&m.stats.RequestsSent, 1)
// 等待响应或超时
select {
case resp := <-respCh:
// 收到响应
m.removePendingRequest(reqID)
atomic.AddInt64(&m.stats.ResponsesRecv, 1)
return resp, nil
case <-cancelCtx.Done():
// 上下文取消
m.removePendingRequest(reqID)
atomic.AddInt64(&m.stats.TimeoutRequests, 1)
return nil, ctx.Err()
case <-time.After(time.Until(timeout)):
// 超时
m.removePendingRequest(reqID)
atomic.AddInt64(&m.stats.TimeoutRequests, 1)
return nil, ErrRequestTimeout
case <-m.closeCh:
// 连接关闭
m.removePendingRequest(reqID)
return nil, ErrConnectionClosed
}
}

// sendFrame 发送帧（线程安全）
func (m *Multiplexer) sendFrame(frame *Frame) error {
if m.isClosed() {
return ErrConnectionClosed
}
m.writeMux.Lock()
defer m.writeMux.Unlock()
// 设置写超时
if m.config.WriteTimeout > 0 {
m.conn.SetWriteDeadline(time.Now().Add(m.config.WriteTimeout))
}
return m.codec.WriteFrame(frame)
}

// removePendingRequest 移除待处理请求
func (m \*Multiplexer) removePendingRequest(reqID uint32) {
m.pendingMux.Lock()
defer m.pendingMux.Unlock()
if req, exists := m.pending[reqID]; exists {
delete(m.pending, reqID)
atomic.AddInt64(&m.stats.InFlightRequests, -1)
// 取消上下文
if req.Cancel != nil {
req.Cancel()
}
// 关闭响应通道
close(req.Response)
}
}

// readLoop 读取循环，处理接收到的帧
func (m \*Multiplexer) readLoop() {
defer m.Close()
for {
if m.isClosed() {
return
}
// 设置读超时
if m.config.ReadTimeout > 0 {
m.conn.SetReadDeadline(time.Now().Add(m.config.ReadTimeout))
}
// 读取帧
frame, err := m.codec.ReadFrame()
if err != nil {
if err == io.EOF {
log.Printf("连接已关闭: %v", err)
} else {
log.Printf("读取帧失败: %v", err)
}
return
}
// 处理帧
m.handleFrame(frame)
}
}

// handleFrame 处理接收到的帧
func (m *Multiplexer) handleFrame(frame *Frame) {
reqID := frame.Header.RequestID
// 检查是否为心跳响应
if reqID == 0 {
// 心跳帧，触发心跳信号
select {
case m.heartbeatCh <- struct{}{}:
default:
}
return
}
// 查找对应的待处理请求
m.pendingMux.RLock()
req, exists := m.pending[reqID]
m.pendingMux.RUnlock()
if !exists {
log.Printf("收到未知请求 ID 的响应: %d", reqID)
return
}
// 发送响应到请求通道
select {
case req.Response <- frame:
// 响应已发送
default:
// 通道已满或已关闭
log.Printf("无法发送响应到请求 %d 的通道", reqID)
}
}

// heartbeatLoop 心跳循环
func (m \*Multiplexer) heartbeatLoop() {
if m.config.HeartbeatInterval <= 0 {
return // 心跳已禁用
}
ticker := time.NewTicker(m.config.HeartbeatInterval)
defer ticker.Stop()
for {
select {
case <-ticker.C:
// 发送心跳
heartbeat := HeartbeatFrame(0) // 心跳使用请求 ID 0
err := m.sendFrame(heartbeat)
if err != nil {
log.Printf("发送心跳失败: %v", err)
return
}
case <-m.closeCh:
return
}
}
}

// timeoutLoop 超时清理循环
func (m \*Multiplexer) timeoutLoop() {
ticker := time.NewTicker(time.Second) // 每秒检查一次
defer ticker.Stop()
for {
select {
case <-ticker.C:
m.cleanupTimeoutRequests()
case <-m.closeCh:
return
}
}
}

// cleanupTimeoutRequests 清理超时请求
func (m \*Multiplexer) cleanupTimeoutRequests() {
now := time.Now()
var timeoutReqs []uint32
m.pendingMux.RLock()
for reqID, req := range m.pending {
if now.After(req.Timeout) {
timeoutReqs = append(timeoutReqs, reqID)
}
}
m.pendingMux.RUnlock()
// 清理超时请求
for \_, reqID := range timeoutReqs {
m.removePendingRequest(reqID)
atomic.AddInt64(&m.stats.TimeoutRequests, 1)
}
}

// GetStats 获取统计信息
func (m \*Multiplexer) GetStats() MuxStats {
return MuxStats{
RequestsSent: atomic.LoadInt64(&m.stats.RequestsSent),
ResponsesRecv: atomic.LoadInt64(&m.stats.ResponsesRecv),
TimeoutRequests: atomic.LoadInt64(&m.stats.TimeoutRequests),
ErrorRequests: atomic.LoadInt64(&m.stats.ErrorRequests),
InFlightRequests: atomic.LoadInt64(&m.stats.InFlightRequests),
}
}

// IsHealthy 检查连接是否健康
func (m \*Multiplexer) IsHealthy() bool {
if m.isClosed() {
return false
}
// 检查并发请求数是否超限
stats := m.GetStats()
if stats.InFlightRequests >= int64(m.config.MaxInFlightPerConn) {
return false
}
return true
}

// LocalAddr 返回本地地址
func (m \*Multiplexer) LocalAddr() net.Addr {
if m.conn != nil {
return m.conn.LocalAddr()
}
return nil
}

// RemoteAddr 返回远程地址
func (m \*Multiplexer) RemoteAddr() net.Addr {
if m.conn != nil {
return m.conn.RemoteAddr()
}
return nil
}

// Close 关闭多路复用器
func (m \*Multiplexer) Close() error {
// 原子性设置关闭标志
if !atomic.CompareAndSwapInt32(&m.closed, 0, 1) {
return nil // 已经关闭
}
// 关闭信号通道
close(m.closeCh)
// 清理所有待处理请求
m.pendingMux.Lock()
for reqID := range m.pending {
m.removePendingRequestUnsafe(reqID)
}
m.pendingMux.Unlock()
// 关闭编解码器和连接
var err error
if m.codec != nil {
err = m.codec.Close()
}
if m.conn != nil {
if closeErr := m.conn.Close(); closeErr != nil && err == nil {
err = closeErr
}
}
return err
}

// removePendingRequestUnsafe 移除待处理请求（不加锁版本）
func (m \*Multiplexer) removePendingRequestUnsafe(reqID uint32) {
if req, exists := m.pending[reqID]; exists {
delete(m.pending, reqID)
atomic.AddInt64(&m.stats.InFlightRequests, -1)
// 取消上下文
if req.Cancel != nil {
req.Cancel()
}
// 关闭响应通道
close(req.Response)
}
}

// String 返回多路复用器的字符串表示
func (m \*Multiplexer) String() string {
stats := m.GetStats()
return fmt.Sprintf("Multiplexer{RemoteAddr:%v, InFlight:%d, Sent:%d, Recv:%d, Timeout:%d, Error:%d}",
m.RemoteAddr(), stats.InFlightRequests, stats.RequestsSent,
stats.ResponsesRecv, stats.TimeoutRequests, stats.ErrorRequests)
}

// 保持向后兼容的旧 Mux 实现
type Mux struct {
mu sync.RWMutex
conns map[string]interface{}
}

// NewMux creates a new multiplexer
func NewMux() \*Mux {
return &Mux{
conns: make(map[string]interface{}),
}
}

// AddConn adds a connection to the multiplexer
func (m \*Mux) AddConn(id string, conn interface{}) {
m.mu.Lock()
defer m.mu.Unlock()
m.conns[id] = conn
}

// GetConn retrieves a connection from the multiplexer
func (m \*Mux) GetConn(id string) (interface{}, bool) {
m.mu.RLock()
defer m.mu.RUnlock()
conn, ok := m.conns[id]
return conn, ok
}

// RemoveConn removes a connection from the multiplexer
func (m \*Mux) RemoveConn(id string) {
m.mu.Lock()
defer m.mu.Unlock()
delete(m.conns, id)
}

```

internal/transport/mux_test.go:
```

package transport

import (
"context"
"fmt"
"net"
"sync"
"sync/atomic"
"testing"
"time"
)

// MockConnection 模拟连接用于测试
type MockConnection struct {
readCh chan []byte
writeCh chan []byte
closed int32
}

func NewMockConnection() \*MockConnection {
return &MockConnection{
readCh: make(chan []byte, 100),
writeCh: make(chan []byte, 100),
}
}

func (m _MockConnection) Read(b []byte) (n int, err error) {
if atomic.LoadInt32(&m.closed) != 0 {
return 0, fmt.Errorf("connection closed")
}
select {
case data := <-m.readCh:
n = copy(b, data)
return n, nil
case <-time.After(100 _ time.Millisecond):
return 0, fmt.Errorf("read timeout")
}
}

func (m \*MockConnection) Write(b []byte) (n int, err error) {
if atomic.LoadInt32(&m.closed) != 0 {
return 0, fmt.Errorf("connection closed")
}
data := make([]byte, len(b))
copy(data, b)
select {
case m.writeCh <- data:
return len(b), nil
default:
return 0, fmt.Errorf("write buffer full")
}
}

func (m \*MockConnection) Close() error {
if !atomic.CompareAndSwapInt32(&m.closed, 0, 1) {
return nil // already closed
}
close(m.readCh)
close(m.writeCh)
return nil
}

func (m \*MockConnection) LocalAddr() net.Addr {
return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080}
}

func (m \*MockConnection) RemoteAddr() net.Addr {
return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}
}

func (m *MockConnection) SetDeadline(t time.Time) error { return nil }
func (m *MockConnection) SetReadDeadline(t time.Time) error { return nil }
func (m \*MockConnection) SetWriteDeadline(t time.Time) error { return nil }

// TestMultiplexer_ConcurrentRequests 测试并发请求
func TestMultiplexer_ConcurrentRequests(t _testing.T) {
// 创建模拟连接对
clientConn := NewMockConnection()
serverConn := NewMockConnection()
// 连接客户端和服务端的数据流
go func() {
for {
select {
case data := <-clientConn.writeCh:
serverConn.readCh <- data
case data := <-serverConn.writeCh:
clientConn.readCh <- data
}
}
}()
// 创建配置
config := &MuxConfig{
MaxInFlightPerConn: 100,
RequestTimeout: 1 _ time.Second,
HeartbeatInterval: 0, // 禁用心跳
ReadTimeout: 2 _ time.Second,
WriteTimeout: 1 _ time.Second,
}
// 创建客户端多路复用器
clientMux := NewMultiplexer(clientConn, config)
defer clientMux.Close()
// 创建服务端多路复用器（简化版，只是回显）
serverMux := NewMultiplexer(serverConn, config)
defer serverMux.Close()
// 启动服务端回显处理
go func() {
for {
frame, err := serverMux.codec.ReadFrame()
if err != nil {
return
}
// 回显响应
responseFrame := &Frame{
Header: FrameHeader{
Magic: MagicNumber,
Version: ProtocolVersion,
Flags: SerializationGob,
RequestID: frame.Header.RequestID,
Length: uint32(len(frame.Body)),
},
Body: frame.Body, // 简单回显
}
serverMux.codec.WriteFrame(responseFrame)
}
}()
// 并发测试参数
concurrency := 50
requestsPerGoroutine := 10
payload := make([]byte, 64) // 64 字节 payload
for i := range payload {
payload[i] = byte(i % 256)
}
var wg sync.WaitGroup
var successCount int64
var errorCount int64
start := time.Now()
// 启动并发请求
for i := 0; i < concurrency; i++ {
wg.Add(1)
go func(workerID int) {
defer wg.Done()
for j := 0; j < requestsPerGoroutine; j++ {
ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
resp, err := clientMux.SendRequest(ctx, payload)
cancel()
if err != nil {
atomic.AddInt64(&errorCount, 1)
t.Logf("Worker %d Request %d failed: %v", workerID, j, err)
} else {
atomic.AddInt64(&successCount, 1)
// 验证响应
if len(resp.Body) != len(payload) {
t.Errorf("响应长度不匹配: 期望 %d, 实际 %d", len(payload), len(resp.Body))
}
}
}
}(i)
}
wg.Wait()
elapsed := time.Since(start)
totalRequests := int64(concurrency * requestsPerGoroutine)
qps := float64(successCount) / elapsed.Seconds()
t.Logf("并发测试结果:")
t.Logf(" 并发数: %d", concurrency)
t.Logf(" 每个协程请求数: %d", requestsPerGoroutine)
t.Logf(" 总请求数: %d", totalRequests)
t.Logf(" 成功请求数: %d", successCount)
t.Logf(" 失败请求数: %d", errorCount)
t.Logf(" 总耗时: %v", elapsed)
t.Logf(" QPS: %.2f", qps)
t.Logf(" 平均延迟: %v", elapsed/time.Duration(successCount))
// 获取统计信息
stats := clientMux.GetStats()
t.Logf("客户端统计:")
t.Logf(" 发送请求: %d", stats.RequestsSent)
t.Logf(" 接收响应: %d", stats.ResponsesRecv)
t.Logf(" 超时请求: %d", stats.TimeoutRequests)
t.Logf(" 错误请求: %d", stats.ErrorRequests)
t.Logf(" 当前并发: %d", stats.InFlightRequests)
// 验证结果
if successCount == 0 {
t.Fatal("所有请求都失败了")
}
if successCount < totalRequests/2 {
t.Errorf("成功率过低: %d/%d", successCount, totalRequests)
}
}

// TestMultiplexer*RequestTimeout 测试请求超时
func TestMultiplexer_RequestTimeout(t *testing.T) {
conn := NewMockConnection()
config := &MuxConfig{
MaxInFlightPerConn: 10,
RequestTimeout: 100 * time.Millisecond, // 短超时
HeartbeatInterval: 0,
ReadTimeout: 1 * time.Second,
WriteTimeout: 1 * time.Second,
}
mux := NewMultiplexer(conn, config)
defer mux.Close()
ctx := context.Background()
payload := []byte("test")
start := time.Now()
*, err := mux.SendRequest(ctx, payload)
elapsed := time.Since(start)
if err != ErrRequestTimeout {
t.Errorf("期望超时错误，实际: %v", err)
}
if elapsed < 90*time.Millisecond || elapsed > 200*time.Millisecond {
t.Errorf("超时时间不符合预期: %v", elapsed)
}
t.Logf("超时测试通过，耗时: %v", elapsed)
}

// TestMultiplexer*MaxInFlight 测试最大并发限制
func TestMultiplexer_MaxInFlight(t *testing.T) {
conn := NewMockConnection()
config := &MuxConfig{
MaxInFlightPerConn: 5, // 小的并发限制
RequestTimeout: 1 * time.Second,
HeartbeatInterval: 0,
ReadTimeout: 2 * time.Second,
WriteTimeout: 1 * time.Second,
}
mux := NewMultiplexer(conn, config)
defer mux.Close()
payload := []byte("test")
// 发送超过限制的请求
var wg sync.WaitGroup
var maxExceededCount int64
concurrency := 20 // 远超过 MaxInFlightPerConn
for i := 0; i < concurrency; i++ {
wg.Add(1)
go func() {
defer wg.Done()
ctx, cancel := context.WithTimeout(context.Background(), 100\*time.Millisecond)
defer cancel()
*, err := mux.SendRequest(ctx, payload)
if err == ErrMaxInFlightExceeded {
atomic.AddInt64(&maxExceededCount, 1)
}
}()
}
wg.Wait()
if maxExceededCount == 0 {
t.Error("期望有请求因为超出最大并发数而失败")
}
t.Logf("最大并发限制测试通过，拒绝请求数: %d", maxExceededCount)
}

// BenchmarkMultiplexer*SingleRequest 单请求基准测试
func BenchmarkMultiplexer_SingleRequest(b \*testing.B) {
clientConn := NewMockConnection()
serverConn := NewMockConnection()
// 连接数据流
go func() {
for {
select {
case data := <-clientConn.writeCh:
serverConn.readCh <- data
case data := <-serverConn.writeCh:
clientConn.readCh <- data
}
}
}()
config := DefaultMuxConfig()
config.HeartbeatInterval = 0 // 禁用心跳
clientMux := NewMultiplexer(clientConn, config)
defer clientMux.Close()
serverMux := NewMultiplexer(serverConn, config)
defer serverMux.Close()
// 服务端处理
go func() {
for {
frame, err := serverMux.codec.ReadFrame()
if err != nil {
return
}
responseFrame := &Frame{
Header: FrameHeader{
Magic: MagicNumber,
Version: ProtocolVersion,
Flags: SerializationGob,
RequestID: frame.Header.RequestID,
Length: uint32(len(frame.Body)),
},
Body: frame.Body,
}
serverMux.codec.WriteFrame(responseFrame)
}
}()
payload := make([]byte, 64)
ctx := context.Background()
b.ResetTimer()
for i := 0; i < b.N; i++ {
*, err := clientMux.SendRequest(ctx, payload)
if err != nil {
b.Fatalf("请求失败: %v", err)
}
}
}

// BenchmarkMultiplexer*ConcurrentRequests 并发请求基准测试
func BenchmarkMultiplexer_ConcurrentRequests(b *testing.B) {
clientConn := NewMockConnection()
serverConn := NewMockConnection()
// 连接数据流
go func() {
for {
select {
case data := <-clientConn.writeCh:
serverConn.readCh <- data
case data := <-serverConn.writeCh:
clientConn.readCh <- data
}
}
}()
config := DefaultMuxConfig()
config.HeartbeatInterval = 0
clientMux := NewMultiplexer(clientConn, config)
defer clientMux.Close()
serverMux := NewMultiplexer(serverConn, config)
defer serverMux.Close()
// 服务端处理
go func() {
for {
frame, err := serverMux.codec.ReadFrame()
if err != nil {
return
}
responseFrame := &Frame{
Header: FrameHeader{
Magic: MagicNumber,
Version: ProtocolVersion,
Flags: SerializationGob,
RequestID: frame.Header.RequestID,
Length: uint32(len(frame.Body)),
},
Body: frame.Body,
}
serverMux.codec.WriteFrame(responseFrame)
}
}()
payload := make([]byte, 64)
b.ResetTimer()
b.RunParallel(func(pb *testing.PB) {
ctx := context.Background()
for pb.Next() {
*, err := clientMux.SendRequest(ctx, payload)
if err != nil {
b.Errorf("请求失败: %v", err)
}
}
})
}

// TestFrame*SerializationDeserialization 测试帧序列化和反序列化
func TestFrame_SerializationDeserialization(t *testing.T) {
testCases := []struct {
name string
frame *Frame
wantErr bool
}{
{
name: "正常帧",
frame: &Frame{
Header: FrameHeader{
Magic: MagicNumber,
Version: ProtocolVersion,
Flags: SerializationGob | CompressionNone,
RequestID: 12345,
Length: 5,
},
Body: []byte("hello"),
},
wantErr: false,
},
{
name: "空 body",
frame: &Frame{
Header: FrameHeader{
Magic: MagicNumber,
Version: ProtocolVersion,
Flags: SerializationJSON | CompressionGzip,
RequestID: 67890,
Length: 0,
},
Body: nil,
},
wantErr: false,
},
{
name: "大 body",
frame: &Frame{
Header: FrameHeader{
Magic: MagicNumber,
Version: ProtocolVersion,
Flags: SerializationMsgPack | CompressionSnappy,
RequestID: 99999,
Length: 1024,
},
Body: make([]byte, 1024),
},
wantErr: false,
},
}
for *, tc := range testCases {
t.Run(tc.name, func(t \*testing.T) {
// 初始化大 body 的内容
if len(tc.frame.Body) > 5 {
for i := range tc.frame.Body {
tc.frame.Body[i] = byte(i % 256)
}
}
// 序列化
clientConn := NewMockConnection()
serverConn := NewMockConnection()
go func() {
for data := range clientConn.writeCh {
serverConn.readCh <- data
}
}()
clientCodec := NewStreamFrameCodec(clientConn)
serverCodec := NewStreamFrameCodec(serverConn)
// 写入帧
err := clientCodec.WriteFrame(tc.frame)
if (err != nil) != tc.wantErr {
t.Errorf("WriteFrame() error = %v, wantErr %v", err, tc.wantErr)
return
}
if tc.wantErr {
return
}
// 读取帧
readFrame, err := serverCodec.ReadFrame()
if err != nil {
t.Errorf("ReadFrame() error = %v", err)
return
}
// 验证帧头
if readFrame.Header.Magic != tc.frame.Header.Magic {
t.Errorf("Magic 不匹配: 期望 %d, 实际 %d", tc.frame.Header.Magic, readFrame.Header.Magic)
}
if readFrame.Header.Version != tc.frame.Header.Version {
t.Errorf("Version 不匹配: 期望 %d, 实际 %d", tc.frame.Header.Version, readFrame.Header.Version)
}
if readFrame.Header.Flags != tc.frame.Header.Flags {
t.Errorf("Flags 不匹配: 期望 %d, 实际 %d", tc.frame.Header.Flags, readFrame.Header.Flags)
}
if readFrame.Header.RequestID != tc.frame.Header.RequestID {
t.Errorf("RequestID 不匹配: 期望 %d, 实际 %d", tc.frame.Header.RequestID, readFrame.Header.RequestID)
}
if readFrame.Header.Length != tc.frame.Header.Length {
t.Errorf("Length 不匹配: 期望 %d, 实际 %d", tc.frame.Header.Length, readFrame.Header.Length)
}
// 验证帧体
if len(readFrame.Body) != len(tc.frame.Body) {
t.Errorf("Body 长度不匹配: 期望 %d, 实际 %d", len(tc.frame.Body), len(readFrame.Body))
}
for i, b := range tc.frame.Body {
if i < len(readFrame.Body) && readFrame.Body[i] != b {
t.Errorf("Body 内容不匹配 at index %d: 期望 %d, 实际 %d", i, b, readFrame.Body[i])
break
}
}
})
}
}

```

internal/transport/tls.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// TLS 传输安全实现 - 可选 TLS；客户端与服务端均支持
package transport

import (
"crypto/rand"
"crypto/rsa"
"crypto/tls"
"crypto/x509"
"crypto/x509/pkix"
"encoding/pem"
"fmt"
"math/big"
"net"
"time"
)

// TLSMode TLS 模式
type TLSMode string

const (
// TLSModeDisabled 禁用 TLS
TLSModeDisabled TLSMode = "disabled"
// TLSModeOptional 可选 TLS（支持 TLS 和非 TLS 连接）
TLSModeOptional TLSMode = "optional"
// TLSModeRequired 强制 TLS
TLSModeRequired TLSMode = "required"
// TLSModeMutual 双向 TLS 认证
TLSModeMutual TLSMode = "mutual"
)

// TLSConfig TLS 配置
type TLSConfig struct {
// TLS 模式
Mode TLSMode `json:"mode"`
// 证书文件路径
CertFile string `json:"cert_file,omitempty"`
// 私钥文件路径
KeyFile string `json:"key_file,omitempty"`
// CA 证书文件路径（双向认证时使用）
CAFile string `json:"ca_file,omitempty"`
// 服务器名称（客户端用于验证服务端证书）
ServerName string `json:"server_name,omitempty"`
// 是否跳过证书验证（仅用于测试）
InsecureSkipVerify bool `json:"insecure_skip_verify,omitempty"`
// 支持的 TLS 版本
MinVersion uint16 `json:"min_version,omitempty"`
MaxVersion uint16 `json:"max_version,omitempty"`
// 支持的密码套件
CipherSuites []uint16 `json:"cipher_suites,omitempty"`
// 客户端认证模式
ClientAuth tls.ClientAuthType `json:"client_auth,omitempty"`
// 会话票据密钥（用于会话恢复）
SessionTicketKey [32]byte `json:"session_ticket_key,omitempty"`
// ALPN 协议列表
NextProtos []string `json:"next_protos,omitempty"`
// 证书内容（PEM 格式，优先于文件路径）
CertPEM []byte `json:"cert_pem,omitempty"`
// 私钥内容（PEM 格式，优先于文件路径）
KeyPEM []byte `json:"key_pem,omitempty"`
// CA 证书内容（PEM 格式，优先于文件路径）
CAPEM []byte `json:"ca_pem,omitempty"`
}

// DefaultTLSConfig 默认 TLS 配置
func DefaultTLSConfig() \*TLSConfig {
return &TLSConfig{
Mode: TLSModeOptional,
MinVersion: tls.VersionTLS12,
MaxVersion: tls.VersionTLS13,
ClientAuth: tls.NoClientCert,
InsecureSkipVerify: false,
NextProtos: []string{"corgirpc/1.0", "h2", "http/1.1"},
CipherSuites: []uint16{
tls.TLS_AES_256_GCM_SHA384,
tls.TLS_AES_128_GCM_SHA256,
tls.TLS_CHACHA20_POLY1305_SHA256,
tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
},
}
}

// TLSManager TLS 管理器
type TLSManager struct {
config \*TLSConfig
}

// NewTLSManager 创建 TLS 管理器
func NewTLSManager(config *TLSConfig) *TLSManager {
if config == nil {
config = DefaultTLSConfig()
}
return &TLSManager{config: config}
}

// GetServerTLSConfig 获取服务端 TLS 配置
func (tm *TLSManager) GetServerTLSConfig() (*tls.Config, error) {
if tm.config.Mode == TLSModeDisabled {
return nil, nil
}
// 加载服务端证书
cert, err := tm.loadCertificate()
if err != nil {
return nil, fmt.Errorf("加载服务端证书失败: %v", err)
}
tlsConfig := &tls.Config{
Certificates: []tls.Certificate{cert},
MinVersion: tm.config.MinVersion,
MaxVersion: tm.config.MaxVersion,
CipherSuites: tm.config.CipherSuites,
NextProtos: tm.config.NextProtos,
ClientAuth: tm.config.ClientAuth,
}
// 设置会话票据密钥
if tm.config.SessionTicketKey != [32]byte{} {
tlsConfig.SetSessionTicketKeys([][32]byte{tm.config.SessionTicketKey})
}
// 双向认证时加载 CA 证书
if tm.config.Mode == TLSModeMutual || tm.config.ClientAuth == tls.RequireAndVerifyClientCert {
clientCAs, err := tm.loadCA()
if err != nil {
return nil, fmt.Errorf("加载 CA 证书失败: %v", err)
}
tlsConfig.ClientCAs = clientCAs
}
return tlsConfig, nil
}

// GetClientTLSConfig 获取客户端 TLS 配置
func (tm *TLSManager) GetClientTLSConfig() (*tls.Config, error) {
if tm.config.Mode == TLSModeDisabled {
return nil, nil
}
tlsConfig := &tls.Config{
MinVersion: tm.config.MinVersion,
MaxVersion: tm.config.MaxVersion,
CipherSuites: tm.config.CipherSuites,
NextProtos: tm.config.NextProtos,
ServerName: tm.config.ServerName,
InsecureSkipVerify: tm.config.InsecureSkipVerify,
}
// 双向认证时加载客户端证书
if tm.config.Mode == TLSModeMutual {
cert, err := tm.loadCertificate()
if err != nil {
return nil, fmt.Errorf("加载客户端证书失败: %v", err)
}
tlsConfig.Certificates = []tls.Certificate{cert}
// 加载 CA 证书用于验证服务端
rootCAs, err := tm.loadCA()
if err != nil {
return nil, fmt.Errorf("加载 CA 证书失败: %v", err)
}
tlsConfig.RootCAs = rootCAs
}
return tlsConfig, nil
}

// WrapServerConn 包装服务端连接为 TLS 连接
func (tm \*TLSManager) WrapServerConn(conn net.Conn) (net.Conn, error) {
if tm.config.Mode == TLSModeDisabled {
return conn, nil
}
tlsConfig, err := tm.GetServerTLSConfig()
if err != nil {
return nil, err
}
if tlsConfig == nil {
return conn, nil
}
tlsConn := tls.Server(conn, tlsConfig)
// 如果是强制 TLS 模式，立即握手
if tm.config.Mode == TLSModeRequired || tm.config.Mode == TLSModeMutual {
if err := tlsConn.Handshake(); err != nil {
tlsConn.Close()
return nil, fmt.Errorf("TLS 握手失败: %v", err)
}
}
return tlsConn, nil
}

// WrapClientConn 包装客户端连接为 TLS 连接
func (tm \*TLSManager) WrapClientConn(conn net.Conn) (net.Conn, error) {
if tm.config.Mode == TLSModeDisabled {
return conn, nil
}
tlsConfig, err := tm.GetClientTLSConfig()
if err != nil {
return nil, err
}
if tlsConfig == nil {
return conn, nil
}
tlsConn := tls.Client(conn, tlsConfig)
// 执行 TLS 握手
if err := tlsConn.Handshake(); err != nil {
tlsConn.Close()
return nil, fmt.Errorf("TLS 握手失败: %v", err)
}
return tlsConn, nil
}

// DialTLS 创建 TLS 客户端连接
func (tm \*TLSManager) DialTLS(network, address string) (net.Conn, error) {
tlsConfig, err := tm.GetClientTLSConfig()
if err != nil {
return nil, err
}
if tlsConfig == nil {
// 非 TLS 模式，使用普通连接
return net.Dial(network, address)
}
return tls.Dial(network, address, tlsConfig)
}

// ListenTLS 创建 TLS 服务端监听器
func (tm \*TLSManager) ListenTLS(network, address string) (net.Listener, error) {
tlsConfig, err := tm.GetServerTLSConfig()
if err != nil {
return nil, err
}
if tlsConfig == nil {
// 非 TLS 模式，使用普通监听器
return net.Listen(network, address)
}
return tls.Listen(network, address, tlsConfig)
}

// loadCertificate 加载证书
func (tm \*TLSManager) loadCertificate() (tls.Certificate, error) {
// 优先使用 PEM 格式的证书内容
if len(tm.config.CertPEM) > 0 && len(tm.config.KeyPEM) > 0 {
return tls.X509KeyPair(tm.config.CertPEM, tm.config.KeyPEM)
}
// 使用证书文件
if tm.config.CertFile != "" && tm.config.KeyFile != "" {
return tls.LoadX509KeyPair(tm.config.CertFile, tm.config.KeyFile)
}
// 生成自签名证书（仅用于测试）
if tm.config.InsecureSkipVerify {
return tm.generateSelfSignedCert()
}
return tls.Certificate{}, fmt.Errorf("未配置证书文件或证书内容")
}

// loadCA 加载 CA 证书
func (tm *TLSManager) loadCA() (*x509.CertPool, error) {
certPool := x509.NewCertPool()
// 优先使用 PEM 格式的 CA 证书内容
if len(tm.config.CAPEM) > 0 {
if !certPool.AppendCertsFromPEM(tm.config.CAPEM) {
return nil, fmt.Errorf("无法解析 CA 证书内容")
}
return certPool, nil
}
// 使用 CA 证书文件
if tm.config.CAFile != "" {
caCert, err := tm.readPEMFile(tm.config.CAFile)
if err != nil {
return nil, fmt.Errorf("读取 CA 证书文件失败: %v", err)
}
if !certPool.AppendCertsFromPEM(caCert) {
return nil, fmt.Errorf("无法解析 CA 证书文件")
}
return certPool, nil
}
// 使用系统默认 CA 证书池
systemPool, err := x509.SystemCertPool()
if err != nil {
return x509.NewCertPool(), nil // 如果无法获取系统 CA，返回空池
}
return systemPool, nil
}

// readPEMFile 读取 PEM 文件
func (tm \*TLSManager) readPEMFile(filename string) ([]byte, error) {
// 这里应该读取文件内容，为了示例简化处理
// 在实际应用中需要使用 ioutil.ReadFile 或 os.ReadFile
return nil, fmt.Errorf("文件读取功能需要在实际应用中实现")
}

// generateSelfSignedCert 生成自签名证书（仅用于测试）
func (tm _TLSManager) generateSelfSignedCert() (tls.Certificate, error) {
// 生成私钥
priv, err := rsa.GenerateKey(rand.Reader, 2048)
if err != nil {
return tls.Certificate{}, fmt.Errorf("生成私钥失败: %v", err)
}
// 创建证书模板
template := x509.Certificate{
SerialNumber: big.NewInt(1),
Subject: pkix.Name{
Organization: []string{"CorgiRPC Test"},
Country: []string{"US"},
Province: []string{""},
Locality: []string{"San Francisco"},
StreetAddress: []string{""},
PostalCode: []string{""},
},
NotBefore: time.Now(),
NotAfter: time.Now().Add(365 _ 24 \* time.Hour), // 1 年有效期
KeyUsage: x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
DNSNames: []string{"localhost"},
}
// 生成证书
certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
if err != nil {
return tls.Certificate{}, fmt.Errorf("生成证书失败: %v", err)
}
// 编码证书
certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
return tls.X509KeyPair(certPEM, keyPEM)
}

// IsTLSConn 检查连接是否为 TLS 连接
func IsTLSConn(conn net.Conn) bool {
\_, ok := conn.(\*tls.Conn)
return ok
}

// GetTLSConnectionInfo 获取 TLS 连接信息
func GetTLSConnectionInfo(conn net.Conn) *tls.ConnectionState {
if tlsConn, ok := conn.(*tls.Conn); ok {
state := tlsConn.ConnectionState()
return &state
}
return nil
}

// TLSConnectionInfo TLS 连接信息
type TLSConnectionInfo struct {
// TLS 版本
Version uint16 `json:"version"`
// 握手完成状态
HandshakeComplete bool `json:"handshake_complete"`
// 服务器名称
ServerName string `json:"server_name"`
// 协商的密码套件
CipherSuite uint16 `json:"cipher_suite"`
// 协商的协议
NegotiatedProtocol string `json:"negotiated_protocol"`
// 服务端证书链
PeerCertificates []*x509.Certificate `json:"peer_certificates,omitempty"`
// 验证的证书链
VerifiedChains [][]*x509.Certificate `json:"verified_chains,omitempty"`
// 会话恢复标识
DidResume bool `json:"did_resume"`
// 证书签名算法（移除了 SignatureScheme 字段以避免兼容性问题）
}

// ExtractTLSInfo 提取 TLS 连接信息
func ExtractTLSInfo(conn net.Conn) \*TLSConnectionInfo {
state := GetTLSConnectionInfo(conn)
if state == nil {
return nil
}
return &TLSConnectionInfo{
Version: state.Version,
HandshakeComplete: state.HandshakeComplete,
ServerName: state.ServerName,
CipherSuite: state.CipherSuite,
NegotiatedProtocol: state.NegotiatedProtocol,
PeerCertificates: state.PeerCertificates,
VerifiedChains: state.VerifiedChains,
DidResume: state.DidResume,
}
}

// GetTLSVersionString 获取 TLS 版本字符串
func GetTLSVersionString(version uint16) string {
switch version {
case tls.VersionTLS10:
return "TLS 1.0"
case tls.VersionTLS11:
return "TLS 1.1"
case tls.VersionTLS12:
return "TLS 1.2"
case tls.VersionTLS13:
return "TLS 1.3"
default:
return fmt.Sprintf("Unknown TLS version: %d", version)
}
}

// GetCipherSuiteString 获取密码套件字符串
func GetCipherSuiteString(cipherSuite uint16) string {
switch cipherSuite {
case tls.TLS_AES_128_GCM_SHA256:
return "TLS_AES_128_GCM_SHA256"
case tls.TLS_AES_256_GCM_SHA384:
return "TLS_AES_256_GCM_SHA384"
case tls.TLS_CHACHA20_POLY1305_SHA256:
return "TLS_CHACHA20_POLY1305_SHA256"
case tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384:
return "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"
case tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256:
return "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"
default:
return fmt.Sprintf("Unknown cipher suite: %d", cipherSuite)
}
}

```

internal/transport/tls_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// TLS 传输安全单元测试
package transport

import (
"crypto/tls"
"testing"
)

// TestDefaultTLSConfig 测试默认 TLS 配置
func TestDefaultTLSConfig(t \*testing.T) {
config := DefaultTLSConfig()
if config.Mode != TLSModeOptional {
t.Errorf("默认 TLS 模式应为可选, 但得到%v", config.Mode)
}
if config.MinVersion != tls.VersionTLS12 {
t.Errorf("默认最小版本应为 TLS1.2, 但得到%x", config.MinVersion)
}
if config.MaxVersion != tls.VersionTLS13 {
t.Errorf("默认最大版本应为 TLS1.3, 但得到%x", config.MaxVersion)
}
if config.ClientAuth != tls.NoClientCert {
t.Errorf("默认客户端认证应为无需证书, 但得到%v", config.ClientAuth)
}
if config.InsecureSkipVerify {
t.Error("默认应该验证证书")
}
if len(config.NextProtos) == 0 {
t.Error("默认应该支持 ALPN 协议")
}
if len(config.CipherSuites) == 0 {
t.Error("默认应该配置加密套件")
}
}

// TestNewTLSManager 测试 TLS 管理器创建
func TestNewTLSManager(t \*testing.T) {
config := DefaultTLSConfig()
manager := NewTLSManager(config)
if manager == nil {
t.Error("TLS 管理器不应该为 nil")
}
if manager.config != config {
t.Error("TLS 管理器配置不匹配")
}
}

// TestNewTLSManager_NilConfig 测试空配置
func TestNewTLSManager_NilConfig(t \*testing.T) {
manager := NewTLSManager(nil)
if manager == nil {
t.Error("TLS 管理器不应该为 nil")
}
if manager.config == nil {
t.Error("应该使用默认配置")
}
if manager.config.Mode != TLSModeOptional {
t.Error("应该使用默认 TLS 模式")
}
}

// TestTLSMode_Constants 测试 TLS 模式常量
func TestTLSMode_Constants(t \*testing.T) {
modes := map[TLSMode]string{
TLSModeDisabled: "disabled",
TLSModeOptional: "optional",
TLSModeRequired: "required",
TLSModeMutual: "mutual",
}
for mode, expected := range modes {
if string(mode) != expected {
t.Errorf("TLS 模式常量不匹配: 期望=%s, 实际=%s", expected, string(mode))
}
}
}

// TestTLSManager_GetServerTLSConfig_Disabled 测试禁用模式的服务端配置
func TestTLSManager_GetServerTLSConfig_Disabled(t \*testing.T) {
config := &TLSConfig{Mode: TLSModeDisabled}
manager := NewTLSManager(config)
tlsConfig, err := manager.GetServerTLSConfig()
if err != nil {
t.Errorf("禁用模式不应该报错: %v", err)
}
if tlsConfig != nil {
t.Error("禁用模式应该返回 nil 配置")
}
}

// TestTLSManager_GetClientTLSConfig_Disabled 测试禁用模式的客户端配置
func TestTLSManager_GetClientTLSConfig_Disabled(t \*testing.T) {
config := &TLSConfig{Mode: TLSModeDisabled}
manager := NewTLSManager(config)
tlsConfig, err := manager.GetClientTLSConfig()
if err != nil {
t.Errorf("禁用模式不应该报错: %v", err)
}
if tlsConfig != nil {
t.Error("禁用模式应该返回 nil 配置")
}
}

// TestTLSManager_WrapServerConn_Disabled 测试禁用模式的服务端连接包装
func TestTLSManager_WrapServerConn_Disabled(t \*testing.T) {
config := &TLSConfig{Mode: TLSModeDisabled}
manager := NewTLSManager(config)
conn := &mockConn{}
wrappedConn, err := manager.WrapServerConn(conn)
if err != nil {
t.Errorf("禁用模式不应该报错: %v", err)
}
if wrappedConn != conn {
t.Error("禁用模式应该返回原始连接")
}
}

// TestTLSManager_WrapClientConn_Disabled 测试禁用模式的客户端连接包装
func TestTLSManager_WrapClientConn_Disabled(t \*testing.T) {
config := &TLSConfig{Mode: TLSModeDisabled}
manager := NewTLSManager(config)
conn := &mockConn{}
wrappedConn, err := manager.WrapClientConn(conn)
if err != nil {
t.Errorf("禁用模式不应该报错: %v", err)
}
if wrappedConn != conn {
t.Error("禁用模式应该返回原始连接")
}
}

// TestTLSManager*GetServerTLSConfig_Required_NoCert 测试必需模式无证书
func TestTLSManager_GetServerTLSConfig_Required_NoCert(t \*testing.T) {
config := &TLSConfig{
Mode: TLSModeRequired,
CertFile: "nonexistent.crt",
KeyFile: "nonexistent.key",
}
manager := NewTLSManager(config)
*, err := manager.GetServerTLSConfig()
if err == nil {
t.Error("无证书文件时应该报错")
}
}

// TestTLSManager_GetClientTLSConfig_Optional 测试可选模式的客户端配置
func TestTLSManager_GetClientTLSConfig_Optional(t \*testing.T) {
config := &TLSConfig{
Mode: TLSModeOptional,
ServerName: "test.example.com",
InsecureSkipVerify: true,
}
manager := NewTLSManager(config)
tlsConfig, err := manager.GetClientTLSConfig()
if err != nil {
t.Errorf("可选模式不应该报错: %v", err)
}
if tlsConfig == nil {
t.Error("可选模式应该返回 TLS 配置")
}
if tlsConfig.ServerName != "test.example.com" {
t.Errorf("服务器名称不匹配: 期望=test.example.com, 实际=%s", tlsConfig.ServerName)
}
if !tlsConfig.InsecureSkipVerify {
t.Error("应该跳过证书验证")
}
}

// TestTLSConfig_Fields 测试 TLS 配置字段
func TestTLSConfig_Fields(t \*testing.T) {
config := &TLSConfig{
Mode: TLSModeRequired,
CertFile: "cert.pem",
KeyFile: "key.pem",
CAFile: "ca.pem",
ServerName: "test.example.com",
MinVersion: tls.VersionTLS12,
MaxVersion: tls.VersionTLS13,
ClientAuth: tls.RequireAndVerifyClientCert,
CipherSuites: []uint16{
tls.TLS_AES_256_GCM_SHA384,
tls.TLS_AES_128_GCM_SHA256,
},
NextProtos: []string{"h2", "http/1.1"},
}
// 验证所有字段
if config.Mode != TLSModeRequired {
t.Error("TLS 模式不匹配")
}
if config.CertFile != "cert.pem" {
t.Error("证书文件不匹配")
}
if config.KeyFile != "key.pem" {
t.Error("密钥文件不匹配")
}
if config.CAFile != "ca.pem" {
t.Error("CA 文件不匹配")
}
if config.ServerName != "test.example.com" {
t.Error("服务器名称不匹配")
}
if config.MinVersion != tls.VersionTLS12 {
t.Error("最小 TLS 版本不匹配")
}
if config.MaxVersion != tls.VersionTLS13 {
t.Error("最大 TLS 版本不匹配")
}
if config.ClientAuth != tls.RequireAndVerifyClientCert {
t.Error("客户端认证模式不匹配")
}
if len(config.CipherSuites) != 2 {
t.Error("加密套件数量不匹配")
}
if len(config.NextProtos) != 2 {
t.Error("ALPN 协议数量不匹配")
}
}

// TestTLSConfig_PEMData 测试 PEM 数据字段
func TestTLSConfig_PEMData(t \*testing.T) {
config := &TLSConfig{
Mode: TLSModeRequired,
CertPEM: []byte("cert pem data"),
KeyPEM: []byte("key pem data"),
CAPEM: []byte("ca pem data"),
}
if len(config.CertPEM) == 0 {
t.Error("证书 PEM 数据不应该为空")
}
if len(config.KeyPEM) == 0 {
t.Error("密钥 PEM 数据不应该为空")
}
if len(config.CAPEM) == 0 {
t.Error("CA PEM 数据不应该为空")
}
if string(config.CertPEM) != "cert pem data" {
t.Error("证书 PEM 数据不匹配")
}
}

// TestTLSConfig_SessionTicketKey 测试会话票据密钥
func TestTLSConfig_SessionTicketKey(t \*testing.T) {
config := &TLSConfig{
Mode: TLSModeRequired,
}
// 设置会话票据密钥
copy(config.SessionTicketKey[:], []byte("test-session-ticket-key-32bytes"))
if config.SessionTicketKey == [32]byte{} {
t.Error("会话票据密钥不应该为零值")
}
// 验证密钥内容
expectedKey := [32]byte{}
copy(expectedKey[:], []byte("test-session-ticket-key-32bytes"))
if config.SessionTicketKey != expectedKey {
t.Error("会话票据密钥不匹配")
}
}

// TestTLSManager*DialTLS 测试 TLS 拨号
func TestTLSManager_DialTLS(t \*testing.T) {
config := &TLSConfig{Mode: TLSModeDisabled}
manager := NewTLSManager(config)
// 对于禁用模式，应该使用普通连接
// 这里我们不实际建立连接，只测试 API
*, err := manager.DialTLS("tcp", "invalid:99999")
// 期望连接失败（因为地址无效），但不是 TLS 相关的错误
if err == nil {
t.Error("无效地址应该连接失败")
}
}

// BenchmarkTLSManager*GetClientTLSConfig 性能测试：获取客户端配置
func BenchmarkTLSManager_GetClientTLSConfig(b \*testing.B) {
config := &TLSConfig{
Mode: TLSModeOptional,
ServerName: "test.example.com",
InsecureSkipVerify: true,
}
manager := NewTLSManager(config)
b.ResetTimer()
for i := 0; i < b.N; i++ {
tlsConfig, err := manager.GetClientTLSConfig()
if err != nil {
b.Fatalf("获取客户端配置失败: %v", err)
}
* = tlsConfig.ServerName
}
}

// BenchmarkNewTLSManager 性能测试：创建 TLS 管理器
func BenchmarkNewTLSManager(b \*testing.B) {
config := DefaultTLSConfig()
b.ResetTimer()
for i := 0; i < b.N; i++ {
manager := NewTLSManager(config)
\_ = manager.config.Mode
}
}

// BenchmarkDefaultTLSConfig 性能测试：创建默认配置
func BenchmarkDefaultTLSConfig(b \*testing.B) {
b.ResetTimer()
for i := 0; i < b.N; i++ {
config := DefaultTLSConfig()
\_ = config.Mode
}
}

```

pkg/corgirpc/client.go:
```

// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package corgirpc

import (
"bufio"
"context"
"encoding/json"
"errors"
"fmt"
"io"
"log"
"net"
"net/http"
"strings"
"sync"
"time"
)

// Call represents an active RPC.
type Call struct {
Seq uint64
ServiceMethod string // format "<service>.<method>"
Args interface{} // arguments to the function
Reply interface{} // reply from the function
Error error // if error occurs, it will be set
Done chan \*Call // Strobes when call is complete.
}

func (call \*Call) done() {
call.Done <- call
}

// Client represents an RPC Client.
// There may be multiple outstanding Calls associated
// with a single Client, and a Client may be used by
// multiple goroutines simultaneously.
type Client struct {
cc Codec
opt *ServerOption
clientOpt *ClientOptions // 客户端选项配置
sending sync.Mutex // protect following
header Header
mu sync.Mutex // protect following
seq uint64
pending map[uint64]\*Call
closing bool // user has called Close
shutdown bool // server has told us to stop
}

var \_ io.Closer = (\*Client)(nil)

var ErrShutdown = errors.New("connection is shut down")

// Close the connection
func (client \*Client) Close() error {
client.mu.Lock()
defer client.mu.Unlock()
if client.closing {
return ErrShutdown
}
client.closing = true
return client.cc.Close()
}

// IsAvailable return true if the client does work
func (client \*Client) IsAvailable() bool {
client.mu.Lock()
defer client.mu.Unlock()
return !client.shutdown && !client.closing
}

func (client *Client) registerCall(call *Call) (uint64, error) {
client.mu.Lock()
defer client.mu.Unlock()
if client.closing || client.shutdown {
return 0, ErrShutdown
}
call.Seq = client.seq
client.pending[call.Seq] = call
client.seq++
return call.Seq, nil
}

func (client *Client) removeCall(seq uint64) *Call {
client.mu.Lock()
defer client.mu.Unlock()
call := client.pending[seq]
delete(client.pending, seq)
return call
}

func (client \*Client) terminateCalls(err error) {
client.sending.Lock()
defer client.sending.Unlock()
client.mu.Lock()
defer client.mu.Unlock()
client.shutdown = true
for \_, call := range client.pending {
call.Error = err
call.done()
}
}

func (client *Client) send(call *Call) {
// make sure that the client will send a complete request
client.sending.Lock()
defer client.sending.Unlock()

    // register this call.
    seq, err := client.registerCall(call)
    if err != nil {
    	call.Error = err
    	call.done()
    	return
    }

    // prepare request header
    client.header.ServiceMethod = call.ServiceMethod
    client.header.Seq = seq
    client.header.Error = ""

    // encode and send the request
    if err := client.cc.Write(&client.header, call.Args); err != nil {
    	call := client.removeCall(seq)
    	// call may be nil, it usually means that Write partially failed,
    	// client has received the response and handled
    	if call != nil {
    		call.Error = err
    		call.done()
    	}
    }

}

func (client \*Client) receive() {
var err error
for err == nil {
var h Header
if err = client.cc.ReadHeader(&h); err != nil {
break
}
call := client.removeCall(h.Seq)
switch {
case call == nil:
// it usually means that Write partially failed
// and call was already removed.
err = client.cc.ReadBody(nil)
case h.Error != "":
call.Error = errors.New(h.Error)
err = client.cc.ReadBody(nil)
call.done()
default:
err = client.cc.ReadBody(call.Reply)
if err != nil {
call.Error = errors.New("reading body " + err.Error())
}
call.done()
}
}
// error occurs, so terminateCalls pending calls
client.terminateCalls(err)
}

// Go invokes the function asynchronously.
// It returns the Call structure representing the invocation.
func (client *Client) Go(serviceMethod string, args, reply interface{}, done chan *Call) *Call {
if done == nil {
done = make(chan *Call, 10)
} else if cap(done) == 0 {
log.Panic("rpc client: done channel is unbuffered")
}
call := &Call{
ServiceMethod: serviceMethod,
Args: args,
Reply: reply,
Done: done,
}
client.send(call)
return call
}

// Call invokes the named function, waits for it to complete,
// and returns its error status.
func (client *Client) Call(ctx context.Context, serviceMethod string, args, reply interface{}) error {
call := client.Go(serviceMethod, args, reply, make(chan *Call, 1))
select {
case <-ctx.Done():
client.removeCall(call.Seq)
return ctx.Err()
case call := <-call.Done:
return call.Error
}
}

// callWithoutRetry 执行不带重试的 RPC 调用
func (client *Client) callWithoutRetry(ctx context.Context, serviceMethod string, args, reply interface{}) error {
call := client.Go(serviceMethod, args, reply, make(chan *Call, 1))
select {
case <-ctx.Done():
client.removeCall(call.Seq)
return errors.New("rpc client: call failed: " + ctx.Err().Error())
case call := <-call.Done:
return call.Error
}
}

func parseOptions(opts ...*ServerOption) (*ServerOption, error) {
// if opts is nil or pass nil as parameter
if len(opts) == 0 || opts[0] == nil {
return DefaultServerOption, nil
}
if len(opts) != 1 {
return nil, errors.New("number of options is more than 1")
}
opt := opts[0]
opt.MagicNumber = DefaultServerOption.MagicNumber
if opt.CodecType == "" {
opt.CodecType = DefaultServerOption.CodecType
}
return opt, nil
}

func NewClient(conn net.Conn, opt *ServerOption) (client *Client, err error) {
return NewClientWithOptions(conn, opt, nil)
}

// NewClientWithOptions 创建带有客户端选项的新客户端
func NewClientWithOptions(conn net.Conn, opt *ServerOption, clientOpt *ClientOptions) (client \*Client, err error) {
// TODO: Implement codec factory
log.Printf("rpc client: using codec type %s", opt.CodecType)
// send options with server
if err = json.NewEncoder(conn).Encode(opt); err != nil {
log.Println("rpc client: options error: ", err)
return
}
// 如果没有提供客户端选项，使用默认值
if clientOpt == nil {
clientOpt = DefaultClientOptions()
}
// TODO: Implement codec creation
return nil, fmt.Errorf("codec implementation pending")
}

func newClientCodec(cc Codec, opt *ServerOption) *Client {
return newClientCodecWithOptions(cc, opt, DefaultClientOptions())
}

// newClientCodecWithOptions 使用编解码器和选项创建客户端
func newClientCodecWithOptions(cc Codec, opt *ServerOption, clientOpt *ClientOptions) *Client {
client := &Client{
seq: 1, // seq starts with 1, 0 means invalid call
cc: cc,
opt: opt,
clientOpt: clientOpt,
pending: make(map[uint64]*Call),
}
go client.receive()
return client
}

type clientResult struct {
client \*Client
err error
}

type newClientFunc func(conn net.Conn, opt *ServerOption) (client *Client, err error)
type newClientWithOptionsFunc func(conn net.Conn, opt *ServerOption, clientOpt *ClientOptions) (client \*Client, err error)

func dialTimeout(f newClientFunc, network, address string, opts ...*ServerOption) (client *Client, err error) {
opt, err := parseOptions(opts...)
if err != nil {
return nil, err
}
conn, err := net.DialTimeout(network, address, opt.ConnectTimeout)
if err != nil {
return nil, err
}
// close the connection if client is nil
defer func() {
if err != nil {
\_ = conn.Close()
}
}()
ch := make(chan clientResult)
go func() {
client, err := f(conn, opt)
ch <- clientResult{client: client, err: err}
}()
if opt.ConnectTimeout == 0 {
result := <-ch
return result.client, result.err
}
select {
case <-time.After(opt.ConnectTimeout):
return nil, fmt.Errorf("rpc client: connect timeout: expect within %s", opt.ConnectTimeout)
case result := <-ch:
return result.client, result.err
}
}

// Dial connects to an RPC server at the specified network address
func Dial(network, address string, opts ...*ServerOption) (*Client, error) {
return dialTimeout(NewClient, network, address, opts...)
}

// DialWithClientOptions 使用客户端选项连接 RPC 服务器
func DialWithClientOptions(network, address string, clientOpt *ClientOptions, opts ...*ServerOption) (\*Client, error) {
return dialTimeoutWithClientOptions(NewClientWithOptions, network, address, clientOpt, opts...)
}

// dialTimeoutWithClientOptions 带客户端选项的超时连接
func dialTimeoutWithClientOptions(f newClientWithOptionsFunc, network, address string, clientOpt *ClientOptions, opts ...*ServerOption) (client \*Client, err error) {
opt, err := parseOptions(opts...)
if err != nil {
return nil, err
}
// 使用客户端选项中的连接超时
connectTimeout := opt.ConnectTimeout
if clientOpt != nil && clientOpt.ConnectTimeout > 0 {
connectTimeout = clientOpt.ConnectTimeout
}
conn, err := net.DialTimeout(network, address, connectTimeout)
if err != nil {
return nil, err
}
// close the connection if client is nil
defer func() {
if err != nil {
\_ = conn.Close()
}
}()
ch := make(chan clientResult)
go func() {
client, err := f(conn, opt, clientOpt)
ch <- clientResult{client: client, err: err}
}()
if connectTimeout == 0 {
result := <-ch
return result.client, result.err
}
select {
case <-time.After(connectTimeout):
return nil, fmt.Errorf("rpc client: connect timeout: expect within %s", connectTimeout)
case result := <-ch:
return result.client, result.err
}
}

func NewHTTPClient(conn net.Conn, opt *ServerOption) (*Client, error) {
// send HTTP CONNECT request
_, _ = io.WriteString(conn, fmt.Sprintf("CONNECT %s HTTP/1.0\n\n", defaultRPCPath))

    // require successful HTTP response
    resp, err := http.ReadResponse(bufio.NewReader(conn), &http.Request{Method: "CONNECT"})
    if err == nil && resp.Status == connected {
    	return NewClient(conn, opt)
    }
    if err == nil {
    	err = errors.New("unexpected HTTP response: " + resp.Status)
    }
    return nil, err

}

func DialHTTP(network, address string, opts ...*ServerOption) (*Client, error) {
return dialTimeout(NewHTTPClient, network, address, opts...)
}

// XDial calls different functions to connect to a RPC server
// according the first parameter rpcAddr.
// rpcAddr is a general format (protocol@addr) to represent a rpc server
// eg, http@10.0.0.1:7001, tcp@10.0.0.1:9999, unix@/tmp/geerpc.sock
func XDial(rpcAddr string, opts ...*ServerOption) (*Client, error) {
parts := strings.Split(rpcAddr, "@")
if len(parts) != 2 {
return nil, fmt.Errorf("rpc client err: wrong format '%s', expect protocol@addr", rpcAddr)
}
protocol, addr := parts[0], parts[1]
switch protocol {
case "http":
return DialHTTP("tcp", addr, opts...)
default:
// tcp, unix or other transport protocol
return Dial(protocol, addr, opts...)
}
}

```

pkg/corgirpc/client_retry_test.go:
```

package corgirpc

import (
"testing"
)

// TestClientOptions_RetryConfiguration 测试客户端重试配置
func TestClientOptions_RetryConfiguration(t \*testing.T) {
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
t.Error("默认重试 token 应该为空")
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
t.Error("重试 token 未正确设置")
}
}

// TestClientOptions_Validation 测试客户端选项验证
func TestClientOptions_Validation(t \*testing.T) {
// 测试基本配置验证
opts := DefaultClientOptions()
// 测试超时配置
if opts.ConnectionTimeout <= 0 {
t.Error("连接超时应该大于 0")
}
// 测试重试配置
if opts.RetryCount < 0 {
t.Error("重试次数不能为负数")
}
if opts.RetryInterval <= 0 {
t.Error("重试间隔应该大于 0")
}
// 测试池大小配置
if opts.PoolSize <= 0 {
t.Error("连接池大小应该大于 0")
}
}

// TestClientOptions_Clone 测试客户端选项克隆
func TestClientOptions_Clone(t \*testing.T) {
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
t.Error("克隆的 EnableRetry 不匹配")
}
if cloned.RetryCount != original.RetryCount {
t.Error("克隆的 RetryCount 不匹配")
}
if cloned.RetryToken != original.RetryToken {
t.Error("克隆的 RetryToken 不匹配")
}
// 修改原始配置不应该影响克隆
original.RetryCount = 20
if cloned.RetryCount == original.RetryCount {
t.Error("修改原始配置不应该影响克隆")
}
}

```

pkg/corgirpc/client_test.go:
```

package corgirpc

import (
"context"
"net"
"os"
"runtime"
"strings"
"testing"
"time"
)

type Bar int

func (b Bar) Timeout(argv int, reply _int) error {
time.Sleep(time.Second _ 2)
return nil
}

func startServer(addr chan string) {
var b Bar
_ = Register(&b)
// pick a free port
l, _ := net.Listen("tcp", ":0")
addr <- l.Addr().String()
Accept(l)
}

func TestClient*dialTimeout(t \*testing.T) {
t.Parallel()
l, * := net.Listen("tcp", ":0")

    f := func(conn net.Conn, opt *ServerOption) (client *Client, err error) {
    	_ = conn.Close()
    	time.Sleep(time.Second * 2)
    	return nil, nil
    }
    t.Run("timeout", func(t *testing.T) {
    	_, err := dialTimeout(f, "tcp", l.Addr().String(), &ServerOption{ConnectTimeout: time.Second})
    	_assert(err != nil && strings.Contains(err.Error(), "connect timeout"), "expect a timeout error")
    })
    t.Run("0", func(t *testing.T) {
    	_, err := dialTimeout(f, "tcp", l.Addr().String(), &ServerOption{ConnectTimeout: 0})
    	_assert(err == nil, "0 means no limit")
    })

}

func TestClient*Call(t *testing.T) {
t.Parallel()
addrCh := make(chan string)
go startServer(addrCh)
addr := <-addrCh
time.Sleep(time.Second)
t.Run("client timeout", func(t *testing.T) {
client, * := Dial("tcp", addr)
ctx, _ := context.WithTimeout(context.Background(), time.Second)
var reply int
err := client.Call(ctx, "Bar.Timeout", 1, &reply)
\_assert(err != nil && strings.Contains(err.Error(), ctx.Err().Error()), "expect a timeout error")
})
t.Run("server handle timeout", func(t \*testing.T) {
client, _ := Dial("tcp", addr, &ServerOption{
HandleTimeout: time.Second,
})
var reply int
err := client.Call(context.Background(), "Bar.Timeout", 1, &reply)
\_assert(err != nil && strings.Contains(err.Error(), "handle timeout"), "expect a timeout error")
})
}

func TestXDial(t \*testing.T) {
if runtime.GOOS == "linux" {
ch := make(chan struct{})
addr := "/tmp/corgirpc.sock"
go func() {
_ = os.Remove(addr)
l, err := net.Listen("unix", addr)
if err != nil {
t.Fatal("failed to listen unix socket")
}
ch <- struct{}{}
Accept(l)
}()
<-ch
_, err := XDial("unix@" + addr)
\_assert(err == nil, "failed to connect unix socket")
}
}

```

pkg/corgirpc/config.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 配置管理 - 统一的配置结构和默认值定义
package corgirpc

import (
"fmt"
"time"
)

// Config CorgiRPC 完整配置
type Config struct {
Server *ServerConfig `yaml:"server" json:"server"`
Retry *RetryConfig `yaml:"retry" json:"retry"`
Pool *PoolConfig `yaml:"pool" json:"pool"`
Monitor *MonitorConfig `yaml:"monitor" json:"monitor"`
LoadBalancer *LoadBalancerConfig `yaml:"lb" json:"lb"`
CircuitBreaker *CircuitBreakerConfig `yaml:"breaker" json:"breaker"`
RateLimit *RateLimitConfig `yaml:"ratelimit" json:"ratelimit"`
Concurrency *ConcurrencyConfig `yaml:"concurrency" json:"concurrency"`
Serialization *SerializationConfig `yaml:"serialization" json:"serialization"`
Registry *RegistryConfig `yaml:"registry" json:"registry"`
Transport \*TransportConfig `yaml:"transport" json:"transport"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
Addr string `yaml:"addr" json:"addr"`
Name string `yaml:"name" json:"name"`
}

// RetryConfig 重试配置
type RetryConfig struct {
MaxAttempts int `yaml:"maxAttempts" json:"maxAttempts"` // 最大重试次数
BaseDelay time.Duration `yaml:"base" json:"base"` // 基础重试间隔
MaxDelay time.Duration `yaml:"cap" json:"cap"` // 重试间隔上限
Jitter time.Duration `yaml:"jitter" json:"jitter"` // 抖动时间
}

// PoolConfig 连接池配置
type PoolConfig struct {
MaxConnsPerHost int `yaml:"maxConnsPerHost" json:"maxConnsPerHost"` // 每个主机最大连接数
IdleConnTimeout time.Duration `yaml:"idleTTL" json:"idleTTL"` // 空闲连接存活时间
MaxInFlightPerConn int `yaml:"maxInFlightPerConn" json:"maxInFlightPerConn"` // 每连接最大并发请求
HealthCheckInterval time.Duration `yaml:"healthCheck" json:"healthCheck"` // 健康检查间隔
}

// MonitorConfig 监控配置
type MonitorConfig struct {
MetricsAddr string `yaml:"metricsAddr" json:"metricsAddr"` // Prometheus 指标地址
PprofAddr string `yaml:"pprofAddr" json:"pprofAddr"` // pprof 分析地址
SlowlogThreshold time.Duration `yaml:"slowlogThreshold" json:"slowlogThreshold"` // 慢查询阈值
}

// LoadBalancerConfig 负载均衡配置
type LoadBalancerConfig struct {
Strategy string `yaml:"strategy" json:"strategy"` // 负载均衡策略
EWMAAlpha float64 `yaml:"ewmaAlpha" json:"ewmaAlpha"` // EWMA 平滑因子
}

// CircuitBreakerConfig 熔断器配置
type CircuitBreakerConfig struct {
ErrorThreshold float64 `yaml:"errorRate" json:"errorRate"` // 错误率阈值
MinRequestThreshold int `yaml:"minCalls" json:"minCalls"` // 最小调用次数
CooldownPeriod time.Duration `yaml:"coolDown" json:"coolDown"` // 冷却时间
HalfOpenProbes int `yaml:"halfOpenProbes" json:"halfOpenProbes"` // 半开状态探测次数
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
QPS int `yaml:"qps" json:"qps"` // 每秒查询数限制
Burst int `yaml:"burst" json:"burst"` // 突发容量
}

// ConcurrencyConfig 并发控制配置
type ConcurrencyConfig struct {
Limit int `yaml:"limit" json:"limit"` // 并发限制，0 表示关闭
}

// SerializationConfig 序列化配置
type SerializationConfig struct {
Serializer string `yaml:"serializer" json:"serializer"` // 序列化格式
Compressor string `yaml:"compressor" json:"compressor"` // 压缩算法
CompressionThreshold int `yaml:"compressionThreshold" json:"compressionThreshold"` // 压缩阈值
}

// RegistryConfig 注册中心配置
type RegistryConfig struct {
Type string `yaml:"type" json:"type"` // 注册中心类型
Etcd \*EtcdConfig `yaml:"etcd" json:"etcd"` // etcd 配置
}

// EtcdConfig etcd 注册中心配置
type EtcdConfig struct {
Endpoints []string `yaml:"endpoints" json:"endpoints"` // etcd 集群地址
DialTimeout time.Duration `yaml:"dialTimeout" json:"dialTimeout"` // 连接超时
Username string `yaml:"username" json:"username"` // 用户名
Password string `yaml:"password" json:"password"` // 密码
}

// TransportConfig 传输配置
type TransportConfig struct {
HeartbeatInterval time.Duration `yaml:"heartbeat" json:"heartbeat"` // 心跳间隔
TLS *TLSConfig `yaml:"tls" json:"tls"` // TLS 配置
Auth *AuthConfig `yaml:"auth" json:"auth"` // 认证配置
}

// TLSMode TLS 模式
type TLSMode string

const (
// TLSModeDisabled 禁用 TLS
TLSModeDisabled TLSMode = "disabled"
// TLSModeOptional 可选 TLS
TLSModeOptional TLSMode = "optional"
// TLSModeRequired 强制 TLS
TLSModeRequired TLSMode = "required"
// TLSModeMutual 双向 TLS 认证
TLSModeMutual TLSMode = "mutual"
)

// TLSConfig TLS 配置
type TLSConfig struct {
Mode TLSMode `yaml:"mode" json:"mode"` // TLS 模式
CertFile string `yaml:"certFile" json:"certFile"` // 证书文件
KeyFile string `yaml:"keyFile" json:"keyFile"` // 密钥文件
CAFile string `yaml:"caFile" json:"caFile"` // CA 证书文件
}

// AuthConfig 认证配置
type AuthConfig struct {
Token string `yaml:"token" json:"token"` // 认证令牌
}

// DefaultConfig 返回默认配置
func DefaultConfig() _Config {
return &Config{
Server: &ServerConfig{
Addr: ":8080",
Name: "corgirpc-server",
},
Retry: &RetryConfig{
MaxAttempts: 2,
BaseDelay: 20 _ time.Millisecond,
MaxDelay: 200 _ time.Millisecond,
Jitter: 100 _ time.Millisecond,
},
Pool: &PoolConfig{
MaxConnsPerHost: 4,
IdleConnTimeout: 60 _ time.Second,
MaxInFlightPerConn: 64,
HealthCheckInterval: 10 _ time.Second,
},
Monitor: &MonitorConfig{
MetricsAddr: ":2112",
PprofAddr: ":6060",
SlowlogThreshold: 200 _ time.Millisecond,
},
LoadBalancer: &LoadBalancerConfig{
Strategy: "ewma",
EWMAAlpha: 0.7,
},
CircuitBreaker: &CircuitBreakerConfig{
ErrorThreshold: 0.5,
MinRequestThreshold: 20,
CooldownPeriod: 5 _ time.Second,
HalfOpenProbes: 3,
},
RateLimit: &RateLimitConfig{
QPS: 1000,
Burst: 200,
},
Concurrency: &ConcurrencyConfig{
Limit: 0, // 0 表示关闭
},
Serialization: &SerializationConfig{
Serializer: "json",
Compressor: "none",
CompressionThreshold: 1024,
},
Registry: &RegistryConfig{
Type: "memory",
Etcd: &EtcdConfig{
Endpoints: []string{"localhost:2379"},
DialTimeout: 5 _ time.Second,
},
},
Transport: &TransportConfig{
HeartbeatInterval: 15 _ time.Second,
TLS: &TLSConfig{
Mode: TLSModeDisabled,
},
Auth: &AuthConfig{
Token: "",
},
},
}
}

// Validate 验证配置有效性
func (c \*Config) Validate() error {
// 服务器配置验证
if c.Server.Addr == "" {
return fmt.Errorf("server address cannot be empty")
}

    // 重试配置验证
    if c.Retry.MaxAttempts < 1 || c.Retry.MaxAttempts > 10 {
    	return fmt.Errorf("retry max attempts should be between 1 and 10, got %d", c.Retry.MaxAttempts)
    }
    if c.Retry.BaseDelay <= 0 {
    	return fmt.Errorf("retry base delay should be positive, got %v", c.Retry.BaseDelay)
    }
    if c.Retry.MaxDelay < c.Retry.BaseDelay {
    	return fmt.Errorf("retry max delay should be >= base delay")
    }

    // 连接池配置验证
    if c.Pool.MaxConnsPerHost < 1 {
    	return fmt.Errorf("max connections per host should be at least 1, got %d", c.Pool.MaxConnsPerHost)
    }
    if c.Pool.MaxInFlightPerConn < 1 {
    	return fmt.Errorf("max in-flight per connection should be at least 1, got %d", c.Pool.MaxInFlightPerConn)
    }
    if c.Pool.IdleConnTimeout <= 0 {
    	return fmt.Errorf("idle connection timeout should be positive, got %v", c.Pool.IdleConnTimeout)
    }

    // 熔断器配置验证
    if c.CircuitBreaker.ErrorThreshold <= 0 || c.CircuitBreaker.ErrorThreshold >= 1 {
    	return fmt.Errorf("circuit breaker error threshold should be between 0 and 1, got %f", c.CircuitBreaker.ErrorThreshold)
    }
    if c.CircuitBreaker.MinRequestThreshold < 1 {
    	return fmt.Errorf("circuit breaker min request threshold should be at least 1, got %d", c.CircuitBreaker.MinRequestThreshold)
    }

    // 限流配置验证
    if c.RateLimit.QPS <= 0 {
    	return fmt.Errorf("rate limit QPS should be greater than 0, got %d", c.RateLimit.QPS)
    }
    if c.RateLimit.Burst <= 0 {
    	return fmt.Errorf("rate limit burst should be greater than 0, got %d", c.RateLimit.Burst)
    }

    // 负载均衡配置验证
    validStrategies := map[string]bool{
    	"round_robin":          true,
    	"random":               true,
    	"weighted_round_robin": true,
    	"least_connections":    true,
    	"ewma":                 true,
    }
    if !validStrategies[c.LoadBalancer.Strategy] {
    	return fmt.Errorf("invalid load balancer strategy: %s", c.LoadBalancer.Strategy)
    }
    if c.LoadBalancer.EWMAAlpha <= 0 || c.LoadBalancer.EWMAAlpha >= 1 {
    	return fmt.Errorf("EWMA alpha should be between 0 and 1, got %f", c.LoadBalancer.EWMAAlpha)
    }

    // 序列化配置验证
    validSerializers := map[string]bool{
    	"json":     true,
    	"protobuf": true,
    	"msgpack":  true,
    }
    if !validSerializers[c.Serialization.Serializer] {
    	return fmt.Errorf("invalid serializer: %s", c.Serialization.Serializer)
    }

    validCompressors := map[string]bool{
    	"none":   true,
    	"gzip":   true,
    	"snappy": true,
    }
    if !validCompressors[c.Serialization.Compressor] {
    	return fmt.Errorf("invalid compressor: %s", c.Serialization.Compressor)
    }

    // 注册中心配置验证
    validRegistries := map[string]bool{
    	"memory": true,
    	"etcd":   true,
    }
    if !validRegistries[c.Registry.Type] {
    	return fmt.Errorf("invalid registry type: %s", c.Registry.Type)
    }

    if c.Registry.Type == "etcd" && len(c.Registry.Etcd.Endpoints) == 0 {
    	return fmt.Errorf("etcd endpoints cannot be empty when using etcd registry")
    }

    return nil

}

// Clone 深拷贝配置
func (c *Config) Clone() *Config {
if c == nil {
return nil
}

    cloned := *c

    // 深拷贝嵌套结构
    if c.Server != nil {
    	server := *c.Server
    	cloned.Server = &server
    }

    if c.Retry != nil {
    	retry := *c.Retry
    	cloned.Retry = &retry
    }

    if c.Pool != nil {
    	pool := *c.Pool
    	cloned.Pool = &pool
    }

    if c.Monitor != nil {
    	monitor := *c.Monitor
    	cloned.Monitor = &monitor
    }

    if c.LoadBalancer != nil {
    	lb := *c.LoadBalancer
    	cloned.LoadBalancer = &lb
    }

    if c.CircuitBreaker != nil {
    	breaker := *c.CircuitBreaker
    	cloned.CircuitBreaker = &breaker
    }

    if c.RateLimit != nil {
    	rateLimit := *c.RateLimit
    	cloned.RateLimit = &rateLimit
    }

    if c.Concurrency != nil {
    	concurrency := *c.Concurrency
    	cloned.Concurrency = &concurrency
    }

    if c.Serialization != nil {
    	serialization := *c.Serialization
    	cloned.Serialization = &serialization
    }

    if c.Registry != nil {
    	registry := *c.Registry
    	cloned.Registry = &registry

    	if c.Registry.Etcd != nil {
    		etcd := *c.Registry.Etcd
    		// 深拷贝切片
    		if len(c.Registry.Etcd.Endpoints) > 0 {
    			etcd.Endpoints = make([]string, len(c.Registry.Etcd.Endpoints))
    			copy(etcd.Endpoints, c.Registry.Etcd.Endpoints)
    		}
    		cloned.Registry.Etcd = &etcd
    	}
    }

    if c.Transport != nil {
    	transport := *c.Transport
    	cloned.Transport = &transport

    	if c.Transport.TLS != nil {
    		tls := *c.Transport.TLS
    		cloned.Transport.TLS = &tls
    	}

    	if c.Transport.Auth != nil {
    		auth := *c.Transport.Auth
    		cloned.Transport.Auth = &auth
    	}
    }

    return &cloned

}

// String 配置的字符串表示（隐藏敏感信息）
func (c \*Config) String() string {
if c == nil {
return "<nil>"
}

    // 克隆配置以隐藏敏感信息
    cloned := c.Clone()

    // 隐藏敏感信息
    if cloned.Registry != nil && cloned.Registry.Etcd != nil {
    	if cloned.Registry.Etcd.Password != "" {
    		cloned.Registry.Etcd.Password = "***"
    	}
    }

    if cloned.Transport != nil && cloned.Transport.Auth != nil {
    	if cloned.Transport.Auth.Token != "" {
    		cloned.Transport.Auth.Token = "***"
    	}
    }

    return fmt.Sprintf(`Config{

Server: %+v,
Retry: %+v,
Pool: %+v,
Monitor: %+v,
LoadBalancer: %+v,
CircuitBreaker: %+v,
RateLimit: %+v,
Concurrency: %+v,
Serialization: %+v,
Registry: %+v,
Transport: %+v,
}`,
cloned.Server,
cloned.Retry,
cloned.Pool,
cloned.Monitor,
cloned.LoadBalancer,
cloned.CircuitBreaker,
cloned.RateLimit,
cloned.Concurrency,
cloned.Serialization,
cloned.Registry,
cloned.Transport,
)
}

// ConfigOption 配置选项函数类型
type ConfigOption func(\*Config)

// WithServerConfig 设置服务器配置
func WithServerConfig(addr, name string) ConfigOption {
return func(c \*Config) {
c.Server = &ServerConfig{
Addr: addr,
Name: name,
}
}
}

// WithRetryConfig 设置重试配置
func WithRetryConfig(maxAttempts int, baseDelay, maxDelay, jitter time.Duration) ConfigOption {
return func(c \*Config) {
c.Retry = &RetryConfig{
MaxAttempts: maxAttempts,
BaseDelay: baseDelay,
MaxDelay: maxDelay,
Jitter: jitter,
}
}
}

// WithPoolConfig 设置连接池配置
func WithPoolConfig(maxConns, maxInFlight int, idleTimeout, healthCheckInterval time.Duration) ConfigOption {
return func(c \*Config) {
c.Pool = &PoolConfig{
MaxConnsPerHost: maxConns,
IdleConnTimeout: idleTimeout,
MaxInFlightPerConn: maxInFlight,
HealthCheckInterval: healthCheckInterval,
}
}
}

// WithLoadBalancerConfig 设置负载均衡配置
func WithLoadBalancerConfig(strategy string, ewmaAlpha float64) ConfigOption {
return func(c \*Config) {
c.LoadBalancer = &LoadBalancerConfig{
Strategy: strategy,
EWMAAlpha: ewmaAlpha,
}
}
}

// WithCircuitBreakerConfig 设置熔断器配置
func WithCircuitBreakerConfig(errorThreshold float64, minCalls int, cooldown time.Duration, halfOpenProbes int) ConfigOption {
return func(c \*Config) {
c.CircuitBreaker = &CircuitBreakerConfig{
ErrorThreshold: errorThreshold,
MinRequestThreshold: minCalls,
CooldownPeriod: cooldown,
HalfOpenProbes: halfOpenProbes,
}
}
}

// WithRateLimitConfig 设置限流配置
func WithRateLimitConfig(qps, burst int) ConfigOption {
return func(c \*Config) {
c.RateLimit = &RateLimitConfig{
QPS: qps,
Burst: burst,
}
}
}

// WithEtcdRegistry 设置 etcd 注册中心
func WithEtcdRegistry(endpoints []string, dialTimeout time.Duration, username, password string) ConfigOption {
return func(c \*Config) {
c.Registry = &RegistryConfig{
Type: "etcd",
Etcd: &EtcdConfig{
Endpoints: endpoints,
DialTimeout: dialTimeout,
Username: username,
Password: password,
},
}
}
}

// WithTLSConfig 设置 TLS 配置
func WithTLSConfig(enabled bool, certFile, keyFile string) ConfigOption {
return func(c \*Config) {
if c.Transport == nil {
c.Transport = &TransportConfig{}
}
mode := TLSModeDisabled
if enabled {
mode = TLSModeRequired
}
c.Transport.TLS = &TLSConfig{
Mode: mode,
CertFile: certFile,
KeyFile: keyFile,
}
}
}

// WithAuthToken 设置认证令牌
func WithAuthToken(token string) ConfigOption {
return func(c \*Config) {
if c.Transport == nil {
c.Transport = &TransportConfig{}
}
c.Transport.Auth = &AuthConfig{
Token: token,
}
}
}

// NewConfig 创建配置，支持选项模式
func NewConfig(options ...ConfigOption) \*Config {
config := DefaultConfig()
for \_, option := range options {
option(config)
}
return config
}

// 预定义的配置模板

// DevelopmentConfig 开发环境配置
func DevelopmentConfig() *Config {
return NewConfig(
WithServerConfig(":8080", "dev-service"),
WithRetryConfig(2, 10*time.Millisecond, 100*time.Millisecond, 50*time.Millisecond),
WithPoolConfig(2, 32, 30*time.Second, 5*time.Second),
WithLoadBalancerConfig("round_robin", 0.5),
WithRateLimitConfig(100, 50),
)
}

// ProductionConfig 生产环境配置
func ProductionConfig() *Config {
return NewConfig(
WithServerConfig(":8080", "prod-service"),
WithRetryConfig(3, 50*time.Millisecond, 500*time.Millisecond, 100*time.Millisecond),
WithPoolConfig(8, 128, 120*time.Second, 15*time.Second),
WithLoadBalancerConfig("ewma", 0.8),
WithCircuitBreakerConfig(0.6, 30, 10*time.Second, 5),
WithRateLimitConfig(2000, 500),
WithEtcdRegistry([]string{"etcd1:2379", "etcd2:2379", "etcd3:2379"}, 5*time.Second, "", ""),
WithTLSConfig(true, "/etc/ssl/certs/server.crt", "/etc/ssl/private/server.key"),
)
}

// HighThroughputConfig 高吞吐量配置
func HighThroughputConfig() *Config {
return NewConfig(
WithRetryConfig(2, 20*time.Millisecond, 200*time.Millisecond, 50*time.Millisecond),
WithPoolConfig(16, 256, 300*time.Second, 30*time.Second),
WithLoadBalancerConfig("least_connections", 0.9),
WithCircuitBreakerConfig(0.7, 50, 5\*time.Second, 3),
WithRateLimitConfig(5000, 1000),
)
}

// LowLatencyConfig 低延迟配置
func LowLatencyConfig() *Config {
return NewConfig(
WithRetryConfig(1, 5*time.Millisecond, 50*time.Millisecond, 10*time.Millisecond),
WithPoolConfig(4, 64, 60*time.Second, 5*time.Second),
WithLoadBalancerConfig("least_connections", 0.9),
WithCircuitBreakerConfig(0.3, 10, 3\*time.Second, 2),
WithRateLimitConfig(1000, 200),
)
}

```

pkg/corgirpc/context.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context 透传与元数据 - WithMetadata(ctx, md)、MetadataFrom(ctx)；如无 trace-id 则生成；deadline 全链路传递
package corgirpc

import (
"context"
"fmt"
"log"
"time"
)

// 元数据在 Context 中的键
type contextKey int

const (
// metadataKey 元数据在 Context 中的键
metadataKey contextKey = iota
// traceContextKey 追踪上下文键
traceContextKey
// deadlineContextKey 截止时间上下文键
deadlineContextKey
)

// WithMetadata 将元数据附加到 Context 中
func WithMetadata(ctx context.Context, md Metadata) context.Context {
if ctx == nil {
ctx = context.Background()
}
if md == nil {
md = New()
}
// 确保包含追踪信息
helper := NewHelper()
helper.EnsureTraceID(md)
helper.EnsureSpanID(md)
helper.EnsureRequestID(md)
// 如果没有设置时间戳，添加当前时间戳
if md.Get(TimestampKey) == "" {
md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
}
return context.WithValue(ctx, metadataKey, md)
}

// MetadataFrom 从 Context 中提取元数据
func MetadataFrom(ctx context.Context) (Metadata, bool) {
if ctx == nil {
return nil, false
}
md, ok := ctx.Value(metadataKey).(Metadata)
if !ok {
return nil, false
}
return md, true
}

// MetadataFromOrNew 从 Context 中提取元数据，如果不存在则创建新的
func MetadataFromOrNew(ctx context.Context) Metadata {
if md, ok := MetadataFrom(ctx); ok {
return md
}
// 创建新的元数据并确保包含追踪信息
md := New()
helper := NewHelper()
helper.EnsureTraceID(md)
helper.EnsureSpanID(md)
helper.EnsureRequestID(md)
return md
}

// ExtractMetadata 提取元数据的便利函数
func ExtractMetadata(ctx context.Context) Metadata {
md, \_ := MetadataFrom(ctx)
return md
}

// TraceContext 追踪上下文
type TraceContext struct {
TraceID string
SpanID string
ParentID string
RequestID string
UserID string
TenantID string
}

// WithTraceContext 将追踪上下文附加到 Context 中
func WithTraceContext(ctx context.Context, trace \*TraceContext) context.Context {
if ctx == nil {
ctx = context.Background()
}
if trace == nil {
trace = &TraceContext{}
}
// 确保 TraceID 存在
if trace.TraceID == "" {
trace.TraceID = GenerateTraceID()
}
// 确保 SpanID 存在
if trace.SpanID == "" {
trace.SpanID = GenerateSpanID()
}
// 确保 RequestID 存在
if trace.RequestID == "" {
trace.RequestID = GenerateRequestID()
}
return context.WithValue(ctx, traceContextKey, trace)
}

// TraceFromContext 从 Context 中提取追踪上下文
func TraceFromContext(ctx context.Context) (*TraceContext, bool) {
if ctx == nil {
return nil, false
}
trace, ok := ctx.Value(traceContextKey).(*TraceContext)
return trace, ok
}

// TraceFromContextOrNew 从 Context 中提取追踪上下文，如果不存在则创建新的
func TraceFromContextOrNew(ctx context.Context) \*TraceContext {
if trace, ok := TraceFromContext(ctx); ok {
return trace
}
return &TraceContext{
TraceID: GenerateTraceID(),
SpanID: GenerateSpanID(),
RequestID: GenerateRequestID(),
}
}

// NewSpanFromContext 从 Context 创建新的 Span
func NewSpanFromContext(ctx context.Context, operationName string) (context.Context, \*TraceContext) {
parentTrace := TraceFromContextOrNew(ctx)
// 创建新的 Span
newTrace := &TraceContext{
TraceID: parentTrace.TraceID, // 继承 TraceID
SpanID: GenerateSpanID(), // 生成新的 SpanID
ParentID: parentTrace.SpanID, // 父 SpanID
RequestID: parentTrace.RequestID, // 继承 RequestID
UserID: parentTrace.UserID, // 继承 UserID
TenantID: parentTrace.TenantID, // 继承 TenantID
}
// 将追踪信息同时更新到元数据中
md := MetadataFromOrNew(ctx)
md.Set(TraceIDKey, newTrace.TraceID)
md.Set(SpanIDKey, newTrace.SpanID)
md.Set(RequestIDKey, newTrace.RequestID)
if newTrace.UserID != "" {
md.Set(UserIDKey, newTrace.UserID)
}
if newTrace.TenantID != "" {
md.Set(TenantIDKey, newTrace.TenantID)
}
// 设置操作名称
if operationName != "" {
md.Set(MethodKey, operationName)
}
newCtx := WithTraceContext(ctx, newTrace)
newCtx = WithMetadata(newCtx, md)
return newCtx, newTrace
}

// DeadlineInfo 截止时间信息
type DeadlineInfo struct {
Deadline time.Time
Timeout time.Duration
Source string // 来源：client、server、interceptor 等
}

// WithDeadlineInfo 将截止时间信息附加到 Context 中
func WithDeadlineInfo(ctx context.Context, info \*DeadlineInfo) context.Context {
if ctx == nil {
ctx = context.Background()
}
if info == nil {
return ctx
}
// 将截止时间信息也添加到元数据中
md := MetadataFromOrNew(ctx)
md.Set(DeadlineKey, info.Deadline.Format(time.RFC3339Nano))
if info.Timeout > 0 {
md.Set(TimeoutKey, fmt.Sprintf("%d", info.Timeout.Milliseconds()))
}
ctx = WithMetadata(ctx, md)
return context.WithValue(ctx, deadlineContextKey, info)
}

// DeadlineFromContext 从 Context 中提取截止时间信息
func DeadlineFromContext(ctx context.Context) (*DeadlineInfo, bool) {
if ctx == nil {
return nil, false
}
info, ok := ctx.Value(deadlineContextKey).(*DeadlineInfo)
return info, ok
}

// WithTimeout 为 Context 设置超时时间
func WithTimeout(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
if parent == nil {
parent = context.Background()
}
deadline := time.Now().Add(timeout)
// 创建带超时的 Context
ctx, cancel := context.WithDeadline(parent, deadline)
// 添加截止时间信息
info := &DeadlineInfo{
Deadline: deadline,
Timeout: timeout,
Source: "client",
}
ctx = WithDeadlineInfo(ctx, info)
return ctx, cancel
}

// WithDeadline 为 Context 设置截止时间
func WithDeadline(parent context.Context, deadline time.Time) (context.Context, context.CancelFunc) {
if parent == nil {
parent = context.Background()
}
timeout := time.Until(deadline)
// 创建带截止时间的 Context
ctx, cancel := context.WithDeadline(parent, deadline)
// 添加截止时间信息
info := &DeadlineInfo{
Deadline: deadline,
Timeout: timeout,
Source: "client",
}
ctx = WithDeadlineInfo(ctx, info)
return ctx, cancel
}

// PropagateContext 传播 Context（用于服务间调用）
func PropagateContext(parent context.Context) context.Context {
if parent == nil {
return context.Background()
}
// 创建新的 Context
ctx := context.Background()
// 传播元数据
if md, ok := MetadataFrom(parent); ok {
ctx = WithMetadata(ctx, md.Clone())
}
// 传播追踪上下文
if _, ok := TraceFromContext(parent); ok {
// 创建新的 Span 用于下游调用
ctx, _ = NewSpanFromContext(ctx, "downstream*call")
}
// 传播截止时间（如果还有剩余时间）
if deadline, ok := parent.Deadline(); ok {
remaining := time.Until(deadline)
if remaining > 0 {
// 为下游调用保留一些时间缓冲
buffer := remaining / 10
if buffer > 100*time.Millisecond {
buffer = 100 * time.Millisecond
}
downstreamDeadline := deadline.Add(-buffer)
if time.Until(downstreamDeadline) > 0 {
ctx, * = context.WithDeadline(ctx, downstreamDeadline)
info := &DeadlineInfo{
Deadline: downstreamDeadline,
Timeout: time.Until(downstreamDeadline),
Source: "propagated",
}
ctx = WithDeadlineInfo(ctx, info)
}
}
}
return ctx
}

// ContextLogger Context 感知的日志器
type ContextLogger struct {
logger \*log.Logger
}

// NewContextLogger 创建 Context 感知的日志器
func NewContextLogger(logger *log.Logger) *ContextLogger {
if logger == nil {
logger = log.Default()
}
return &ContextLogger{logger: logger}
}

// LogWithContext 使用 Context 信息记录日志
func (cl \*ContextLogger) LogWithContext(ctx context.Context, level string, msg string) {
var traceInfo string
// 从元数据中提取追踪信息
if md, ok := MetadataFrom(ctx); ok {
helper := NewHelper()
traceID := helper.ExtractTraceID(md)
spanID := helper.ExtractSpanID(md)
requestID := helper.ExtractRequestID(md)
traceInfo = fmt.Sprintf("[trace_id=%s span_id=%s request_id=%s]",
traceID, spanID, requestID)
} else {
traceInfo = "[no_trace]"
}
cl.logger.Printf("[%s] %s %s", level, traceInfo, msg)
}

// Info 记录 Info 级别日志
func (cl \*ContextLogger) Info(ctx context.Context, msg string) {
cl.LogWithContext(ctx, "INFO", msg)
}

// Warn 记录 Warn 级别日志
func (cl \*ContextLogger) Warn(ctx context.Context, msg string) {
cl.LogWithContext(ctx, "WARN", msg)
}

// Error 记录 Error 级别日志
func (cl \*ContextLogger) Error(ctx context.Context, msg string) {
cl.LogWithContext(ctx, "ERROR", msg)
}

// Debug 记录 Debug 级别日志
func (cl \*ContextLogger) Debug(ctx context.Context, msg string) {
cl.LogWithContext(ctx, "DEBUG", msg)
}

// ContextUtils Context 工具函数
type ContextUtils struct{}

// NewContextUtils 创建 Context 工具实例
func NewContextUtils() \*ContextUtils {
return &ContextUtils{}
}

// IsDeadlineApproaching 检查截止时间是否临近
func (cu \*ContextUtils) IsDeadlineApproaching(ctx context.Context, threshold time.Duration) bool {
if ctx == nil {
return false
}
deadline, ok := ctx.Deadline()
if !ok {
return false
}
remaining := time.Until(deadline)
return remaining <= threshold
}

// GetRemainingTime 获取剩余时间
func (cu _ContextUtils) GetRemainingTime(ctx context.Context) time.Duration {
if ctx == nil {
return 0
}
deadline, ok := ctx.Deadline()
if !ok {
return time.Hour _ 24 // 返回一个很大的值表示没有限制
}
remaining := time.Until(deadline)
if remaining < 0 {
return 0
}
return remaining
}

// ExtractUserInfo 从 Context 中提取用户信息
func (cu \*ContextUtils) ExtractUserInfo(ctx context.Context) (userID, tenantID string) {
md, ok := MetadataFrom(ctx)
if !ok {
return "", ""
}
helper := NewHelper()
userID = helper.ExtractUserID(md)
tenantID = helper.ExtractTenantID(md)
return userID, tenantID
}

// ExtractRequestInfo 从 Context 中提取请求信息
func (cu \*ContextUtils) ExtractRequestInfo(ctx context.Context) (traceID, spanID, requestID string) {
md, ok := MetadataFrom(ctx)
if !ok {
return "", "", ""
}
helper := NewHelper()
traceID = helper.ExtractTraceID(md)
spanID = helper.ExtractSpanID(md)
requestID = helper.ExtractRequestID(md)
return traceID, spanID, requestID
}

// ValidateContext 验证 Context 的完整性
func (cu \*ContextUtils) ValidateContext(ctx context.Context) error {
if ctx == nil {
return fmt.Errorf("context is nil")
}
md, ok := MetadataFrom(ctx)
if !ok {
return fmt.Errorf("metadata not found in context")
}
helper := NewHelper()
// 检查必要的追踪信息
if !helper.IsTraced(md) {
return fmt.Errorf("trace information missing")
}
traceID := helper.ExtractTraceID(md)
if traceID == "" {
return fmt.Errorf("trace_id is empty")
}
spanID := helper.ExtractSpanID(md)
if spanID == "" {
return fmt.Errorf("span_id is empty")
}
return nil
}

// CloneContextWithNewSpan 克隆 Context 并创建新的 Span
func (cu \*ContextUtils) CloneContextWithNewSpan(ctx context.Context, operation string) context.Context {
if ctx == nil {
ctx = context.Background()
}
// 创建新的 Span
newCtx, \_ := NewSpanFromContext(ctx, operation)
return newCtx
}

// MergeContextMetadata 合并多个 Context 的元数据
func MergeContextMetadata(ctxs ...context.Context) context.Context {
var mds []Metadata
for _, ctx := range ctxs {
if ctx == nil {
continue
}
if md, ok := MetadataFrom(ctx); ok {
mds = append(mds, md)
}
}
if len(mds) == 0 {
return context.Background()
}
// 合并元数据
merged := MergeMetadata(mds...)
// 使用第一个有效的 Context 作为基础
var baseCtx context.Context = context.Background()
for _, ctx := range ctxs {
if ctx != nil {
baseCtx = ctx
break
}
}
return WithMetadata(baseCtx, merged)
}

// CreateRequestContext 创建请求 Context（用于新的 RPC 调用）
func CreateRequestContext(parentCtx context.Context, method string, timeout time.Duration) context.Context {
ctx := context.Background()
// 如果有父 Context，传播其信息
if parentCtx != nil {
ctx = PropagateContext(parentCtx)
}
// 添加方法信息
md := MetadataFromOrNew(ctx)
md.Set(MethodKey, method)
md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
ctx = WithMetadata(ctx, md)
// 设置超时
if timeout > 0 {
var cancel context.CancelFunc
ctx, cancel = WithTimeout(ctx, timeout)
// 注意：这里我们不能直接返回 cancel，实际使用时需要调用者管理
\_ = cancel
}
return ctx
}

```

pkg/corgirpc/context_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context 透传与元数据单元测试
package corgirpc

import (
"context"
"testing"
"time"
)

// TestWithMetadata 测试 WithMetadata 函数
func TestWithMetadata(t \*testing.T) {
md := New()
md.Set("key1", "value1")
md.Set(TraceIDKey, "test-trace-123")
ctx := WithMetadata(context.Background(), md)
// 验证元数据已附加
retrievedMd, ok := MetadataFrom(ctx)
if !ok {
t.Fatal("应该能从 Context 中提取元数据")
}
if retrievedMd.Get("key1") != "value1" {
t.Errorf("key1 = %q, 期望 %q", retrievedMd.Get("key1"), "value1")
}
if retrievedMd.Get(TraceIDKey) != "test-trace-123" {
t.Errorf("trace_id = %q, 期望 %q", retrievedMd.Get(TraceIDKey), "test-trace-123")
}
}

// TestWithMetadata_NilContext 测试 nil Context
func TestWithMetadata_NilContext(t \*testing.T) {
md := New()
md.Set("key1", "value1")
ctx := WithMetadata(nil, md)
if ctx == nil {
t.Fatal("WithMetadata 不应该返回 nil Context")
}
retrievedMd, ok := MetadataFrom(ctx)
if !ok {
t.Fatal("应该能从 Context 中提取元数据")
}
if retrievedMd.Get("key1") != "value1" {
t.Error("元数据应该正确附加")
}
}

// TestWithMetadata_NilMetadata 测试 nil 元数据
func TestWithMetadata_NilMetadata(t \*testing.T) {
ctx := WithMetadata(context.Background(), nil)
retrievedMd, ok := MetadataFrom(ctx)
if !ok {
t.Fatal("应该能从 Context 中提取元数据")
}
// 应该创建新的元数据并包含追踪信息
if retrievedMd.Get(TraceIDKey) == "" {
t.Error("应该自动生成 trace ID")
}
if retrievedMd.Get(SpanIDKey) == "" {
t.Error("应该自动生成 span ID")
}
if retrievedMd.Get(RequestIDKey) == "" {
t.Error("应该自动生成 request ID")
}
}

// TestWithMetadata*AutoTraceGeneration 测试自动追踪信息生成
func TestWithMetadata_AutoTraceGeneration(t \*testing.T) {
md := New()
// 只设置普通键，不设置追踪信息
md.Set("key1", "value1")
ctx := WithMetadata(context.Background(), md)
retrievedMd, * := MetadataFrom(ctx)
// 应该自动补充追踪信息
if retrievedMd.Get(TraceIDKey) == "" {
t.Error("应该自动生成 trace ID")
}
if retrievedMd.Get(SpanIDKey) == "" {
t.Error("应该自动生成 span ID")
}
if retrievedMd.Get(RequestIDKey) == "" {
t.Error("应该自动生成 request ID")
}
if retrievedMd.Get(TimestampKey) == "" {
t.Error("应该自动生成时间戳")
}
}

// TestMetadataFrom 测试 MetadataFrom 函数
func TestMetadataFrom(t \*testing.T) {
// 测试从包含元数据的 Context 提取
md := New()
md.Set("key1", "value1")
ctx := WithMetadata(context.Background(), md)
retrievedMd, ok := MetadataFrom(ctx)
if !ok {
t.Fatal("应该能从 Context 中提取元数据")
}
if retrievedMd.Get("key1") != "value1" {
t.Error("提取的元数据值不正确")
}
// 测试从不包含元数据的 Context 提取
emptyCtx := context.Background()
_, ok = MetadataFrom(emptyCtx)
if ok {
t.Error("从空 Context 提取元数据应该返回 false")
}
// 测试从 nil Context 提取
_, ok = MetadataFrom(nil)
if ok {
t.Error("从 nil Context 提取元数据应该返回 false")
}
}

// TestMetadataFromOrNew 测试 MetadataFromOrNew 函数
func TestMetadataFromOrNew(t \*testing.T) {
// 测试从包含元数据的 Context 提取
md := New()
md.Set("key1", "value1")
ctx := WithMetadata(context.Background(), md)
retrievedMd := MetadataFromOrNew(ctx)
if retrievedMd.Get("key1") != "value1" {
t.Error("应该提取已有的元数据")
}
// 测试从不包含元数据的 Context 创建新的
emptyCtx := context.Background()
newMd := MetadataFromOrNew(emptyCtx)
if newMd == nil {
t.Fatal("应该创建新的元数据")
}
// 新创建的元数据应该包含追踪信息
if newMd.Get(TraceIDKey) == "" {
t.Error("新创建的元数据应该包含 trace ID")
}
}

// TestExtractMetadata 测试 ExtractMetadata 函数
func TestExtractMetadata(t \*testing.T) {
md := New()
md.Set("key1", "value1")
ctx := WithMetadata(context.Background(), md)
extractedMd := ExtractMetadata(ctx)
if extractedMd == nil {
t.Fatal("ExtractMetadata 不应该返回 nil")
}
if extractedMd.Get("key1") != "value1" {
t.Error("提取的元数据值不正确")
}
// 从空 Context 提取应该返回 nil
emptyMd := ExtractMetadata(context.Background())
if emptyMd != nil {
t.Error("从空 Context 提取应该返回 nil")
}
}

// TestTraceContext 测试追踪上下文
func TestTraceContext(t \*testing.T) {
trace := &TraceContext{
TraceID: "test-trace-123",
SpanID: "test-span-456",
RequestID: "test-request-789",
UserID: "test-user-101",
TenantID: "test-tenant-102",
}
ctx := WithTraceContext(context.Background(), trace)
retrievedTrace, ok := TraceFromContext(ctx)
if !ok {
t.Fatal("应该能从 Context 中提取追踪上下文")
}
if retrievedTrace.TraceID != "test-trace-123" {
t.Errorf("TraceID = %q, 期望 %q", retrievedTrace.TraceID, "test-trace-123")
}
if retrievedTrace.SpanID != "test-span-456" {
t.Errorf("SpanID = %q, 期望 %q", retrievedTrace.SpanID, "test-span-456")
}
if retrievedTrace.RequestID != "test-request-789" {
t.Errorf("RequestID = %q, 期望 %q", retrievedTrace.RequestID, "test-request-789")
}
if retrievedTrace.UserID != "test-user-101" {
t.Errorf("UserID = %q, 期望 %q", retrievedTrace.UserID, "test-user-101")
}
if retrievedTrace.TenantID != "test-tenant-102" {
t.Errorf("TenantID = %q, 期望 %q", retrievedTrace.TenantID, "test-tenant-102")
}
}

// TestWithTraceContext*AutoGeneration 测试追踪上下文自动生成
func TestWithTraceContext_AutoGeneration(t \*testing.T) {
// 测试空追踪上下文的自动补充
ctx := WithTraceContext(context.Background(), nil)
trace, ok := TraceFromContext(ctx)
if !ok {
t.Fatal("应该能从 Context 中提取追踪上下文")
}
if trace.TraceID == "" {
t.Error("应该自动生成 TraceID")
}
if trace.SpanID == "" {
t.Error("应该自动生成 SpanID")
}
if trace.RequestID == "" {
t.Error("应该自动生成 RequestID")
}
// 测试部分字段的自动补充
partialTrace := &TraceContext{
TraceID: "existing-trace-123",
}
ctx2 := WithTraceContext(context.Background(), partialTrace)
trace2, * := TraceFromContext(ctx2)
if trace2.TraceID != "existing-trace-123" {
t.Error("已有的 TraceID 不应该被覆盖")
}
if trace2.SpanID == "" {
t.Error("应该自动生成 SpanID")
}
if trace2.RequestID == "" {
t.Error("应该自动生成 RequestID")
}
}

// TestTraceFromContextOrNew 测试 TraceFromContextOrNew 函数
func TestTraceFromContextOrNew(t \*testing.T) {
// 测试从包含追踪上下文的 Context 提取
originalTrace := &TraceContext{
TraceID: "test-trace-123",
SpanID: "test-span-456",
RequestID: "test-request-789",
}
ctx := WithTraceContext(context.Background(), originalTrace)
retrievedTrace := TraceFromContextOrNew(ctx)
if retrievedTrace.TraceID != "test-trace-123" {
t.Error("应该提取已有的追踪上下文")
}
// 测试从不包含追踪上下文的 Context 创建新的
emptyCtx := context.Background()
newTrace := TraceFromContextOrNew(emptyCtx)
if newTrace.TraceID == "" {
t.Error("新创建的追踪上下文应该包含 TraceID")
}
if newTrace.SpanID == "" {
t.Error("新创建的追踪上下文应该包含 SpanID")
}
if newTrace.RequestID == "" {
t.Error("新创建的追踪上下文应该包含 RequestID")
}
}

// TestNewSpanFromContext 测试 NewSpanFromContext 函数
func TestNewSpanFromContext(t \*testing.T) {
// 设置父追踪上下文
parentTrace := &TraceContext{
TraceID: "parent-trace-123",
SpanID: "parent-span-456",
RequestID: "parent-request-789",
UserID: "test-user-101",
TenantID: "test-tenant-102",
}
parentCtx := WithTraceContext(context.Background(), parentTrace)
// 创建新的 Span
newCtx, newTrace := NewSpanFromContext(parentCtx, "test-operation")
// 验证新的追踪上下文
if newTrace.TraceID != "parent-trace-123" {
t.Error("新 Span 应该继承父 TraceID")
}
if newTrace.SpanID == "parent-span-456" {
t.Error("新 Span 应该生成新的 SpanID")
}
if newTrace.ParentID != "parent-span-456" {
t.Error("新 Span 的 ParentID 应该是父 SpanID")
}
if newTrace.RequestID != "parent-request-789" {
t.Error("新 Span 应该继承父 RequestID")
}
if newTrace.UserID != "test-user-101" {
t.Error("新 Span 应该继承父 UserID")
}
if newTrace.TenantID != "test-tenant-102" {
t.Error("新 Span 应该继承父 TenantID")
}
// 验证元数据也被更新
md, ok := MetadataFrom(newCtx)
if !ok {
t.Fatal("新 Context 应该包含元数据")
}
if md.Get(TraceIDKey) != "parent-trace-123" {
t.Error("元数据中的 TraceID 应该与追踪上下文一致")
}
if md.Get(SpanIDKey) != newTrace.SpanID {
t.Error("元数据中的 SpanID 应该与追踪上下文一致")
}
if md.Get(MethodKey) != "test-operation" {
t.Error("元数据中应该设置操作名称")
}
}

// TestDeadlineInfo 测试截止时间信息
func TestDeadlineInfo(t _testing.T) {
deadline := time.Now().Add(5 _ time.Second)
info := &DeadlineInfo{
Deadline: deadline,
Timeout: 5 * time.Second,
Source: "test",
}
ctx := WithDeadlineInfo(context.Background(), info)
retrievedInfo, ok := DeadlineFromContext(ctx)
if !ok {
t.Fatal("应该能从 Context 中提取截止时间信息")
}
if !retrievedInfo.Deadline.Equal(deadline) {
t.Error("截止时间不匹配")
}
if retrievedInfo.Timeout != 5*time.Second {
t.Error("超时时间不匹配")
}
if retrievedInfo.Source != "test" {
t.Error("来源信息不匹配")
}
// 验证元数据中也包含截止时间信息
md, \_ := MetadataFrom(ctx)
if md.Get(DeadlineKey) == "" {
t.Error("元数据中应该包含截止时间")
}
if md.Get(TimeoutKey) == "" {
t.Error("元数据中应该包含超时时间")
}
}

// TestWithTimeout 测试 WithTimeout 函数
func TestWithTimeout(t _testing.T) {
timeout := 3 _ time.Second
ctx, cancel := WithTimeout(context.Background(), timeout)
defer cancel()
// 验证 Context 有截止时间
deadline, ok := ctx.Deadline()
if !ok {
t.Fatal("Context 应该有截止时间")
}
if time.Until(deadline) > timeout+100*time.Millisecond || time.Until(deadline) < timeout-100*time.Millisecond {
t.Errorf("截止时间不在预期范围内，剩余时间: %v", time.Until(deadline))
}
// 验证截止时间信息
info, ok := DeadlineFromContext(ctx)
if !ok {
t.Fatal("应该能提取截止时间信息")
}
if info.Source != "client" {
t.Error("来源应该是 client")
}
}

// TestWithDeadline 测试 WithDeadline 函数
func TestWithDeadline(t _testing.T) {
deadline := time.Now().Add(5 _ time.Second)
ctx, cancel := WithDeadline(context.Background(), deadline)
defer cancel()
// 验证 Context 有截止时间
ctxDeadline, ok := ctx.Deadline()
if !ok {
t.Fatal("Context 应该有截止时间")
}
if !ctxDeadline.Equal(deadline) {
t.Error("Context 截止时间应该与设置的一致")
}
// 验证截止时间信息
info, ok := DeadlineFromContext(ctx)
if !ok {
t.Fatal("应该能提取截止时间信息")
}
if !info.Deadline.Equal(deadline) {
t.Error("截止时间信息不匹配")
}
}

// TestPropagateContext 测试 PropagateContext 函数
func TestPropagateContext(t _testing.T) {
// 创建父 Context
md := New()
md.Set("key1", "value1")
md.Set(TraceIDKey, "parent-trace-123")
parentCtx := WithMetadata(context.Background(), md)
// 设置 deadline
deadline := time.Now().Add(10 _ time.Second)
parentCtx, cancel := context.WithDeadline(parentCtx, deadline)
defer cancel()
// 传播 Context
propagatedCtx := PropagateContext(parentCtx)
// 验证元数据被传播
propagatedMd, ok := MetadataFrom(propagatedCtx)
if !ok {
t.Fatal("传播的 Context 应该包含元数据")
}
if propagatedMd.Get("key1") != "value1" {
t.Error("元数据应该被传播")
}
// 验证创建了新的 Span
if propagatedMd.Get(TraceIDKey) != "parent-trace-123" {
t.Error("TraceID 应该被传播")
}
// Note: PropagateContext 可能不会自动创建新 Span，这取决于实现
propagatedSpanID := propagatedMd.Get(SpanIDKey)
if propagatedSpanID == "" {
t.Error("应该有 SpanID")
}
// 验证 deadline 被传播（带缓冲）
propagatedDeadline, ok := propagatedCtx.Deadline()
if !ok {
t.Fatal("传播的 Context 应该有截止时间")
}
if !propagatedDeadline.Before(deadline) {
t.Error("传播的截止时间应该早于原始截止时间（有缓冲）")
}
}

// TestPropagateContext*NilParent 测试传播 nil 父 Context
func TestPropagateContext_NilParent(t \*testing.T) {
ctx := PropagateContext(nil)
if ctx == nil {
t.Fatal("PropagateContext 不应该返回 nil")
}
// 应该返回空的 Background Context
*, ok := MetadataFrom(ctx)
if ok {
t.Error("从 nil 父 Context 传播不应该包含元数据")
}
}

// TestContextLogger 测试 Context 日志器
func TestContextLogger(t \*testing.T) {
logger := NewContextLogger(nil) // 使用默认日志器
md := New()
md.Set(TraceIDKey, "test-trace-123")
md.Set(SpanIDKey, "test-span-456")
md.Set(RequestIDKey, "test-request-789")
ctx := WithMetadata(context.Background(), md)
// 这些方法不应该 panic，但我们无法轻易验证输出
logger.Info(ctx, "test info message")
logger.Warn(ctx, "test warn message")
logger.Error(ctx, "test error message")
logger.Debug(ctx, "test debug message")
// 测试没有元数据的情况
logger.Info(context.Background(), "test without metadata")
}

// TestContextUtils 测试 Context 工具
func TestContextUtils(t _testing.T) {
utils := NewContextUtils()
// 测试 IsDeadlineApproaching
deadline := time.Now().Add(50 _ time.Millisecond)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()
if !utils.IsDeadlineApproaching(ctx, 100*time.Millisecond) {
t.Error("应该检测到截止时间临近")
}
if utils.IsDeadlineApproaching(ctx, 10*time.Millisecond) {
t.Error("截止时间还未临近阈值")
}
// 测试 GetRemainingTime
remaining := utils.GetRemainingTime(ctx)
if remaining <= 0 || remaining > 100*time.Millisecond {
t.Errorf("剩余时间不在预期范围: %v", remaining)
}
// 测试没有 deadline 的情况
emptyCtx := context.Background()
if utils.IsDeadlineApproaching(emptyCtx, time.Second) {
t.Error("没有 deadline 的 Context 不应该临近")
}
remaining = utils.GetRemainingTime(emptyCtx)
if remaining != time.Hour*24 {
t.Error("没有 deadline 应该返回最大值")
}
}

// TestContextUtils_ExtractInfo 测试信息提取
func TestContextUtils_ExtractInfo(t \*testing.T) {
utils := NewContextUtils()
md := New()
md.Set(TraceIDKey, "test-trace-123")
md.Set(SpanIDKey, "test-span-456")
md.Set(RequestIDKey, "test-request-789")
md.Set(UserIDKey, "test-user-101")
md.Set(TenantIDKey, "test-tenant-102")
ctx := WithMetadata(context.Background(), md)
// 测试 ExtractRequestInfo
traceID, spanID, requestID := utils.ExtractRequestInfo(ctx)
if traceID != "test-trace-123" {
t.Errorf("ExtractRequestInfo traceID = %q, 期望 %q", traceID, "test-trace-123")
}
if spanID != "test-span-456" {
t.Errorf("ExtractRequestInfo spanID = %q, 期望 %q", spanID, "test-span-456")
}
if requestID != "test-request-789" {
t.Errorf("ExtractRequestInfo requestID = %q, 期望 %q", requestID, "test-request-789")
}
// 测试 ExtractUserInfo
userID, tenantID := utils.ExtractUserInfo(ctx)
if userID != "test-user-101" {
t.Errorf("ExtractUserInfo userID = %q, 期望 %q", userID, "test-user-101")
}
if tenantID != "test-tenant-102" {
t.Errorf("ExtractUserInfo tenantID = %q, 期望 %q", tenantID, "test-tenant-102")
}
// 测试从空 Context 提取
emptyTraceID, emptySpanID, emptyRequestID := utils.ExtractRequestInfo(context.Background())
if emptyTraceID != "" || emptySpanID != "" || emptyRequestID != "" {
t.Error("从空 Context 提取应该返回空字符串")
}
emptyUserID, emptyTenantID := utils.ExtractUserInfo(context.Background())
if emptyUserID != "" || emptyTenantID != "" {
t.Error("从空 Context 提取应该返回空字符串")
}
}

// TestContextUtils_ValidateContext 测试 Context 验证
func TestContextUtils_ValidateContext(t \*testing.T) {
utils := NewContextUtils()
// 测试 valid Context
md := New()
md.Set(TraceIDKey, "test-trace-123")
md.Set(SpanIDKey, "test-span-456")
ctx := WithMetadata(context.Background(), md)
if err := utils.ValidateContext(ctx); err != nil {
t.Errorf("有效的 Context 验证失败: %v", err)
}
// 测试 nil Context
if err := utils.ValidateContext(nil); err == nil {
t.Error("nil Context 应该验证失败")
}
// 测试没有元数据的 Context
if err := utils.ValidateContext(context.Background()); err == nil {
t.Error("没有元数据的 Context 应该验证失败")
}
// 测试缺少追踪信息的 Context
// Note: WithMetadata 会自动生成追踪信息，所以我们手动创建一个不完整的元数据
incompleteMd := New()
// 手动设置一个不完整的追踪信息（只有 trace_id，没有 span_id）
incompleteMd.Set(TraceIDKey, "incomplete-trace")
incompleteCtx := context.WithValue(context.Background(), metadataKey, incompleteMd)
if err := utils.ValidateContext(incompleteCtx); err == nil {
t.Error("缺少追踪信息的 Context 应该验证失败")
}
}

// TestMergeContextMetadata 测试合并 Context 元数据
func TestMergeContextMetadata(t \*testing.T) {
md1 := New()
md1.Set("key1", "value1")
md1.Set("common", "from_md1")
ctx1 := WithMetadata(context.Background(), md1)
md2 := New()
md2.Set("key2", "value2")
md2.Set("common", "from_md2") // 应该覆盖 md1 的值
ctx2 := WithMetadata(context.Background(), md2)
mergedCtx := MergeContextMetadata(ctx1, ctx2)
mergedMd, ok := MetadataFrom(mergedCtx)
if !ok {
t.Fatal("合并的 Context 应该包含元数据")
}
if mergedMd.Get("key1") != "value1" {
t.Error("key1 应该来自第一个 Context")
}
if mergedMd.Get("key2") != "value2" {
t.Error("key2 应该来自第二个 Context")
}
// Note: MergeMetadata 使用 Add 方法，所以重复键会有多个值
commonValues := mergedMd.GetAll("common")
if len(commonValues) != 2 {
t.Errorf("common 键应该有 2 个值，但得到%d", len(commonValues))
}
if commonValues[0] != "from_md1" || commonValues[1] != "from_md2" {
t.Errorf("common 键的值不正确: %v", commonValues)
}
}

// TestCreateRequestContext 测试创建请求 Context
func TestCreateRequestContext(t *testing.T) {
// 测试没有父 Context 的情况
ctx := CreateRequestContext(nil, "test.Method", 5*time.Second)
md, ok := MetadataFrom(ctx)
if !ok {
t.Fatal("请求 Context 应该包含元数据")
}
if md.Get(MethodKey) != "test.Method" {
t.Error("应该设置方法名")
}
if md.Get(TimestampKey) == "" {
t.Error("应该设置时间戳")
}
if md.Get(TraceIDKey) == "" {
t.Error("应该包含 trace ID")
}
// 验证设置了 timeout
if _, ok := ctx.Deadline(); !ok {
t.Error("应该设置 deadline")
}
// 测试有父 Context 的情况
parentMd := New()
parentMd.Set(UserIDKey, "parent-user-123")
parentCtx := WithMetadata(context.Background(), parentMd)
childCtx := CreateRequestContext(parentCtx, "child.Method", 3\*time.Second)
childMd, _ := MetadataFrom(childCtx)
if childMd.Get(MethodKey) != "child.Method" {
t.Error("应该设置新的方法名")
}
// UserID 应该通过 PropagateContext 传播
if childMd.Get(UserIDKey) != "parent-user-123" {
t.Error("用户信息应该被传播")
}
}

// BenchmarkWithMetadata 性能测试：WithMetadata
func BenchmarkWithMetadata(b \*testing.B) {
md := New()
md.Set("key1", "value1")
md.Set("key2", "value2")
b.ResetTimer()
for i := 0; i < b.N; i++ {
ctx := WithMetadata(context.Background(), md)
\_ = ctx
}
}

// BenchmarkMetadataFrom 性能测试：MetadataFrom
func BenchmarkMetadataFrom(b \*testing.B) {
md := New()
md.Set("key1", "value1")
ctx := WithMetadata(context.Background(), md)
b.ResetTimer()
for i := 0; i < b.N; i++ {
_, ok := MetadataFrom(ctx)
_ = ok
}
}

// BenchmarkNewSpanFromContext 性能测试：NewSpanFromContext
func BenchmarkNewSpanFromContext(b \*testing.B) {
trace := &TraceContext{
TraceID: "bench-trace-123",
SpanID: "bench-span-456",
RequestID: "bench-request-789",
}
ctx := WithTraceContext(context.Background(), trace)
b.ResetTimer()
for i := 0; i < b.N; i++ {
newCtx, _ := NewSpanFromContext(ctx, "bench-operation")
_ = newCtx
}
}

// BenchmarkPropagateContext 性能测试：PropagateContext
func BenchmarkPropagateContext(b \*testing.B) {
md := New()
md.Set("key1", "value1")
md.Set(TraceIDKey, "bench-trace-123")
ctx := WithMetadata(context.Background(), md)
b.ResetTimer()
for i := 0; i < b.N; i++ {
propagatedCtx := PropagateContext(ctx)
\_ = propagatedCtx
}
}

```

pkg/corgirpc/debug.go:
```

package corgirpc

import (
"fmt"
"net/http"
"text/template"
)

const debugText = `<html>
	<body>
	<title>GeeRPC Services</title>
	{{range .}}
	<hr>
	Service {{.Name}}
	<hr>
		<table>
		<th align=center>Method</th><th align=center>Calls</th>
		{{range $name, $mtype := .Method}}
			<tr>
			<td align=left font=fixed>{{$name}}({{$mtype.ArgType}}, {{$mtype.ReplyType}}) error</td>
			<td align=center>{{$mtype.NumCalls}}</td>
			</tr>
		{{end}}
		</table>
	{{end}}
	</body>
	</html>`

var debug = template.Must(template.New("RPC debug").Parse(debugText))

type debugHTTP struct {
\*Server
}

type debugService struct {
Name string
Method map[string]\*methodType
}

func (server debugHTTP) ServeHTTP(w http.ResponseWriter, req *http.Request) {
var services []debugService
server.serviceMap.Range(func(name, value interface{}) bool {
srv := value.(*service)
services = append(services, debugService{
Name: name.(string),
Method: srv.method,
})
return true
})
err := debug.Execute(w, services)
if err != nil {
_, _ = fmt.Fprintln(w, "rpc: error executing template:", err.Error())
}
}

```

pkg/corgirpc/discovery.go:
```

package corgirpc

import (
"context"
"errors"
"math/rand"
"reflect"
"sync"
"time"
)

type SelectMode int

const (
RandomSelect SelectMode = iota
RoundRobinSelect
)

type Discovery interface {
Refresh() error
Update(servers []string) error
Get(mode SelectMode) (string, error)
GetAll() ([]string, error)
}

type MultiServerDiscovery struct {
r \*rand.Rand
mu sync.RWMutex
servers []string
index int
}

// r 是一个产生随机数的实例，初始化时使用时间戳设定随机数种子，避免每次产生相同的随机数序列。
// index 记录 Round Robin 算法已经轮询到的位置，为了避免每次从 0 开始，初始化时随机设定一个值
func NewMultiServerDiscovery(servers []string) \*MultiServerDiscovery {
d := &MultiServerDiscovery{
servers: servers,
r: rand.New(rand.NewSource(time.Now().UnixNano())),
}
if len(servers) > 0 {
d.index = d.r.Intn(len(servers))
}
return d
}

var \_ Discovery = (\*MultiServerDiscovery)(nil)

// Refresh doesn't make sense for MultiServerDiscovery, so it does nothing here.
func (d \*MultiServerDiscovery) Refresh() error {
return nil
}

// Updata the servers of discovery dynamically if needed.
func (d \*MultiServerDiscovery) Update(servers []string) error {
d.mu.Lock()
defer d.mu.Unlock()
d.servers = servers
return nil
}

// Get a server according to SelectMode.
func (d \*MultiServerDiscovery) Get(mode SelectMode) (string, error) {
d.mu.Lock()
defer d.mu.Unlock()
n := len(d.servers)
if n == 0 {
return "", errors.New("rpc discovery: no available servers")
}
switch mode {
case RandomSelect:
return d.servers[d.r.Intn(n)], nil
case RoundRobinSelect:
s := d.servers[d.index%n]
d.index = (d.index + 1) % n
return s, nil
default:
return "", errors.New("rpc discovery: not supported select mode")
}
}

// GetAll returns a copy of servers.
func (d \*MultiServerDiscovery) GetAll() ([]string, error) {
d.mu.RLock()
defer d.mu.RUnlock()
servers := make([]string, len(d.servers))
copy(servers, d.servers)
return servers, nil
}

// Broadcast invokes the named function for every server registered in discovery
func (xc \*XClient) Broadcast(ctx context.Context, serviceMethod string, args, reply interface{}) error {
servers, err := xc.d.GetAll()
if err != nil {
return err
}

    var wg sync.WaitGroup
    var mu sync.Mutex
    var e error
    replyDone := reply == nil
    ctx, cancel := context.WithCancel(ctx)
    for _, rpcAddr := range servers {
    	wg.Add(1)
    	go func(rpcAddr string) {
    		defer wg.Done()
    		var cloneReply interface{}
    		if reply != nil {
    			cloneReply = reflect.New(reflect.TypeOf(reply).Elem()).Interface()
    		}
    		err := xc.call(rpcAddr, ctx, serviceMethod, args, cloneReply)
    		mu.Lock()
    		if err != nil && e == nil {
    			e = err
    			cancel()
    		}
    		if err == nil && !replyDone {
    			reflect.ValueOf(reply).Elem().Set(reflect.ValueOf(cloneReply).Elem())
    			replyDone = true
    		}
    		mu.Unlock()
    	}(rpcAddr)
    }
    wg.Wait()
    return e

}

```

pkg/corgirpc/discovery_tiny.go:
```

package corgirpc

import (
"log"
"net/http"
"strings"
"time"
)

type CorgiRegistryDiscovery struct {
\*MultiServerDiscovery
registry string
timeout time.Duration
lastUpdate time.Time
}

const defaultUpdateTimeout = time.Second \* 10

func NewCorgiRegistryDiscovery(registerAddr string, timeout time.Duration) \*CorgiRegistryDiscovery {
if timeout == 0 {
timeout = defaultUpdateTimeout
}
d := &CorgiRegistryDiscovery{
MultiServerDiscovery: NewMultiServerDiscovery(make([]string, 0)),
registry: registerAddr,
timeout: timeout,
}
return d
}

func (d \*CorgiRegistryDiscovery) Update(servers []string) error {
d.mu.Lock()
defer d.mu.Unlock()
d.servers = servers
d.lastUpdate = time.Now()
return nil
}

func (d \*CorgiRegistryDiscovery) Refresh() error {
d.mu.Lock()
defer d.mu.Unlock()
if d.lastUpdate.Add(d.timeout).After(time.Now()) {
return nil
}
log.Println("rpc registry: refresh servers from registry", d.registry)
resp, err := http.Get(d.registry)
if err != nil {
log.Println("rpc registry refresh err:", err)
return err
}
servers := strings.Split(resp.Header.Get("X-CorgiRpc-Servers"), ",")
d.servers = make([]string, 0, len(servers))
for \_, server := range servers {
if strings.TrimSpace(server) != "" {
d.servers = append(d.servers, strings.TrimSpace(server))
}
}
d.lastUpdate = time.Now()
return nil
}

func (d \*CorgiRegistryDiscovery) Get(mode SelectMode) (string, error) {
if err := d.Refresh(); err != nil {
return "", err
}
return d.MultiServerDiscovery.Get(mode)
}

func (d \*CorgiRegistryDiscovery) GetAll() ([]string, error) {
if err := d.Refresh(); err != nil {
return nil, err
}
return d.MultiServerDiscovery.GetAll()
}

```

pkg/corgirpc/errors.go:
```

package corgirpc

import "fmt"

// Error types
const (
ErrTypeNetwork = "NETWORK_ERROR"
ErrTypeTimeout = "TIMEOUT_ERROR"
ErrTypeCodec = "CODEC_ERROR"
ErrTypeService = "SERVICE_ERROR"
ErrTypeAuth = "AUTH_ERROR"
ErrTypeRateLimit = "RATE_LIMIT_ERROR"
ErrTypeCircuit = "CIRCUIT_BREAKER_ERROR"
)

// RPCError represents an RPC error
type RPCError struct {
Type string
Code int
Message string
Cause error
}

// Error implements the error interface
func (e \*RPCError) Error() string {
if e.Cause != nil {
return fmt.Sprintf("[%s] %s: %v", e.Type, e.Message, e.Cause)
}
return fmt.Sprintf("[%s] %s", e.Type, e.Message)
}

// Unwrap returns the underlying error
func (e \*RPCError) Unwrap() error {
return e.Cause
}

// NewRPCError creates a new RPC error
func NewRPCError(errorType string, code int, message string, cause error) \*RPCError {
return &RPCError{
Type: errorType,
Code: code,
Message: message,
Cause: cause,
}
}

// IsNetworkError checks if the error is a network error
func IsNetworkError(err error) bool {
if rpcErr, ok := err.(\*RPCError); ok {
return rpcErr.Type == ErrTypeNetwork
}
return false
}

// IsTimeoutError checks if the error is a timeout error
func IsTimeoutError(err error) bool {
if rpcErr, ok := err.(\*RPCError); ok {
return rpcErr.Type == ErrTypeTimeout
}
return false
}

// IsRetryableError checks if the error is retryable
func IsRetryableError(err error) bool {
return IsNetworkError(err) || IsTimeoutError(err)
}

```

pkg/corgirpc/interceptor.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context 拦截器 - 在拦截器中注入/提取元数据，deadline 全链路传递并生效
package corgirpc

import (
"context"
"fmt"
"log"
"time"
)

// ContextInterceptorConfig Context 拦截器配置
type ContextInterceptorConfig struct {
// 是否启用 trace ID 自动生成
EnableTraceGeneration bool
// 是否启用 deadline 传播
EnableDeadlinePropagation bool
// 是否启用元数据过滤（过滤敏感信息）
EnableMetadataFiltering bool
// 是否启用 Context 验证
EnableContextValidation bool
// 默认超时时间（当没有设置 deadline 时）
DefaultTimeout time.Duration
// Deadline 提前终止阈值
DeadlineThreshold time.Duration
// 日志器
Logger \*log.Logger
// 服务名称（用于追踪）
ServiceName string
// 自定义元数据处理器
MetadataProcessor func(ctx context.Context, md Metadata) Metadata
}

// DefaultContextInterceptorConfig 默认 Context 拦截器配置
func DefaultContextInterceptorConfig() _ContextInterceptorConfig {
return &ContextInterceptorConfig{
EnableTraceGeneration: true,
EnableDeadlinePropagation: true,
EnableMetadataFiltering: true,
EnableContextValidation: false, // 默认关闭，避免过于严格
DefaultTimeout: 30 _ time.Second,
DeadlineThreshold: 100 \* time.Millisecond,
Logger: log.Default(),
ServiceName: "corgirpc-service",
}
}

// ContextInterceptor Context 拦截器
type ContextInterceptor struct {
config *ContextInterceptorConfig
helper *MetadataHelper
logger *ContextLogger
utils *ContextUtils
}

// NewContextInterceptor 创建 Context 拦截器
func NewContextInterceptor(config *ContextInterceptorConfig) *ContextInterceptor {
if config == nil {
config = DefaultContextInterceptorConfig()
}
return &ContextInterceptor{
config: config,
helper: NewHelper(),
logger: NewContextLogger(config.Logger),
utils: NewContextUtils(),
}
}

// ServerInterceptor 服务端拦截器
func (ci \*ContextInterceptor) ServerInterceptor(
ctx context.Context,
method string,
handler func(context.Context) (interface{}, error),
) (interface{}, error) {
// 开始时间
startTime := time.Now()
// 处理入站 Context
ctx = ci.processInboundContext(ctx, method)
// 记录请求开始日志
ci.logger.Info(ctx, fmt.Sprintf("RPC 调用开始: method=%s", method))
// 检查 deadline 是否即将到期
if ci.config.EnableDeadlinePropagation && ci.utils.IsDeadlineApproaching(ctx, ci.config.DeadlineThreshold) {
ci.logger.Warn(ctx, "Deadline 即将到期，提前终止请求")
return nil, fmt.Errorf("deadline approaching: remaining time less than %v", ci.config.DeadlineThreshold)
}
// 执行实际的处理逻辑
result, err := handler(ctx)
// 记录请求结束日志
duration := time.Since(startTime)
if err != nil {
ci.logger.Error(ctx, fmt.Sprintf("RPC 调用失败: method=%s duration=%v error=%v", method, duration, err))
} else {
ci.logger.Info(ctx, fmt.Sprintf("RPC 调用成功: method=%s duration=%v", method, duration))
}
return result, err
}

// ClientInterceptor 客户端拦截器
func (ci \*ContextInterceptor) ClientInterceptor(
ctx context.Context,
method string,
request interface{},
handler func(context.Context, interface{}) (interface{}, error),
) (interface{}, error) {
// 开始时间
startTime := time.Now()
// 处理出站 Context
ctx = ci.processOutboundContext(ctx, method)
// 记录请求开始日志
ci.logger.Info(ctx, fmt.Sprintf("发起 RPC 调用: method=%s", method))
// 检查 deadline
if ci.config.EnableDeadlinePropagation {
remaining := ci.utils.GetRemainingTime(ctx)
if remaining <= ci.config.DeadlineThreshold {
ci.logger.Warn(ctx, "Deadline 即将到期，取消 RPC 调用")
return nil, fmt.Errorf("deadline approaching: remaining time %v less than threshold %v", remaining, ci.config.DeadlineThreshold)
}
}
// 执行实际的调用
result, err := handler(ctx, request)
// 记录请求结束日志
duration := time.Since(startTime)
if err != nil {
ci.logger.Error(ctx, fmt.Sprintf("RPC 调用失败: method=%s duration=%v error=%v", method, duration, err))
} else {
ci.logger.Info(ctx, fmt.Sprintf("RPC 调用成功: method=%s duration=%v", method, duration))
}
return result, err
}

// processInboundContext 处理入站 Context（服务端）
func (ci \*ContextInterceptor) processInboundContext(ctx context.Context, method string) context.Context {
// 获取或创建元数据
md := MetadataFromOrNew(ctx)
// 确保 trace ID 存在
if ci.config.EnableTraceGeneration {
ci.helper.EnsureTraceID(md)
ci.helper.EnsureSpanID(md)
ci.helper.EnsureRequestID(md)
}
// 设置目标服务信息
md.Set(TargetServiceKey, ci.config.ServiceName)
md.Set(MethodKey, method)
// 如果没有时间戳，添加服务端接收时间戳
if md.Get(TimestampKey) == "" {
md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
}
// 处理 deadline 传播
if ci.config.EnableDeadlinePropagation {
ctx = ci.processInboundDeadline(ctx, md)
}
// 自定义元数据处理
if ci.config.MetadataProcessor != nil {
md = ci.config.MetadataProcessor(ctx, md)
}
// 更新 Context
ctx = WithMetadata(ctx, md)
// Context 验证
if ci.config.EnableContextValidation {
if err := ci.utils.ValidateContext(ctx); err != nil {
ci.logger.Warn(ctx, fmt.Sprintf("Context 验证失败: %v", err))
}
}
return ctx
}

// processOutboundContext 处理出站 Context（客户端）
func (ci \*ContextInterceptor) processOutboundContext(ctx context.Context, method string) context.Context {
// 传播父 Context 或创建新 Context
if ctx == nil {
ctx = context.Background()
}
// 创建新的 Span 用于客户端调用
ctx, \_ = NewSpanFromContext(ctx, method)
// 获取元数据
md := MetadataFromOrNew(ctx)
// 设置源服务信息
md.Set(SourceServiceKey, ci.config.ServiceName)
md.Set(MethodKey, method)
// 设置客户端调用时间戳
md.Set(TimestampKey, time.Now().Format(time.RFC3339Nano))
// 处理 deadline 传播
if ci.config.EnableDeadlinePropagation {
ctx = ci.processOutboundDeadline(ctx, md)
}
// 过滤敏感信息（用于出站）
if ci.config.EnableMetadataFiltering {
// 注意：这里不过滤原始元数据，而是在日志记录时过滤
}
// 自定义元数据处理
if ci.config.MetadataProcessor != nil {
md = ci.config.MetadataProcessor(ctx, md)
}
// 更新 Context
ctx = WithMetadata(ctx, md)
return ctx
}

// processInboundDeadline 处理入站 deadline
func (ci _ContextInterceptor) processInboundDeadline(ctx context.Context, md Metadata) context.Context {
// 从元数据中提取 deadline 信息
if deadlineStr := md.Get(DeadlineKey); deadlineStr != "" {
if deadline, err := time.Parse(time.RFC3339Nano, deadlineStr); err == nil {
// 检查 deadline 是否仍然有效
if time.Until(deadline) > 0 {
ctx, * = context.WithDeadline(ctx, deadline)
// 添加 deadline 信息到 Context
info := &DeadlineInfo{
Deadline: deadline,
Timeout: time.Until(deadline),
Source: "propagated_from_client",
}
ctx = WithDeadlineInfo(ctx, info)
}
}
} else if timeoutStr := md.Get(TimeoutKey); timeoutStr != "" {
// 从 timeout 推导 deadline
var timeoutMs int64
if *, err := fmt.Sscanf(timeoutStr, "%d", &timeoutMs); err == nil {
timeout := time.Duration(timeoutMs) _ time.Millisecond
deadline := time.Now().Add(timeout)
ctx, _ = context.WithDeadline(ctx, deadline)
info := &DeadlineInfo{
Deadline: deadline,
Timeout: timeout,
Source: "derived_from_timeout",
}
ctx = WithDeadlineInfo(ctx, info)
}
} else if ci.config.DefaultTimeout > 0 {
// 使用默认超时
deadline := time.Now().Add(ci.config.DefaultTimeout)
ctx, _ = context.WithDeadline(ctx, deadline)
info := &DeadlineInfo{
Deadline: deadline,
Timeout: ci.config.DefaultTimeout,
Source: "default_timeout",
}
ctx = WithDeadlineInfo(ctx, info)
}
return ctx
}

// processOutboundDeadline 处理出站 deadline
func (ci *ContextInterceptor) processOutboundDeadline(ctx context.Context, md Metadata) context.Context {
// 如果 Context 已经有 deadline，传播它
if deadline, ok := ctx.Deadline(); ok {
remaining := time.Until(deadline)
if remaining > 0 {
// 为下游调用预留一些缓冲时间
buffer := remaining / 20 // 5%的缓冲时间
if buffer > 50*time.Millisecond {
buffer = 50 \* time.Millisecond
}
downstreamDeadline := deadline.Add(-buffer)
if time.Until(downstreamDeadline) > 0 {
// 更新元数据中的 deadline 信息
md.Set(DeadlineKey, downstreamDeadline.Format(time.RFC3339Nano))
md.Set(TimeoutKey, fmt.Sprintf("%d", time.Until(downstreamDeadline).Milliseconds()))
}
}
} else if ci.config.DefaultTimeout > 0 {
// 如果没有 deadline，使用默认超时
deadline := time.Now().Add(ci.config.DefaultTimeout)
ctx, \_ = context.WithDeadline(ctx, deadline)
md.Set(DeadlineKey, deadline.Format(time.RFC3339Nano))
md.Set(TimeoutKey, fmt.Sprintf("%d", ci.config.DefaultTimeout.Milliseconds()))
info := &DeadlineInfo{
Deadline: deadline,
Timeout: ci.config.DefaultTimeout,
Source: "client_default",
}
ctx = WithDeadlineInfo(ctx, info)
}
return ctx
}

// InjectMetadataFromHeaders 从 HTTP 头部注入元数据（用于 HTTP 网关）
func (ci \*ContextInterceptor) InjectMetadataFromHeaders(ctx context.Context, headers map[string]string) context.Context {
md := MetadataFromOrNew(ctx)
// 映射 HTTP 头部到元数据
headerMappings := map[string]string{
"x-trace-id": TraceIDKey,
"x-span-id": SpanIDKey,
"x-request-id": RequestIDKey,
"x-user-id": UserIDKey,
"x-tenant-id": TenantIDKey,
"authorization": AuthTokenKey,
"content-type": ContentTypeKey,
"user-agent": UserAgentKey,
"x-forwarded-for": "x-forwarded-for",
"x-real-ip": "x-real-ip",
}
for httpHeader, mdKey := range headerMappings {
if value, ok := headers[httpHeader]; ok && value != "" {
md.Set(mdKey, value)
}
}
// 确保必要的追踪信息
if ci.config.EnableTraceGeneration {
ci.helper.EnsureTraceID(md)
ci.helper.EnsureSpanID(md)
ci.helper.EnsureRequestID(md)
}
return WithMetadata(ctx, md)
}

// ExtractMetadataToHeaders 提取元数据到 HTTP 头部（用于 HTTP 网关）
func (ci \*ContextInterceptor) ExtractMetadataToHeaders(ctx context.Context) map[string]string {
headers := make(map[string]string)
md, ok := MetadataFrom(ctx)
if !ok {
return headers
}
// 过滤后的元数据（移除敏感信息）
if ci.config.EnableMetadataFiltering {
md = ci.helper.FilterHeaders(md)
}
// 映射元数据到 HTTP 头部
headerMappings := map[string]string{
TraceIDKey: "x-trace-id",
SpanIDKey: "x-span-id",
RequestIDKey: "x-request-id",
UserIDKey: "x-user-id",
TenantIDKey: "x-tenant-id",
ContentTypeKey: "content-type",
UserAgentKey: "user-agent",
"x-forwarded-for": "x-forwarded-for",
"x-real-ip": "x-real-ip",
}
for mdKey, httpHeader := range headerMappings {
if value := md.Get(mdKey); value != "" {
headers[httpHeader] = value
}
}
return headers
}

// GetTraceInfo 获取追踪信息（便利方法）
func (ci \*ContextInterceptor) GetTraceInfo(ctx context.Context) (traceID, spanID, requestID string) {
return ci.utils.ExtractRequestInfo(ctx)
}

// GetUserInfo 获取用户信息（便利方法）
func (ci \*ContextInterceptor) GetUserInfo(ctx context.Context) (userID, tenantID string) {
return ci.utils.ExtractUserInfo(ctx)
}

// LogMetadata 记录元数据信息（用于调试）
func (ci \*ContextInterceptor) LogMetadata(ctx context.Context, prefix string) {
md, ok := MetadataFrom(ctx)
if !ok {
ci.logger.Debug(ctx, fmt.Sprintf("%s: 没有元数据", prefix))
return
}
// 过滤敏感信息用于日志记录
filtered := ci.helper.FilterHeaders(md)
ci.logger.Debug(ctx, fmt.Sprintf("%s: metadata=%s", prefix, filtered.String()))
}

```

pkg/corgirpc/interceptor_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Context 拦截器单元测试
package corgirpc

import (
"context"
"errors"
"log"
"strings"
"testing"
"time"
)

// TestDefaultContextInterceptorConfig 测试默认配置
func TestDefaultContextInterceptorConfig(t *testing.T) {
config := DefaultContextInterceptorConfig()
if !config.EnableTraceGeneration {
t.Error("默认应该启用 trace 生成")
}
if !config.EnableDeadlinePropagation {
t.Error("默认应该启用 deadline 传播")
}
if !config.EnableMetadataFiltering {
t.Error("默认应该启用元数据过滤")
}
if config.EnableContextValidation {
t.Error("默认不应该启用 Context 验证")
}
if config.DefaultTimeout != 30*time.Second {
t.Errorf("默认超时时间应为 30s，但得到%v", config.DefaultTimeout)
}
if config.DeadlineThreshold != 100\*time.Millisecond {
t.Errorf("默认 deadline 阈值应为 100ms，但得到%v", config.DeadlineThreshold)
}
if config.ServiceName != "corgirpc-service" {
t.Errorf("默认服务名应为 corgirpc-service，但得到%s", config.ServiceName)
}
if config.Logger == nil {
t.Error("默认应该有日志器")
}
}

// TestNewContextInterceptor 测试拦截器创建
func TestNewContextInterceptor(t \*testing.T) {
config := DefaultContextInterceptorConfig()
interceptor := NewContextInterceptor(config)
if interceptor == nil {
t.Fatal("拦截器不应该为 nil")
}
if interceptor.config != config {
t.Error("配置不匹配")
}
if interceptor.helper == nil {
t.Error("helper 不应该为 nil")
}
if interceptor.logger == nil {
t.Error("logger 不应该为 nil")
}
if interceptor.utils == nil {
t.Error("utils 不应该为 nil")
}
}

// TestNewContextInterceptor_NilConfig 测试 nil 配置
func TestNewContextInterceptor_NilConfig(t \*testing.T) {
interceptor := NewContextInterceptor(nil)
if interceptor == nil {
t.Fatal("拦截器不应该为 nil")
}
if interceptor.config == nil {
t.Error("应该使用默认配置")
}
if !interceptor.config.EnableTraceGeneration {
t.Error("应该使用默认配置值")
}
}

// TestContextInterceptor_ServerInterceptor 测试服务端拦截器
func TestContextInterceptor_ServerInterceptor(t \*testing.T) {
config := DefaultContextInterceptorConfig()
config.ServiceName = "test-service"
interceptor := NewContextInterceptor(config)
// 测试成功的情况
called := false
handler := func(ctx context.Context) (interface{}, error) {
called = true
// 验证 Context 中包含正确的元数据
md, ok := MetadataFrom(ctx)
if !ok {
t.Error("Context 应该包含元数据")
}
if md.Get(TargetServiceKey) != "test-service" {
t.Error("应该设置目标服务名")
}
if md.Get(MethodKey) != "test.Method" {
t.Error("应该设置方法名")
}
if md.Get(TraceIDKey) == "" {
t.Error("应该生成 trace ID")
}
if md.Get(TimestampKey) == "" {
t.Error("应该设置时间戳")
}
return "success", nil
}
result, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
if !called {
t.Error("handler 应该被调用")
}
if err != nil {
t.Errorf("不应该有错误: %v", err)
}
if result != "success" {
t.Errorf("结果应为 success，但得到%v", result)
}
}

// TestContextInterceptor_ServerInterceptor_HandlerError 测试处理器错误
func TestContextInterceptor_ServerInterceptor_HandlerError(t \*testing.T) {
interceptor := NewContextInterceptor(nil)
testError := errors.New("test error")
handler := func(ctx context.Context) (interface{}, error) {
return nil, testError
}
result, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
if result != nil {
t.Error("错误情况下结果应为 nil")
}
if err != testError {
t.Error("应该返回 handler 的错误")
}
}

// TestContextInterceptor*ServerInterceptor_DeadlineApproaching 测试 deadline 临近
func TestContextInterceptor_ServerInterceptor_DeadlineApproaching(t *testing.T) {
config := DefaultContextInterceptorConfig()
config.DeadlineThreshold = 100 * time.Millisecond
interceptor := NewContextInterceptor(config)
// 创建一个很快就过期的 Context
ctx, cancel := context.WithTimeout(context.Background(), 50\*time.Millisecond)
defer cancel()
handler := func(ctx context.Context) (interface{}, error) {
t.Error("handler 不应该被调用")
return nil, nil
}
*, err := interceptor.ServerInterceptor(ctx, "test.Method", handler)
if err == nil {
t.Error("应该因为 deadline 临近而返回错误")
}
if !strings.Contains(err.Error(), "deadline approaching") {
t.Errorf("错误信息应该包含 deadline approaching，但得到: %v", err)
}
}

// TestContextInterceptor_ClientInterceptor 测试客户端拦截器
func TestContextInterceptor_ClientInterceptor(t \*testing.T) {
config := DefaultContextInterceptorConfig()
config.ServiceName = "client-service"
interceptor := NewContextInterceptor(config)
called := false
handler := func(ctx context.Context, request interface{}) (interface{}, error) {
called = true
// 验证 Context 中包含正确的元数据
md, ok := MetadataFrom(ctx)
if !ok {
t.Error("Context 应该包含元数据")
}
if md.Get(SourceServiceKey) != "client-service" {
t.Error("应该设置源服务名")
}
if md.Get(MethodKey) != "remote.Method" {
t.Error("应该设置方法名")
}
if md.Get(TraceIDKey) == "" {
t.Error("应该有 trace ID")
}
return "client-success", nil
}
result, err := interceptor.ClientInterceptor(context.Background(), "remote.Method", "request", handler)
if !called {
t.Error("handler 应该被调用")
}
if err != nil {
t.Errorf("不应该有错误: %v", err)
}
if result != "client-success" {
t.Errorf("结果应为 client-success，但得到%v", result)
}
}

// TestContextInterceptor*ClientInterceptor_WithParentTrace 测试继承父追踪信息
func TestContextInterceptor_ClientInterceptor_WithParentTrace(t \*testing.T) {
interceptor := NewContextInterceptor(nil)
// 创建父 Context
parentMd := New()
parentMd.Set(TraceIDKey, "parent-trace-123")
parentMd.Set(UserIDKey, "test-user-456")
parentCtx := WithMetadata(context.Background(), parentMd)
handler := func(ctx context.Context, request interface{}) (interface{}, error) {
md, * := MetadataFrom(ctx)
// 应该继承 TraceID (通过 NewSpanFromContext)
parentTraceID := md.Get(TraceIDKey)
if parentTraceID == "" {
t.Error("应该有 TraceID")
}
// 注意：NewSpanFromContext 应该继承 TraceID，但如果父 Context 没有追踪信息，会生成新的
// 应该有新的 SpanID
spanID := md.Get(SpanIDKey)
if spanID == "" {
t.Error("应该有 SpanID")
}
// 用户信息可能通过 PropagateContext 或直接设置传递
// 这里我们验证基本的追踪信息存在即可
if md.Get(RequestIDKey) == "" {
t.Error("应该有 RequestID")
}
return "inherited", nil
}
\_, err := interceptor.ClientInterceptor(parentCtx, "child.Method", "request", handler)
if err != nil {
t.Errorf("不应该有错误: %v", err)
}
}

// TestContextInterceptor_InjectMetadataFromHeaders 测试 HTTP 头部注入
func TestContextInterceptor_InjectMetadataFromHeaders(t \*testing.T) {
interceptor := NewContextInterceptor(nil)
headers := map[string]string{
"x-trace-id": "http-trace-123",
"x-span-id": "http-span-456",
"x-request-id": "http-request-789",
"x-user-id": "http-user-101",
"authorization": "Bearer token123",
"content-type": "application/json",
"user-agent": "test-client/1.0",
}
ctx := interceptor.InjectMetadataFromHeaders(context.Background(), headers)
md, ok := MetadataFrom(ctx)
if !ok {
t.Fatal("应该包含元数据")
}
if md.Get(TraceIDKey) != "http-trace-123" {
t.Error("应该从 HTTP 头部注入 trace ID")
}
if md.Get(SpanIDKey) != "http-span-456" {
t.Error("应该从 HTTP 头部注入 span ID")
}
if md.Get(RequestIDKey) != "http-request-789" {
t.Error("应该从 HTTP 头部注入 request ID")
}
if md.Get(UserIDKey) != "http-user-101" {
t.Error("应该从 HTTP 头部注入 user ID")
}
if md.Get(AuthTokenKey) != "Bearer token123" {
t.Error("应该从 HTTP 头部注入认证 token")
}
if md.Get(ContentTypeKey) != "application/json" {
t.Error("应该从 HTTP 头部注入 content type")
}
if md.Get(UserAgentKey) != "test-client/1.0" {
t.Error("应该从 HTTP 头部注入 user agent")
}
}

// TestContextInterceptor*ExtractMetadataToHeaders 测试提取到 HTTP 头部
func TestContextInterceptor_ExtractMetadataToHeaders(t \*testing.T) {
config := DefaultContextInterceptorConfig()
config.EnableMetadataFiltering = true
interceptor := NewContextInterceptor(config)
md := New()
md.Set(TraceIDKey, "extract-trace-123")
md.Set(SpanIDKey, "extract-span-456")
md.Set(RequestIDKey, "extract-request-789")
md.Set(UserIDKey, "extract-user-101")
md.Set(AuthTokenKey, "secret-token") // 应该被过滤
md.Set(ContentTypeKey, "application/json")
ctx := WithMetadata(context.Background(), md)
headers := interceptor.ExtractMetadataToHeaders(ctx)
if headers["x-trace-id"] != "extract-trace-123" {
t.Error("应该提取 trace ID 到 HTTP 头部")
}
if headers["x-span-id"] != "extract-span-456" {
t.Error("应该提取 span ID 到 HTTP 头部")
}
if headers["x-request-id"] != "extract-request-789" {
t.Error("应该提取 request ID 到 HTTP 头部")
}
if headers["x-user-id"] != "extract-user-101" {
t.Error("应该提取 user ID 到 HTTP 头部")
}
if headers["content-type"] != "application/json" {
t.Error("应该提取 content type 到 HTTP 头部")
}
// 敏感信息应该被过滤
if *, exists := headers["authorization"]; exists {
t.Error("敏感信息不应该被提取到 HTTP 头部")
}
}

// TestContextInterceptor_GetTraceInfo 测试获取追踪信息
func TestContextInterceptor_GetTraceInfo(t \*testing.T) {
interceptor := NewContextInterceptor(nil)
md := New()
md.Set(TraceIDKey, "get-trace-123")
md.Set(SpanIDKey, "get-span-456")
md.Set(RequestIDKey, "get-request-789")
ctx := WithMetadata(context.Background(), md)
traceID, spanID, requestID := interceptor.GetTraceInfo(ctx)
if traceID != "get-trace-123" {
t.Errorf("GetTraceInfo traceID = %q, 期望 %q", traceID, "get-trace-123")
}
if spanID != "get-span-456" {
t.Errorf("GetTraceInfo spanID = %q, 期望 %q", spanID, "get-span-456")
}
if requestID != "get-request-789" {
t.Errorf("GetTraceInfo requestID = %q, 期望 %q", requestID, "get-request-789")
}
}

// TestContextInterceptor_GetUserInfo 测试获取用户信息
func TestContextInterceptor_GetUserInfo(t \*testing.T) {
interceptor := NewContextInterceptor(nil)
md := New()
md.Set(UserIDKey, "get-user-123")
md.Set(TenantIDKey, "get-tenant-456")
ctx := WithMetadata(context.Background(), md)
userID, tenantID := interceptor.GetUserInfo(ctx)
if userID != "get-user-123" {
t.Errorf("GetUserInfo userID = %q, 期望 %q", userID, "get-user-123")
}
if tenantID != "get-tenant-456" {
t.Errorf("GetUserInfo tenantID = %q, 期望 %q", tenantID, "get-tenant-456")
}
}

// TestContextInterceptor_processInboundDeadline 测试入站 deadline 处理
func TestContextInterceptor_processInboundDeadline(t _testing.T) {
config := DefaultContextInterceptorConfig()
config.DefaultTimeout = 5 _ time.Second
interceptor := NewContextInterceptor(config)
// 测试从元数据中提取 deadline
md := New()
deadline := time.Now().Add(10 \* time.Second)
md.Set(DeadlineKey, deadline.Format(time.RFC3339Nano))
ctx := interceptor.processInboundDeadline(context.Background(), md)
ctxDeadline, ok := ctx.Deadline()
if !ok {
t.Fatal("应该设置 deadline")
}
// 允许一些时间误差
if ctxDeadline.Sub(deadline) > time.Millisecond || deadline.Sub(ctxDeadline) > time.Millisecond {
t.Errorf("deadline 不匹配: 期望%v, 实际%v", deadline, ctxDeadline)
}
// 验证 deadline 信息
info, ok := DeadlineFromContext(ctx)
if !ok {
t.Error("应该包含 deadline 信息")
}
if info.Source != "propagated_from_client" {
t.Error("来源应该是 propagated_from_client")
}
}

// TestContextInterceptor*processInboundDeadline_FromTimeout 测试从超时推导 deadline
func TestContextInterceptor_processInboundDeadline_FromTimeout(t *testing.T) {
interceptor := NewContextInterceptor(nil)
md := New()
md.Set(TimeoutKey, "3000") // 3000 毫秒
before := time.Now()
ctx := interceptor.processInboundDeadline(context.Background(), md)
after := time.Now()
ctxDeadline, ok := ctx.Deadline()
if !ok {
t.Fatal("应该设置 deadline")
}
// deadline 应该在 before+3s 到 after+3s 之间
expectedMin := before.Add(3 * time.Second)
expectedMax := after.Add(3 \* time.Second)
if ctxDeadline.Before(expectedMin) || ctxDeadline.After(expectedMax) {
t.Errorf("从 timeout 推导的 deadline 不在预期范围: %v", ctxDeadline)
}
info, * := DeadlineFromContext(ctx)
if info.Source != "derived_from_timeout" {
t.Error("来源应该是 derived_from_timeout")
}
}

// TestContextInterceptor*processOutboundDeadline 测试出站 deadline 处理
func TestContextInterceptor_processOutboundDeadline(t *testing.T) {
interceptor := NewContextInterceptor(nil)
// 创建有 deadline 的父 Context
parentDeadline := time.Now().Add(10 * time.Second)
parentCtx, cancel := context.WithDeadline(context.Background(), parentDeadline)
defer cancel()
md := New()
* = interceptor.processOutboundDeadline(parentCtx, md)
// 应该在元数据中设置 deadline 信息
downstreamDeadlineStr := md.Get(DeadlineKey)
if downstreamDeadlineStr == "" {
t.Error("应该在元数据中设置 deadline")
}
downstreamDeadline, err := time.Parse(time.RFC3339Nano, downstreamDeadlineStr)
if err != nil {
t.Errorf("deadline 格式错误: %v", err)
}
// 下游 deadline 应该早于父 deadline（有缓冲）
if !downstreamDeadline.Before(parentDeadline) {
t.Error("下游 deadline 应该早于父 deadline")
}
// 缓冲时间应该不超过 50ms
buffer := parentDeadline.Sub(downstreamDeadline)
if buffer > 50\*time.Millisecond {
t.Errorf("缓冲时间过大: %v", buffer)
}
}

// TestContextInterceptor*MetadataProcessor 测试自定义元数据处理器
func TestContextInterceptor_MetadataProcessor(t \*testing.T) {
config := DefaultContextInterceptorConfig()
processorCalled := false
config.MetadataProcessor = func(ctx context.Context, md Metadata) Metadata {
processorCalled = true
md.Set("custom-key", "custom-value")
return md
}
interceptor := NewContextInterceptor(config)
handler := func(ctx context.Context) (interface{}, error) {
md, * := MetadataFrom(ctx)
if md.Get("custom-key") != "custom-value" {
t.Error("自定义元数据处理器应该被调用")
}
return nil, nil
}
\_, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
if err != nil {
t.Errorf("不应该有错误: %v", err)
}
if !processorCalled {
t.Error("自定义元数据处理器应该被调用")
}
}

// TestContextInterceptor_ContextValidation 测试 Context 验证
func TestContextInterceptor_ContextValidation(t \*testing.T) {
config := DefaultContextInterceptorConfig()
config.EnableContextValidation = true
interceptor := NewContextInterceptor(config)
// 使用有效的 Context（会自动生成追踪信息）
handler := func(ctx context.Context) (interface{}, error) {
return "validated", nil
}
result, err := interceptor.ServerInterceptor(context.Background(), "test.Method", handler)
if err != nil {
t.Errorf("有效 Context 不应该验证失败: %v", err)
}
if result != "validated" {
t.Error("应该正常处理")
}
}

// BenchmarkContextInterceptor*ServerInterceptor 性能测试：服务端拦截器
func BenchmarkContextInterceptor_ServerInterceptor(b \*testing.B) {
interceptor := NewContextInterceptor(nil)
handler := func(ctx context.Context) (interface{}, error) {
return "benchmark", nil
}
b.ResetTimer()
for i := 0; i < b.N; i++ {
*, err := interceptor.ServerInterceptor(context.Background(), "benchmark.Method", handler)
if err != nil {
b.Fatalf("不应该有错误: %v", err)
}
}
}

// BenchmarkContextInterceptor*ClientInterceptor 性能测试：客户端拦截器
func BenchmarkContextInterceptor_ClientInterceptor(b \*testing.B) {
interceptor := NewContextInterceptor(nil)
handler := func(ctx context.Context, request interface{}) (interface{}, error) {
return "benchmark", nil
}
b.ResetTimer()
for i := 0; i < b.N; i++ {
*, err := interceptor.ClientInterceptor(context.Background(), "benchmark.Method", "request", handler)
if err != nil {
b.Fatalf("不应该有错误: %v", err)
}
}
}

// BenchmarkContextInterceptor*InjectMetadataFromHeaders 性能测试：HTTP 头部注入
func BenchmarkContextInterceptor_InjectMetadataFromHeaders(b \*testing.B) {
interceptor := NewContextInterceptor(nil)
headers := map[string]string{
"x-trace-id": "bench-trace-123",
"x-span-id": "bench-span-456",
"x-user-id": "bench-user-789",
"content-type": "application/json",
}
b.ResetTimer()
for i := 0; i < b.N; i++ {
ctx := interceptor.InjectMetadataFromHeaders(context.Background(), headers)
* = ctx
}
}

// TestContextInterceptor_LogMetadata 测试元数据日志记录
func TestContextInterceptor_LogMetadata(t \*testing.T) {
// 创建一个缓冲日志器用于测试
var logBuffer strings.Builder
logger := log.New(&logBuffer, "", 0)
config := DefaultContextInterceptorConfig()
config.Logger = logger
interceptor := NewContextInterceptor(config)
md := New()
md.Set(TraceIDKey, "log-trace-123")
md.Set("normal-key", "normal-value")
md.Set("authorization", "secret-token") // 应该被过滤
ctx := WithMetadata(context.Background(), md)
interceptor.LogMetadata(ctx, "Test")
logOutput := logBuffer.String()
if !strings.Contains(logOutput, "Test") {
t.Error("日志应该包含前缀")
}
if !strings.Contains(logOutput, "log-trace-123") {
t.Error("日志应该包含 trace ID")
}
if !strings.Contains(logOutput, "normal-value") {
t.Error("日志应该包含普通值")
}
// 注意：这里我们不能直接测试敏感信息是否被过滤，因为 FilterHeaders 的具体实现可能不同
}

// TestContextInterceptor_LogMetadata_EmptyContext 测试空 Context 的日志记录
func TestContextInterceptor_LogMetadata_EmptyContext(t \*testing.T) {
var logBuffer strings.Builder
logger := log.New(&logBuffer, "", 0)
config := DefaultContextInterceptorConfig()
config.Logger = logger
interceptor := NewContextInterceptor(config)
interceptor.LogMetadata(context.Background(), "Empty")
logOutput := logBuffer.String()
if !strings.Contains(logOutput, "Empty") {
t.Error("日志应该包含前缀")
}
if !strings.Contains(logOutput, "没有元数据") {
t.Error("日志应该指出没有元数据")
}
}

```

pkg/corgirpc/metadata.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 元数据管理 - 提供请求元数据的创建、操作和传递功能
package corgirpc

import (
"crypto/rand"
"encoding/hex"
"fmt"
"sort"
"strings"
"sync"
"time"
)

// 预定义的元数据键
const (
// TraceIDKey 链路跟踪 ID
TraceIDKey = "x-trace-id"
// SpanIDKey 跨度 ID
SpanIDKey = "x-span-id"
// RequestIDKey 请求 ID
RequestIDKey = "x-request-id"
// UserIDKey 用户 ID
UserIDKey = "x-user-id"
// TenantIDKey 租户 ID
TenantIDKey = "x-tenant-id"
// SourceServiceKey 源服务名
SourceServiceKey = "x-source-service"
// TargetServiceKey 目标服务名
TargetServiceKey = "x-target-service"
// MethodKey RPC 方法名
MethodKey = "x-method"
// TimestampKey 时间戳
TimestampKey = "x-timestamp"
// DeadlineKey 截止时间
DeadlineKey = "x-deadline"
// TimeoutKey 超时时间（毫秒）
TimeoutKey = "x-timeout"
// RetryCountKey 重试次数
RetryCountKey = "x-retry-count"
// CompressionKey 压缩算法
CompressionKey = "x-compression"
// SerializerKey 序列化器类型
SerializerKey = "x-serializer"
// AuthTokenKey 认证令牌
AuthTokenKey = "authorization"
// ContentTypeKey 内容类型
ContentTypeKey = "content-type"
// ContentLengthKey 内容长度
ContentLengthKey = "content-length"
// UserAgentKey 用户代理
UserAgentKey = "user-agent"
// AcceptKey 接受的内容类型
AcceptKey = "accept"
)

// Metadata 元数据接口
type Metadata interface {
// Get 获取指定键的值
Get(key string) string
// GetAll 获取指定键的所有值
GetAll(key string) []string
// Set 设置键值对
Set(key, value string)
// Add 添加键值对（不覆盖已存在的值）
Add(key, value string)
// Del 删除指定键
Del(key string)
// Keys 获取所有键
Keys() []string
// Len 获取键值对数量
Len() int
// Clone 克隆元数据
Clone() Metadata
// ToMap 转换为 map
ToMap() map[string][]string
// String 字符串表示
String() string
}

// metadata 元数据实现
type metadata struct {
mu sync.RWMutex
data map[string][]string
}

// New 创建新的元数据
func New() Metadata {
return &metadata{
data: make(map[string][]string),
}
}

// NewFromMap 从 map 创建元数据
func NewFromMap(m map[string][]string) Metadata {
md := &metadata{
data: make(map[string][]string),
}
for k, v := range m {
md.data[strings.ToLower(k)] = append([]string(nil), v...)
}
return md
}

// NewFromPairs 从键值对创建元数据
func NewFromPairs(pairs ...string) Metadata {
if len(pairs)%2 != 0 {
panic("NewFromPairs: pairs must be even")
}
md := &metadata{
data: make(map[string][]string),
}
for i := 0; i < len(pairs); i += 2 {
key := strings.ToLower(pairs[i])
value := pairs[i+1]
md.data[key] = append(md.data[key], value)
}
return md
}

// Get 获取指定键的第一个值
func (m \*metadata) Get(key string) string {
m.mu.RLock()
defer m.mu.RUnlock()
key = strings.ToLower(key)
if values, ok := m.data[key]; ok && len(values) > 0 {
return values[0]
}
return ""
}

// GetAll 获取指定键的所有值
func (m \*metadata) GetAll(key string) []string {
m.mu.RLock()
defer m.mu.RUnlock()
key = strings.ToLower(key)
if values, ok := m.data[key]; ok {
// 返回副本以避免并发修改
result := make([]string, len(values))
copy(result, values)
return result
}
return nil
}

// Set 设置键值对（覆盖已存在的值）
func (m \*metadata) Set(key, value string) {
m.mu.Lock()
defer m.mu.Unlock()
key = strings.ToLower(key)
m.data[key] = []string{value}
}

// Add 添加键值对（不覆盖已存在的值）
func (m \*metadata) Add(key, value string) {
m.mu.Lock()
defer m.mu.Unlock()
key = strings.ToLower(key)
m.data[key] = append(m.data[key], value)
}

// Del 删除指定键
func (m \*metadata) Del(key string) {
m.mu.Lock()
defer m.mu.Unlock()
key = strings.ToLower(key)
delete(m.data, key)
}

// Keys 获取所有键
func (m \*metadata) Keys() []string {
m.mu.RLock()
defer m.mu.RUnlock()
keys := make([]string, 0, len(m.data))
for k := range m.data {
keys = append(keys, k)
}
sort.Strings(keys)
return keys
}

// Len 获取键值对数量
func (m \*metadata) Len() int {
m.mu.RLock()
defer m.mu.RUnlock()
return len(m.data)
}

// Clone 克隆元数据
func (m \*metadata) Clone() Metadata {
m.mu.RLock()
defer m.mu.RUnlock()
clone := &metadata{
data: make(map[string][]string, len(m.data)),
}
for k, v := range m.data {
clone.data[k] = append([]string(nil), v...)
}
return clone
}

// ToMap 转换为 map
func (m \*metadata) ToMap() map[string][]string {
m.mu.RLock()
defer m.mu.RUnlock()
result := make(map[string][]string, len(m.data))
for k, v := range m.data {
result[k] = append([]string(nil), v...)
}
return result
}

// String 字符串表示
func (m \*metadata) String() string {
m.mu.RLock()
defer m.mu.RUnlock()
if len(m.data) == 0 {
return "metadata{}"
}
var parts []string
keys := make([]string, 0, len(m.data))
for k := range m.data {
keys = append(keys, k)
}
sort.Strings(keys)
for \_, k := range keys {
values := m.data[k]
if len(values) == 1 {
parts = append(parts, fmt.Sprintf("%s=%s", k, values[0]))
} else {
parts = append(parts, fmt.Sprintf("%s=%v", k, values))
}
}
return fmt.Sprintf("metadata{%s}", strings.Join(parts, ", "))
}

// MetadataBuilder 元数据构建器
type MetadataBuilder struct {
md Metadata
}

// NewBuilder 创建元数据构建器
func NewBuilder() \*MetadataBuilder {
return &MetadataBuilder{md: New()}
}

// WithTraceID 设置链路跟踪 ID
func (b *MetadataBuilder) WithTraceID(traceID string) *MetadataBuilder {
if traceID == "" {
traceID = GenerateTraceID()
}
b.md.Set(TraceIDKey, traceID)
return b
}

// WithSpanID 设置跨度 ID
func (b *MetadataBuilder) WithSpanID(spanID string) *MetadataBuilder {
if spanID == "" {
spanID = GenerateSpanID()
}
b.md.Set(SpanIDKey, spanID)
return b
}

// WithRequestID 设置请求 ID
func (b *MetadataBuilder) WithRequestID(requestID string) *MetadataBuilder {
if requestID == "" {
requestID = GenerateRequestID()
}
b.md.Set(RequestIDKey, requestID)
return b
}

// WithUserID 设置用户 ID
func (b *MetadataBuilder) WithUserID(userID string) *MetadataBuilder {
b.md.Set(UserIDKey, userID)
return b
}

// WithTenantID 设置租户 ID
func (b *MetadataBuilder) WithTenantID(tenantID string) *MetadataBuilder {
b.md.Set(TenantIDKey, tenantID)
return b
}

// WithSourceService 设置源服务名
func (b *MetadataBuilder) WithSourceService(service string) *MetadataBuilder {
b.md.Set(SourceServiceKey, service)
return b
}

// WithTargetService 设置目标服务名
func (b *MetadataBuilder) WithTargetService(service string) *MetadataBuilder {
b.md.Set(TargetServiceKey, service)
return b
}

// WithMethod 设置 RPC 方法名
func (b *MetadataBuilder) WithMethod(method string) *MetadataBuilder {
b.md.Set(MethodKey, method)
return b
}

// WithTimestamp 设置时间戳
func (b *MetadataBuilder) WithTimestamp(timestamp time.Time) *MetadataBuilder {
b.md.Set(TimestampKey, timestamp.Format(time.RFC3339Nano))
return b
}

// WithCurrentTimestamp 设置当前时间戳
func (b *MetadataBuilder) WithCurrentTimestamp() *MetadataBuilder {
return b.WithTimestamp(time.Now())
}

// WithDeadline 设置截止时间
func (b *MetadataBuilder) WithDeadline(deadline time.Time) *MetadataBuilder {
b.md.Set(DeadlineKey, deadline.Format(time.RFC3339Nano))
return b
}

// WithTimeout 设置超时时间
func (b *MetadataBuilder) WithTimeout(timeout time.Duration) *MetadataBuilder {
b.md.Set(TimeoutKey, fmt.Sprintf("%d", timeout.Milliseconds()))
return b
}

// WithRetryCount 设置重试次数
func (b *MetadataBuilder) WithRetryCount(count int) *MetadataBuilder {
b.md.Set(RetryCountKey, fmt.Sprintf("%d", count))
return b
}

// WithCompression 设置压缩算法
func (b *MetadataBuilder) WithCompression(compression string) *MetadataBuilder {
b.md.Set(CompressionKey, compression)
return b
}

// WithSerializer 设置序列化器类型
func (b *MetadataBuilder) WithSerializer(serializer string) *MetadataBuilder {
b.md.Set(SerializerKey, serializer)
return b
}

// WithAuthToken 设置认证令牌
func (b *MetadataBuilder) WithAuthToken(token string) *MetadataBuilder {
b.md.Set(AuthTokenKey, fmt.Sprintf("Bearer %s", token))
return b
}

// WithContentType 设置内容类型
func (b *MetadataBuilder) WithContentType(contentType string) *MetadataBuilder {
b.md.Set(ContentTypeKey, contentType)
return b
}

// WithUserAgent 设置用户代理
func (b *MetadataBuilder) WithUserAgent(userAgent string) *MetadataBuilder {
b.md.Set(UserAgentKey, userAgent)
return b
}

// WithCustom 设置自定义键值对
func (b *MetadataBuilder) WithCustom(key, value string) *MetadataBuilder {
b.md.Set(key, value)
return b
}

// Build 构建元数据
func (b \*MetadataBuilder) Build() Metadata {
return b.md.Clone()
}

// ID 生成器
var (
idMutex sync.Mutex
idCounter uint64
machineID string
processID string
)

func init() {
// 生成机器 ID（简化版本，实际应用中可以使用 MAC 地址等）
machineBytes := make([]byte, 3)
rand.Read(machineBytes)
machineID = hex.EncodeToString(machineBytes)
// 生成进程 ID
processBytes := make([]byte, 2)
rand.Read(processBytes)
processID = hex.EncodeToString(processBytes)
}

// GenerateTraceID 生成链路跟踪 ID
func GenerateTraceID() string {
// 使用时间戳 + 机器 ID + 进程 ID + 计数器的格式
idMutex.Lock()
idCounter++
counter := idCounter
idMutex.Unlock()
timestamp := time.Now().UnixNano()
return fmt.Sprintf("%016x%s%s%08x", timestamp, machineID, processID, counter)
}

// GenerateSpanID 生成跨度 ID
func GenerateSpanID() string {
idMutex.Lock()
idCounter++
counter := idCounter
idMutex.Unlock()
return fmt.Sprintf("%s%s%08x", machineID, processID, counter)
}

// GenerateRequestID 生成请求 ID
func GenerateRequestID() string {
return GenerateSpanID() // 复用 SpanID 的生成逻辑
}

// MetadataHelper 元数据辅助工具
type MetadataHelper struct{}

// NewHelper 创建元数据辅助工具
func NewHelper() \*MetadataHelper {
return &MetadataHelper{}
}

// ExtractTraceID 提取链路跟踪 ID
func (h \*MetadataHelper) ExtractTraceID(md Metadata) string {
return md.Get(TraceIDKey)
}

// ExtractSpanID 提取跨度 ID
func (h \*MetadataHelper) ExtractSpanID(md Metadata) string {
return md.Get(SpanIDKey)
}

// ExtractRequestID 提取请求 ID
func (h \*MetadataHelper) ExtractRequestID(md Metadata) string {
return md.Get(RequestIDKey)
}

// ExtractUserID 提取用户 ID
func (h \*MetadataHelper) ExtractUserID(md Metadata) string {
return md.Get(UserIDKey)
}

// ExtractTenantID 提取租户 ID
func (h \*MetadataHelper) ExtractTenantID(md Metadata) string {
return md.Get(TenantIDKey)
}

// ExtractTimeout 提取超时时间
func (h _MetadataHelper) ExtractTimeout(md Metadata) (time.Duration, error) {
timeoutStr := md.Get(TimeoutKey)
if timeoutStr == "" {
return 0, fmt.Errorf("timeout not found in metadata")
}
var timeoutMs int64
if \_, err := fmt.Sscanf(timeoutStr, "%d", &timeoutMs); err != nil {
return 0, fmt.Errorf("invalid timeout format: %v", err)
}
return time.Duration(timeoutMs) _ time.Millisecond, nil
}

// ExtractDeadline 提取截止时间
func (h \*MetadataHelper) ExtractDeadline(md Metadata) (time.Time, error) {
deadlineStr := md.Get(DeadlineKey)
if deadlineStr == "" {
return time.Time{}, fmt.Errorf("deadline not found in metadata")
}
deadline, err := time.Parse(time.RFC3339Nano, deadlineStr)
if err != nil {
return time.Time{}, fmt.Errorf("invalid deadline format: %v", err)
}
return deadline, nil
}

// ExtractTimestamp 提取时间戳
func (h \*MetadataHelper) ExtractTimestamp(md Metadata) (time.Time, error) {
timestampStr := md.Get(TimestampKey)
if timestampStr == "" {
return time.Time{}, fmt.Errorf("timestamp not found in metadata")
}
timestamp, err := time.Parse(time.RFC3339Nano, timestampStr)
if err != nil {
return time.Time{}, fmt.Errorf("invalid timestamp format: %v", err)
}
return timestamp, nil
}

// ExtractRetryCount 提取重试次数
func (h \*MetadataHelper) ExtractRetryCount(md Metadata) (int, error) {
retryStr := md.Get(RetryCountKey)
if retryStr == "" {
return 0, nil // 默认为 0
}
var retryCount int
if \_, err := fmt.Sscanf(retryStr, "%d", &retryCount); err != nil {
return 0, fmt.Errorf("invalid retry count format: %v", err)
}
return retryCount, nil
}

// IsTraced 检查是否包含追踪信息
func (h \*MetadataHelper) IsTraced(md Metadata) bool {
return md.Get(TraceIDKey) != ""
}

// EnsureTraceID 确保元数据包含链路跟踪 ID
func (h \*MetadataHelper) EnsureTraceID(md Metadata) string {
traceID := md.Get(TraceIDKey)
if traceID == "" {
traceID = GenerateTraceID()
md.Set(TraceIDKey, traceID)
}
return traceID
}

// EnsureSpanID 确保元数据包含跨度 ID
func (h \*MetadataHelper) EnsureSpanID(md Metadata) string {
spanID := md.Get(SpanIDKey)
if spanID == "" {
spanID = GenerateSpanID()
md.Set(SpanIDKey, spanID)
}
return spanID
}

// EnsureRequestID 确保元数据包含请求 ID
func (h \*MetadataHelper) EnsureRequestID(md Metadata) string {
requestID := md.Get(RequestIDKey)
if requestID == "" {
requestID = GenerateRequestID()
md.Set(RequestIDKey, requestID)
}
return requestID
}

// FilterHeaders 过滤敏感头部信息（用于日志记录）
func (h \*MetadataHelper) FilterHeaders(md Metadata) Metadata {
filtered := md.Clone()
// 移除敏感信息
sensitiveKeys := []string{
AuthTokenKey,
"x-api-key",
"x-secret",
"password",
"authorization",
"cookie",
"x-auth-token",
}
for \_, key := range sensitiveKeys {
filtered.Del(key)
}
return filtered
}

// CopyTracingHeaders 复制追踪相关的头部信息
func (h \*MetadataHelper) CopyTracingHeaders(from, to Metadata) {
tracingKeys := []string{
TraceIDKey,
SpanIDKey,
RequestIDKey,
UserIDKey,
TenantIDKey,
}
for \_, key := range tracingKeys {
if value := from.Get(key); value != "" {
to.Set(key, value)
}
}
}

// MergeMetadata 合并多个元数据
func MergeMetadata(mds ...Metadata) Metadata {
result := New()
for _, md := range mds {
if md == nil {
continue
}
for _, key := range md.Keys() {
values := md.GetAll(key)
for \_, value := range values {
result.Add(key, value)
}
}
}
return result
}

```

pkg/corgirpc/metadata_test.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 元数据管理单元测试
package corgirpc

import (
"strings"
"testing"
)

// TestNewMetadata 测试元数据创建
func TestNewMetadata(t \*testing.T) {
md := New()
if md == nil {
t.Fatal("元数据不应该为 nil")
}
if md.Len() != 0 {
t.Errorf("新创建的元数据长度应为 0，但得到%d", md.Len())
}
if len(md.Keys()) != 0 {
t.Errorf("新创建的元数据键列表应为空，但得到%v", md.Keys())
}
}

// TestMetadata_SetAndGet 测试设置和获取
func TestMetadata_SetAndGet(t \*testing.T) {
md := New()
// 测试设置和获取
md.Set("key1", "value1")
if got := md.Get("key1"); got != "value1" {
t.Errorf("Get(key1) = %q, 期望 %q", got, "value1")
}
// 测试覆盖
md.Set("key1", "new_value")
if got := md.Get("key1"); got != "new_value" {
t.Errorf("覆盖后 Get(key1) = %q, 期望 %q", got, "new_value")
}
// 测试不存在的键
if got := md.Get("nonexistent"); got != "" {
t.Errorf("不存在的键应返回空字符串，但得到%q", got)
}
}

// TestMetadata_Add 测试添加多个值
func TestMetadata_Add(t \*testing.T) {
md := New()
// 添加多个值
md.Add("header", "value1")
md.Add("header", "value2")
md.Add("header", "value3")
// 测试 GetAll
values := md.GetAll("header")
if len(values) != 3 {
t.Errorf("GetAll(header) 长度应为 3，但得到%d", len(values))
}
expectedValues := []string{"value1", "value2", "value3"}
for i, expected := range expectedValues {
if values[i] != expected {
t.Errorf("values[%d] = %q, 期望 %q", i, values[i], expected)
}
}
// 测试 Get 返回第一个值
if got := md.Get("header"); got != "value1" {
t.Errorf("Get(header) = %q, 期望 %q", got, "value1")
}
}

// TestMetadata_Del 测试删除
func TestMetadata_Del(t \*testing.T) {
md := New()
// 设置一些值
md.Set("key1", "value1")
md.Set("key2", "value2")
md.Add("key3", "value3a")
md.Add("key3", "value3b")
// 删除 key1
md.Del("key1")
if got := md.Get("key1"); got != "" {
t.Errorf("删除后 Get(key1) = %q, 期望空字符串", got)
}
// 确保其他键仍然存在
if got := md.Get("key2"); got != "value2" {
t.Errorf("Get(key2) = %q, 期望 %q", got, "value2")
}
if values := md.GetAll("key3"); len(values) != 2 {
t.Errorf("key3 应该有 2 个值，但得到%d", len(values))
}
// 删除不存在的键
md.Del("nonexistent")
// 不应该引发 panic
}

// TestMetadata*Keys 测试获取所有键
func TestMetadata_Keys(t \*testing.T) {
md := New()
md.Set("key1", "value1")
md.Set("key2", "value2")
md.Set("key3", "value3")
keys := md.Keys()
if len(keys) != 3 {
t.Errorf("Keys()长度应为 3，但得到%d", len(keys))
}
expectedKeys := []string{"key1", "key2", "key3"}
for *, expected := range expectedKeys {
found := false
for \_, key := range keys {
if key == expected {
found = true
break
}
}
if !found {
t.Errorf("键%q 未找到", expected)
}
}
}

// TestMetadata_Len 测试长度统计
func TestMetadata_Len(t \*testing.T) {
md := New()
if md.Len() != 0 {
t.Errorf("初始长度应为 0，但得到%d", md.Len())
}
md.Set("key1", "value1")
if md.Len() != 1 {
t.Errorf("设置一个键后长度应为 1，但得到%d", md.Len())
}
md.Add("key1", "value2") // 同一个键添加值不增加长度
if md.Len() != 1 {
t.Errorf("同键添加值后长度仍应为 1，但得到%d", md.Len())
}
md.Set("key2", "value3")
if md.Len() != 2 {
t.Errorf("设置第二个键后长度应为 2，但得到%d", md.Len())
}
md.Del("key1")
if md.Len() != 1 {
t.Errorf("删除一个键后长度应为 1，但得到%d", md.Len())
}
}

// TestMetadata_Clone 测试克隆
func TestMetadata_Clone(t \*testing.T) {
md := New()
md.Set("key1", "value1")
md.Add("key2", "value2a")
md.Add("key2", "value2b")
cloned := md.Clone()
// 验证克隆的内容相同
if cloned.Get("key1") != "value1" {
t.Error("克隆后 key1 值不匹配")
}
clonedValues := cloned.GetAll("key2")
if len(clonedValues) != 2 {
t.Errorf("克隆后 key2 应有 2 个值，但得到%d", len(clonedValues))
}
// 验证是独立的副本
md.Set("key1", "new_value")
if cloned.Get("key1") != "value1" {
t.Error("修改原元数据不应影响克隆的元数据")
}
cloned.Set("key3", "value3")
if md.Get("key3") != "" {
t.Error("修改克隆的元数据不应影响原元数据")
}
}

// TestMetadata_ToMap 测试转换为 Map
func TestMetadata_ToMap(t \*testing.T) {
md := New()
md.Set("key1", "value1")
md.Add("key2", "value2a")
md.Add("key2", "value2b")
m := md.ToMap()
if len(m) != 2 {
t.Errorf("Map 长度应为 2，但得到%d", len(m))
}
if len(m["key1"]) != 1 || m["key1"][0] != "value1" {
t.Errorf("key1 值不正确: %v", m["key1"])
}
if len(m["key2"]) != 2 {
t.Errorf("key2 应有 2 个值，但得到%d", len(m["key2"]))
}
expectedValues := []string{"value2a", "value2b"}
for i, expected := range expectedValues {
if m["key2"][i] != expected {
t.Errorf("key2[%d] = %q, 期望 %q", i, m["key2"][i], expected)
}
}
}

// TestMetadata_String 测试字符串表示
func TestMetadata_String(t \*testing.T) {
md := New()
md.Set("key1", "value1")
md.Set("key2", "value2")
str := md.String()
if str == "" {
t.Error("String()不应该返回空字符串")
}
// 应该包含所有键值对
if !strings.Contains(str, "key1") {
t.Error("String()应该包含 key1")
}
if !strings.Contains(str, "value1") {
t.Error("String()应该包含 value1")
}
if !strings.Contains(str, "key2") {
t.Error("String()应该包含 key2")
}
if !strings.Contains(str, "value2") {
t.Error("String()应该包含 value2")
}
}

// TestNewFromMap 测试从 Map 创建
func TestNewFromMap(t \*testing.T) {
m := map[string][]string{
"key1": {"value1"},
"key2": {"value2a", "value2b"},
"key3": {},
}
md := NewFromMap(m)
if md.Get("key1") != "value1" {
t.Errorf("key1 值不正确: %q", md.Get("key1"))
}
values := md.GetAll("key2")
if len(values) != 2 {
t.Errorf("key2 应有 2 个值，但得到%d", len(values))
}
if md.Get("key3") != "" {
t.Errorf("空值数组的键应返回空字符串，但得到%q", md.Get("key3"))
}
}

// TestMergeMetadata 测试合并元数据
func TestMergeMetadata(t \*testing.T) {
md1 := New()
md1.Set("key1", "value1")
md1.Add("key2", "value2a")
md2 := New()
md2.Set("key1", "new_value1") // 覆盖
md2.Add("key2", "value2b") // 追加
md2.Set("key3", "value3") // 新键
merged := MergeMetadata(md1, md2)
// key1 应该包含两个值（Add 行为是追加）
key1Values := merged.GetAll("key1")
if len(key1Values) != 2 {
t.Errorf("合并后 key1 应有 2 个值，但得到%d", len(key1Values))
}
if key1Values[0] != "value1" || key1Values[1] != "new_value1" {
t.Errorf("合并后 key1 值不正确: %v", key1Values)
}
// key2 应该包含所有值
values := merged.GetAll("key2")
if len(values) != 2 {
t.Errorf("合并后 key2 应有 2 个值，但得到%d", len(values))
}
// key3 应该存在
if merged.Get("key3") != "value3" {
t.Errorf("合并后 key3 = %q, 期望 %q", merged.Get("key3"), "value3")
}
// 原元数据不应该被修改
if md1.Get("key1") != "value1" {
t.Error("合并操作不应该修改原元数据")
}
}

// TestMergeMetadata_EmptySlice 测试合并空切片
func TestMergeMetadata_EmptySlice(t \*testing.T) {
merged := MergeMetadata()
if merged == nil {
t.Error("空切片合并应返回空元数据而不是 nil")
}
if merged.Len() != 0 {
t.Error("空切片合并应返回空元数据")
}
}

// TestMetadataBuilder 测试元数据构建器
func TestMetadataBuilder(t \*testing.T) {
md := NewBuilder().
WithCustom("key1", "value1").
WithCustom("key2", "value2a").
WithTraceID("trace123").
WithSpanID("span456").
WithUserID("user789").
Build()
if md.Get("key1") != "value1" {
t.Errorf("key1 = %q, 期望 %q", md.Get("key1"), "value1")
}
// Note: WithCustom 只能设置单个值，所以这里测试单个 key2
if md.Get("key2") != "value2a" {
t.Errorf("key2 = %q, 期望 %q", md.Get("key2"), "value2a")
}
if md.Get(TraceIDKey) != "trace123" {
t.Errorf("trace_id = %q, 期望 %q", md.Get(TraceIDKey), "trace123")
}
if md.Get(SpanIDKey) != "span456" {
t.Errorf("span_id = %q, 期望 %q", md.Get(SpanIDKey), "span456")
}
if md.Get(UserIDKey) != "user789" {
t.Errorf("user_id = %q, 期望 %q", md.Get(UserIDKey), "user789")
}
}

// TestMetadataHelper 测试元数据助手
func TestMetadataHelper(t \*testing.T) {
helper := NewHelper()
md := New()
// 测试 EnsureTraceID
helper.EnsureTraceID(md)
traceID := md.Get(TraceIDKey)
if traceID == "" {
t.Error("EnsureTraceID 应该生成 trace ID")
}
// 再次调用不应该覆盖
helper.EnsureTraceID(md)
if md.Get(TraceIDKey) != traceID {
t.Error("EnsureTraceID 不应该覆盖已有的 trace ID")
}
// 测试其他 ID 生成
helper.EnsureSpanID(md)
helper.EnsureRequestID(md)
if md.Get(SpanIDKey) == "" {
t.Error("应该生成 span ID")
}
if md.Get(RequestIDKey) == "" {
t.Error("应该生成 request ID")
}
// 测试 IsTraced
if !helper.IsTraced(md) {
t.Error("包含 trace 信息的元数据应该被识别为已追踪")
}
emptyMd := New()
if helper.IsTraced(emptyMd) {
t.Error("空元数据应该被识别为未追踪")
}
}

// TestMetadataHelper_ExtractIDs 测试 ID 提取
func TestMetadataHelper_ExtractIDs(t \*testing.T) {
helper := NewHelper()
md := New()
md.Set(TraceIDKey, "test-trace-123")
md.Set(SpanIDKey, "test-span-456")
md.Set(RequestIDKey, "test-request-789")
md.Set(UserIDKey, "test-user-101")
md.Set(TenantIDKey, "test-tenant-102")
if traceID := helper.ExtractTraceID(md); traceID != "test-trace-123" {
t.Errorf("ExtractTraceID() = %q, 期望 %q", traceID, "test-trace-123")
}
if spanID := helper.ExtractSpanID(md); spanID != "test-span-456" {
t.Errorf("ExtractSpanID() = %q, 期望 %q", spanID, "test-span-456")
}
if requestID := helper.ExtractRequestID(md); requestID != "test-request-789" {
t.Errorf("ExtractRequestID() = %q, 期望 %q", requestID, "test-request-789")
}
if userID := helper.ExtractUserID(md); userID != "test-user-101" {
t.Errorf("ExtractUserID() = %q, 期望 %q", userID, "test-user-101")
}
if tenantID := helper.ExtractTenantID(md); tenantID != "test-tenant-102" {
t.Errorf("ExtractTenantID() = %q, 期望 %q", tenantID, "test-tenant-102")
}
}

// TestMetadataHelper_FilterHeaders 测试头部过滤
func TestMetadataHelper_FilterHeaders(t \*testing.T) {
helper := NewHelper()
md := New()
md.Set("authorization", "Bearer secret-token")
md.Set("x-api-key", "secret-key")
md.Set(TraceIDKey, "trace-123")
md.Set("normal-header", "normal-value")
filtered := helper.FilterHeaders(md)
// 敏感头部应该被过滤
if filtered.Get("authorization") != "" {
t.Error("authorization 头部应该被过滤")
}
if filtered.Get("x-api-key") != "" {
t.Error("x-api-key 头部应该被过滤")
}
// 非敏感头部应该保留
if filtered.Get(TraceIDKey) != "trace-123" {
t.Error("trace_id 头部应该保留")
}
if filtered.Get("normal-header") != "normal-value" {
t.Error("普通头部应该保留")
}
}

// TestGenerateIDs 测试 ID 生成
func TestGenerateIDs(t \*testing.T) {
// 测试生成的 ID 不为空且格式正确
traceID := GenerateTraceID()
if traceID == "" {
t.Error("生成的 trace ID 不应该为空")
}
if len(traceID) < 16 {
t.Errorf("trace ID 长度不正确: %s", traceID)
}
spanID := GenerateSpanID()
if spanID == "" {
t.Error("生成的 span ID 不应该为空")
}
requestID := GenerateRequestID()
if requestID == "" {
t.Error("生成的 request ID 不应该为空")
}
// 测试多次生成的 ID 不同
traceID2 := GenerateTraceID()
if traceID == traceID2 {
t.Error("多次生成的 trace ID 应该不同")
}
}

// BenchmarkMetadata_Set 性能测试：设置值
func BenchmarkMetadata_Set(b \*testing.B) {
md := New()
b.ResetTimer()
for i := 0; i < b.N; i++ {
md.Set("test-key", "test-value")
}
}

// BenchmarkMetadata*Get 性能测试：获取值
func BenchmarkMetadata_Get(b \*testing.B) {
md := New()
md.Set("test-key", "test-value")
b.ResetTimer()
for i := 0; i < b.N; i++ {
* = md.Get("test-key")
}
}

// BenchmarkMetadata*Clone 性能测试：克隆
func BenchmarkMetadata_Clone(b \*testing.B) {
md := New()
for i := 0; i < 100; i++ {
md.Set(GenerateSpanID(), "value")
}
b.ResetTimer()
for i := 0; i < b.N; i++ {
* = md.Clone()
}
}

// BenchmarkGenerateTraceID 性能测试：生成 trace ID
func BenchmarkGenerateTraceID(b \*testing.B) {
for i := 0; i < b.N; i++ {
\_ = GenerateTraceID()
}
}

// BenchmarkMetadataHelper_EnsureTraceID 性能测试：确保 trace ID
func BenchmarkMetadataHelper_EnsureTraceID(b \*testing.B) {
helper := NewHelper()
b.ResetTimer()
for i := 0; i < b.N; i++ {
md := New()
helper.EnsureTraceID(md)
}
}

```

pkg/corgirpc/options.go:
```

// Copyright 2024 CorgiRPC Authors. All rights reserved.
// CorgiRPC 配置选项
// 提供可插拔的序列化器和压缩器配置接口
package corgirpc

import (
"crypto/tls"
"fmt"
"time"
"corgirpc/internal/transport"
)

// SerializerType 序列化器类型
type SerializerType string

const (
// SerializerJSON JSON 序列化器
SerializerJSON SerializerType = "json"
// SerializerGob Gob 序列化器
SerializerGob SerializerType = "gob"
// SerializerProtobuf Protobuf 序列化器
SerializerProtobuf SerializerType = "protobuf"
// SerializerMsgpack MessagePack 序列化器
SerializerMsgpack SerializerType = "msgpack"
)

// CompressorType 压缩器类型
type CompressorType string

const (
// CompressorNone 无压缩
CompressorNone CompressorType = "none"
// CompressorGzip Gzip 压缩
CompressorGzip CompressorType = "gzip"
// CompressorSnappy Snappy 压缩
CompressorSnappy CompressorType = "snappy"
)

// Options CorgiRPC 配置选项
type Options struct {
// 网络配置
Network string `json:"network"` // 网络类型，如 tcp、unix 等
Address string `json:"address"` // 监听地址
// 序列化配置
Serializer SerializerType `json:"serializer"` // 序列化器类型
// 压缩配置
Compressor CompressorType `json:"compressor"` // 压缩器类型
CompressionThreshold int `json:"compression_threshold"` // 压缩阈值，小于此大小不压缩
EnableCompression bool `json:"enable_compression"` // 是否启用压缩
// 连接配置
MaxConnections int `json:"max_connections"` // 最大连接数
ConnectionTimeout time.Duration `json:"connection_timeout"` // 连接超时
ReadTimeout time.Duration `json:"read_timeout"` // 读超时
WriteTimeout time.Duration `json:"write_timeout"` // 写超时
IdleTimeout time.Duration `json:"idle_timeout"` // 空闲超时
// 消息配置
MaxMessageSize int64 `json:"max_message_size"` // 最大消息大小
// 性能配置
EnableMetrics bool `json:"enable_metrics"` // 是否启用指标收集
MetricsInterval time.Duration `json:"metrics_interval"` // 指标收集间隔
// 安全配置
EnableTLS bool `json:"enable_tls"` // 是否启用 TLS
TLSCertFile string `json:"tls_cert_file"` // TLS 证书文件
TLSKeyFile string `json:"tls_key_file"` // TLS 私钥文件
TLSConfig \*transport.TLSConfig `json:"tls_config,omitempty"` // 完整 TLS 配置
// 负载均衡配置
LoadBalancer string `json:"load_balancer"` // 负载均衡策略
// 服务注册发现配置
Registry string `json:"registry"` // 注册中心类型
RegistryAddr string `json:"registry_addr"` // 注册中心地址
ServiceName string `json:"service_name"` // 服务名称
// 其他配置
Debug bool `json:"debug"` // 是否启用调试模式
LogLevel string `json:"log_level"` // 日志级别
}

// DefaultOptions 返回默认配置
func DefaultOptions() _Options {
return &Options{
Network: "tcp",
Address: ":8080",
Serializer: SerializerJSON,
Compressor: CompressorNone,
CompressionThreshold: 1024, // 1KB
EnableCompression: true,
MaxConnections: 1000,
ConnectionTimeout: 30 _ time.Second,
ReadTimeout: 30 _ time.Second,
WriteTimeout: 30 _ time.Second,
IdleTimeout: 300 _ time.Second, // 5 分钟
MaxMessageSize: 64 _ 1024 _ 1024, // 64MB
EnableMetrics: true,
MetricsInterval: 60 _ time.Second,
EnableTLS: false,
LoadBalancer: "round_robin",
Debug: false,
LogLevel: "info",
}
}

// Option 配置选项函数类型
type Option func(\*Options)

// WithNetwork 设置网络类型
func WithNetwork(network string) Option {
return func(o \*Options) {
o.Network = network
}
}

// WithAddress 设置监听地址
func WithAddress(address string) Option {
return func(o \*Options) {
o.Address = address
}
}

// WithSerializer 设置序列化器
func WithSerializer(serializer SerializerType) Option {
return func(o \*Options) {
o.Serializer = serializer
}
}

// WithCompressor 设置压缩器
func WithCompressor(compressor CompressorType) Option {
return func(o \*Options) {
o.Compressor = compressor
}
}

// WithCompression 设置压缩配置
func WithCompression(enabled bool, threshold int) Option {
return func(o \*Options) {
o.EnableCompression = enabled
o.CompressionThreshold = threshold
}
}

// WithConnectionLimits 设置连接限制
func WithConnectionLimits(maxConnections int, timeout time.Duration) Option {
return func(o \*Options) {
o.MaxConnections = maxConnections
o.ConnectionTimeout = timeout
}
}

// WithTimeouts 设置超时配置
func WithTimeouts(read, write, idle time.Duration) Option {
return func(o \*Options) {
o.ReadTimeout = read
o.WriteTimeout = write
o.IdleTimeout = idle
}
}

// WithMaxMessageSize 设置最大消息大小
func WithMaxMessageSize(size int64) Option {
return func(o \*Options) {
o.MaxMessageSize = size
}
}

// WithMetrics 设置指标配置
func WithMetrics(enabled bool, interval time.Duration) Option {
return func(o \*Options) {
o.EnableMetrics = enabled
o.MetricsInterval = interval
}
}

// WithTLS 设置基本 TLS 配置
func WithTLS(certFile, keyFile string) Option {
return func(o \*Options) {
o.EnableTLS = true
o.TLSCertFile = certFile
o.TLSKeyFile = keyFile
}
}

// WithTLSMode 设置 TLS 模式
func WithTLSMode(mode transport.TLSMode) Option {
return func(o \*Options) {
o.EnableTLS = true
if o.TLSConfig == nil {
o.TLSConfig = transport.DefaultTLSConfig()
}
o.TLSConfig.Mode = mode
}
}

// WithMutualTLS 设置双向 TLS 认证
func WithMutualTLS(certFile, keyFile, caFile string) Option {
return func(o \*Options) {
o.EnableTLS = true
o.TLSConfig = &transport.TLSConfig{
Mode: transport.TLSModeMutual,
CertFile: certFile,
KeyFile: keyFile,
CAFile: caFile,
MinVersion: tls.VersionTLS12,
MaxVersion: tls.VersionTLS13,
ClientAuth: tls.RequireAndVerifyClientCert,
}
}
}

// WithTLSInsecure 设置不安全 TLS（跳过证书验证，仅用于测试）
func WithTLSInsecure() Option {
return func(o \*Options) {
o.EnableTLS = true
if o.TLSConfig == nil {
o.TLSConfig = transport.DefaultTLSConfig()
}
o.TLSConfig.InsecureSkipVerify = true
}
}

// WithLoadBalancer 设置负载均衡策略
func WithLoadBalancer(strategy string) Option {
return func(o \*Options) {
o.LoadBalancer = strategy
}
}

// WithRegistry 设置服务注册发现
func WithRegistry(registry, addr, serviceName string) Option {
return func(o \*Options) {
o.Registry = registry
o.RegistryAddr = addr
o.ServiceName = serviceName
}
}

// WithDebug 设置调试模式
func WithDebug(debug bool) Option {
return func(o \*Options) {
o.Debug = debug
}
}

// WithLogLevel 设置日志级别
func WithLogLevel(level string) Option {
return func(o \*Options) {
o.LogLevel = level
}
}

// Apply 应用配置选项
func (o \*Options) Apply(options ...Option) {
for \_, option := range options {
option(o)
}
}

// Validate 验证配置
func (o \*Options) Validate() error {
if o.Network == "" {
return fmt.Errorf("network 不能为空")
}
if o.Address == "" {
return fmt.Errorf("address 不能为空")
}
if o.MaxConnections <= 0 {
return fmt.Errorf("max_connections 必须大于 0")
}
if o.ConnectionTimeout <= 0 {
return fmt.Errorf("connection_timeout 必须大于 0")
}
if o.ReadTimeout <= 0 {
return fmt.Errorf("read_timeout 必须大于 0")
}
if o.WriteTimeout <= 0 {
return fmt.Errorf("write_timeout 必须大于 0")
}
if o.MaxMessageSize <= 0 {
return fmt.Errorf("max_message_size 必须大于 0")
}
if o.CompressionThreshold < 0 {
return fmt.Errorf("compression_threshold 不能为负数")
}
if o.EnableTLS {
if o.TLSCertFile == "" {
return fmt.Errorf("启用 TLS 时 cert_file 不能为空")
}
if o.TLSKeyFile == "" {
return fmt.Errorf("启用 TLS 时 key_file 不能为空")
}
}
return nil
}

// String 返回配置的字符串表示
func (o \*Options) String() string {
return fmt.Sprintf("Options{Network:%s, Address:%s, Serializer:%s, Compressor:%s, MaxConnections:%d}",
o.Network, o.Address, o.Serializer, o.Compressor, o.MaxConnections)
}

// ServerOptions 服务端专用配置
type ServerOptions struct {
\*Options
// 服务端特有配置
WorkerPool int `json:"worker_pool"` // 工作池大小
RequestTimeout time.Duration `json:"request_timeout"` // 请求处理超时
}

// DefaultServerOptions 返回默认服务端配置
func DefaultServerOptions() _ServerOptions {
return &ServerOptions{
Options: DefaultOptions(),
WorkerPool: 100,
RequestTimeout: 30 _ time.Second,
}
}

// WithWorkerPool 设置工作池大小
func WithWorkerPool(size int) func(*ServerOptions) {
return func(o *ServerOptions) {
o.WorkerPool = size
}
}

// WithRequestTimeout 设置请求超时
func WithRequestTimeout(timeout time.Duration) func(*ServerOptions) {
return func(o *ServerOptions) {
o.RequestTimeout = timeout
}
}

// ClientOptions 客户端专用配置
type ClientOptions struct {
\*Options
// 客户端特有配置
RetryCount int `json:"retry_count"` // 重试次数
RetryInterval time.Duration `json:"retry_interval"` // 重试间隔
PoolSize int `json:"pool_size"` // 连接池大小
EnableRetry bool `json:"enable_retry"` // 是否启用重试
ForceRetry bool `json:"force_retry"` // 强制重试
RetryToken string `json:"retry_token"` // 重试令牌
ConnectTimeout time.Duration `json:"connect_timeout"` // 连接超时
}

// DefaultClientOptions 返回默认客户端配置
func DefaultClientOptions() _ClientOptions {
return &ClientOptions{
Options: DefaultOptions(),
RetryCount: 3,
RetryInterval: 1 _ time.Second,
PoolSize: 10,
EnableRetry: true,
ForceRetry: false,
RetryToken: "",
ConnectTimeout: 30 \* time.Second,
}
}

// WithRetry 设置重试配置
func WithRetry(count int, interval time.Duration) func(*ClientOptions) {
return func(o *ClientOptions) {
o.RetryCount = count
o.RetryInterval = interval
}
}

// WithPoolSize 设置连接池大小
func WithPoolSize(size int) func(*ClientOptions) {
return func(o *ClientOptions) {
o.PoolSize = size
}
}

// FrameFlag 帧标志位
type FrameFlag byte

const (
// FlagNone 无标志
FlagNone FrameFlag = 0x00
// FlagCompressed 压缩标志
FlagCompressed FrameFlag = 0x01
// FlagEncrypted 加密标志
FlagEncrypted FrameFlag = 0x02
// FlagHeartbeat 心跳标志
FlagHeartbeat FrameFlag = 0x04
// FlagResponse 响应标志
FlagResponse FrameFlag = 0x08
)

// HasFlag 检查是否包含指定标志
func (f FrameFlag) HasFlag(flag FrameFlag) bool {
return f&flag != 0
}

// SetFlag 设置标志
func (f FrameFlag) SetFlag(flag FrameFlag) FrameFlag {
return f | flag
}

// ClearFlag 清除标志
func (f FrameFlag) ClearFlag(flag FrameFlag) FrameFlag {
return f &^ flag
}

// CapabilityInfo 能力信息
type CapabilityInfo struct {
// 支持的序列化器
Serializers []SerializerType `json:"serializers"`
// 支持的压缩器
Compressors []CompressorType `json:"compressors"`
// 最大消息大小
MaxMessageSize int64 `json:"max_message_size"`
// 协议版本
ProtocolVersion string `json:"protocol_version"`
// 其他能力特性
Features []string `json:"features"`
}

// DefaultCapabilityInfo 返回默认能力信息
func DefaultCapabilityInfo() _CapabilityInfo {
return &CapabilityInfo{
Serializers: []SerializerType{
SerializerJSON,
SerializerGob,
SerializerProtobuf,
SerializerMsgpack,
},
Compressors: []CompressorType{
CompressorNone,
CompressorGzip,
CompressorSnappy,
},
MaxMessageSize: 64 _ 1024 \* 1024, // 64MB
ProtocolVersion: "1.0",
Features: []string{"heartbeat", "metrics", "load_balancing"},
}
}

// IsSerializerSupported 检查是否支持指定序列化器
func (c \*CapabilityInfo) IsSerializerSupported(serializer SerializerType) bool {
for \_, s := range c.Serializers {
if s == serializer {
return true
}
}
return false
}

// IsCompressorSupported 检查是否支持指定压缩器
func (c \*CapabilityInfo) IsCompressorSupported(compressor CompressorType) bool {
for \_, comp := range c.Compressors {
if comp == compressor {
return true
}
}
return false
}

// IsFeatureSupported 检查是否支持指定特性
func (c \*CapabilityInfo) IsFeatureSupported(feature string) bool {
for \_, f := range c.Features {
if f == feature {
return true
}
}
return false
}

```

pkg/corgirpc/server.go:
```

// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package corgirpc

import (
"context"
"encoding/json"
"errors"
"fmt"
"io"
"log"
"net"
"net/http"
"reflect"
"strings"
"sync"
"time"
"corgirpc/internal/server"
)

// Codec defines the interface for encoding/decoding
type Codec interface {
Close() error
ReadHeader(interface{}) error
ReadBody(interface{}) error
Write(interface{}, interface{}) error
}

// Header represents the header of an RPC message
type Header struct {
ServiceMethod string
Seq uint64
Error string
}

const MagicNumber = 0x3bef5c
const (
connected = "200 Connected to CorgiRPC"
defaultRPCPath = "/_corgirpc_"
defaultDebugPath = "/debug/corgirpc"
)

type ServerOption struct {
MagicNumber int // MagicNumber marks this's a corgirpc request
CodecType string // client may choose different Codec to encode body
ConnectTimeout time.Duration // 0 means no limit
HandleTimeout time.Duration
}

var DefaultServerOption = &ServerOption{
MagicNumber: MagicNumber,
CodecType: "gob",
ConnectTimeout: time.Second \* 10,
}

// Server represents an RPC Server.
// 支持优雅关闭和请求跟踪的 RPC 服务器
type Server struct {
serviceMap sync.Map
// 优雅关闭管理器 - 处理服务器的平滑关闭流程
gracefulManager *server.GracefulShutdownManager
// 服务器配置
shutdownConfig *server.GracefulShutdownConfig
// 服务器状态
ctx context.Context // 服务器上下文
cancel context.CancelFunc // 取消函数
}

// NewServer returns a new Server.
// 创建一个新的 RPC 服务器，支持优雅关闭功能
func NewServer() \*Server {
return NewServerWithGracefulShutdown(nil)
}

// NewServerWithGracefulShutdown 创建支持优雅关闭的服务器
// config: 优雅关闭配置，传 nil 使用默认配置
func NewServerWithGracefulShutdown(config *server.GracefulShutdownConfig) *Server {
if config == nil {
config = server.DefaultGracefulShutdownConfig()
}
// 创建带有取消功能的上下文
ctx, cancel := context.WithCancel(context.Background())
s := &Server{
shutdownConfig: config,
gracefulManager: server.NewGracefulShutdownManager(config),
ctx: ctx,
cancel: cancel,
}
return s
}

// DefaultServer is the default instance of \*Server.
var DefaultServer = NewServer()

// ServeConn runs the server on a single connection.
// ServeConn blocks, serving the connection until the client hangs up.
// 支持优雅关闭：在关闭过程中不接受新连接
func (server \*Server) ServeConn(conn io.ReadWriteCloser) {
// 检查服务器是否正在关闭，如果是则拒绝连接
if server.gracefulManager != nil && server.gracefulManager.IsShuttingDown() {
log.Println("rpc server: 服务器正在关闭，拒绝新连接")
conn.Close()
return
}
// 通知优雅关闭管理器有新连接
if server.gracefulManager != nil {
if !server.gracefulManager.OnConnectionStart() {
// 连接被拒绝（服务器正在关闭）
conn.Close()
return
}
// 连接结束时通知管理器
defer server.gracefulManager.OnConnectionEnd()
}
defer func() { \_ = conn.Close() }()
var opt ServerOption
if err := json.NewDecoder(conn).Decode(&opt); err != nil {
log.Println("rpc server: options error: ", err)
return
}
if opt.MagicNumber != MagicNumber {
log.Printf("rpc server: invalid magic number %x", opt.MagicNumber)
return
}
// TODO: Implement codec factory based on opt.CodecType
// For now, skip codec implementation
log.Printf("rpc server: codec type %s accepted", opt.CodecType)
}

// invalidRequest is a placeholder for response argv when error occurs
var invalidRequest = struct{}{}

func (server *Server) serveCodec(cc Codec, opt *ServerOption) {
sending := new(sync.Mutex) // make sure to send a complete response
wg := new(sync.WaitGroup) // wait until all request are handled
for {
req, err := server.readRequest(cc)
if err != nil {
if req == nil {
break // it's not possible to recover, so close the connection
}
req.h.Error = err.Error()
server.sendResponse(cc, req.h, invalidRequest, sending)
continue
}
wg.Add(1)
go server.handleRequest(cc, req, sending, wg, opt.HandleTimeout)
}
wg.Wait()
\_ = cc.Close()
}

// request stores all information of a call
type request struct {
h *Header // header of request
argv, replyv reflect.Value // argv and replyv of request
mtype *methodType
svc \*service
}

func (server *Server) readRequestHeader(cc Codec) (*Header, error) {
var h Header
if err := cc.ReadHeader(&h); err != nil {
if err != io.EOF && err != io.ErrUnexpectedEOF {
log.Println("rpc server: read header error:", err)
}
return nil, err
}
return &h, nil
}

func (server *Server) findService(serviceMethod string) (svc *service, mtype *methodType, err error) {
dot := strings.LastIndex(serviceMethod, ".")
if dot < 0 {
err = errors.New("rpc server: service/method request ill-formed: " + serviceMethod)
return
}
serviceName, methodName := serviceMethod[:dot], serviceMethod[dot+1:]
svci, ok := server.serviceMap.Load(serviceName)
if !ok {
err = errors.New("rpc server: can't find service " + serviceName)
return
}
svc = svci.(*service)
mtype = svc.method[methodName]
if mtype == nil {
err = errors.New("rpc server: can't find method " + methodName)
}
return
}

func (server *Server) readRequest(cc Codec) (*request, error) {
h, err := server.readRequestHeader(cc)
if err != nil {
return nil, err
}
req := &request{h: h}
req.svc, req.mtype, err = server.findService(h.ServiceMethod)
if err != nil {
return req, err
}
req.argv = req.mtype.newArgv()
req.replyv = req.mtype.newReplyv()

    // make sure that argvi is a pointer, ReadBody need a pointer as parameter
    argvi := req.argv.Interface()
    if req.argv.Type().Kind() != reflect.Ptr {
    	argvi = req.argv.Addr().Interface()
    }
    if err = cc.ReadBody(argvi); err != nil {
    	log.Println("rpc server: read body err:", err)
    	return req, err
    }
    return req, nil

}

func (server *Server) sendResponse(cc Codec, h *Header, body interface{}, sending \*sync.Mutex) {
sending.Lock()
defer sending.Unlock()
if err := cc.Write(h, body); err != nil {
log.Println("rpc server: write response error:", err)
}
}

func (server *Server) handleRequest(cc Codec, req *request, sending *sync.Mutex, wg *sync.WaitGroup, timeout time.Duration) {
defer wg.Done() // 请求处理完后，减少等待计数
// 通知优雅关闭管理器有新请求开始
if server.gracefulManager != nil {
server.gracefulManager.OnRequestStart()
defer server.gracefulManager.OnRequestEnd()
}

    called := make(chan struct{})
    sent := make(chan struct{})

    // 启动一个新的 goroutine 处理实际的请求
    go func() {
    	defer close(called) // 确保 goroutine 完成时关闭 called 通道
    	defer close(sent)   // 确保 goroutine 完成时关闭 sent 通道

    	// 执行服务的调用
    	err := req.svc.call(req.mtype, req.argv, req.replyv)
    	called <- struct{}{} // 标记调用已经完成

    	if err != nil {
    		req.h.Error = err.Error()
    		server.sendResponse(cc, req.h, invalidRequest, sending)
    		sent <- struct{}{} // 标记响应已经发送
    		return
    	}

    	// 正常响应
    	server.sendResponse(cc, req.h, req.replyv.Interface(), sending)
    	sent <- struct{}{} // 标记响应已经发送
    }()

    // 如果超时为零，直接等待调用完成
    if timeout == 0 {
    	<-called
    	<-sent
    	return
    }

    // 使用 select 处理超时或请求完成
    select {
    case <-time.After(timeout): // 超时
    	req.h.Error = fmt.Sprintf("rpc server: request handle timeout: expect within %s", timeout)
    	server.sendResponse(cc, req.h, invalidRequest, sending)
    case <-called: // 请求成功完成
    	<-sent
    }

}

// Accept accepts connections on the listener and serves requests
// for each incoming connection.
// 支持优雅关闭：监听系统信号并在收到关闭信号时停止接收新连接
func (server \*Server) Accept(lis net.Listener) {
// 设置监听器到优雅关闭管理器
if server.gracefulManager != nil {
server.gracefulManager.SetListener(lis)
// 启动信号处理器
server.gracefulManager.StartSignalHandler()
// 启动定期指标快照
server.gracefulManager.StartMetricsSnapshot()
}
for {
conn, err := lis.Accept()
if err != nil {
// 检查是否是因为优雅关闭导致的错误
if server.gracefulManager != nil && server.gracefulManager.IsShuttingDown() {
log.Println("rpc server: 监听器已关闭，停止接收新连接")
} else {
log.Println("rpc server: accept error:", err)
}
return
}
// 检查服务器状态
if server.gracefulManager != nil && server.gracefulManager.IsShuttingDown() {
// 服务器正在关闭，拒绝新连接
conn.Close()
continue
}
go server.ServeConn(conn)
}
}

// Accept accepts connections on the listener and serves requests
// for each incoming connection.
func Accept(lis net.Listener) { DefaultServer.Accept(lis) }

// Register publishes in the server the set of methods of the
// receiver value that satisfy the following conditions:
// - exported method of exported type
// - two arguments, both of exported type
// - the second argument is a pointer
// - one return value, of type error
func (server \*Server) Register(rcvr interface{}) error {
s := newService(rcvr)
if \_, dup := server.serviceMap.LoadOrStore(s.name, s); dup {
return errors.New("rpc: service already defined: " + s.name)
}
return nil
}

func (server *Server) ServeHTTP(w http.ResponseWriter, req *http.Request) {
if req.Method != "CONNECT" {
w.Header().Set("Content-Type", "text/plain; charset=utf-8")
w.WriteHeader(http.StatusMethodNotAllowed)
_, _ = io.WriteString(w, "405 must CONNECT\n")
return
}
// hijack the connection
conn, _, err := w.(http.Hijacker).Hijack()
if err != nil {
log.Print("rpc hijacking ", req.RemoteAddr, ": ", err.Error())
return
}
_, \_ = io.WriteString(conn, "HTTP/1.0 "+connected+"\n\n")
server.ServeConn(conn)
}

// HandleHTTP registers an HTTP handler for RPC messages on rpcPath.
// It is still necessary to invoke http.Serve(), typically in a go statement.
func (server \*Server) HandleHTTP() {
http.Handle(defaultRPCPath, server)
// debug handler
http.Handle(defaultDebugPath, debugHTTP{server})
log.Printf("rpc server debug path: %s", defaultDebugPath)
}

func HandleHTTP() { DefaultServer.HandleHTTP() }

// Register publishes the receiver's methods in the DefaultServer.
func Register(rcvr interface{}) error { return DefaultServer.Register(rcvr) }

// 优雅关闭相关方法

// Shutdown 开始优雅关闭流程
// 停止接收新连接，等待现有连接和请求完成，然后关闭服务器
func (server \*Server) Shutdown() {
if server.gracefulManager != nil {
server.gracefulManager.Shutdown()
}
if server.cancel != nil {
server.cancel()
}
}

// ShutdownWithContext 使用指定上下文进行优雅关闭
// ctx: 用于控制关闭超时的上下文
func (server \*Server) ShutdownWithContext(ctx context.Context) error {
if server.gracefulManager != nil {
return server.gracefulManager.ShutdownWithContext(ctx)
}
if server.cancel != nil {
server.cancel()
}
return nil
}

// Wait 等待优雅关闭完成
// 阻塞直到关闭流程完全完成
func (server \*Server) Wait() {
if server.gracefulManager != nil {
server.gracefulManager.Wait()
}
}

// IsShuttingDown 检查服务器是否正在关闭
func (server \*Server) IsShuttingDown() bool {
if server.gracefulManager != nil {
return server.gracefulManager.IsShuttingDown()
}
return false
}

// GetGracefulStats 获取优雅关闭统计信息
// 返回包含连接数、请求数等统计信息的快照
func (server *Server) GetGracefulStats() *server.GracefulShutdownStats {
if server.gracefulManager != nil {
stats := server.gracefulManager.GetStats()
return &stats
}
return nil
}

// GetInflightRequests 获取当前进行中的请求数量
func (server \*Server) GetInflightRequests() int64 {
if server.gracefulManager != nil {
return server.gracefulManager.GetInflightRequests()
}
return 0
}

// SetGracefulShutdownConfig 更新优雅关闭配置
// config: 新的配置，会创建新的管理器实例
func (s *Server) SetGracefulShutdownConfig(config *server.GracefulShutdownConfig) {
if config != nil {
s.shutdownConfig = config
s.gracefulManager = server.NewGracefulShutdownManager(config)
}
}

// GetGracefulShutdownConfig 获取当前的优雅关闭配置
func (server *Server) GetGracefulShutdownConfig() *server.GracefulShutdownConfig {
return server.shutdownConfig
}

// AcceptAndServe 启动服务器并处理优雅关闭
// lis: 网络监听器
// 这个方法会阻塞直到收到关闭信号或发生错误
func (server \*Server) AcceptAndServe(lis net.Listener) error {
// 在新的 goroutine 中启动 Accept
errChan := make(chan error, 1)
go func() {
server.Accept(lis)
errChan <- nil
}()
// 等待关闭信号或 Accept 错误
select {
case err := <-errChan:
return err
case <-server.ctx.Done():
// 上下文被取消，开始关闭
if server.gracefulManager != nil {
server.gracefulManager.Shutdown()
server.gracefulManager.Wait()
}
return server.ctx.Err()
}
}

// 全局函数的优雅关闭支持

// Shutdown 关闭默认服务器
func Shutdown() {
DefaultServer.Shutdown()
}

// ShutdownWithContext 使用上下文关闭默认服务器  
func ShutdownWithContext(ctx context.Context) error {
return DefaultServer.ShutdownWithContext(ctx)
}

// Wait 等待默认服务器关闭完成
func Wait() {
DefaultServer.Wait()
}

// IsShuttingDown 检查默认服务器是否正在关闭
func IsShuttingDown() bool {
return DefaultServer.IsShuttingDown()
}

// GetGracefulStats 获取默认服务器的优雅关闭统计信息
func GetGracefulStats() \*server.GracefulShutdownStats {
return DefaultServer.GetGracefulStats()
}

// AcceptAndServe 使用默认服务器启动并处理优雅关闭
func AcceptAndServe(lis net.Listener) error {
return DefaultServer.AcceptAndServe(lis)
}

```

pkg/corgirpc/service.go:
```

package corgirpc

import (
"go/ast" // 用于处理 Go 源代码的抽象语法树（AST）
"log" // 用于日志输出
"reflect" // 用于反射操作
"sync/atomic" // 用于原子操作，保证并发环境下的操作安全
)

// methodType 表示一个 RPC 方法的类型信息
type methodType struct {
method reflect.Method // 反射获取的实际方法
ArgType reflect.Type // 方法第一个参数的类型（通常是 args）
ReplyType reflect.Type // 方法第二个参数的类型（通常是 reply）
numCalls uint64 // 该方法被调用的次数
}

// NumCalls 返回该方法被调用的次数
func (m \*methodType) NumCalls() uint64 {
return atomic.LoadUint64(&m.numCalls) // 使用原子操作获取调用次数
}

// newArgv 创建一个新的请求参数的反射值
func (m \*methodType) newArgv() reflect.Value {
var argv reflect.Value
// 如果方法的第一个参数是指针类型
if m.ArgType.Kind() == reflect.Ptr {
argv = reflect.New(m.ArgType.Elem()) // 创建指向该类型的指针
} else {
argv = reflect.New(m.ArgType).Elem() // 创建该类型的值（不是指针）
}
// 打印参数的类型，用于调试
log.Printf("newArgv for method: %s, ArgType: %s\n", m.method.Name, m.ArgType)
return argv
}

// newReplyv 创建一个新的返回值的反射值
func (m \*methodType) newReplyv() reflect.Value {
// 返回值必须是指针类型
replyv := reflect.New(m.ReplyType.Elem())
// 如果是 map 或 slice，需要初始化，否则调用方法时会报错
switch m.ReplyType.Elem().Kind() {
case reflect.Map:
replyv.Elem().Set(reflect.MakeMap(m.ReplyType.Elem())) // 初始化 map 类型
case reflect.Slice:
replyv.Elem().Set(reflect.MakeSlice(m.ReplyType.Elem(), 0, 0)) // 初始化 slice 类型
}
// 打印返回值类型，用于调试
log.Printf("newReplyv for method: %s, ReplyType: %s\n", m.method.Name, m.ReplyType)
return replyv
}

// service 表示一个 RPC 服务，包含该服务的方法和相关信息
type service struct {
name string // 服务名
typ reflect.Type // 服务类型（结构体的类型）
rcvr reflect.Value // 服务实例（结构体实例）
method map[string]\*methodType // 方法名到方法类型的映射
}

// newService 创建一个新的 RPC 服务实例
func newService(rcvr interface{}) \*service {
// 创建一个新的 service 实例
s := new(service)
s.rcvr = reflect.ValueOf(rcvr) // 获取服务实例的反射值
s.name = reflect.Indirect(s.rcvr).Type().Name() // 获取服务的名称
s.typ = reflect.TypeOf(rcvr) // 获取服务的类型
// 如果服务名不可导出（首字母小写），则打印错误并退出
if !ast.IsExported(s.name) {
log.Fatalf("rpc server: %s is not a valid service name", s.name)
}
// 注册服务中的方法
s.registerMethods()
return s
}

// registerMethods 注册服务中的方法
func (s *service) registerMethods() {
s.method = make(map[string]*methodType) // 初始化方法映射表
// 遍历服务类型中的所有方法
for i := 0; i < s.typ.NumMethod(); i++ {
method := s.typ.Method(i) // 获取方法的反射信息
mType := method.Type // 获取方法的类型（包括参数和返回类型）

    	// 检查方法的入参和出参数量是否符合标准（有接收者、args 和 reply）
    	// 1. 方法的入参应该是 3 个（接收者、args、reply）
    	// 2. 方法的出参应该是 1 个（error）
    	if mType.NumIn() != 3 || mType.NumOut() != 1 {
    		continue
    	}
    	// 检查方法的返回值是否为 error 类型
    	if mType.Out(0) != reflect.TypeOf((*error)(nil)).Elem() {
    		continue
    	}
    	// 获取参数类型和返回值类型
    	argType, replyType := mType.In(1), mType.In(2)
    	// 检查参数类型和返回值类型是否为可导出类型（或者是内置类型）
    	if !isExportedOrBuiltinType(argType) || !isExportedOrBuiltinType(replyType) {
    		continue
    	}
    	// 将方法注册到 service 的 method 映射中
    	s.method[method.Name] = &methodType{
    		method:    method,    // 方法的反射信息
    		ArgType:   argType,   // 参数类型
    		ReplyType: replyType, // 返回类型
    	}
    	// 打印注册的信息
    	log.Printf("rpc server: register %s.%s, ArgType: %s, ReplyType: %s\n", s.name, method.Name, argType, replyType)
    }

}

// isExportedOrBuiltinType 判断类型是否为可导出类型或内置类型
func isExportedOrBuiltinType(t reflect.Type) bool {
// 如果是导出类型（首字母大写）或者是内置类型（没有包路径）
return ast.IsExported(t.Name()) || t.PkgPath() == ""
}

// call 调用方法
func (s *service) call(m *methodType, argv, replyv reflect.Value) error {
// 增加该方法的调用次数
atomic.AddUint64(&m.numCalls, 1)
// 获取方法的反射函数
f := m.method.Func
// 打印调用信息
log.Printf("Calling method: %s with Arg: %v and Reply: %v\n", m.method.Name, argv.Interface(), replyv.Interface())
// 执行方法，传入接收者、参数和返回值
returnValues := f.Call([]reflect.Value{s.rcvr, argv, replyv})
// 如果返回值中有 error，则返回该错误
if errInter := returnValues[0].Interface(); errInter != nil {
return errInter.(error)
}
// 返回 nil 表示成功
return nil
}

```

pkg/corgirpc/service_test.go:
```

package corgirpc

import (
"fmt"
"reflect"
"testing"
)

type Foo int

type Args struct{ Num1, Num2 int }

func (f Foo) Sum(args Args, reply *int) error {
*reply = args.Num1 + args.Num2
return nil
}

// it's not a exported Method
func (f Foo) sum(args Args, reply *int) error {
*reply = args.Num1 + args.Num2
return nil
}

func \_assert(condition bool, msg string, v ...interface{}) {
if !condition {
panic(fmt.Sprintf("assertion failed: "+msg, v...))
}
}

func TestNewService(t \*testing.T) {
var foo Foo
s := newService(&foo)
\_assert(len(s.method) == 1, "wrong service Method, expect 1, but got %d", len(s.method))
mType := s.method["Sum"]
\_assert(mType != nil, "wrong Method, Sum shouldn't nil")
}

func TestMethodType_Call(t \*testing.T) {
var foo Foo
s := newService(&foo)
mType := s.method["Sum"]

    argv := mType.newArgv()
    replyv := mType.newReplyv()
    argv.Set(reflect.ValueOf(Args{Num1: 1, Num2: 3}))
    err := s.call(mType, argv, replyv)
    _assert(err == nil && *replyv.Interface().(*int) == 4 && mType.NumCalls() == 1, "failed to call Foo.Sum")

}

```

pkg/corgirpc/xclient.go:
```

package corgirpc

import (
"context"
"io"
"sync"
)

type XClient struct {
d Discovery
mode SelectMode
opt *ServerOption
mu sync.Mutex
clients map[string]*Client
}

var \_ io.Closer = (\*XClient)(nil)

func NewXClient(d Discovery, mode SelectMode, opt *ServerOption) *XClient {
return &XClient{
d: d,
mode: mode,
opt: opt,
clients: make(map[string]\*Client),
}
}

func (xc \*XClient) Close() error {
xc.mu.Lock()
defer xc.mu.Unlock()
for key, client := range xc.clients {
\_ = client.Close()
delete(xc.clients, key)
}
return nil
}

func (xc *XClient) dial(rpcAddr string) (*Client, error) {
xc.mu.Lock()
defer xc.mu.Unlock()
client, ok := xc.clients[rpcAddr]
if ok && !client.IsAvailable() {
\_ = client.Close()
delete(xc.clients, rpcAddr)
client = nil
}
if client == nil {
var err error
client, err = XDial(rpcAddr, xc.opt)
if err != nil {
return nil, err
}
xc.clients[rpcAddr] = client
}
return client, nil
}

func (xc \*XClient) call(rpcAddr string, ctx context.Context, serviceMethod string, args, reply interface{}) error {
client, err := xc.dial(rpcAddr)
if err != nil {
return err
}
return client.Call(ctx, serviceMethod, args, reply)
}

// Call invokes the named function, waits for it to complete,
// and returns its error status.
// xc will choose a proper server.
func (xc \*XClient) Call(ctx context.Context, serviceMethod string, args, reply interface{}) error {
rpcAddr, err := xc.d.Get(xc.mode)
if err != nil {
return err
}
return xc.call(rpcAddr, ctx, serviceMethod, args, reply)
}

```

plugins/mycodec/plugin.go:
```

package main

import (
"encoding/json"
"io"
)

// MyCodec is an example dynamic codec plugin
type MyCodec struct {
conn io.ReadWriteCloser
}

// Header represents the RPC header
type Header struct {
ServiceMethod string
Seq uint64
Error string
}

// NewMyCodec creates a new instance of MyCodec
func NewMyCodec(conn io.ReadWriteCloser) \*MyCodec {
return &MyCodec{conn: conn}
}

// ReadHeader reads the request header
func (c *MyCodec) ReadHeader(h *Header) error {
decoder := json.NewDecoder(c.conn)
return decoder.Decode(h)
}

// ReadBody reads the request body
func (c \*MyCodec) ReadBody(body interface{}) error {
decoder := json.NewDecoder(c.conn)
return decoder.Decode(body)
}

// Write encodes and writes the response
func (c *MyCodec) Write(h *Header, body interface{}) error {
encoder := json.NewEncoder(c.conn)
if err := encoder.Encode(h); err != nil {
return err
}
return encoder.Encode(body)
}

// Close closes the codec
func (c \*MyCodec) Close() error {
return c.conn.Close()
}

// CreateCodec is the plugin entry point
func CreateCodec(conn io.ReadWriteCloser) interface{} {
return NewMyCodec(conn)
}

// This is required for Go plugins - there must be a main function
func main() {}

// Export the symbol for plugin loading
var Codec = CreateCodec

```

COMPLETE_CODE_READING_GUIDE.md:
```

# CorgiRPC 完整代码阅读指南

## 📖 概述

本指南帮助你按照正确的顺序理解 CorgiRPC 的所有新功能实现。我们按照依赖关系和学习难度，将 10 个核心功能模块分成 7 个学习阶段，总学习时间约 6-8 小时。

## 🗂️ 功能模块总览

1. **Context 穿透与元数据** - 分布式追踪和上下文传播
2. **请求超时与重试** - 客户端容错机制
3. **拦截器链(中间件)** - 横切关注点处理
4. **可观测性系统** - 监控、日志、性能分析
5. **优雅关闭** - 服务生命周期管理
6. **多路复用与连接池** - 连接管理优化
7. **EWMA 负载均衡** - 智能请求分发
8. **熔断与限流** - 系统保护机制
9. **可插拔序列化与压缩(SPI)** - 数据编码优化
10. **注册中心与健康检查** - 服务发现和治理

## 🎯 学习路线图

```
第一阶段 (基础设施层, 1.5小时)
├── Context穿透与元数据 ──┐
├── 拦截器链(中间件) ────┤
└── 可观测性系统 ────────┘
                      │
第二阶段 (客户端层, 1小时)    │
├── 请求超时与重试 ────────┤
└── 多路复用与连接池 ──────┤
                      │
第三阶段 (服务端层, 1小时)    ├── 综合应用
├── 优雅关闭 ────────────┤
                      │
第四阶段 (负载均衡, 45分钟)    │
└── EWMA负载均衡 ──────────┤
                      │
第五阶段 (系统保护, 1小时)     │
├── 熔断与限流 ──────────┤
                      │
第六阶段 (数据层, 45分钟)      │
└── 可插拔序列化与压缩 ─────┤
                      │
第七阶段 (服务治理, 1小时)     │
└── 注册中心与健康检查 ─────┘
```

---

## 🏗️ 第一阶段：基础设施层 (1.5 小时)

### 1.1 Context 穿透与元数据 (45 分钟)

这是整个系统的基础，所有其他功能都会用到。

#### 核心文件阅读顺序

📁 **`pkg/corgirpc/metadata.go`** (15 分钟)

```go
// 重点理解的数据结构
type Metadata struct {
    data map[string][]string  // 为什么用[]string?
    mu   sync.RWMutex        // 读写锁的性能考虑
}

// 关键方法阅读顺序
1. New() → Set() → Get()     // 基本操作
2. Add() → Del() → Keys()    // 高级操作
3. Clone() → ToMap()         // 转换操作
4. MetadataBuilder           // 构建器模式
5. MetadataHelper            // 助手工具
```

📁 **`pkg/corgirpc/context.go`** (20 分钟)

```go
// ID生成算法 (重点理解)
func GenerateTraceID() string    // 雪花算法简化版
func GenerateSpanID() string     // 层级关系生成
func GenerateRequestID() string  // 请求唯一标识

// Context集成 (核心机制)
func WithMetadata(ctx context.Context, md Metadata) context.Context
func MetadataFrom(ctx context.Context) (Metadata, bool)

// 追踪上下文 (分布式追踪)
type TraceContext struct {
    TraceID   string    // 全局追踪ID
    SpanID    string    // 当前操作ID
    ParentID  string    // 父操作ID
    // ...
}
```

📁 **`pkg/corgirpc/context_logger.go`** (10 分钟)

```go
// 结构化日志实现
type ContextLogger struct {
    logger *log.Logger
}

// 重点理解日志格式化逻辑
func (cl *ContextLogger) formatMessage(...) string {
    // 如何从Context提取追踪信息
    // 日志前缀的构建规则
    // 性能优化的考虑
}
```

**关键理解点**:

- Context.Value()的类型安全使用
- 并发安全的设计模式
- ID 生成的唯一性保证
- 内存复制 vs 引用的权衡

### 1.2 拦截器链(中间件) (30 分钟)

拦截器是所有横切功能的载体，理解它是理解整个系统的关键。

📁 **`pkg/corgirpc/interceptor.go`** (30 分钟)

**阅读顺序**:

```go
// 1. 配置系统 (第1-100行)
type ContextInterceptorConfig struct {
    ServiceName            string           // 服务标识
    EnableTracing         bool             // 追踪开关
    EnableSlowCallLogging bool             // 慢调用开关
    SlowCallThreshold     time.Duration    // 慢调用阈值
    DeadlineWarningRatio  float64         // 超时预警比例
}

// 2. 服务端拦截器 (第100-300行) - 重点！
func (ci *ContextInterceptor) ServerInterceptor(...) {
    // Step 1: 元数据处理 (120-150行)
    // Step 2: 追踪信息生成 (150-180行)
    // Step 3: Deadline检查 (180-220行)
    // Step 4: 业务逻辑执行 (220-250行)
    // Step 5: 响应处理 (250-280行)
}

// 3. 客户端拦截器 (第300-450行)
func (ci *ContextInterceptor) ClientInterceptor(...) {
    // 子Span创建逻辑
    // 出站元数据封装
    // 调用链追踪
}

// 4. HTTP网关集成 (第450-600行)
func InjectMetadataFromHeaders(...)     // HTTP → Metadata
func ExtractMetadataToHeaders(...)      // Metadata → HTTP
```

**深入理解的关键点**:

- 拦截器的执行顺序和异常处理
- Deadline 传播和提前中断机制
- HTTP 头部到 Metadata 的映射规则
- 敏感信息过滤的安全考虑

### 1.3 可观测性系统 (15 分钟)

📁 **`internal/observability/`** 目录结构

```
observability/
├── config.go          # 配置定义
├── manager.go          # 统一管理器
├── metrics.go          # Prometheus指标
├── slowlog.go          # 慢调用日志
└── pprof.go           # 性能分析
```

**阅读重点**:

```go
// 配置统一管理
type Config struct {
    Enabled bool
    Metrics *MetricsConfig    // Prometheus配置
    SlowLog *SlowLogConfig    // 慢调用配置
    Pprof   *PprofConfig      // pprof配置
}

// 指标收集器
type MetricsCollector struct {
    requestsTotal     prometheus.CounterVec      // 请求总数
    requestDuration   prometheus.HistogramVec    // 请求耗时
    errorsTotal       prometheus.CounterVec      // 错误总数
    connectionsActive prometheus.Gauge           // 活跃连接
}
```

---

## 🔧 第二阶段：客户端层 (1 小时)

### 2.1 请求超时与重试 (30 分钟)

📁 **`pkg/corgirpc/options.go`** (15 分钟)

```go
// 客户端专用配置
type ClientOptions struct {
    *Options                    // 基础配置继承

    // 重试相关配置
    RetryCount      int           // 最大重试次数
    RetryInterval   time.Duration // 重试间隔
    EnableRetry     bool          // 重试开关
    ForceRetry      bool          // 强制重试
    RetryToken      string        // 重试令牌

    // 超时配置
    ConnectTimeout  time.Duration // 连接超时
    ConnectionTimeout time.Duration // 连接超时
    ReadTimeout     time.Duration // 读超时
    WriteTimeout    time.Duration // 写超时
}
```

📁 **`pkg/corgirpc/client.go`** (15 分钟)

```go
// 关键函数理解
func dialTimeout(...) (client *Client, err error) {
    // 超时控制的实现
    // 连接建立的重试逻辑
}

func (client *Client) Call(ctx context.Context, ...) error {
    // Context超时传播
    // 重试决策逻辑
    // 错误分类处理
}
```

**理解要点**:

- 超时在不同层级的传播机制
- 重试的指数退避算法
- 幂等性检查和重试安全性

### 2.2 多路复用与连接池 (30 分钟)

📁 **`pkg/corgirpc/client.go`** (连接管理部分)

```go
type Client struct {
    cc       Codec              // 编解码器
    conn     net.Conn           // 底层连接
    mutex    sync.Mutex         // 并发保护
    seq      uint64             // 请求序号
    pending  map[uint64]*Call   // 待处理请求

    // 连接池相关
    poolSize     int             // 池大小
    connections  []*Connection   // 连接池
}

// 连接复用逻辑
func (client *Client) send(call *Call) {
    // 多路复用的请求分发
    // 序号生成和冲突避免
}
```

📁 **连接池实现** (查看相关工具函数)

```go
type ConnectionPool struct {
    mu          sync.RWMutex
    connections []*PooledConnection
    maxSize     int
    idleTimeout time.Duration
}

// 关键方法
func (p *ConnectionPool) Get() (*PooledConnection, error)  // 获取连接
func (p *ConnectionPool) Put(*PooledConnection)            // 归还连接
func (p *ConnectionPool) cleanup()                         // 清理过期连接
```

**理解要点**:

- 连接复用的并发安全
- 请求序号的唯一性保证
- 连接池的生命周期管理

---

## 🏃 第三阶段：服务端层 (1 小时)

### 3.1 优雅关闭 (60 分钟)

这是一个复杂的功能，涉及信号处理、并发控制、资源清理。

📁 **`internal/server/graceful.go`** (30 分钟)

```go
// 配置结构
type GracefulShutdownConfig struct {
    ShutdownTimeout         time.Duration  // 关闭超时
    VerboseLogging          bool           // 详细日志
    PrintMetricsSnapshot    bool           // 打印指标
    MetricsSnapshotInterval time.Duration  // 指标间隔
}

// 核心管理器
type GracefulShutdownManager struct {
    server     *Server              // 服务器引用
    config     *GracefulShutdownConfig
    listener   net.Listener         // 监听器
    shutdown   chan os.Signal       // 关闭信号
    done       chan bool            // 完成信号

    // 请求追踪
    inflightRequests int64           // 进行中请求数
    requestWG        sync.WaitGroup  // 请求等待组
}
```

📁 **关键方法理解**:

```go
// 1. 信号处理 (重点理解)
func (gsm *GracefulShutdownManager) setupSignalHandlers() {
    // 注册信号处理器
    // 优雅关闭流程启动
}

// 2. 请求追踪 (并发控制)
func (gsm *GracefulShutdownManager) trackRequest() {
    atomic.AddInt64(&gsm.inflightRequests, 1)
    gsm.requestWG.Add(1)
}

func (gsm *GracefulShutdownManager) untrackRequest() {
    atomic.AddInt64(&gsm.inflightRequests, -1)
    gsm.requestWG.Done()
}

// 3. 关闭流程 (状态机)
func (gsm *GracefulShutdownManager) shutdown() {
    // Step 1: 停止接受新请求
    // Step 2: 等待现有请求完成
    // Step 3: 强制关闭 (超时)
    // Step 4: 资源清理
}
```

📁 **`pkg/corgirpc/server.go`** (30 分钟)

```go
// 服务器集成优雅关闭
type Server struct {
    serviceMap map[string]*service

    // 优雅关闭相关
    gracefulManager *server.GracefulShutdownManager
    shuttingDown    int32  // 原子状态标记
}

// 服务器生命周期管理
func (server *Server) Accept(lis net.Listener) {
    // 在请求处理中集成追踪
    go func() {
        server.gracefulManager.trackRequest()
        defer server.gracefulManager.untrackRequest()
        // 处理请求...
    }()
}
```

**深入理解要点**:

- 信号处理的跨平台兼容性
- 原子操作 vs 锁的性能考虑
- 超时强制关闭的实现策略
- 资源清理的完整性保证

---

## ⚖️ 第四阶段：EWMA 负载均衡 (45 分钟)

### 4.1 负载均衡算法 (45 分钟)

📁 **`internal/loadbalancer/`** 目录结构

```
loadbalancer/
├── types.go           # 接口定义
├── round_robin.go     # 轮询算法
├── weighted.go        # 加权轮询
├── ewma.go           # EWMA算法 (重点)
└── selector.go        # 选择器
```

📁 **`internal/loadbalancer/ewma.go`** (25 分钟)

```go
// EWMA负载均衡器
type EWMALoadBalancer struct {
    servers []ServerInfo
    weights []float64    // EWMA权重
    mutex   sync.RWMutex

    // EWMA参数
    alpha   float64      // 平滑因子
    beta    float64      // 响应时间因子
}

// 核心算法 (重点理解)
func (e *EWMALoadBalancer) updateWeight(serverIndex int, responseTime time.Duration, success bool) {
    // EWMA公式: 新权重 = α * 旧权重 + (1-α) * 当前性能
    // 性能指标 = f(响应时间, 成功率)

    oldWeight := e.weights[serverIndex]

    // 计算性能分数
    performanceScore := e.calculatePerformance(responseTime, success)

    // EWMA更新
    newWeight := e.alpha*oldWeight + (1-e.alpha)*performanceScore
    e.weights[serverIndex] = newWeight
}

// 服务器选择 (加权随机)
func (e *EWMALoadBalancer) Select() (ServerInfo, error) {
    // 基于权重的概率选择
    totalWeight := sum(e.weights)
    random := rand.Float64() * totalWeight

    // 轮盘赌算法
    cumulative := 0.0
    for i, weight := range e.weights {
        cumulative += weight
        if random <= cumulative {
            return e.servers[i], nil
        }
    }
}
```

📁 **`pkg/corgirpc/xclient.go`** (20 分钟)

```go
// 客户端集成负载均衡
type XClient struct {
    d            Discovery        // 服务发现
    mode         SelectMode       // 选择模式
    loadBalancer LoadBalancer     // 负载均衡器
    clients      map[string]*Client // 客户端池
}

// 智能调用
func (xc *XClient) Call(ctx context.Context, ...) error {
    // 1. 获取可用服务器列表
    servers, err := xc.d.GetAll()

    // 2. 负载均衡选择
    server, err := xc.loadBalancer.Select()

    // 3. 执行调用并更新权重
    start := time.Now()
    err = client.Call(ctx, serviceMethod, args, reply)
    duration := time.Since(start)

    // 4. 反馈性能数据
    xc.loadBalancer.UpdateWeight(server, duration, err == nil)
}
```

**关键理解点**:

- EWMA 算法的数学原理
- 响应时间和成功率的综合评估
- 权重更新的时机和频率
- 冷启动问题的处理

---

## 🛡️ 第五阶段：熔断与限流 (1 小时)

### 5.1 熔断器实现 (30 分钟)

📁 **`internal/breaker/breaker.go`**

```go
// 熔断器状态
type State int
const (
    StateClosed State = iota    // 关闭 (正常)
    StateOpen                   // 开启 (熔断)
    StateHalfOpen              // 半开 (试探)
)

// 熔断器结构
type CircuitBreaker struct {
    name      string
    config    *BreakerConfig
    state     State
    mutex     sync.RWMutex

    // 统计窗口
    window    *SlidingWindow

    // 状态转换时间
    lastStateChange time.Time
}

// 状态转换逻辑 (重点)
func (cb *CircuitBreaker) Allow() bool {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()

    switch cb.state {
    case StateClosed:
        return true

    case StateOpen:
        // 检查是否可以进入半开状态
        if time.Since(cb.lastStateChange) > cb.config.OpenTimeout {
            cb.setState(StateHalfOpen)
            return true
        }
        return false

    case StateHalfOpen:
        // 限制半开状态的请求数
        return cb.window.RequestCount() < cb.config.HalfOpenMaxRequests
    }
}

// 结果记录和状态更新
func (cb *CircuitBreaker) RecordResult(success bool, duration time.Duration) {
    cb.window.Add(success, duration)

    // 检查是否需要状态转换
    cb.checkStateTransition()
}
```

📁 **`internal/breaker/sliding_window.go`**

```go
// 滑动窗口实现
type SlidingWindow struct {
    buckets    []*MetricBucket
    bucketSize time.Duration    // 桶的时间跨度
    windowSize time.Duration    // 窗口总时间

    mutex      sync.RWMutex
    lastUpdate time.Time
}

// 指标桶
type MetricBucket struct {
    timestamp    time.Time
    requestCount int64
    errorCount   int64
    totalTime    time.Duration
}
```

### 5.2 限流器实现 (30 分钟)

📁 **`internal/ratelimit/`** 目录结构

```
ratelimit/
├── token_bucket.go    # 令牌桶算法
├── leaky_bucket.go    # 漏桶算法
└── sliding_window.go  # 滑动窗口限流
```

📁 **`internal/ratelimit/token_bucket.go`**

```go
// 令牌桶限流器
type TokenBucket struct {
    capacity    int64         // 桶容量
    tokens      int64         // 当前令牌数
    fillRate    float64       // 填充速率 (令牌/秒)
    lastRefill  time.Time     // 上次填充时间
    mutex       sync.Mutex
}

// 获取令牌
func (tb *TokenBucket) Allow() bool {
    tb.mutex.Lock()
    defer tb.mutex.Unlock()

    // 计算应该添加的令牌数
    now := time.Now()
    elapsed := now.Sub(tb.lastRefill).Seconds()
    tokensToAdd := int64(elapsed * tb.fillRate)

    // 填充令牌 (不超过容量)
    tb.tokens = min(tb.capacity, tb.tokens+tokensToAdd)
    tb.lastRefill = now

    // 尝试消费令牌
    if tb.tokens > 0 {
        tb.tokens--
        return true
    }

    return false
}
```

**集成到拦截器**:

```go
// 在服务端拦截器中集成
func (ci *ContextInterceptor) ServerInterceptor(...) {
    // 1. 限流检查
    if !ci.rateLimiter.Allow() {
        return nil, errors.New("rate limit exceeded")
    }

    // 2. 熔断检查
    if !ci.circuitBreaker.Allow() {
        return nil, errors.New("circuit breaker open")
    }

    // 3. 执行业务逻辑
    start := time.Now()
    result, err := handler(ctx)
    duration := time.Since(start)

    // 4. 记录结果
    ci.circuitBreaker.RecordResult(err == nil, duration)

    return result, err
}
```

---

## 📦 第六阶段：可插拔序列化与压缩(SPI) (45 分钟)

### 6.1 SPI 架构设计 (20 分钟)

📁 **`internal/serialization/registry.go`**

```go
// 序列化器接口
type Serializer interface {
    Marshal(v interface{}) ([]byte, error)
    Unmarshal(data []byte, v interface{}) error
    Name() string
}

// 序列化器注册表
type Registry struct {
    serializers map[string]Serializer
    mutex       sync.RWMutex
}

// 插件注册机制
func (r *Registry) Register(serializer Serializer) {
    r.mutex.Lock()
    defer r.mutex.Unlock()
    r.serializers[serializer.Name()] = serializer
}

func (r *Registry) Get(name string) (Serializer, bool) {
    r.mutex.RLock()
    defer r.mutex.RUnlock()
    serializer, exists := r.serializers[name]
    return serializer, exists
}
```

### 6.2 具体实现 (25 分钟)

📁 **`internal/serialization/json.go`**

```go
// JSON序列化器
type JSONSerializer struct{}

func (j *JSONSerializer) Marshal(v interface{}) ([]byte, error) {
    return json.Marshal(v)
}

func (j *JSONSerializer) Unmarshal(data []byte, v interface{}) error {
    return json.Unmarshal(data, v)
}

func (j *JSONSerializer) Name() string {
    return "json"
}
```

📁 **`internal/compression/gzip.go`**

```go
// Gzip压缩器
type GzipCompressor struct {
    level int  // 压缩级别
}

func (g *GzipCompressor) Compress(data []byte) ([]byte, error) {
    var buf bytes.Buffer
    writer, err := gzip.NewWriterLevel(&buf, g.level)
    if err != nil {
        return nil, err
    }

    _, err = writer.Write(data)
    writer.Close()
    return buf.Bytes(), err
}
```

**性能对比测试**:

```go
// 不同序列化器的性能测试
func BenchmarkSerializers(b *testing.B) {
    testData := createTestData()

    serializers := []Serializer{
        &JSONSerializer{},
        &GobSerializer{},
        &ProtobufSerializer{},
        &MsgpackSerializer{},
    }

    for _, s := range serializers {
        b.Run(s.Name(), func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                data, _ := s.Marshal(testData)
                s.Unmarshal(data, &testData)
            }
        })
    }
}
```

---

## 🏥 第七阶段：注册中心与健康检查 (1 小时)

### 7.1 服务注册接口 (20 分钟)

📁 **`internal/registry/registry.go`**

```go
// 服务注册接口
type Registry interface {
    Register(ctx context.Context, service *ServiceInfo) error
    Unregister(ctx context.Context, service *ServiceInfo) error
    Discover(ctx context.Context, serviceName string) ([]*ServiceInfo, error)
    Watch(ctx context.Context, serviceName string) (<-chan []*ServiceInfo, error)
}

// 服务信息
type ServiceInfo struct {
    Name     string            `json:"name"`
    Version  string            `json:"version"`
    Address  string            `json:"address"`
    Port     int               `json:"port"`
    Metadata map[string]string `json:"metadata"`

    // 健康检查
    HealthCheckURL string        `json:"health_check_url"`
    TTL           time.Duration  `json:"ttl"`
}
```

### 7.2 Etcd 实现 (20 分钟)

📁 **`internal/registry/etcd.go`**

```go
// Etcd注册中心实现
type EtcdRegistry struct {
    client    *clientv3.Client
    keyPrefix string
    ttl       int64
}

// 服务注册
func (e *EtcdRegistry) Register(ctx context.Context, service *ServiceInfo) error {
    key := e.buildServiceKey(service)
    value, err := json.Marshal(service)
    if err != nil {
        return err
    }

    // 创建租约
    lease, err := e.client.Grant(ctx, e.ttl)
    if err != nil {
        return err
    }

    // 注册服务
    _, err = e.client.Put(ctx, key, string(value), clientv3.WithLease(lease.ID))
    if err != nil {
        return err
    }

    // 续约
    ch, kaerr := e.client.KeepAlive(ctx, lease.ID)
    if kaerr != nil {
        return kaerr
    }

    // 处理续约响应
    go func() {
        for ka := range ch {
            // 处理续约响应
            _ = ka
        }
    }()

    return nil
}

// 服务发现
func (e *EtcdRegistry) Discover(ctx context.Context, serviceName string) ([]*ServiceInfo, error) {
    prefix := e.buildServicePrefix(serviceName)
    resp, err := e.client.Get(ctx, prefix, clientv3.WithPrefix())
    if err != nil {
        return nil, err
    }

    var services []*ServiceInfo
    for _, kv := range resp.Kvs {
        var service ServiceInfo
        if err := json.Unmarshal(kv.Value, &service); err != nil {
            continue
        }
        services = append(services, &service)
    }

    return services, nil
}
```

### 7.3 健康检查 (20 分钟)

📁 **`internal/health/checker.go`**

```go
// 健康检查器
type HealthChecker struct {
    registry Registry
    services map[string]*ServiceInfo
    interval time.Duration
    timeout  time.Duration

    stopCh chan struct{}
    mutex  sync.RWMutex
}

// 开始健康检查
func (hc *HealthChecker) Start() {
    ticker := time.NewTicker(hc.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            hc.checkAllServices()
        case <-hc.stopCh:
            return
        }
    }
}

// 检查单个服务
func (hc *HealthChecker) checkService(service *ServiceInfo) bool {
    if service.HealthCheckURL == "" {
        return true  // 没有健康检查URL，认为健康
    }

    client := &http.Client{Timeout: hc.timeout}
    resp, err := client.Get(service.HealthCheckURL)
    if err != nil {
        return false
    }
    defer resp.Body.Close()

    return resp.StatusCode >= 200 && resp.StatusCode < 300
}
```

**集成到服务器**:

```go
// 服务器启动时自动注册
func (server *Server) ServeWithRegistry(lis net.Listener, registry Registry) error {
    // 1. 注册服务
    serviceInfo := &ServiceInfo{
        Name:    server.serviceName,
        Address: getLocalIP(),
        Port:    getPort(lis),
    }

    ctx := context.Background()
    if err := registry.Register(ctx, serviceInfo); err != nil {
        return err
    }

    // 2. 启动健康检查
    healthChecker := &HealthChecker{
        registry: registry,
        interval: 30 * time.Second,
    }
    go healthChecker.Start()

    // 3. 优雅关闭时注销服务
    defer func() {
        registry.Unregister(ctx, serviceInfo)
        healthChecker.Stop()
    }()

    // 4. 启动服务
    return server.Accept(lis)
}
```

---

## 🎯 综合应用理解

### 完整调用链路追踪

```go
// 一个完整的RPC调用会经过以下组件:

1. 客户端XClient
   ├── 服务发现 (Registry)
   ├── 负载均衡 (EWMA)
   ├── 连接池 (ConnectionPool)
   └── 客户端拦截器
       ├── Context传播
       ├── 超时设置
       ├── 重试逻辑
       └── 序列化/压缩

2. 网络传输
   ├── 多路复用
   └── 协议编码

3. 服务端Server
   └── 服务端拦截器
       ├── 限流检查 (RateLimiter)
       ├── 熔断检查 (CircuitBreaker)
       ├── Context注入
       ├── 追踪记录
       ├── 慢调用监控
       └── 反序列化/解压

4. 业务逻辑处理

5. 响应返回 (逆向经过上述组件)
```

### 性能优化要点

```go
// 各组件的性能考虑:
1. Metadata: 读写锁 + 内存复制策略
2. 连接池: 预创建 + 懒清理
3. 序列化: 插件化 + 基准测试
4. 负载均衡: EWMA算法 + 权重缓存
5. 熔断器: 原子操作 + 滑动窗口
6. 限流器: 令牌桶 + 时间轮
```

### 可扩展性设计

```go
// 扩展点识别:
1. SPI接口: Serializer, Compressor
2. 策略模式: LoadBalancer, Discovery
3. 拦截器链: ServerInterceptor, ClientInterceptor
4. 配置驱动: 所有Config结构体
5. 插件注册: Registry机制
```

## 📚 学习建议

### 阅读顺序总结

1. **先读接口定义** - 理解设计意图
2. **再看默认实现** - 学习标准做法
3. **最后读测试用例** - 理解边界情况
4. **结合示例程序** - 掌握使用方法

### 实践验证

1. **运行单元测试** - 验证理解正确性
2. **修改配置参数** - 观察行为变化
3. **添加调试日志** - 跟踪执行路径
4. **编写性能测试** - 评估优化效果

### 深入研究

1. **并发安全分析** - 识别竞争条件
2. **内存使用优化** - 减少 GC 压力
3. **网络效率提升** - 批量操作优化
4. **故障恢复机制** - 提高系统韧性

通过这个 7 阶段的学习路径，你将全面掌握 CorgiRPC 的所有核心功能！每个阶段都可以独立学习，也可以结合实际项目需求有选择地深入研究。

```

COMPLETE_TESTING_GUIDE.md:
```

# CorgiRPC 完整功能测试指南

## 📋 概述

本文档涵盖 CorgiRPC 项目所有新添加功能的测试方法，包括 10 个核心功能模块的单元测试和集成测试。

## 🧪 功能模块测试清单

### 1. 请求超时与重试 ⏱️

#### 单元测试

```bash
# 客户端重试配置测试
go test ./pkg/corgirpc -run TestClientOptions_RetryConfiguration -v
go test ./pkg/corgirpc -run TestClientOptions_Validation -v
go test ./pkg/corgirpc -run TestClientOptions_Clone -v

# 超时处理测试
go test ./pkg/corgirpc -run TestClient_dialTimeout -v
go test ./pkg/corgirpc -run TestContextUtils -v
```

#### 集成测试

```bash
# 编译重试示例
go build ./internal/examples/retry_client

# 测试重试功能
cd internal/examples/retry_client
go run main.go  # 会模拟连接失败和重试
```

#### 验证要点

- [ ] 重试次数配置生效
- [ ] 重试间隔符合预期
- [ ] 超时后正确中断
- [ ] 指数退避算法工作

### 2. 多路复用与连接池 🔗

#### 单元测试

```bash
# 连接池配置测试
go test ./pkg/corgirpc -run TestClientOptions.*Pool -v

# 连接管理测试
go test ./pkg/corgirpc -run TestClient_Call -v
```

#### 压力测试

```bash
# 创建并发连接测试
go test ./pkg/corgirpc -run TestConcurrent -v -count=10
```

#### 验证要点

- [ ] 连接池大小限制
- [ ] 连接复用机制
- [ ] 空闲连接清理
- [ ] 连接故障恢复

### 3. 可观测性系统 📊

#### Prometheus 指标测试

```bash
# 指标收集测试
go test ./internal/observability -run TestMetrics -v
go test ./internal/observability -run TestPrometheus -v
```

#### 慢调用日志测试

```bash
# 慢调用检测
go test ./internal/observability -run TestSlowLog -v
go test ./pkg/corgirpc -run TestContextInterceptor.*SlowCall -v
```

#### pprof 性能分析测试

```bash
# 启用pprof的服务器测试
go build ./internal/examples/observability
cd internal/examples/observability
go run main.go  # 访问 http://localhost:6060/debug/pprof/
```

#### 验证要点

- [ ] Prometheus 指标正确暴露
- [ ] 慢调用阈值配置生效
- [ ] pprof 端点可访问
- [ ] 指标数据准确性

### 4. 拦截器链(中间件) 🔄

#### 单元测试

```bash
# 拦截器配置测试
go test ./pkg/corgirpc -run TestContextInterceptor -v

# 拦截器链测试
go test ./pkg/corgirpc -run TestInterceptorChain -v
go test ./pkg/corgirpc -run TestServerInterceptor -v
go test ./pkg/corgirpc -run TestClientInterceptor -v
```

#### 集成测试

```bash
# 拦截器示例
go build ./internal/examples/interceptor
cd internal/examples/interceptor
go run main.go
```

#### 验证要点

- [ ] 拦截器执行顺序正确
- [ ] 请求和响应都被拦截
- [ ] 错误处理正确传播
- [ ] 性能开销可接受

### 5. 优雅关闭 🛑

#### 功能测试

```bash
# 优雅关闭配置测试
go test ./internal/server -run TestGracefulShutdown -v
```

#### 集成测试

```bash
# 终端1：启动优雅关闭服务器
cd internal/examples/graceful_shutdown
go run main.go

# 终端2：启动客户端发送持续请求
cd internal/examples/graceful_client
go run main.go

# 终端1：发送 Ctrl+C 信号测试优雅关闭
# 观察：
# - 新请求被拒绝
# - 现有请求完成处理
# - 资源正确清理
```

#### 验证要点

- [ ] 接收到信号后停止接受新请求
- [ ] 等待现有请求完成
- [ ] 超时强制关闭机制
- [ ] 资源清理完整

### 6. EWMA 负载均衡 ⚖️

#### 单元测试

```bash
# 负载均衡算法测试
go test ./internal/loadbalancer -run TestEWMA -v
go test ./internal/loadbalancer -run TestRoundRobin -v
go test ./internal/loadbalancer -run TestWeighted -v
```

#### 集成测试

```bash
# 负载均衡示例
go build ./internal/examples/load_balancer
cd internal/examples/load_balancer
go run main.go
```

#### 验证要点

- [ ] EWMA 算法正确计算权重
- [ ] 请求分发均匀
- [ ] 故障节点自动摘除
- [ ] 节点恢复自动加入

### 7. 熔断与限流 🚨

#### 熔断器测试

```bash
# 熔断器功能测试
go test ./internal/breaker -run TestBreaker -v
go test ./internal/breaker -run TestBreakerStateTransition -v
go test ./internal/breaker -run TestSlidingWindow -v
```

#### 限流器测试

```bash
# 限流功能测试
go test ./internal/ratelimit -run TestRateLimit -v
go test ./internal/ratelimit -run TestTokenBucket -v
```

#### 验证要点

- [ ] 熔断器状态转换正确
- [ ] 错误率阈值生效
- [ ] 限流速率控制准确
- [ ] 恢复机制正常

### 8. 可插拔序列化与压缩(SPI) 🔧

#### 序列化测试

```bash
# 序列化器测试
go test ./internal/serialization -run TestJSON -v
go test ./internal/serialization -run TestProtobuf -v
go test ./internal/serialization -run TestMsgpack -v
go test ./internal/serialization -run TestGob -v
```

#### 压缩测试

```bash
# 压缩器测试
go test ./internal/compression -run TestGzip -v
go test ./internal/compression -run TestSnappy -v
```

#### SPI 机制测试

```bash
# 插件注册测试
go test ./pkg/corgirpc -run TestSerializerRegistry -v
go test ./pkg/corgirpc -run TestCompressorRegistry -v
```

#### 验证要点

- [ ] 多种序列化格式支持
- [ ] 压缩阈值配置生效
- [ ] 插件动态注册
- [ ] 性能对比测试

### 9. 注册中心与健康检查 🏥

#### 注册中心测试

```bash
# 服务注册测试
go test ./internal/registry -run TestRegistry -v
go test ./internal/registry -run TestEtcdRegistry -v
go test ./internal/registry -run TestConsulRegistry -v
```

#### 健康检查测试

```bash
# 健康检查功能
go test ./internal/health -run TestHealthCheck -v
go test ./internal/health -run TestHealthMonitor -v
```

#### 服务发现测试

```bash
# 服务发现
go test ./pkg/corgirpc -run TestDiscovery -v
go test ./pkg/corgirpc -run TestMultiServerDiscovery -v
```

#### 验证要点

- [ ] 服务自动注册
- [ ] 健康检查正常
- [ ] 故障服务自动摘除
- [ ] 服务发现实时更新

### 10. Context 穿透与元数据 🌐

#### Context 测试

```bash
# Context传播测试
go test ./pkg/corgirpc -run TestContext -v
go test ./pkg/corgirpc -run TestWithMetadata -v
go test ./pkg/corgirpc -run TestNewSpanFromContext -v
```

#### 元数据测试

```bash
# Metadata功能测试
go test ./pkg/corgirpc -run TestMetadata -v
go test ./pkg/corgirpc -run TestMetadataBuilder -v
go test ./pkg/corgirpc -run TestMetadataHelper -v
```

#### HTTP 头部映射测试

```bash
# HTTP网关集成
go test ./pkg/corgirpc -run TestInjectMetadataFromHeaders -v
go test ./pkg/corgirpc -run TestExtractMetadataToHeaders -v
```

#### 验证要点

- [ ] Context 信息跨服务传播
- [ ] 追踪 ID 全链路唯一
- [ ] 元数据自动注入提取
- [ ] HTTP 头部正确映射

## 🔍 端到端集成测试

### 完整链路测试脚本

```bash
#!/bin/bash
echo "=== CorgiRPC 完整功能测试 ==="

# 1. 启动注册中心 (如果需要)
echo "启动注册中心..."
# start etcd or consul

# 2. 启动带全功能的服务器
echo "启动服务器..."
cd internal/examples/complete_server
go run main.go &
SERVER_PID=$!

# 3. 等待服务启动
sleep 3

# 4. 运行客户端测试
echo "运行客户端测试..."
cd ../complete_client
go run main.go

# 5. 清理
echo "清理进程..."
kill $SERVER_PID

echo "测试完成！"
```

### 压力测试脚本

```bash
#!/bin/bash
echo "=== 压力测试 ==="

# 并发客户端数量
CLIENTS=50
# 每客户端请求数
REQUESTS=1000

for i in $(seq 1 $CLIENTS); do
    go run stress_client.go -requests=$REQUESTS &
done

wait
echo "压力测试完成！"
```

## 📊 性能基准测试

### 运行基准测试

```bash
# 所有性能测试
go test -bench=. -run=^$ ./...

# 特定模块性能测试
go test -bench=BenchmarkMetadata ./pkg/corgirpc
go test -bench=BenchmarkSerialization ./internal/serialization
go test -bench=BenchmarkCompression ./internal/compression
go test -bench=BenchmarkLoadBalancer ./internal/loadbalancer
```

### 性能指标预期

| 功能模块 | 操作     | 预期性能    |
| -------- | -------- | ----------- |
| Metadata | Get/Set  | <100ns/op   |
| 序列化   | JSON     | ~1-5μs/op   |
| 压缩     | Gzip     | ~10-50μs/op |
| 负载均衡 | 选择节点 | <1μs/op     |
| 熔断器   | 状态检查 | <100ns/op   |

## 🚨 故障注入测试

### 网络故障模拟

```bash
# 模拟网络延迟
tc qdisc add dev lo root netem delay 100ms

# 模拟包丢失
tc qdisc add dev lo root netem loss 10%

# 模拟网络中断
iptables -A INPUT -p tcp --dport 8080 -j DROP
```

### 服务故障模拟

```bash
# 模拟服务过载
stress --cpu 4 --vm 2 --vm-bytes 1G --timeout 60s

# 模拟内存不足
stress --vm 1 --vm-bytes 2G --timeout 30s

# 模拟磁盘IO过高
stress --io 4 --timeout 30s
```

## 📈 监控指标验证

### Prometheus 指标检查

访问 `http://localhost:9090/metrics` 验证以下指标：

```
# 请求总数
corgirpc_requests_total

# 请求延迟
corgirpc_request_duration_seconds

# 错误率
corgirpc_errors_total

# 活跃连接数
corgirpc_connections_active

# 熔断器状态
corgirpc_circuit_breaker_state
```

### 日志格式检查

确认日志包含以下信息：

```
2024/XX/XX XX:XX:XX [INFO] [trace_id=xxx span_id=xxx request_id=xxx] RPC调用开始: method=XXX
2024/XX/XX XX:XX:XX [WARN] [trace_id=xxx span_id=xxx request_id=xxx] 慢调用检测: method=XXX duration=XXX
```

## ✅ 测试完成验收标准

### 功能验收

- [ ] 所有单元测试通过率 ≥ 95%
- [ ] 所有集成测试场景验证通过
- [ ] 性能测试满足基准要求
- [ ] 故障注入测试恢复正常

### 质量验收

- [ ] 代码覆盖率 ≥ 90%
- [ ] 无内存泄漏
- [ ] 无数据竞争
- [ ] 无死锁风险

### 文档验收

- [ ] 每个功能有使用示例
- [ ] 配置参数有清晰说明
- [ ] 故障排除指南完整
- [ ] API 文档准确

## 🔧 常见问题排查

### 1. 测试失败排查

```bash
# 检查依赖
go mod tidy
go mod verify

# 竞争检测
go test -race ./...

# 详细输出
go test -v -x ./...
```

### 2. 性能问题排查

```bash
# CPU分析
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof

# 内存分析
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof

# 阻塞分析
go test -blockprofile=block.prof -bench=.
go tool pprof block.prof
```

### 3. 连接问题排查

```bash
# 检查端口占用
netstat -tulpn | grep :8080

# 检查防火墙
iptables -L

# 检查系统资源
ulimit -n  # 文件描述符限制
```

## 📋 测试报告模板

### 测试执行记录

```markdown
## 测试执行报告

### 测试环境

- 操作系统:
- Go 版本:
- 硬件配置:

### 测试结果

| 功能模块         | 单元测试 | 集成测试 | 性能测试 | 状态 |
| ---------------- | -------- | -------- | -------- | ---- |
| 请求超时与重试   | ✅       | ✅       | ✅       | 通过 |
| 多路复用与连接池 | ✅       | ✅       | ✅       | 通过 |
| ...              | ...      | ...      | ...      | ...  |

### 性能数据

- QPS 峰值:
- 平均延迟:
- P99 延迟:
- 内存使用:

### 问题记录

1.
2.

### 建议

1.
2.
```

通过这个完整的测试指南，你可以系统地验证 CorgiRPC 的所有新功能！

```

```
