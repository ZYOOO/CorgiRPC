package interceptor

import (
	"context"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/log"
	"github.com/ZYOOO/CorgiRPC/internal/observability"
)

type MetricsConfig struct {
	Manager         *observability.Manager
	RecordInflight  bool
	RecordLatency   bool
	RecordRequests  bool
	RecordRetries   bool
	Enabled         bool
}

func DefaultMetricsConfig() *MetricsConfig {
	return &MetricsConfig{
		Manager:        observability.GetDefaultManager(),
		RecordInflight: true,
		RecordLatency:  true,
		RecordRequests: true,
		RecordRetries:  true,
		Enabled:        true,
	}
}

type MetricsInterceptor struct {
	config *MetricsConfig
}

func NewMetricsInterceptor(config *MetricsConfig) *MetricsInterceptor {
	if config == nil {
		config = DefaultMetricsConfig()
	}
	return &MetricsInterceptor{
		config: config,
	}
}

func (m *MetricsInterceptor) Type() InterceptorType {
	return TypeMetrics
}

func (m *MetricsInterceptor) Priority() int {
	return 200
}

func (m *MetricsInterceptor) Name() string {
	return "metrics"
}

func (m *MetricsInterceptor) ServerInterceptor() UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		if !m.config.Enabled || m.config.Manager == nil {
			return handler(ctx, req)
		}

		start := time.Now()

		// 记录进行中请求
		if m.config.RecordInflight {
			m.config.Manager.RecordInflightRequest(info.Method, info.Peer, true)
			defer m.config.Manager.RecordInflightRequest(info.Method, info.Peer, false)
		}

		// 执行调用
		resp, err := handler(ctx, req)

		// 计算耗时
		duration := time.Since(start)

		// 获取重试次数
		retries := log.GetRetries(ctx)

		// 记录指标数据
		m.recordMetrics(ctx, info, duration, err, retries)

		return resp, err
	}
}

func (m *MetricsInterceptor) ClientInterceptor() UnaryClientInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		if !m.config.Enabled || m.config.Manager == nil {
			return invoker(ctx, req)
		}

		start := time.Now()

		// 记录进行中请求
		if m.config.RecordInflight {
			m.config.Manager.RecordInflightRequest(info.Method, info.Peer, true)
			defer m.config.Manager.RecordInflightRequest(info.Method, info.Peer, false)
		}

		// 执行调用
		resp, err := invoker(ctx, req)

		// 计算耗时
		duration := time.Since(start)

		// 获取重试次数
		retries := log.GetRetries(ctx)

		// 记录指标数据
		m.recordMetrics(ctx, info, duration, err, retries)

		return resp, err
	}
}

func (m *MetricsInterceptor) recordMetrics(ctx context.Context, info *CallInfo, duration time.Duration, err error, retries int) {
	// 记录完整的RPC调用指标
	if m.config.RecordRequests || m.config.RecordLatency || m.config.RecordRetries {
		m.config.Manager.RecordRPCCall(ctx, info.Method, info.Peer, duration, err, retries)
	} else {
		// 单独记录各项指标
		if m.config.RecordRequests {
			code := "success"
			if err != nil {
				code = "error"
			}
			metrics := m.config.Manager.GetMetrics()
			if metrics != nil {
				metrics.RecordRPCRequest(info.Method, code, info.Peer)
			}
		}

		if m.config.RecordLatency {
			metrics := m.config.Manager.GetMetrics()
			if metrics != nil {
				metrics.RecordRPCDuration(info.Method, info.Peer, duration)
			}
		}

		if m.config.RecordRetries && retries > 0 {
			reason := "timeout"
			if err != nil {
				reason = "error"
			}
			metrics := m.config.Manager.GetMetrics()
			if metrics != nil {
				for i := 0; i < retries; i++ {
					metrics.RecordRetry(info.Method, info.Peer, reason)
				}
			}
		}
	}
}

// 工厂函数
func NewServerMetricsInterceptor(config *MetricsConfig) UnaryServerInterceptor {
	interceptor := NewMetricsInterceptor(config)
	return interceptor.ServerInterceptor()
}

func NewClientMetricsInterceptor(config *MetricsConfig) UnaryClientInterceptor {
	interceptor := NewMetricsInterceptor(config)
	return interceptor.ClientInterceptor()
}