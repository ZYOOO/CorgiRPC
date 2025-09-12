package metrics

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsConfig Prometheus指标配置
type MetricsConfig struct {
	Enabled   bool   `json:"enabled"`   // 是否启用指标
	Endpoint  string `json:"endpoint"`  // 指标暴露端点，默认/metrics
	Port      int    `json:"port"`      // 指标服务端口，默认9090
	Namespace string `json:"namespace"` // 指标命名空间，默认corgirpc
}

// DefaultMetricsConfig 默认指标配置
func DefaultMetricsConfig() *MetricsConfig {
	return &MetricsConfig{
		Enabled:   true,
		Endpoint:  "/metrics",
		Port:      9090,
		Namespace: "corgirpc",
	}
}

// Metrics Prometheus指标管理器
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
	connPoolIdle   *prometheus.GaugeVec
	
	// 心跳指标
	heartbeatSent     *prometheus.CounterVec
	heartbeatReceived *prometheus.CounterVec
	
	registry *prometheus.Registry
	server   *http.Server
	mutex    sync.RWMutex
}

// NewMetrics 创建指标管理器
func NewMetrics(config *MetricsConfig) *Metrics {
	if config == nil {
		config = DefaultMetricsConfig()
	}
	
	registry := prometheus.NewRegistry()
	
	m := &Metrics{
		config:   config,
		registry: registry,
	}
	
	m.initMetrics()
	m.registerMetrics()
	
	return m
}

// initMetrics 初始化所有指标
func (m *Metrics) initMetrics() {
	namespace := m.config.Namespace
	
	// RPC请求总数
	m.requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "rpc_requests_total",
			Help:      "Total number of RPC requests",
		},
		[]string{"method", "code", "peer"},
	)
	
	// RPC请求延迟分布
	m.requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "rpc_latency_seconds",
			Help:      "RPC request latency distribution",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0, 2.5, 5.0, 10.0},
		},
		[]string{"method", "peer"},
	)
	
	// 进行中的RPC请求数
	m.inflightRequests = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "rpc_inflight",
			Help:      "Number of inflight RPC requests",
		},
		[]string{"method", "peer"},
	)
	
	// 重试总数
	m.retriesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "rpc_retries_total",
			Help:      "Total number of RPC retries",
		},
		[]string{"method", "peer", "reason"},
	)
	
	// 熔断器状态 (0=关闭, 1=半开, 2=开启)
	m.breakerState = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "breaker_state",
			Help:      "Circuit breaker state (0=closed, 1=half-open, 2=open)",
		},
		[]string{"service", "peer"},
	)
	
	// 负载均衡选择计数
	m.lbPickCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "lb_pick_count",
			Help:      "Load balancer pick count by strategy and peer",
		},
		[]string{"strategy", "peer"},
	)
	
	// 连接池活跃连接数
	m.connPoolActive = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "connection_pool_active",
			Help:      "Number of active connections in the pool",
		},
		[]string{"address"},
	)
	
	// 连接池空闲连接数
	m.connPoolIdle = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "connection_pool_idle",
			Help:      "Number of idle connections in the pool",
		},
		[]string{"address"},
	)
	
	// 心跳发送计数
	m.heartbeatSent = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "heartbeat_sent_total",
			Help:      "Total number of heartbeats sent",
		},
		[]string{"peer"},
	)
	
	// 心跳接收计数
	m.heartbeatReceived = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "heartbeat_received_total",
			Help:      "Total number of heartbeats received",
		},
		[]string{"peer"},
	)
}

