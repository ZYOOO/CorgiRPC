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
	"github.com/ZYOOO/CorgiRPC/internal/transport"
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
	MaxConnsPerHost     int           // 每个主机最大连接数
	MaxIdleConns        int           // 最大空闲连接数
	IdleTTL             time.Duration // 空闲连接生存时间
	HealthCheckInterval time.Duration // 健康检查间隔
	ConnectTimeout      time.Duration // 连接超时
	KeepAlive           time.Duration // 保活时间
	MuxConfig           *transport.MuxConfig // 多路复用器配置
}

// DefaultPoolConfig 返回默认连接池配置
func DefaultPoolConfig() *PoolConfig {
	return &PoolConfig{
		MaxConnsPerHost:     10,
		MaxIdleConns:        5,
		IdleTTL:             5 * time.Minute,
		HealthCheckInterval: 30 * time.Second,
		ConnectTimeout:      10 * time.Second,
		KeepAlive:           30 * time.Second,
		MuxConfig:           transport.DefaultMuxConfig(),
	}
}

// PooledConnection 池化连接
type PooledConnection struct {
	mux       *transport.Multiplexer // 多路复用器
	address   string                 // 连接地址
	createdAt time.Time             // 创建时间
	lastUsed  int64                 // 最后使用时间（原子操作）
	useCount  int64                 // 使用次数（原子操作）
	closed    int32                 // 关闭标志（原子操作）
	pool      *ConnectionPool       // 所属连接池
}

// NewPooledConnection 创建池化连接
func NewPooledConnection(conn net.Conn, address string, config *transport.MuxConfig, pool *ConnectionPool) *PooledConnection {
	pc := &PooledConnection{
		mux:       transport.NewMultiplexer(conn, config),
		address:   address,
		createdAt: time.Now(),
		lastUsed:  time.Now().Unix(),
		useCount:  0,
		closed:    0,
		pool:      pool,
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
func (pc *PooledConnection) IsHealthy() bool {
	if atomic.LoadInt32(&pc.closed) != 0 {
		return false
	}
	
	return pc.mux.IsHealthy()
}

// IsIdle 检查连接是否空闲
func (pc *PooledConnection) IsIdle(maxIdleTime time.Duration) bool {
	lastUsed := atomic.LoadInt64(&pc.lastUsed)
	return time.Since(time.Unix(lastUsed, 0)) > maxIdleTime
}

// GetStats 获取连接统计信息
func (pc *PooledConnection) GetStats() transport.MuxStats {
	return pc.mux.GetStats()
}

// GetAddress 获取连接地址
func (pc *PooledConnection) GetAddress() string {
	return pc.address
}

// GetUseCount 获取使用次数
func (pc *PooledConnection) GetUseCount() int64 {
	return atomic.LoadInt64(&pc.useCount)
}

// Close 关闭连接
func (pc *PooledConnection) Close() error {
	if !atomic.CompareAndSwapInt32(&pc.closed, 0, 1) {
		return nil // 已经关闭
	}
	
	return pc.mux.Close()
}

// String 返回连接的字符串表示
func (pc *PooledConnection) String() string {
	stats := pc.GetStats()
	return fmt.Sprintf("PooledConnection{Addr:%s, UseCount:%d, InFlight:%d, Healthy:%t}",
		pc.address, pc.GetUseCount(), stats.InFlightRequests, pc.IsHealthy())
}

// ConnectionPool 连接池
type ConnectionPool struct {
	config   *PoolConfig                     // 配置
	pools    sync.Map                        // 按地址分组的连接池 map[string]*HostPool
	factory  func(address string) (net.Conn, error) // 连接工厂
	closed   int32                          // 关闭标志（原子操作）
	closeCh  chan struct{}                  // 关闭信号
}

// HostPool 单个主机的连接池
type HostPool struct {
	address     string                      // 主机地址
	conns       []*PooledConnection        // 连接列表
	mu          sync.RWMutex               // 读写锁
	stats       HostPoolStats              // 统计信息
}

// HostPoolStats 主机连接池统计信息
type HostPoolStats struct {
	TotalConns   int64 // 总连接数
	ActiveConns  int64 // 活跃连接数
	IdleConns    int64 // 空闲连接数
	RequestsSent int64 // 发送请求数
	Errors       int64 // 错误数
}

// NewConnectionPool 创建新的连接池
func NewConnectionPool(config *PoolConfig, factory func(address string) (net.Conn, error)) *ConnectionPool {
	if config == nil {
		config = DefaultPoolConfig()
	}
	
	pool := &ConnectionPool{
		config:  config,
		factory: factory,
		closed:  0,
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
	hostPoolInterface, _ := p.pools.LoadOrStore(address, &HostPool{
		address: address,
		conns:   make([]*PooledConnection, 0),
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
func (p *ConnectionPool) getHealthyConnection(hostPool *HostPool) *PooledConnection {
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
	hostPool := hostPoolInterface.(*HostPool)
	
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
func (p *ConnectionPool) healthCheckLoop() {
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
	
	var healthyConns []*PooledConnection
	
	for _, conn := range hostPool.conns {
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
func (p *ConnectionPool) cleanupLoop() {
	if p.config.IdleTTL <= 0 {
		return // 空闲清理已禁用
	}
	
	ticker := time.NewTicker(p.config.IdleTTL / 2) // 每隔一半TTL时间检查一次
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
	
	var activeConns []*PooledConnection
	
	for _, conn := range hostPool.conns {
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
			TotalConns:   atomic.LoadInt64(&hostPool.stats.TotalConns),
			ActiveConns:  atomic.LoadInt64(&hostPool.stats.ActiveConns),
			IdleConns:    atomic.LoadInt64(&hostPool.stats.IdleConns),
			RequestsSent: atomic.LoadInt64(&hostPool.stats.RequestsSent),
			Errors:       atomic.LoadInt64(&hostPool.stats.Errors),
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
	for _, conn := range hostPool.conns {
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
	
	for _, conn := range hostPool.conns {
		conn.Close()
	}
	
	hostPool.conns = nil
}

// String 返回连接池的字符串表示
func (p *ConnectionPool) String() string {
	stats := p.GetStats()
	totalConns := 0
	totalActive := int64(0)
	totalIdle := int64(0)
	
	for _, stat := range stats {
		totalConns++
		totalActive += stat.ActiveConns
		totalIdle += stat.IdleConns
	}
	
	return fmt.Sprintf("ConnectionPool{Hosts:%d, Active:%d, Idle:%d}",
		totalConns, totalActive, totalIdle)
}

// 保持向后兼容的旧Pool实现
type Pool struct {
	mu       sync.Mutex
	conns    []net.Conn
	factory  func() (net.Conn, error)
	maxConns int
	timeout  time.Duration
}

// NewPool creates a new connection pool
func NewPool(maxConns int, timeout time.Duration, factory func() (net.Conn, error)) *Pool {
	return &Pool{
		conns:    make([]net.Conn, 0, maxConns),
		factory:  factory,
		maxConns: maxConns,
		timeout:  timeout,
	}
}

// Get retrieves a connection from the pool
func (p *Pool) Get() (net.Conn, error) {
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
func (p *Pool) Put(conn net.Conn) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if len(p.conns) >= p.maxConns {
		return conn.Close()
	}
	
	p.conns = append(p.conns, conn)
	return nil
}

// Close closes all connections in the pool
func (p *Pool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	for _, conn := range p.conns {
		conn.Close()
	}
	p.conns = p.conns[:0]
	
	return nil
}