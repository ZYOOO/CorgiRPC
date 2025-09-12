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
	readData  []byte
	writeData []byte
	readPos   int
	closed    bool
}

func (m *mockConn) Read(b []byte) (n int, err error) {
	if m.readPos >= len(m.readData) {
		return 0, net.ErrClosed
	}
	n = copy(b, m.readData[m.readPos:])
	m.readPos += n
	return n, nil
}

func (m *mockConn) Write(b []byte) (n int, err error) {
	if m.closed {
		return 0, net.ErrClosed
	}
	m.writeData = append(m.writeData, b...)
	return len(b), nil
}

func (m *mockConn) Close() error {
	m.closed = true
	return nil
}

func (m *mockConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080}
}

func (m *mockConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}
}

func (m *mockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *mockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *mockConn) SetWriteDeadline(t time.Time) error {
	return nil
}

// TestHandshakeManager_PerformServerHandshake 测试服务端握手
func TestHandshakeManager_PerformServerHandshake(t *testing.T) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	// 模拟客户端握手请求的JSON数据
	requestJSON := `{"version":"1.0","supported_codecs":["json","protobuf"],"supported_compression":["gzip","snappy"],"heartbeat_interval":30,"max_frame_size":1048576}`
	requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
	
	conn := &mockConn{readData: []byte(requestData)}
	
	// 执行服务端握手
	_, result, err := manager.PerformServerHandshake(conn)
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
func TestHandshakeManager_PerformClientHandshake(t *testing.T) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	// 模拟服务端响应JSON数据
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

// TestHandshakeManager_VersionMismatch 测试版本不匹配
func TestHandshakeManager_VersionMismatch(t *testing.T) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	// 模拟不兼容版本的握手请求
	requestJSON := `{"version":"2.0","supported_codecs":["json"],"supported_compression":["gzip"],"heartbeat_interval":30,"max_frame_size":1048576}`
	requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
	
	conn := &mockConn{readData: []byte(requestData)}
	
	// 执行服务端握手应该失败
	_, _, err := manager.PerformServerHandshake(conn)
	if err == nil {
		t.Error("版本不匹配时握手应该失败")
	}
}

// TestHandshakeManager_UnsupportedCodec 测试不支持的编解码器
func TestHandshakeManager_UnsupportedCodec(t *testing.T) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	// 模拟不支持编解码器的握手请求
	requestJSON := `{"version":"1.0","supported_codecs":["xml","yaml"],"supported_compression":["gzip"],"heartbeat_interval":30,"max_frame_size":1048576}`
	requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
	
	conn := &mockConn{readData: []byte(requestData)}
	
	// 执行服务端握手应该失败
	_, _, err := manager.PerformServerHandshake(conn)
	if err == nil {
		t.Error("不支持的编解码器时握手应该失败")
	}
}

// TestHandshakeManager_Timeout 测试握手超时
func TestHandshakeManager_Timeout(t *testing.T) {
	config := DefaultHandshakeConfig()
	config.Timeout = 10 * time.Millisecond  // 设置很短的超时时间
	manager := NewHandshakeManager(config)
	
	// 模拟永不响应的连接
	conn := &mockConn{readData: []byte{}}
	
	// 执行服务端握手应该超时
	_, _, err := manager.PerformServerHandshake(conn)
	if err == nil {
		t.Error("握手应该因为超时而失败")
	}
}

// TestHandshakeManager_InvalidMessage 测试无效消息处理
func TestHandshakeManager_InvalidMessage(t *testing.T) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	// 发送无效数据
	invalidData := "10\ninvalid json"
	conn := &mockConn{readData: []byte(invalidData)}
	
	// 执行服务端握手应该失败
	_, _, err := manager.PerformServerHandshake(conn)
	if err == nil {
		t.Error("无效消息应该导致握手失败")
	}
}

// TestDefaultHandshakeConfig 测试默认配置
func TestDefaultHandshakeConfig(t *testing.T) {
	config := DefaultHandshakeConfig()
	
	if config.Timeout <= 0 {
		t.Error("默认超时时间应该大于0")
	}
	
	if len(config.SupportedCodecs) == 0 {
		t.Error("默认配置应该支持编解码器")
	}
	
	if len(config.SupportedCompression) == 0 {
		t.Error("默认配置应该支持压缩算法")
	}
	
	if config.MaxFrameSize <= 0 {
		t.Error("默认最大帧长应该大于0")
	}
}

