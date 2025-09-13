package interceptor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/breaker"
)

// CircuitBreakerConfig 熔断器拦截器配置
type CircuitBreakerConfig struct {
	// 基本配置
	Enabled       bool `json:"enabled"`
	PerPeer       bool `json:"per_peer"`     // 是否按peer进行熔断
	PerMethod     bool `json:"per_method"`   // 是否按方法进行熔断
	
	// 熔断器配置
	BreakerConfig *breaker.BreakerConfig `json:"breaker_config"`
	
	// 全局熔断器配置
	GlobalEnabled bool `json:"global_enabled"`
	
	// 故障转移配置  
	EnableFailover    bool          `json:"enable_failover"`    // 启用故障转移
	FailoverTimeout   time.Duration `json:"failover_timeout"`   // 故障转移超时
	FailoverMessage   string        `json:"failover_message"`   // 故障转移消息
	FailoverResponse  interface{}   `json:"failover_response"`  // 故障转移响应
	
	// 监控配置
	EnableMetrics     bool          `json:"enable_metrics"`     // 启用指标收集
	MetricsPrefix     string        `json:"metrics_prefix"`     // 指标前缀
	
	// 日志配置
	EnableLogging     bool `json:"enable_logging"`     // 启用日志记录
	LogLevel          string `json:"log_level"`        // 日志级别
}

// DefaultCircuitBreakerConfig 返回默认的熔断器配置
func DefaultCircuitBreakerConfig() *CircuitBreakerConfig {
	return &CircuitBreakerConfig{
		Enabled:           true,
		PerPeer:           true,
		PerMethod:         true,
		BreakerConfig:     breaker.DefaultBreakerConfig(),
		GlobalEnabled:     false, // 默认不启用全局熔断器
		EnableFailover:    true,
		FailoverTimeout:   5 * time.Second,
		FailoverMessage:   "服务暂时不可用，请稍后重试",
		FailoverResponse:  nil,
		EnableMetrics:     true,
		MetricsPrefix:     "circuitbreaker",
		EnableLogging:     true,
		LogLevel:          "info",
	}
}

// CircuitBreakerInterceptor 熔断器拦截器
// 支持全局熔断器、per-peer熔断器、per-method熔断器等多种粒度
type CircuitBreakerInterceptor struct {
	config *CircuitBreakerConfig
	
	// 全局熔断器
	globalBreaker *breaker.CircuitBreaker
	
	// Peer级别的熔断器
	peerBreakers map[string]*breaker.CircuitBreaker
	peerMutex    sync.RWMutex
	
	// 方法级别的熔断器  
	methodBreakers map[string]*breaker.CircuitBreaker
	methodMutex    sync.RWMutex
	
	// 组合熔断器(peer + method)
	combinedBreakers map[string]*breaker.CircuitBreaker
	combinedMutex    sync.RWMutex
}

// NewCircuitBreakerInterceptor 创建新的熔断器拦截器
func NewCircuitBreakerInterceptor(config *CircuitBreakerConfig) (*CircuitBreakerInterceptor, error) {
	if config == nil {
		config = DefaultCircuitBreakerConfig()
	}
	
	interceptor := &CircuitBreakerInterceptor{
		config:           config,
		peerBreakers:     make(map[string]*breaker.CircuitBreaker),
		methodBreakers:   make(map[string]*breaker.CircuitBreaker),
		combinedBreakers: make(map[string]*breaker.CircuitBreaker),
	}
	
	// 创建全局熔断器（如果启用）
	if config.GlobalEnabled {
		var err error
		interceptor.globalBreaker, err = breaker.NewCircuitBreaker(config.BreakerConfig)
		if err != nil {
			return nil, fmt.Errorf("创建全局熔断器失败: %w", err)
		}
		interceptor.globalBreaker.Start()
	}
	
	return interceptor, nil
}

// Type 返回拦截器类型
func (cb *CircuitBreakerInterceptor) Type() InterceptorType {
	return TypeCircuitBreaker
}