// registerMetrics 注册所有指标到registry
func (m *Metrics) registerMetrics() {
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
	
	// 注册Go运行时指标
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
		Addr:         ":" + strconv.Itoa(m.config.Port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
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
func (m *Metrics) Stop() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	if m.server == nil {
		return nil
	}
	
	err := m.server.Close()
	m.server = nil
	return err
}

// RPC指标记录方法

// RecordRPCRequest 记录RPC请求
func (m *Metrics) RecordRPCRequest(method, code, peer string) {
	if !m.config.Enabled {
		return
	}
	m.requestsTotal.WithLabelValues(method, code, peer).Inc()
}

// RecordRPCDuration 记录RPC延迟
func (m *Metrics) RecordRPCDuration(method, peer string, duration time.Duration) {
	if !m.config.Enabled {
		return
	}
	m.requestDuration.WithLabelValues(method, peer).Observe(duration.Seconds())
}

// IncInflightRequests 增加进行中请求数
func (m *Metrics) IncInflightRequests(method, peer string) {
	if !m.config.Enabled {
		return
	}
	m.inflightRequests.WithLabelValues(method, peer).Inc()
}

// DecInflightRequests 减少进行中请求数
func (m *Metrics) DecInflightRequests(method, peer string) {
	if !m.config.Enabled {
		return
	}
	m.inflightRequests.WithLabelValues(method, peer).Dec()
}

// RecordRetry 记录重试
func (m *Metrics) RecordRetry(method, peer, reason string) {
	if !m.config.Enabled {
		return
	}
	m.retriesTotal.WithLabelValues(method, peer, reason).Inc()
}

// SetBreakerState 设置熔断器状态
func (m *Metrics) SetBreakerState(service, peer string, state int) {
	if !m.config.Enabled {
		return
	}
	m.breakerState.WithLabelValues(service, peer).Set(float64(state))
}

// RecordLBPick 记录负载均衡选择
func (m *Metrics) RecordLBPick(strategy, peer string) {
	if !m.config.Enabled {
		return
	}
	m.lbPickCount.WithLabelValues(strategy, peer).Inc()
}

// 连接池指标记录方法

// SetConnectionPoolActive 设置活跃连接数
func (m *Metrics) SetConnectionPoolActive(address string, count int) {
	if !m.config.Enabled {
		return
	}
	m.connPoolActive.WithLabelValues(address).Set(float64(count))
}

// SetConnectionPoolIdle 设置空闲连接数
func (m *Metrics) SetConnectionPoolIdle(address string, count int) {
	if !m.config.Enabled {
		return
	}
	m.connPoolIdle.WithLabelValues(address).Set(float64(count))
}

// 心跳指标记录方法

// RecordHeartbeatSent 记录心跳发送
func (m *Metrics) RecordHeartbeatSent(peer string) {
	if !m.config.Enabled {
		return
	}
	m.heartbeatSent.WithLabelValues(peer).Inc()
}

// RecordHeartbeatReceived 记录心跳接收
func (m *Metrics) RecordHeartbeatReceived(peer string) {
	if !m.config.Enabled {
		return
	}
	m.heartbeatReceived.WithLabelValues(peer).Inc()
}

// GetRegistry 获取Prometheus注册器（用于测试）
func (m *Metrics) GetRegistry() *prometheus.Registry {
	return m.registry
}

// 全局指标实例
var (
	defaultMetrics *Metrics
	metricsOnce    sync.Once
)

// GetDefaultMetrics 获取默认指标实例
func GetDefaultMetrics() *Metrics {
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

// NewPrometheusMetrics 创建新的Prometheus指标收集器（向后兼容）
func NewPrometheusMetrics() *PrometheusMetrics {
	return NewMetrics(DefaultMetricsConfig())
}

// RecordRequest 记录请求指标（向后兼容）
func (p *PrometheusMetrics) RecordRequest(method string, duration time.Duration, success bool) {
	code := "success"
	if !success {
		code = "error"
	}
	p.RecordRPCRequest(method, code, "unknown")
	p.RecordRPCDuration(method, "unknown", duration)
}

// RecordConnection 记录连接指标（向后兼容）
func (p *PrometheusMetrics) RecordConnection(addr string, connected bool) {
	if connected {
		p.SetConnectionPoolActive(addr, 1)
	} else {
		p.SetConnectionPoolActive(addr, 0)
	}
}

// RecordError 记录错误指标（向后兼容）
func (p *PrometheusMetrics) RecordError(errorType string) {
	p.RecordRPCRequest("unknown", errorType, "unknown")
}