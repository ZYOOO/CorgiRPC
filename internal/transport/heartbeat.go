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
	
	// PingType Ping消息类型
	PingType = "ping"
	
	// PongType Pong消息类型
	PongType = "pong"
	
	// DefaultHeartbeatTimeout 默认心跳超时时间
	DefaultHeartbeatTimeout = 10 * time.Second
	
	// DefaultMaxMissedHeartbeats 默认最大心跳丢失次数
	DefaultMaxMissedHeartbeats = 3
	
	// DefaultReconnectDelay 默认重连延迟
	DefaultReconnectDelay = 5 * time.Second
)

// HeartbeatMessage 心跳消息
type HeartbeatMessage struct {
	Type      string `json:"type"`      // 消息类型: ping/pong
	Timestamp int64  `json:"timestamp"` // 时间戳
	ID        string `json:"id"`        // 心跳ID
	Data      string `json:"data,omitempty"` // 附加数据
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
func DefaultHeartbeatConfig() *HeartbeatConfig {
	return &HeartbeatConfig{
		Interval:            DefaultHeartbeatInterval,
		Timeout:             DefaultHeartbeatTimeout,
		MaxMissedHeartbeats: DefaultMaxMissedHeartbeats,
		ReconnectDelay:      DefaultReconnectDelay,
		EnableReconnect:     true,
		EnableStats:         true,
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
	Type      HeartbeatEventType `json:"type"`
	Timestamp time.Time         `json:"timestamp"`
	Error     error             `json:"error,omitempty"`
	Data      interface{}       `json:"data,omitempty"`
}

// HeartbeatEventHandler 心跳事件处理器
type HeartbeatEventHandler func(*HeartbeatEvent)

// HeartbeatManager 心跳管理器
type HeartbeatManager struct {
	// 配置
	config *HeartbeatConfig
	
	// 连接
	conn net.Conn
	
	// 心跳统计
	stats *HeartbeatStats
	
	// 状态管理
	mu         sync.RWMutex
	isRunning  bool
	lastPingID string
	lastPingTime time.Time
	missedHeartbeats int
	
	// 生命周期管理
	ctx    context.Context
	cancel context.CancelFunc
	
	// 事件处理
	eventHandler HeartbeatEventHandler
	
	// 重连回调
	reconnectFunc func() (net.Conn, error)
	
	// 日志
	logger *log.Logger
}

// NewHeartbeatManager 创建心跳管理器
func NewHeartbeatManager(conn net.Conn, config *HeartbeatConfig) *HeartbeatManager {
	if config == nil {
		config = DefaultHeartbeatConfig()
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	return &HeartbeatManager{
		config: config,
		conn:   conn,
		stats: &HeartbeatStats{
			LastHeartbeat: time.Now(),
			MinRTT:        time.Hour, // 初始化为很大的值
		},
		ctx:    ctx,
		cancel: cancel,
		logger: log.New(log.Writer(), "[Heartbeat] ", log.LstdFlags),
	}
}

// SetEventHandler 设置事件处理器
func (hm *HeartbeatManager) SetEventHandler(handler HeartbeatEventHandler) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.eventHandler = handler
}

// SetReconnectFunc 设置重连函数
func (hm *HeartbeatManager) SetReconnectFunc(reconnectFunc func() (net.Conn, error)) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.reconnectFunc = reconnectFunc
}

// Start 启动心跳
func (hm *HeartbeatManager) Start() {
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
		Type:      HeartbeatEventConnected,
		Timestamp: time.Now(),
	})
}

// Stop 停止心跳
func (hm *HeartbeatManager) Stop() {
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
	statsCopy := *hm.stats
	return &statsCopy
}

// IsHealthy 检查连接是否健康
func (hm *HeartbeatManager) IsHealthy() bool {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	
	return hm.isRunning && hm.missedHeartbeats < hm.config.MaxMissedHeartbeats
}

