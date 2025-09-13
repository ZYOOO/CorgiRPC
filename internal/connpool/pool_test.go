package connpool

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"github.com/ZYOOO/CorgiRPC/internal/transport"
)

// MockDialer 模拟连接器
type MockDialer struct {
	connections   map[string][]*MockNetConn
	mu           sync.Mutex
	dialCount    int64
	failureRate  float32 // 失败率 0.0-1.0
}

// MockNetConn 模拟网络连接
type MockNetConn struct {
	localAddr  net.Addr
	remoteAddr net.Addr
	closed     int32
	delay      time.Duration // 模拟网络延迟
}

func NewMockDialer() *MockDialer {
	return &MockDialer{
		connections: make(map[string][]*MockNetConn),
		failureRate: 0.0,
	}
}

func (d *MockDialer) SetFailureRate(rate float32) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.failureRate = rate
}

func (d *MockDialer) Dial(address string) (net.Conn, error) {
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
		localAddr:  &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
		remoteAddr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081},
		delay:      time.Millisecond, // 1ms延迟
	}
	
	d.connections[address] = append(d.connections[address], conn)
	return conn, nil
}

func (d *MockDialer) GetDialCount() int64 {
	return atomic.LoadInt64(&d.dialCount)
}

func (d *MockDialer) GetConnectionCount(address string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.connections[address])
}

// 实现net.Conn接口
func (c *MockNetConn) Read(b []byte) (n int, err error) {
	if atomic.LoadInt32(&c.closed) != 0 {
		return 0, fmt.Errorf("连接已关闭")
	}
	time.Sleep(c.delay)
	return len(b), nil
}

func (c *MockNetConn) Write(b []byte) (n int, err error) {
	if atomic.LoadInt32(&c.closed) != 0 {
		return 0, fmt.Errorf("连接已关闭")
	}
	time.Sleep(c.delay)
	return len(b), nil
}

func (c *MockNetConn) Close() error {
	atomic.StoreInt32(&c.closed, 1)
	return nil
}

func (c *MockNetConn) LocalAddr() net.Addr                { return c.localAddr }
func (c *MockNetConn) RemoteAddr() net.Addr               { return c.remoteAddr }
func (c *MockNetConn) SetDeadline(t time.Time) error      { return nil }
func (c *MockNetConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *MockNetConn) SetWriteDeadline(t time.Time) error { return nil }

