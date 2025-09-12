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
func TestHeartbeatManager_StartStop(t *testing.T) {
	config := DefaultHeartbeatConfig()
	config.Interval = 50 * time.Millisecond // 设置较短的间隔用于测试
	config.Timeout = 100 * time.Millisecond
	
	conn := &mockConn{}
	manager := NewHeartbeatManager(conn, config)
	
	// 启动心跳
	manager.Start()
	
	// 验证状态
	if !manager.isRunning {
		t.Error("心跳管理器应该处于运行状态")
	}
	
	// 等待一段时间让心跳运行
	time.Sleep(200 * time.Millisecond)
	
	// 停止心跳
	manager.Stop()
	
	// 验证状态
	if manager.isRunning {
		t.Error("心跳管理器应该处于停止状态")
	}
}

// TestHeartbeatManager_GetStats 测试获取统计信息
func TestHeartbeatManager_GetStats(t *testing.T) {
	config := DefaultHeartbeatConfig()
	conn := &mockHeartbeatConn{autoResponse: true}
	manager := NewHeartbeatManager(conn, config)
	
	stats := manager.GetStats()
	if stats == nil {
		t.Error("应该返回统计信息")
	}
	
	// 验证初始状态
	if stats.SentPings != 0 {
		t.Errorf("初始发送心跳数应为0，但得到%d", stats.SentPings)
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
	time.Sleep(50 * time.Millisecond)
	
	if !eventReceived.Load() {
		t.Error("应该接收到事件")
	}
}

// TestHeartbeatManager_SetReconnectFunc 测试设置重连函数
func TestHeartbeatManager_SetReconnectFunc(t *testing.T) {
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
func TestDefaultHeartbeatConfig(t *testing.T) {
	config := DefaultHeartbeatConfig()
	
	if config.Interval <= 0 {
		t.Error("默认心跳间隔应该大于0")
	}
	
	if config.Timeout <= 0 {
		t.Error("默认超时时间应该大于0")
	}
	
	if config.MaxMissedHeartbeats <= 0 {
		t.Error("默认最大丢失心跳数应该大于0")
	}
	
	if config.ReconnectDelay <= 0 {
		t.Error("默认重连延迟应该大于0")
	}
	
	if !config.EnableReconnect {
		t.Error("默认应该启用重连")
	}
	
	if !config.EnableStats {
		t.Error("默认应该启用统计")
	}
}

// TestHeartbeatMessage 测试心跳消息结构
func TestHeartbeatMessage(t *testing.T) {
	msg := &HeartbeatMessage{
		Type:      PingType,
		Timestamp: time.Now().Unix(),
		ID:        "test-123",
		Data:      "test data",
	}
	
	if msg.Type != PingType {
		t.Errorf("消息类型不匹配: 期望=%s, 实际=%s", PingType, msg.Type)
	}
	
	if msg.ID != "test-123" {
		t.Errorf("消息ID不匹配: 期望=test-123, 实际=%s", msg.ID)
	}
	
	if msg.Data != "test data" {
		t.Errorf("消息数据不匹配: 期望=test data, 实际=%s", msg.Data)
	}
}

// TestHeartbeatEventTypes 测试心跳事件类型
func TestHeartbeatEventTypes(t *testing.T) {
	events := []HeartbeatEventType{
		HeartbeatEventConnected,
		HeartbeatEventDisconnected,
		HeartbeatEventReconnecting,
		HeartbeatEventReconnected,
		HeartbeatEventTimeout,
		HeartbeatEventError,
	}
	
	for _, eventType := range events {
		if string(eventType) == "" {
			t.Errorf("事件类型不能为空: %v", eventType)
		}
	}
}

// TestHeartbeatEvent 测试心跳事件结构
func TestHeartbeatEvent(t *testing.T) {
	event := &HeartbeatEvent{
		Type:      HeartbeatEventConnected,
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"key": "value"},
	}
	
	if event.Type != HeartbeatEventConnected {
		t.Errorf("事件类型不匹配: 期望=%s, 实际=%s", HeartbeatEventConnected, event.Type)
	}
	
	if event.Timestamp.IsZero() {
		t.Error("事件时间戳不应该为零值")
	}
	
	if event.Data == nil {
		t.Error("事件数据不应该为nil")
	}
}

// TestHeartbeatStats 测试心跳统计结构
func TestHeartbeatStats(t *testing.T) {
	stats := &HeartbeatStats{
		SentPings:        10,
		ReceivedPongs:    8,
		MissedHeartbeats: 2,
		LastHeartbeat:    time.Now(),
		AvgRTT:           50 * time.Millisecond,
		MaxRTT:           100 * time.Millisecond,
		MinRTT:           10 * time.Millisecond,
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
func TestHeartbeatManager_MultipleStartStop(t *testing.T) {
	config := DefaultHeartbeatConfig()
	conn := &mockConn{}
	manager := NewHeartbeatManager(conn, config)
	
	// 多次启动和停止
	for i := 0; i < 5; i++ {
		manager.Start()
		
		if !manager.isRunning {
			t.Errorf("第%d次启动后应该处于运行状态", i+1)
		}
		
		manager.Stop()
		
		if manager.isRunning {
			t.Errorf("第%d次停止后应该处于停止状态", i+1)
		}
	}
}

// TestHeartbeatManager_ConcurrentAccess 测试并发访问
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
				_ = stats.SentPings
				time.Sleep(1 * time.Millisecond)
			}
		}()
	}
	
	// 等待所有goroutine完成
	for i := 0; i < 10; i++ {
		<-done
	}
}