// TestHandshakeManager_NegotiateCodec 测试编解码器协商
func TestHandshakeManager_NegotiateCodec(t *testing.T) {
	config := DefaultHandshakeConfig()
	config.SupportedCodecs = []string{"json", "protobuf", "gob"}
	manager := NewHandshakeManager(config)
	
	// 测试有交集的情况
	client := []string{"protobuf", "json"}
	result := manager.negotiateCodec(client)
	if result != "json" {
		t.Errorf("期望选择json, 但得到%s", result)
	}
	
	// 测试无交集
	client = []string{"xml", "yaml"}
	result = manager.negotiateCodec(client)
	if result != "" {
		t.Errorf("无交集时应返回空字符串, 但得到%s", result)
	}
}

// TestHandshakeManager_NegotiateCompression 测试压缩算法协商
func TestHandshakeManager_NegotiateCompression(t *testing.T) {
	config := DefaultHandshakeConfig()
	config.SupportedCompression = []string{"gzip", "snappy", "lz4"}
	manager := NewHandshakeManager(config)
	
	// 测试有交集的情况
	client := []string{"snappy", "gzip"}
	result := manager.negotiateCompression(client)
	if result != "gzip" {
		t.Errorf("期望选择gzip, 但得到%s", result)
	}
	
	// 测试无交集
	client = []string{"zstd", "brotli"}
	result = manager.negotiateCompression(client)
	if result != "" {
		t.Errorf("无交集时应返回空字符串, 但得到%s", result)
	}
}

// TestHandshakeManager_NegotiateHeartbeatInterval 测试心跳间隔协商
func TestHandshakeManager_NegotiateHeartbeatInterval(t *testing.T) {
	config := DefaultHandshakeConfig()
	config.HeartbeatInterval = 60 * time.Second
	manager := NewHandshakeManager(config)
	
	// 测试选择较小值
	result := manager.negotiateHeartbeatInterval(30)
	if result != 30 {
		t.Errorf("期望选择30秒, 但得到%d秒", result)
	}
	
	// 测试最小值限制
	result = manager.negotiateHeartbeatInterval(2)
	if result != 5 {
		t.Errorf("期望最小值为5秒, 但得到%d秒", result)
	}
}

// TestHandshakeManager_NegotiateMaxFrameSize 测试最大帧长协商
func TestHandshakeManager_NegotiateMaxFrameSize(t *testing.T) {
	config := DefaultHandshakeConfig()
	config.MaxFrameSize = 2 * 1024 * 1024 // 2MB
	manager := NewHandshakeManager(config)
	
	// 测试选择较小值
	result := manager.negotiateMaxFrameSize(1024 * 1024) // 1MB
	if result != 1024*1024 {
		t.Errorf("期望选择1MB, 但得到%d字节", result)
	}
	
	// 测试最小值限制
	result = manager.negotiateMaxFrameSize(1024) // 1KB
	if result != 64*1024 {
		t.Errorf("期望最小值为64KB, 但得到%d字节", result)
	}
}

// TestExtractConnectionInfo 测试连接信息提取
func TestExtractConnectionInfo(t *testing.T) {
	conn := &mockConn{}
	response := &HandshakeResponse{
		SelectedCodec:       "json",
		SelectedCompression: "gzip",
		HeartbeatInterval:   30,
		MaxFrameSize:        1024 * 1024,
		Features:            map[string]interface{}{"test": "value"},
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

// TestHandshakeManager_ConnClosed 测试连接关闭情况
func TestHandshakeManager_ConnClosed(t *testing.T) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	conn := &mockConn{closed: true}
	
	// 执行握手应该失败
	_, _, err := manager.PerformServerHandshake(conn)
	if err == nil {
		t.Error("连接关闭时握手应该失败")
	}
}

// BenchmarkHandshakeManager_PerformServerHandshake 性能测试：服务端握手
func BenchmarkHandshakeManager_PerformServerHandshake(b *testing.B) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	requestJSON := `{"version":"1.0","supported_codecs":["json","protobuf"],"supported_compression":["gzip","snappy"],"heartbeat_interval":30,"max_frame_size":1048576}`
	requestData := fmt.Sprintf("%d\n%s", len(requestJSON), requestJSON)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		conn := &mockConn{readData: []byte(requestData)}
		_, _, err := manager.PerformServerHandshake(conn)
		if err != nil {
			b.Fatalf("握手失败: %v", err)
		}
	}
}

// BenchmarkHandshakeManager_PerformClientHandshake 性能测试：客户端握手
func BenchmarkHandshakeManager_PerformClientHandshake(b *testing.B) {
	config := DefaultHandshakeConfig()
	manager := NewHandshakeManager(config)
	
	responseJSON := `{"version":"1.0","selected_codec":"json","selected_compression":"gzip","heartbeat_interval":30,"max_frame_size":1048576,"success":true}`
	responseData := fmt.Sprintf("%d\n%s", len(responseJSON), responseJSON)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		conn := &mockConn{readData: []byte(responseData)}
		_, err := manager.PerformClientHandshake(conn, nil)
		if err != nil {
			b.Fatalf("握手失败: %v", err)
		}
	}
}