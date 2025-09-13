package observability

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/log"
	"github.com/ZYOOO/CorgiRPC/internal/metrics"
)

// Config 可观测性总配置
type Config struct {
	Metrics  *metrics.MetricsConfig `json:"metrics"`
	SlowLog  *log.SlowLogConfig     `json:"slow_log"`
	Pprof    *PprofConfig           `json:"pprof"`
	Enabled  bool                   `json:"enabled"`
}

// DefaultConfig 默认可观测性配置
func DefaultConfig() *Config {
	return &Config{
		Metrics: metrics.DefaultMetricsConfig(),
		SlowLog: log.DefaultSlowLogConfig(),
		Pprof:   DefaultPprofConfig(),
		Enabled: true,
	}
}

// Manager 可观测性管理器
type Manager struct {
	config    *Config
	metrics   *metrics.Metrics
	slowLog   *log.SlowLogger
	pprof     *PprofServer
	started   bool
	mutex     sync.RWMutex
}

// NewManager 创建可观测性管理器
func NewManager(config *Config) (*Manager, error) {
	if config == nil {
		config = DefaultConfig()
	}
	
	var (
		metricsInstance *metrics.Metrics
		slowLogInstance *log.SlowLogger
		pprofInstance   *PprofServer
		err             error
	)
	
	// 初始化Metrics
	if config.Enabled && config.Metrics.Enabled {
		metricsInstance = metrics.NewMetrics(config.Metrics)
	}
	
	// 初始化SlowLog
	if config.Enabled && config.SlowLog.Enabled {
		slowLogInstance, err = log.NewSlowLogger(config.SlowLog)
		if err != nil {
			return nil, fmt.Errorf("初始化慢日志失败: %w", err)
		}
	}
	
	// 初始化pprof
	if config.Enabled && config.Pprof.Enabled {
		pprofInstance = NewPprofServerWithConfig(config.Pprof)
	}
	
	return &Manager{
		config:  config,
		metrics: metricsInstance,
		slowLog: slowLogInstance,
		pprof:   pprofInstance,
		started: false,
	}, nil
}

// Start 启动可观测性服务
func (m *Manager) Start() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	if m.started {
		return nil
	}
	
	if !m.config.Enabled {
		return nil
	}
	
	// 启动Metrics服务器
	if m.metrics != nil {
		if err := m.metrics.Start(); err != nil {
			return fmt.Errorf("启动Metrics服务失败: %w", err)
		}
	}
	
	// pprof服务器异步启动
	if m.pprof != nil {
		m.pprof.StartAsync()
	}
	
	m.started = true
	return nil
}

// Stop 停止可观测性服务
func (m *Manager) Stop() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	if !m.started {
		return nil
	}
	
	var errs []error
	
	// 停止Metrics服务器
	if m.metrics != nil {
		if err := m.metrics.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("停止Metrics服务失败: %w", err))
		}
	}
	
	// 停止SlowLog
	if m.slowLog != nil {
		if err := m.slowLog.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("停止SlowLog服务失败: %w", err))
		}
	}
	
	// 停止pprof服务器
	if m.pprof != nil {
		if err := m.pprof.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("停止pprof服务失败: %w", err))
		}
	}
	
	m.started = false
	
	if len(errs) > 0 {
		return fmt.Errorf("停止可观测性服务时发生错误: %v", errs)
	}
	
	return nil
}

// RecordRPCCall 记录RPC调用（集成所有可观测性功能）
func (m *Manager) RecordRPCCall(ctx context.Context, method, peer string, duration time.Duration, err error, retries int) {
	if !m.config.Enabled {
		return
	}
	
	// 记录Metrics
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
func (m *Manager) RecordInflightRequest(method, peer string, inc bool) {
	if m.metrics != nil {
		if inc {
			m.metrics.IncInflightRequests(method, peer)
		} else {
			m.metrics.DecInflightRequests(method, peer)
		}
	}
}

// RecordConnectionPool 记录连接池状态
func (m *Manager) RecordConnectionPool(address string, active, idle int) {
	if m.metrics != nil {
		m.metrics.SetConnectionPoolActive(address, active)
		m.metrics.SetConnectionPoolIdle(address, idle)
	}
}

// RecordHeartbeat 记录心跳
func (m *Manager) RecordHeartbeat(peer string, sent bool) {
	if m.metrics != nil {
		if sent {
			m.metrics.RecordHeartbeatSent(peer)
		} else {
			m.metrics.RecordHeartbeatReceived(peer)
		}
	}
}

// RecordBreakerState 记录熔断器状态
func (m *Manager) RecordBreakerState(service, peer string, state int) {
	if m.metrics != nil {
		m.metrics.SetBreakerState(service, peer, state)
	}
}

// RecordLBPick 记录负载均衡选择
func (m *Manager) RecordLBPick(strategy, peer string) {
	if m.metrics != nil {
		m.metrics.RecordLBPick(strategy, peer)
	}
}

// GetMetrics 获取Metrics实例
func (m *Manager) GetMetrics() *metrics.Metrics {
	return m.metrics
}

// GetSlowLog 获取SlowLog实例
func (m *Manager) GetSlowLog() *log.SlowLogger {
	return m.slowLog
}

// GetPprof 获取pprof实例
func (m *Manager) GetPprof() *PprofServer {
	return m.pprof
}

// GetStats 获取可观测性统计信息
func (m *Manager) GetStats() ObservabilityStats {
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
	Enabled       bool                   `json:"enabled"`
	Started       bool                   `json:"started"`
	MetricsEnabled bool                  `json:"metrics_enabled"`
	MetricsPort   int                    `json:"metrics_port"`
	SlowLogEnabled bool                  `json:"slow_log_enabled"`
	SlowLogStats  *log.SlowLogStats      `json:"slow_log_stats,omitempty"`
	PprofEnabled  bool                   `json:"pprof_enabled"`
	PprofStats    *PprofStats            `json:"pprof_stats,omitempty"`
}

// Middleware 可观测性中间件
type Middleware struct {
	manager *Manager
}

// NewMiddleware 创建可观测性中间件
func NewMiddleware(manager *Manager) *Middleware {
	return &Middleware{
		manager: manager,
	}
}

// WrapRPCCall 包装RPC调用，自动记录可观测性数据
func (m *Middleware) WrapRPCCall(ctx context.Context, method, peer string, call func() error) error {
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
	
	// 记录RPC调用数据
	m.manager.RecordRPCCall(ctx, method, peer, duration, err, retries)
	
	return err
}

// 全局可观测性管理器
var (
	defaultManager *Manager
	managerOnce    sync.Once
	managerErr     error
)

// GetDefaultManager 获取默认可观测性管理器
func GetDefaultManager() *Manager {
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

// RecordRPC 记录RPC调用（便捷函数）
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
func NewDefaultMiddleware() *Middleware {
	return NewMiddleware(GetDefaultManager())
}