// TestConnectionPool_ConcurrentGetPut 测试并发获取和归还连接
func TestConnectionPool_ConcurrentGetPut(t *testing.T) {
	dialer := NewMockDialer()
	config := &PoolConfig{
		MaxConnsPerHost:     10,
		MaxIdleConns:        5,
		IdleTTL:             1 * time.Minute,
		HealthCheckInterval: 0, // 禁用健康检查
		ConnectTimeout:      1 * time.Second,
		KeepAlive:          30 * time.Second,
		MuxConfig:          transport.DefaultMuxConfig(),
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
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				
				// 获取连接
				conn, err := pool.GetConnection(ctx, address)
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					cancel()
					continue
				}
				
				// 模拟使用连接
				payload := make([]byte, 64)
				_, err = conn.SendRequest(ctx, payload)
				
				// 归还连接
				pool.PutConnection(conn)
				cancel()
				
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
				} else {
					atomic.AddInt64(&successCount, 1)
				}
				
				// 添加一些随机延迟
				time.Sleep(time.Duration(workerID+j) * time.Microsecond)
			}
		}(i)
	}
	
	wg.Wait()
	elapsed := time.Since(start)
	
	totalOperations := int64(concurrency * operationsPerGoroutine)
	opsPerSecond := float64(successCount) / elapsed.Seconds()
	
	t.Logf("连接池并发测试结果:")
	t.Logf("  并发数: %d", concurrency)
	t.Logf("  每个协程操作数: %d", operationsPerGoroutine)
	t.Logf("  总操作数: %d", totalOperations)
	t.Logf("  成功操作数: %d", successCount)
	t.Logf("  失败操作数: %d", errorCount)
	t.Logf("  总耗时: %v", elapsed)
	t.Logf("  OPS: %.2f", opsPerSecond)
	t.Logf("  平均延迟: %v", elapsed/time.Duration(successCount))
	
	// 获取统计信息
	stats := pool.GetStats()
	if hostStats, exists := stats[address]; exists {
		t.Logf("连接池统计:")
		t.Logf("  总连接数: %d", hostStats.TotalConns)
		t.Logf("  活跃连接数: %d", hostStats.ActiveConns)
		t.Logf("  空闲连接数: %d", hostStats.IdleConns)
		t.Logf("  错误数: %d", hostStats.Errors)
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

// TestConnectionPool_MaxConnections 测试连接数限制
func TestConnectionPool_MaxConnections(t *testing.T) {
	dialer := NewMockDialer()
	config := &PoolConfig{
		MaxConnsPerHost:     3, // 小的连接数限制
		MaxIdleConns:        2,
		IdleTTL:             1 * time.Minute,
		HealthCheckInterval: 0,
		ConnectTimeout:      1 * time.Second,
		KeepAlive:          30 * time.Second,
		MuxConfig:          transport.DefaultMuxConfig(),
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
			// 前3个应该成功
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
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	conn, err := pool.GetConnection(ctx, address)
	cancel()
	
	if err != nil {
		t.Errorf("归还连接后获取连接失败: %v", err)
	} else {
		connections = append(connections, conn)
	}
	
	// 清理连接
	for _, conn := range connections {
		pool.PutConnection(conn)
	}
	
	t.Logf("最大连接数限制测试通过")
}

// TestConnectionPool_IdleTTL 测试空闲连接TTL
func TestConnectionPool_IdleTTL(t *testing.T) {
	dialer := NewMockDialer()
	config := &PoolConfig{
		MaxConnsPerHost:     5,
		MaxIdleConns:        3,
		IdleTTL:             100 * time.Millisecond, // 短TTL
		HealthCheckInterval: 0,
		ConnectTimeout:      1 * time.Second,
		KeepAlive:          30 * time.Second,
		MuxConfig:          transport.DefaultMuxConfig(),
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
			t.Errorf("期望1个空闲连接，实际: %d", hostStats.IdleConns)
		}
	}
	
	// 等待TTL过期
	time.Sleep(150 * time.Millisecond)
	
	// 触发清理（通常由cleanupLoop处理）
	pool.performCleanup()
	
	// 检查连接是否被清理
	stats = pool.GetStats()
	if hostStats, exists := stats[address]; exists {
		if hostStats.IdleConns != 0 {
			t.Errorf("期望0个空闲连接（TTL过期），实际: %d", hostStats.IdleConns)
		}
	}
	
	t.Logf("空闲TTL测试通过")
}

// TestConnectionPool_HealthCheck 测试健康检查
func TestConnectionPool_HealthCheck(t *testing.T) {
	dialer := NewMockDialer()
	config := &PoolConfig{
		MaxConnsPerHost:     5,
		MaxIdleConns:        3,
		IdleTTL:             1 * time.Minute,
		HealthCheckInterval: 50 * time.Millisecond, // 短间隔
		ConnectTimeout:      1 * time.Second,
		KeepAlive:          30 * time.Second,
		MuxConfig:          transport.DefaultMuxConfig(),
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
			t.Errorf("期望1个空闲连接，实际: %d", hostStats.IdleConns)
		}
	}
	
	// 手动关闭连接以模拟不健康状态
	conn.Close()
	
	// 等待健康检查运行
	time.Sleep(100 * time.Millisecond)
	
	// 检查不健康的连接是否被清理
	stats = pool.GetStats()
	if hostStats, exists := stats[address]; exists {
		if hostStats.IdleConns != 0 {
			t.Errorf("期望0个空闲连接（健康检查清理），实际: %d", hostStats.IdleConns)
		}
	}
	
	t.Logf("健康检查测试通过")
}

// BenchmarkConnectionPool_GetPutConnection 连接池获取归还基准测试
func BenchmarkConnectionPool_GetPutConnection(b *testing.B) {
	dialer := NewMockDialer()
	config := &PoolConfig{
		MaxConnsPerHost:     100,
		MaxIdleConns:        20,
		IdleTTL:             5 * time.Minute,
		HealthCheckInterval: 0, // 禁用健康检查
		ConnectTimeout:      1 * time.Second,
		KeepAlive:          30 * time.Second,
		MuxConfig:          transport.DefaultMuxConfig(),
	}
	
	pool := NewConnectionPool(config, dialer.Dial)
	defer pool.Close()
	
	address := "localhost:8080"
	ctx := context.Background()
	
	b.ResetTimer()
	
	b.RunParallel(func(pb *testing.PB) {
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
func BenchmarkConnectionPool_HighConcurrency(b *testing.B) {
	dialer := NewMockDialer()
	config := &PoolConfig{
		MaxConnsPerHost:     200,
		MaxIdleConns:        50,
		IdleTTL:             5 * time.Minute,
		HealthCheckInterval: 0,
		ConnectTimeout:      1 * time.Second,
		KeepAlive:          30 * time.Second,
		MuxConfig:          transport.DefaultMuxConfig(),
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
	
	b.RunParallel(func(pb *testing.PB) {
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

// TestConnectionPool_MultipleHosts 测试多主机连接池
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
	for _, address := range addresses {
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
func TestConnectionPool_ConnectionReuse(t *testing.T) {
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
		t.Fatalf("获取连接1失败: %v", err)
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
		t.Fatalf("获取连接2失败: %v", err)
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