// Priority 返回拦截器优先级
func (cb *CircuitBreakerInterceptor) Priority() int {
	return 400 // 在限流之后，重试之前
}

// Name 返回拦截器名称
func (cb *CircuitBreakerInterceptor) Name() string {
	return "circuitbreaker"
}

// ServerInterceptor 返回服务端拦截器
func (cb *CircuitBreakerInterceptor) ServerInterceptor() UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		if !cb.config.Enabled {
			return handler(ctx, req)
		}
		
		// 获取相关的熔断器
		breakers := cb.getBreakers(info.Peer, info.Method)
		
		// 检查所有熔断器的状态
		for _, cbr := range breakers {
			if !cbr.Allow() {
				// 熔断器开启，返回故障转移响应
				if cb.config.EnableFailover {
					return cb.handleFailover(info), nil
				}
				return nil, fmt.Errorf("熔断器开启: %s", cb.config.FailoverMessage)
			}
		}
		
		// 记录请求开始时间
		startTime := time.Now()
		
		// 执行请求
		resp, err := handler(ctx, req)
		
		// 计算响应时间
		latency := time.Since(startTime)
		
		// 更新所有熔断器的统计信息
		for _, cbr := range breakers {
			if err != nil {
				cbr.RecordError(err, latency)
			} else {
				cbr.RecordSuccess(latency)
			}
		}
		
		return resp, err
	}
}

// ClientInterceptor 返回客户端拦截器
func (cb *CircuitBreakerInterceptor) ClientInterceptor() UnaryClientInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		if !cb.config.Enabled {
			return invoker(ctx, req)
		}
		
		// 获取相关的熔断器
		breakers := cb.getBreakers(info.Peer, info.Method)
		
		// 检查所有熔断器的状态
		for _, cbr := range breakers {
			if !cbr.Allow() {
				// 熔断器开启，返回故障转移响应或错误
				if cb.config.EnableFailover {
					return cb.handleFailover(info), nil
				}
				return nil, fmt.Errorf("熔断器开启: %s", cb.config.FailoverMessage)
			}
		}
		
		// 记录请求开始时间
		startTime := time.Now()
		
		// 执行请求
		resp, err := invoker(ctx, req)
		
		// 计算响应时间
		latency := time.Since(startTime)
		
		// 更新所有熔断器的统计信息
		for _, cbr := range breakers {
			if err != nil {
				cbr.RecordError(err, latency)
			} else {
				cbr.RecordSuccess(latency)
			}
		}
		
		return resp, err
	}
}

// getBreakers 获取相关的熔断器列表
func (cb *CircuitBreakerInterceptor) getBreakers(peer, method string) []*breaker.CircuitBreaker {
	var breakers []*breaker.CircuitBreaker
	
	// 全局熔断器
	if cb.globalBreaker != nil {
		breakers = append(breakers, cb.globalBreaker)
	}
	
	// Peer级别的熔断器
	if cb.config.PerPeer && peer != "" {
		if cbr := cb.getPeerBreaker(peer); cbr != nil {
			breakers = append(breakers, cbr)
		}
	}
	
	// 方法级别的熔断器
	if cb.config.PerMethod && method != "" {
		if cbr := cb.getMethodBreaker(method); cbr != nil {
			breakers = append(breakers, cbr)
		}
	}
	
	// 组合熔断器(peer + method)
	if cb.config.PerPeer && cb.config.PerMethod && peer != "" && method != "" {
		key := fmt.Sprintf("%s:%s", peer, method)
		if cbr := cb.getCombinedBreaker(key); cbr != nil {
			breakers = append(breakers, cbr)
		}
	}
	
	return breakers
}

