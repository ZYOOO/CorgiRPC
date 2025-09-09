package transport

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// HeartbeatManager 心跳管理器
type HeartbeatManager struct {
	config      *HeartbeatConfig    // 心跳配置
	connections sync.Map            // 管理的连接 map[*Multiplexer]*HeartbeatState
	stopped     int32               // 停止标志（原子操作）
	stopCh      chan struct{}       // 停止信号
}

// HeartbeatConfig 心跳配置
type HeartbeatConfig struct {
	Interval         time.Duration // 心跳发送间隔
	Timeout          time.Duration // 心跳超时时间
	MaxMissedBeats   int          // 最大丢失心跳次数
	EnableClientSide bool         // 是否启用客户端心跳
	EnableServerSide bool         // 是否启用服务端心跳
}

// DefaultHeartbeatConfig 返回默认心跳配置
func DefaultHeartbeatConfig() *HeartbeatConfig {
	return &HeartbeatConfig{
		Interval:         30 * time.Second,
		Timeout:          10 * time.Second,
		MaxMissedBeats:   3,
		EnableClientSide: true,
		EnableServerSide: true,
	}
}

// HeartbeatState 心跳状态
type HeartbeatState struct {
	lastSent     int64           // 最后发送时间（原子操作）
	lastReceived int64           // 最后接收时间（原子操作）
	missedBeats  int32           // 丢失心跳次数（原子操作）
	isHealthy    int32           // 健康状态（原子操作）
	mux          *Multiplexer    // 关联的多路复用器
}

// NewHeartbeatManager 创建心跳管理器
func NewHeartbeatManager(config *HeartbeatConfig) *HeartbeatManager {
	if config == nil {
		config = DefaultHeartbeatConfig()
	}
	
	hm := &HeartbeatManager{
		config: config,
		stopCh: make(chan struct{}),
	}
	
	// 启动心跳检查协程
	go hm.heartbeatLoop()
	
	return hm
}

// RegisterConnection 注册连接进行心跳管理
func (hm *HeartbeatManager) RegisterConnection(mux *Multiplexer) {
	if atomic.LoadInt32(&hm.stopped) != 0 {
		return
	}
	
	now := time.Now().Unix()
	state := &HeartbeatState{
		lastSent:     now,
		lastReceived: now,
		missedBeats:  0,
		isHealthy:    1,
		mux:          mux,
	}
	
	hm.connections.Store(mux, state)
	log.Printf("注册连接进行心跳管理: %s", mux.RemoteAddr())
}

// UnregisterConnection 取消注册连接
func (hm *HeartbeatManager) UnregisterConnection(mux *Multiplexer) {
	hm.connections.Delete(mux)
	log.Printf("取消注册连接心跳管理: %s", mux.RemoteAddr())
}

// UpdateHeartbeat 更新心跳状态（收到心跳时调用）
func (hm *HeartbeatManager) UpdateHeartbeat(mux *Multiplexer) {
	if stateInterface, ok := hm.connections.Load(mux); ok {
		state := stateInterface.(*HeartbeatState)
		now := time.Now().Unix()
		atomic.StoreInt64(&state.lastReceived, now)
		atomic.StoreInt32(&state.missedBeats, 0)
		atomic.StoreInt32(&state.isHealthy, 1)
	}
}

// IsHealthy 检查连接是否健康
func (hm *HeartbeatManager) IsHealthy(mux *Multiplexer) bool {
	if stateInterface, ok := hm.connections.Load(mux); ok {
		state := stateInterface.(*HeartbeatState)
		return atomic.LoadInt32(&state.isHealthy) != 0
	}
	return false
}