// mockHeartbeatConn 用于心跳测试的模拟连接
type mockHeartbeatConn struct {
	writeData    []byte
	readData     []byte
	readPos      int
	closed       bool
	autoResponse bool // 是否自动响应Ping
}

func (m *mockHeartbeatConn) Read(b []byte) (n int, err error) {
	if m.closed {
		return 0, net.ErrClosed
	}
	
	if m.readPos >= len(m.readData) {
		// 如果启用自动响应，生成Pong响应
		if m.autoResponse && len(m.writeData) > 0 {
			// 简单模拟：收到Ping后立即回复Pong
			m.readData = []byte("pong")
			m.readPos = 0
		} else {
			// 模拟阻塞读取
			time.Sleep(10 * time.Millisecond)
			return 0, nil
		}
	}
	
	n = copy(b, m.readData[m.readPos:])
	m.readPos += n
	return n, nil
}

func (m *mockHeartbeatConn) Write(b []byte) (n int, err error) {
	if m.closed {
		return 0, net.ErrClosed
	}
	m.writeData = append(m.writeData, b...)
	return len(b), nil
}

func (m *mockHeartbeatConn) Close() error {
	m.closed = true
	return nil
}

func (m *mockHeartbeatConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080}
}

func (m *mockHeartbeatConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8081}
}

func (m *mockHeartbeatConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *mockHeartbeatConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *mockHeartbeatConn) SetWriteDeadline(t time.Time) error {
	return nil
}

// TestHeartbeatConfig_Copy 测试配置复制
func TestHeartbeatConfig_Copy(t *testing.T) {
	config := DefaultHeartbeatConfig()
	config.Interval = 123 * time.Second
	config.EnableReconnect = false
	
	// 验证配置值
	if config.Interval != 123*time.Second {
		t.Errorf("心跳间隔不匹配: 期望=123s, 实际=%v", config.Interval)
	}
	
	if config.EnableReconnect {
		t.Error("重连应该被禁用")
	}
}

// TestHeartbeatManager_StatsInitialization 测试统计信息初始化
func TestHeartbeatManager_StatsInitialization(t *testing.T) {
	config := DefaultHeartbeatConfig()
	conn := &mockConn{}
	manager := NewHeartbeatManager(conn, config)
	
	stats := manager.GetStats()
	
	// 验证初始统计值
	if stats.SentPings != 0 {
		t.Errorf("初始发送心跳数应为0, 但得到%d", stats.SentPings)
	}
	
	if stats.ReceivedPongs != 0 {
		t.Errorf("初始接收心跳响应数应为0, 但得到%d", stats.ReceivedPongs)
	}
	
	if stats.MissedHeartbeats != 0 {
		t.Errorf("初始丢失心跳数应为0, 但得到%d", stats.MissedHeartbeats)
	}
	
	if stats.MinRTT != time.Hour {
		t.Errorf("初始最小RTT应为1小时, 但得到%v", stats.MinRTT)
	}
	
	if stats.LastHeartbeat.IsZero() {
		t.Error("最后心跳时间不应该为零值")
	}
}

// BenchmarkHeartbeatManager_GetStats 性能测试：获取统计信息
func BenchmarkHeartbeatManager_GetStats(b *testing.B) {
	config := DefaultHeartbeatConfig()
	conn := &mockConn{}
	manager := NewHeartbeatManager(conn, config)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stats := manager.GetStats()
		_ = stats.SentPings
	}
}

// BenchmarkHeartbeatManager_StartStop 性能测试：启动停止
func BenchmarkHeartbeatManager_StartStop(b *testing.B) {
	config := DefaultHeartbeatConfig()
	conn := &mockConn{}
	manager := NewHeartbeatManager(conn, config)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		manager.Start()
		manager.Stop()
	}
}