// getPeerBreaker 获取或创建Peer级别的熔断器
func (cb *CircuitBreakerInterceptor) getPeerBreaker(peer string) *breaker.CircuitBreaker {
	cb.peerMutex.RLock()
	cbr, exists := cb.peerBreakers[peer]
	cb.peerMutex.RUnlock()
	
	if exists {
		return cbr
	}
	
	cb.peerMutex.Lock()
	defer cb.peerMutex.Unlock()
	
	// 双重检查
	if cbr, exists := cb.peerBreakers[peer]; exists {
		return cbr
	}
	
	// 创建新的熔断器
	cbr, err := breaker.NewCircuitBreaker(cb.config.BreakerConfig)
	if err != nil {
		// 创建失败时记录日志，但不阻塞请求
		if cb.config.EnableLogging {
			fmt.Printf("创建Peer熔断器失败 %s: %v\n", peer, err)
		}
		return nil
	}
	
	cbr.Start()
	cb.peerBreakers[peer] = cbr
	return cbr
}

// getMethodBreaker 获取或创建方法级别的熔断器
func (cb *CircuitBreakerInterceptor) getMethodBreaker(method string) *breaker.CircuitBreaker {
	cb.methodMutex.RLock()
	cbr, exists := cb.methodBreakers[method]
	cb.methodMutex.RUnlock()
	
	if exists {
		return cbr
	}
	
	cb.methodMutex.Lock()
	defer cb.methodMutex.Unlock()
	
	// 双重检查
	if cbr, exists := cb.methodBreakers[method]; exists {
		return cbr
	}
	
	// 创建新的熔断器
	cbr, err := breaker.NewCircuitBreaker(cb.config.BreakerConfig)
	if err != nil {
		if cb.config.EnableLogging {
			fmt.Printf("创建方法熔断器失败 %s: %v\n", method, err)
		}
		return nil
	}
	
	cbr.Start()
	cb.methodBreakers[method] = cbr
	return cbr
}

// getCombinedBreaker 获取或创建组合熔断器
func (cb *CircuitBreakerInterceptor) getCombinedBreaker(key string) *breaker.CircuitBreaker {
	cb.combinedMutex.RLock()
	cbr, exists := cb.combinedBreakers[key]
	cb.combinedMutex.RUnlock()
	
	if exists {
		return cbr
	}
	
	cb.combinedMutex.Lock()
	defer cb.combinedMutex.Unlock()
	
	// 双重检查
	if cbr, exists := cb.combinedBreakers[key]; exists {
		return cbr
	}
	
	// 创建新的熔断器
	cbr, err := breaker.NewCircuitBreaker(cb.config.BreakerConfig)
	if err != nil {
		if cb.config.EnableLogging {
			fmt.Printf("创建组合熔断器失败 %s: %v\n", key, err)
		}
		return nil
	}
	
	cbr.Start()
	cb.combinedBreakers[key] = cbr
	return cbr
}

// handleFailover 处理故障转移
func (cb *CircuitBreakerInterceptor) handleFailover(info *CallInfo) interface{} {
	if cb.config.FailoverResponse != nil {
		return cb.config.FailoverResponse
	}
	
	// 返回默认的故障转移响应
	return &FailoverResponse{
		Message: cb.config.FailoverMessage,
		Code:    503, // Service Unavailable
		Method:  info.Method,
		Peer:    info.Peer,
	}
}

// FailoverResponse 故障转移响应
type FailoverResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Method  string `json:"method"`
	Peer    string `json:"peer"`
}

// GetStats 获取熔断器统计信息
func (cb *CircuitBreakerInterceptor) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})
	
	// 全局熔断器统计
	if cb.globalBreaker != nil {
		stats["global"] = cb.globalBreaker.GetStats()
	}
	
	// Peer熔断器统计
	cb.peerMutex.RLock()
	peerStats := make(map[string]interface{})
	for peer, cbr := range cb.peerBreakers {
		peerStats[peer] = cbr.GetStats()
	}
	cb.peerMutex.RUnlock()
	stats["peers"] = peerStats
	
	// 方法熔断器统计
	cb.methodMutex.RLock()
	methodStats := make(map[string]interface{})
	for method, cbr := range cb.methodBreakers {
		methodStats[method] = cbr.GetStats()
	}
	cb.methodMutex.RUnlock()
	stats["methods"] = methodStats
	
	// 组合熔断器统计
	cb.combinedMutex.RLock()
	combinedStats := make(map[string]interface{})
	for key, cbr := range cb.combinedBreakers {
		combinedStats[key] = cbr.GetStats()
	}
	cb.combinedMutex.RUnlock()
	stats["combined"] = combinedStats
	
	return stats
}