// GetStats 获取心跳统计信息
func (hm *HeartbeatManager) GetStats() map[string]HeartbeatStats {
	stats := make(map[string]HeartbeatStats)
	
	hm.connections.Range(func(key, value interface{}) bool {
		mux := key.(*Multiplexer)
		state := value.(*HeartbeatState)
		
		addr := "unknown"
		if mux.RemoteAddr() != nil {
			addr = mux.RemoteAddr().String()
		}
		
		stats[addr] = HeartbeatStats{
			LastSent:     time.Unix(atomic.LoadInt64(&state.lastSent), 0),
			LastReceived: time.Unix(atomic.LoadInt64(&state.lastReceived), 0),
			MissedBeats:  atomic.LoadInt32(&state.missedBeats),
			IsHealthy:    atomic.LoadInt32(&state.isHealthy) != 0,
		}
		
		return true
	})
	
	return stats
}

// HeartbeatStats 心跳统计信息
type HeartbeatStats struct {
	LastSent     time.Time // 最后发送时间
	LastReceived time.Time // 最后接收时间
	MissedBeats  int32     // 丢失心跳次数
	IsHealthy    bool      // 是否健康
}

// heartbeatLoop 心跳循环
func (hm *HeartbeatManager) heartbeatLoop() {
	if hm.config.Interval <= 0 {
		return // 心跳已禁用
	}
	
	ticker := time.NewTicker(hm.config.Interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			hm.sendHeartbeats()
			hm.checkHealth()
			
		case <-hm.stopCh:
			return
		}
	}
}

// sendHeartbeats 发送心跳到所有连接
func (hm *HeartbeatManager) sendHeartbeats() {
	if !hm.config.EnableClientSide {
		return
	}
	
	now := time.Now().Unix()
	
	hm.connections.Range(func(key, value interface{}) bool {
		mux := key.(*Multiplexer)
		state := value.(*HeartbeatState)
		
		// 检查是否需要发送心跳
		lastSent := atomic.LoadInt64(&state.lastSent)
		if time.Unix(now, 0).Sub(time.Unix(lastSent, 0)) >= hm.config.Interval {
			// 发送心跳
			heartbeat := HeartbeatFrame(0) // 心跳使用请求ID 0
			err := mux.sendFrame(heartbeat)
			if err != nil {
				log.Printf("发送心跳失败到 %s: %v", mux.RemoteAddr(), err)
			} else {
				atomic.StoreInt64(&state.lastSent, now)
			}
		}
		
		return true
	})
}

// checkHealth 检查连接健康状态
func (hm *HeartbeatManager) checkHealth() {
	now := time.Now()
	
	hm.connections.Range(func(key, value interface{}) bool {
		mux := key.(*Multiplexer)
		state := value.(*HeartbeatState)
		
		lastReceived := atomic.LoadInt64(&state.lastReceived)
		timeSinceLastHeartbeat := now.Sub(time.Unix(lastReceived, 0))
		
		// 检查是否超时
		if timeSinceLastHeartbeat > hm.config.Interval+hm.config.Timeout {
			// 增加丢失心跳计数
			missedBeats := atomic.AddInt32(&state.missedBeats, 1)
			
			log.Printf("连接 %s 心跳超时，丢失心跳次数: %d", mux.RemoteAddr(), missedBeats)
			
			// 检查是否超过最大丢失次数
			if missedBeats >= int32(hm.config.MaxMissedBeats) {
				// 标记为不健康
				atomic.StoreInt32(&state.isHealthy, 0)
				log.Printf("连接 %s 被标记为不健康，将被关闭", mux.RemoteAddr())
				
				// 关闭连接
				go func(m *Multiplexer) {
					m.Close()
					hm.UnregisterConnection(m)
				}(mux)
			}
		}
		
		return true
	})
}

// Stop 停止心跳管理器
func (hm *HeartbeatManager) Stop() {
	if !atomic.CompareAndSwapInt32(&hm.stopped, 0, 1) {
		return // 已经停止
	}
	
	close(hm.stopCh)
	log.Printf("心跳管理器已停止")
}

