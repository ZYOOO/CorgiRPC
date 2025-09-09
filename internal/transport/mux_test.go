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
	readCh  chan []byte
	writeCh chan []byte
	closed  int32
}

func NewMockConnection() *MockConnection {
	return &MockConnection{
		readCh:  make(chan []byte, 100),
		writeCh: make(chan []byte, 100),
	}
}

func (m *MockConnection) Read(b []byte) (n int, err error) {
	if atomic.LoadInt32(&m.closed) != 0 {
		return 0, fmt.Errorf("connection closed")
	}
	
	select {
	case data := <-m.readCh:
		n = copy(b, data)
		return n, nil
	case <-time.After(100 * time.Millisecond):
		return 0, fmt.Errorf("read timeout")
	}
}

func (m *MockConnection) Write(b []byte) (n int, err error) {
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

func (m *MockConnection) Close() error {
	if !atomic.CompareAndSwapInt32(&m.closed, 0, 1) {
		return nil // already closed
	}
	close(m.readCh)
	close(m.writeCh)
	return nil
}

func (m *MockConnection) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080}
}

func (m *MockConnection) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}
}

func (m *MockConnection) SetDeadline(t time.Time) error      { return nil }
func (m *MockConnection) SetReadDeadline(t time.Time) error  { return nil }
func (m *MockConnection) SetWriteDeadline(t time.Time) error { return nil }

// TestMultiplexer_ConcurrentRequests 测试并发请求
func TestMultiplexer_ConcurrentRequests(t *testing.T) {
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
		RequestTimeout:     1 * time.Second,
		HeartbeatInterval:  0, // 禁用心跳
		ReadTimeout:        2 * time.Second,
		WriteTimeout:       1 * time.Second,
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
					Magic:     MagicNumber,
					Version:   ProtocolVersion,
					Flags:     SerializationGob,
					RequestID: frame.Header.RequestID,
					Length:    uint32(len(frame.Body)),
				},
				Body: frame.Body, // 简单回显
			}
			
			serverMux.codec.WriteFrame(responseFrame)
		}
	}()
	
	// 并发测试参数
	concurrency := 50
	requestsPerGoroutine := 10
	payload := make([]byte, 64) // 64字节payload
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
	t.Logf("  并发数: %d", concurrency)
	t.Logf("  每个协程请求数: %d", requestsPerGoroutine)
	t.Logf("  总请求数: %d", totalRequests)
	t.Logf("  成功请求数: %d", successCount)
	t.Logf("  失败请求数: %d", errorCount)
	t.Logf("  总耗时: %v", elapsed)
	t.Logf("  QPS: %.2f", qps)
	t.Logf("  平均延迟: %v", elapsed/time.Duration(successCount))
	
	// 获取统计信息
	stats := clientMux.GetStats()
	t.Logf("客户端统计:")
	t.Logf("  发送请求: %d", stats.RequestsSent)
	t.Logf("  接收响应: %d", stats.ResponsesRecv)
	t.Logf("  超时请求: %d", stats.TimeoutRequests)
	t.Logf("  错误请求: %d", stats.ErrorRequests)
	t.Logf("  当前并发: %d", stats.InFlightRequests)
	
	// 验证结果
	if successCount == 0 {
		t.Fatal("所有请求都失败了")
	}
	
	if successCount < totalRequests/2 {
		t.Errorf("成功率过低: %d/%d", successCount, totalRequests)
	}
}

// TestMultiplexer_RequestTimeout 测试请求超时
func TestMultiplexer_RequestTimeout(t *testing.T) {
	conn := NewMockConnection()
	
	config := &MuxConfig{
		MaxInFlightPerConn: 10,
		RequestTimeout:     100 * time.Millisecond, // 短超时
		HeartbeatInterval:  0,
		ReadTimeout:        1 * time.Second,
		WriteTimeout:       1 * time.Second,
	}
	
	mux := NewMultiplexer(conn, config)
	defer mux.Close()
	
	ctx := context.Background()
	payload := []byte("test")
	
	start := time.Now()
	_, err := mux.SendRequest(ctx, payload)
	elapsed := time.Since(start)
	
	if err != ErrRequestTimeout {
		t.Errorf("期望超时错误，实际: %v", err)
	}
	
	if elapsed < 90*time.Millisecond || elapsed > 200*time.Millisecond {
		t.Errorf("超时时间不符合预期: %v", elapsed)
	}
	
	t.Logf("超时测试通过，耗时: %v", elapsed)
}