// heartbeatSender 心跳发送协程
func (hm *HeartbeatManager) heartbeatSender() {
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
func (hm *HeartbeatManager) heartbeatReceiver() {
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

// sendPing 发送Ping消息
func (hm *HeartbeatManager) sendPing() {
	hm.mu.Lock()
	
	pingID := fmt.Sprintf("ping_%d", time.Now().UnixNano())
	pingTime := time.Now()
	
	ping := &HeartbeatMessage{
		Type:      PingType,
		Timestamp: pingTime.Unix(),
		ID:        pingID,
	}
	
	hm.lastPingID = pingID
	hm.lastPingTime = pingTime
	hm.mu.Unlock()
	
	// 发送Ping消息
	if err := hm.sendHeartbeatMessage(ping); err != nil {
		hm.logger.Printf("发送Ping消息失败: %v", err)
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

// receivePong 接收Pong消息
func (hm *HeartbeatManager) receivePong() error {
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
		// 收到Ping，回复Pong
		hm.handlePingReceived(&pong)
	}
	
	return nil
}

// handlePongReceived 处理收到的Pong消息
func (hm *HeartbeatManager) handlePongReceived(pong *HeartbeatMessage) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	
	// 验证Pong ID
	if pong.ID != hm.lastPingID {
		hm.logger.Printf("收到无效的Pong消息: 期望ID=%s, 收到ID=%s", hm.lastPingID, pong.ID)
		return
	}
	
	// 计算往返时间
	rtt := time.Since(hm.lastPingTime)
	
	// 更新统计信息
	hm.stats.ReceivedPongs++
	hm.stats.LastHeartbeat = time.Now()
	hm.missedHeartbeats = 0 // 重置丢失计数
	
	// 更新RTT统计
	if hm.config.EnableStats {
		hm.updateRTTStats(rtt)
	}
	
	hm.logger.Printf("收到Pong响应，RTT: %v", rtt)
}

// handlePingReceived 处理收到的Ping消息
func (hm *HeartbeatManager) handlePingReceived(ping *HeartbeatMessage) {
	// 回复Pong消息
	pong := &HeartbeatMessage{
		Type:      PongType,
		Timestamp: time.Now().Unix(),
		ID:        ping.ID,
	}
	
	if err := hm.sendHeartbeatMessage(pong); err != nil {
		hm.logger.Printf("发送Pong响应失败: %v", err)
	} else {
		hm.logger.Printf("发送Pong响应: ID=%s", ping.ID)
	}
}

// checkPingTimeout 检查Ping超时
func (hm *HeartbeatManager) checkPingTimeout(pingID string, pingTime time.Time) {
	// 等待超时时间
	time.Sleep(hm.config.Timeout)
	
	hm.mu.Lock()
	defer hm.mu.Unlock()
	
	// 检查是否仍是最新的Ping
	if hm.lastPingID != pingID {
		return // 已经收到新的Pong或发送了新的Ping
	}
	
	// 检查是否超时
	if time.Since(pingTime) >= hm.config.Timeout {
		hm.missedHeartbeats++
		hm.stats.MissedHeartbeats++
		
		hm.logger.Printf("心跳超时: ID=%s, 已丢失=%d/%d", 
			pingID, hm.missedHeartbeats, hm.config.MaxMissedHeartbeats)
		
		// 发送超时事件
		hm.sendEvent(&HeartbeatEvent{
			Type:      HeartbeatEventTimeout,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{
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
func (hm *HeartbeatManager) handleConnectionLost() {
	hm.logger.Println("检测到连接丢失")
	
	// 发送断开连接事件
	hm.sendEvent(&HeartbeatEvent{
		Type:      HeartbeatEventDisconnected,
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
func (hm *HeartbeatManager) attemptReconnect() {
	hm.logger.Println("开始尝试重连")
	
	// 发送重连中事件
	hm.sendEvent(&HeartbeatEvent{
		Type:      HeartbeatEventReconnecting,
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
			Type:      HeartbeatEventReconnected,
			Timestamp: time.Now(),
		})
		
		// 重新启动心跳接收协程
		go hm.heartbeatReceiver()
		
		break
	}
}

// handleSendError 处理发送错误
func (hm *HeartbeatManager) handleSendError(err error) {
	hm.logger.Printf("心跳发送错误: %v", err)
	
	hm.sendEvent(&HeartbeatEvent{
		Type:      HeartbeatEventError,
		Timestamp: time.Now(),
		Error:     err,
	})
}

// handleReceiveError 处理接收错误
func (hm *HeartbeatManager) handleReceiveError(err error) {
	hm.logger.Printf("心跳接收错误: %v", err)
	
	hm.sendEvent(&HeartbeatEvent{
		Type:      HeartbeatEventError,
		Timestamp: time.Now(),
		Error:     err,
	})
}

// updateRTTStats 更新RTT统计
func (hm *HeartbeatManager) updateRTTStats(rtt time.Duration) {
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