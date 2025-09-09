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
	MaxInFlightPerConn int           // 单连接最大并发请求数
	RequestTimeout     time.Duration // 请求超时时间
	HeartbeatInterval  time.Duration // 心跳间隔
	ReadTimeout        time.Duration // 读超时
	WriteTimeout       time.Duration // 写超时
}

// DefaultMuxConfig 返回默认多路复用器配置
func DefaultMuxConfig() *MuxConfig {
	return &MuxConfig{
		MaxInFlightPerConn: 1000,
		RequestTimeout:     30 * time.Second,
		HeartbeatInterval:  30 * time.Second,
		ReadTimeout:        60 * time.Second,
		WriteTimeout:       10 * time.Second,
	}
}

// PendingRequest 待处理请求
type PendingRequest struct {
	RequestID uint32              // 请求ID
	Response  chan *Frame         // 响应通道
	Timeout   time.Time           // 超时时间
	Cancel    context.CancelFunc  // 取消函数
}

// Multiplexer 多路复用器
type Multiplexer struct {
	conn        net.Conn                    // 底层网络连接
	codec       FrameCodec                  // 帧编解码器
	config      *MuxConfig                  // 配置
	
	// 状态管理
	closed      int32                       // 关闭标志（原子操作）
	nextReqID   uint32                      // 下一个请求ID（原子操作）
	
	// 请求管理
	pendingMux  sync.RWMutex               // 待处理请求锁
	pending     map[uint32]*PendingRequest // 待处理请求映射
	
	// 读写锁
	writeMux    sync.Mutex                 // 写锁
	
	// 控制通道
	closeCh     chan struct{}              // 关闭信号
	heartbeatCh chan struct{}              // 心跳信号
	
	// 统计信息
	stats       MuxStats                   // 统计信息
}

// MuxStats 多路复用器统计信息
type MuxStats struct {
	RequestsSent     int64 // 发送请求数
	ResponsesRecv    int64 // 接收响应数
	TimeoutRequests  int64 // 超时请求数
	ErrorRequests    int64 // 错误请求数
	InFlightRequests int64 // 当前并发请求数
}

// NewMultiplexer 创建新的多路复用器
func NewMultiplexer(conn net.Conn, config *MuxConfig) *Multiplexer {
	if config == nil {
		config = DefaultMuxConfig()
	}
	
	mux := &Multiplexer{
		conn:        conn,
		codec:       NewStreamFrameCodec(conn),
		config:      config,
		closed:      0,
		nextReqID:   1,
		pending:     make(map[uint32]*PendingRequest),
		closeCh:     make(chan struct{}),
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

// generateRequestID 生成新的请求ID
func (m *Multiplexer) generateRequestID() uint32 {
	return atomic.AddUint32(&m.nextReqID, 1)
}

// isClosed 检查是否已关闭
func (m *Multiplexer) isClosed() bool {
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
	
	// 生成请求ID
	reqID := m.generateRequestID()
	
	// 创建响应通道
	respCh := make(chan *Frame, 1)
	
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
		Response:  respCh,
		Timeout:   timeout,
		Cancel:    cancel,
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
func (m *Multiplexer) removePendingRequest(reqID uint32) {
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
func (m *Multiplexer) readLoop() {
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
		log.Printf("收到未知请求ID的响应: %d", reqID)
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
func (m *Multiplexer) heartbeatLoop() {
	if m.config.HeartbeatInterval <= 0 {
		return // 心跳已禁用
	}
	
	ticker := time.NewTicker(m.config.HeartbeatInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// 发送心跳
			heartbeat := HeartbeatFrame(0) // 心跳使用请求ID 0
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
func (m *Multiplexer) timeoutLoop() {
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
func (m *Multiplexer) cleanupTimeoutRequests() {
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
	for _, reqID := range timeoutReqs {
		m.removePendingRequest(reqID)
		atomic.AddInt64(&m.stats.TimeoutRequests, 1)
	}
}

// GetStats 获取统计信息
func (m *Multiplexer) GetStats() MuxStats {
	return MuxStats{
		RequestsSent:     atomic.LoadInt64(&m.stats.RequestsSent),
		ResponsesRecv:    atomic.LoadInt64(&m.stats.ResponsesRecv),
		TimeoutRequests:  atomic.LoadInt64(&m.stats.TimeoutRequests),
		ErrorRequests:    atomic.LoadInt64(&m.stats.ErrorRequests),
		InFlightRequests: atomic.LoadInt64(&m.stats.InFlightRequests),
	}
}

// IsHealthy 检查连接是否健康
func (m *Multiplexer) IsHealthy() bool {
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
func (m *Multiplexer) LocalAddr() net.Addr {
	if m.conn != nil {
		return m.conn.LocalAddr()
	}
	return nil
}

// RemoteAddr 返回远程地址
func (m *Multiplexer) RemoteAddr() net.Addr {
	if m.conn != nil {
		return m.conn.RemoteAddr()
	}
	return nil
}

// Close 关闭多路复用器
func (m *Multiplexer) Close() error {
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
func (m *Multiplexer) removePendingRequestUnsafe(reqID uint32) {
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
func (m *Multiplexer) String() string {
	stats := m.GetStats()
	return fmt.Sprintf("Multiplexer{RemoteAddr:%v, InFlight:%d, Sent:%d, Recv:%d, Timeout:%d, Error:%d}",
		m.RemoteAddr(), stats.InFlightRequests, stats.RequestsSent, 
		stats.ResponsesRecv, stats.TimeoutRequests, stats.ErrorRequests)
}

// 保持向后兼容的旧Mux实现
type Mux struct {
	mu    sync.RWMutex
	conns map[string]interface{}
}

// NewMux creates a new multiplexer
func NewMux() *Mux {
	return &Mux{
		conns: make(map[string]interface{}),
	}
}

// AddConn adds a connection to the multiplexer
func (m *Mux) AddConn(id string, conn interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.conns[id] = conn
}

// GetConn retrieves a connection from the multiplexer
func (m *Mux) GetConn(id string) (interface{}, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	conn, ok := m.conns[id]
	return conn, ok
}

// RemoveConn removes a connection from the multiplexer
func (m *Mux) RemoveConn(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.conns, id)
}