// TestMultiplexer_MaxInFlight 测试最大并发限制
func TestMultiplexer_MaxInFlight(t *testing.T) {
	conn := NewMockConnection()
	
	config := &MuxConfig{
		MaxInFlightPerConn: 5, // 小的并发限制
		RequestTimeout:     1 * time.Second,
		HeartbeatInterval:  0,
		ReadTimeout:        2 * time.Second,
		WriteTimeout:       1 * time.Second,
	}
	
	mux := NewMultiplexer(conn, config)
	defer mux.Close()
	
	payload := []byte("test")
	
	// 发送超过限制的请求
	var wg sync.WaitGroup
	var maxExceededCount int64
	
	concurrency := 20 // 远超过MaxInFlightPerConn
	
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			
			_, err := mux.SendRequest(ctx, payload)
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

// BenchmarkMultiplexer_SingleRequest 单请求基准测试
func BenchmarkMultiplexer_SingleRequest(b *testing.B) {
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
					Magic:     MagicNumber,
					Version:   ProtocolVersion,
					Flags:     SerializationGob,
					RequestID: frame.Header.RequestID,
					Length:    uint32(len(frame.Body)),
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
		_, err := clientMux.SendRequest(ctx, payload)
		if err != nil {
			b.Fatalf("请求失败: %v", err)
		}
	}
}

// BenchmarkMultiplexer_ConcurrentRequests 并发请求基准测试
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
					Magic:     MagicNumber,
					Version:   ProtocolVersion,
					Flags:     SerializationGob,
					RequestID: frame.Header.RequestID,
					Length:    uint32(len(frame.Body)),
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
			_, err := clientMux.SendRequest(ctx, payload)
			if err != nil {
				b.Errorf("请求失败: %v", err)
			}
		}
	})
}

// TestFrame_SerializationDeserialization 测试帧序列化和反序列化
func TestFrame_SerializationDeserialization(t *testing.T) {
	testCases := []struct {
		name    string
		frame   *Frame
		wantErr bool
	}{
		{
			name: "正常帧",
			frame: &Frame{
				Header: FrameHeader{
					Magic:     MagicNumber,
					Version:   ProtocolVersion,
					Flags:     SerializationGob | CompressionNone,
					RequestID: 12345,
					Length:    5,
				},
				Body: []byte("hello"),
			},
			wantErr: false,
		},
		{
			name: "空body",
			frame: &Frame{
				Header: FrameHeader{
					Magic:     MagicNumber,
					Version:   ProtocolVersion,
					Flags:     SerializationJSON | CompressionGzip,
					RequestID: 67890,
					Length:    0,
				},
				Body: nil,
			},
			wantErr: false,
		},
		{
			name: "大body",
			frame: &Frame{
				Header: FrameHeader{
					Magic:     MagicNumber,
					Version:   ProtocolVersion,
					Flags:     SerializationMsgPack | CompressionSnappy,
					RequestID: 99999,
					Length:    1024,
				},
				Body: make([]byte, 1024),
			},
			wantErr: false,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 初始化大body的内容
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
				t.Errorf("Magic不匹配: 期望 %d, 实际 %d", tc.frame.Header.Magic, readFrame.Header.Magic)
			}
			
			if readFrame.Header.Version != tc.frame.Header.Version {
				t.Errorf("Version不匹配: 期望 %d, 实际 %d", tc.frame.Header.Version, readFrame.Header.Version)
			}
			
			if readFrame.Header.Flags != tc.frame.Header.Flags {
				t.Errorf("Flags不匹配: 期望 %d, 实际 %d", tc.frame.Header.Flags, readFrame.Header.Flags)
			}
			
			if readFrame.Header.RequestID != tc.frame.Header.RequestID {
				t.Errorf("RequestID不匹配: 期望 %d, 实际 %d", tc.frame.Header.RequestID, readFrame.Header.RequestID)
			}
			
			if readFrame.Header.Length != tc.frame.Header.Length {
				t.Errorf("Length不匹配: 期望 %d, 实际 %d", tc.frame.Header.Length, readFrame.Header.Length)
			}
			
			// 验证帧体
			if len(readFrame.Body) != len(tc.frame.Body) {
				t.Errorf("Body长度不匹配: 期望 %d, 实际 %d", len(tc.frame.Body), len(readFrame.Body))
			}
			
			for i, b := range tc.frame.Body {
				if i < len(readFrame.Body) && readFrame.Body[i] != b {
					t.Errorf("Body内容不匹配 at index %d: 期望 %d, 实际 %d", i, b, readFrame.Body[i])
					break
				}
			}
		})
	}
}