// Reset 重置所有熔断器
func (cb *CircuitBreakerInterceptor) Reset() {
	// 重置全局熔断器
	if cb.globalBreaker != nil {
		cb.globalBreaker.Reset()
	}
	
	// 重置Peer熔断器
	cb.peerMutex.Lock()
	for _, cbr := range cb.peerBreakers {
		cbr.Reset()
	}
	cb.peerMutex.Unlock()
	
	// 重置方法熔断器
	cb.methodMutex.Lock()
	for _, cbr := range cb.methodBreakers {
		cbr.Reset()
	}
	cb.methodMutex.Unlock()
	
	// 重置组合熔断器
	cb.combinedMutex.Lock()
	for _, cbr := range cb.combinedBreakers {
		cbr.Reset()
	}
	cb.combinedMutex.Unlock()
}

// Stop 停止所有熔断器
func (cb *CircuitBreakerInterceptor) Stop() {
	// 停止全局熔断器
	if cb.globalBreaker != nil {
		cb.globalBreaker.Stop()
	}
	
	// 停止Peer熔断器
	cb.peerMutex.Lock()
	for _, cbr := range cb.peerBreakers {
		cbr.Stop()
	}
	cb.peerMutex.Unlock()
	
	// 停止方法熔断器
	cb.methodMutex.Lock()
	for _, cbr := range cb.methodBreakers {
		cbr.Stop()
	}
	cb.methodMutex.Unlock()
	
	// 停止组合熔断器
	cb.combinedMutex.Lock()
	for _, cbr := range cb.combinedBreakers {
		cbr.Stop()
	}
	cb.combinedMutex.Unlock()
}

// UpdateConfig 更新配置
func (cb *CircuitBreakerInterceptor) UpdateConfig(config *CircuitBreakerConfig) error {
	if config == nil {
		return fmt.Errorf("配置不能为nil")
	}
	
	cb.config = config
	
	// 如果全局熔断器配置发生变化
	if config.GlobalEnabled && cb.globalBreaker == nil {
		// 创建全局熔断器
		var err error
		cb.globalBreaker, err = breaker.NewCircuitBreaker(config.BreakerConfig)
		if err != nil {
			return fmt.Errorf("创建全局熔断器失败: %w", err)
		}
		cb.globalBreaker.Start()
	} else if !config.GlobalEnabled && cb.globalBreaker != nil {
		// 停止并移除全局熔断器
		cb.globalBreaker.Stop()
		cb.globalBreaker = nil
	} else if cb.globalBreaker != nil {
		// 更新全局熔断器配置
		cb.globalBreaker.UpdateConfig(config.BreakerConfig)
	}
	
	return nil
}

// 工厂函数

// NewServerCircuitBreakerInterceptor 创建服务端熔断器拦截器
func NewServerCircuitBreakerInterceptor(config *CircuitBreakerConfig) (UnaryServerInterceptor, error) {
	interceptor, err := NewCircuitBreakerInterceptor(config)
	if err != nil {
		return nil, err
	}
	return interceptor.ServerInterceptor(), nil
}

// NewClientCircuitBreakerInterceptor 创建客户端熔断器拦截器
func NewClientCircuitBreakerInterceptor(config *CircuitBreakerConfig) (UnaryClientInterceptor, error) {
	interceptor, err := NewCircuitBreakerInterceptor(config)
	if err != nil {
		return nil, err
	}
	return interceptor.ClientInterceptor(), nil
}