// ConnectionHealthChecker 连接健康检查器接口
type ConnectionHealthChecker interface {
	// CheckHealth 检查连接健康状态
	CheckHealth(ctx context.Context) error
	
	// IsHealthy 返回连接是否健康
	IsHealthy() bool
	
	// GetLastCheckTime 获取最后检查时间
	GetLastCheckTime() time.Time
}

// MuxHealthChecker 多路复用器健康检查器
type MuxHealthChecker struct {
	mux           *Multiplexer  // 多路复用器
	lastCheckTime int64         // 最后检查时间（原子操作）
	isHealthy     int32         // 健康状态（原子操作）
	config        *HealthCheckConfig // 配置
}

// HealthCheckConfig 健康检查配置
type HealthCheckConfig struct {
	Timeout         time.Duration // 检查超时时间
	Interval        time.Duration // 检查间隔
	MaxFailures     int          // 最大失败次数
	RecoveryTime    time.Duration // 恢复时间
}

// DefaultHealthCheckConfig 返回默认健康检查配置
func DefaultHealthCheckConfig() *HealthCheckConfig {
	return &HealthCheckConfig{
		Timeout:      5 * time.Second,
		Interval:     10 * time.Second,
		MaxFailures:  3,
		RecoveryTime: 30 * time.Second,
	}
}

// NewMuxHealthChecker 创建多路复用器健康检查器
func NewMuxHealthChecker(mux *Multiplexer, config *HealthCheckConfig) *MuxHealthChecker {
	if config == nil {
		config = DefaultHealthCheckConfig()
	}
	
	return &MuxHealthChecker{
		mux:           mux,
		lastCheckTime: time.Now().Unix(),
		isHealthy:     1,
		config:        config,
	}
}

// CheckHealth 实现ConnectionHealthChecker接口
func (c *MuxHealthChecker) CheckHealth(ctx context.Context) error {
	if c.mux.isClosed() {
		atomic.StoreInt32(&c.isHealthy, 0)
		return ErrConnectionClosed
	}
	
	// 使用超时上下文
	checkCtx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()
	
	// 发送心跳进行健康检查
	heartbeat := HeartbeatFrame(0)
	
	// 创建临时响应通道
	respCh := make(chan error, 1)
	
	go func() {
		err := c.mux.sendFrame(heartbeat)
		respCh <- err
	}()
	
	select {
	case err := <-respCh:
		atomic.StoreInt64(&c.lastCheckTime, time.Now().Unix())
		if err == nil {
			atomic.StoreInt32(&c.isHealthy, 1)
		} else {
			atomic.StoreInt32(&c.isHealthy, 0)
		}
		return err
		
	case <-checkCtx.Done():
		atomic.StoreInt32(&c.isHealthy, 0)
		return checkCtx.Err()
	}
}

// IsHealthy 实现ConnectionHealthChecker接口
func (c *MuxHealthChecker) IsHealthy() bool {
	return atomic.LoadInt32(&c.isHealthy) != 0
}

// GetLastCheckTime 实现ConnectionHealthChecker接口
func (c *MuxHealthChecker) GetLastCheckTime() time.Time {
	return time.Unix(atomic.LoadInt64(&c.lastCheckTime), 0)
}

// PingRequest 发送ping请求进行连接测试
func (mux *Multiplexer) PingRequest(ctx context.Context) error {
	if mux.isClosed() {
		return ErrConnectionClosed
	}
	
	// 创建ping帧（使用特殊的请求ID）
	pingFrame := HeartbeatFrame(0xFFFFFFFF) // 使用最大值作为ping请求ID
	
	// 发送ping
	err := mux.sendFrame(pingFrame)
	if err != nil {
		return err
	}
	
	// 等待响应或超时
	timeout := 5 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}
	
	select {
	case <-time.After(timeout):
		return ErrRequestTimeout
	case <-ctx.Done():
		return ctx.Err()
	case <-mux.heartbeatCh:
		// 收到心跳响应
		return nil
	}
}