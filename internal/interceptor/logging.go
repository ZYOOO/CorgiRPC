package interceptor

import (
	"context"
	"fmt"
	stdlog "log"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/log"
)

type LoggingConfig struct {
	Logger        *log.SlowLogger
	LogLevel      log.LogLevel
	LogRequests   bool
	LogResponses  bool
	LogErrors     bool
	LogSlow       bool
	SlowThreshold time.Duration
}

func DefaultLoggingConfig() *LoggingConfig {
	return &LoggingConfig{
		LogLevel:      log.LogLevelInfo,
		LogRequests:   true,
		LogResponses:  false,
		LogErrors:     true,
		LogSlow:       true,
		SlowThreshold: 100 * time.Millisecond,
	}
}

type LoggingInterceptor struct {
	config *LoggingConfig
}

func NewLoggingInterceptor(config *LoggingConfig) *LoggingInterceptor {
	if config == nil {
		config = DefaultLoggingConfig()
	}
	return &LoggingInterceptor{
		config: config,
	}
}

func (l *LoggingInterceptor) Type() InterceptorType {
	return TypeLogging
}

func (l *LoggingInterceptor) Priority() int {
	return 100
}

func (l *LoggingInterceptor) Name() string {
	return "logging"
}

func (l *LoggingInterceptor) ServerInterceptor() UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, handler Invoker) (interface{}, error) {
		start := time.Now()
		
		// 获取trace-id
		traceID := log.GetTraceID(ctx)
		if traceID == "" {
			traceID = fmt.Sprintf("server-%d", time.Now().UnixNano())
			ctx = log.SetTraceID(ctx, traceID)
		}
		
		// 记录请求开始
		if l.config.LogRequests {
			l.logRequest(ctx, traceID, info, req)
		}
		
		// 执行调用
		resp, err := handler(ctx, req)
		
		// 计算耗时
		duration := time.Since(start)
		
		// 确定状态码
		statusCode := "success"
		if err != nil {
			statusCode = "error"
		}
		
		// 记录调用结果
		l.logCall(ctx, traceID, info, duration, statusCode, err, req, resp)
		
		return resp, err
	}
}

func (l *LoggingInterceptor) ClientInterceptor() UnaryClientInterceptor {
	return func(ctx context.Context, req interface{}, info *CallInfo, invoker Invoker) (interface{}, error) {
		start := time.Now()
		
		// 获取或生成trace-id
		traceID := log.GetTraceID(ctx)
		if traceID == "" {
			traceID = fmt.Sprintf("client-%d", time.Now().UnixNano())
			ctx = log.SetTraceID(ctx, traceID)
		}
		
		// 记录请求开始
		if l.config.LogRequests {
			l.logRequest(ctx, traceID, info, req)
		}
		
		// 执行调用
		resp, err := invoker(ctx, req)
		
		// 计算耗时
		duration := time.Since(start)
		
		// 确定状态码
		statusCode := "success"
		if err != nil {
			statusCode = "error"
		}
		
		// 记录调用结果
		l.logCall(ctx, traceID, info, duration, statusCode, err, req, resp)
		
		return resp, err
	}
}

func (l *LoggingInterceptor) logRequest(ctx context.Context, traceID string, info *CallInfo, req interface{}) {
	extra := map[string]interface{}{
		"trace_id": traceID,
		"method":   info.Method,
		"peer":     info.Peer,
		"phase":    "request",
	}
	
	if info.Metadata != nil {
		for k, v := range info.Metadata {
			extra[k] = v
		}
	}
	
	l.logWithLevel(l.config.LogLevel, fmt.Sprintf("RPC请求开始: %s -> %s", info.Method, info.Peer), extra)
}

func (l *LoggingInterceptor) logCall(ctx context.Context, traceID string, info *CallInfo, duration time.Duration, statusCode string, err error, req, resp interface{}) {
	extra := map[string]interface{}{
		"trace_id":    traceID,
		"method":      info.Method,
		"peer":        info.Peer,
		"duration_ms": duration.Nanoseconds() / 1e6,
		"status_code": statusCode,
		"phase":       "response",
	}
	
	if info.Metadata != nil {
		for k, v := range info.Metadata {
			extra[k] = v
		}
	}
	
	// 获取重试次数
	retries := log.GetRetries(ctx)
	if retries > 0 {
		extra["retries"] = retries
	}
	
	// 确定日志级别和消息
	var message string
	var logLevel log.LogLevel
	
	if err != nil {
		// 错误日志
		if l.config.LogErrors {
			logLevel = log.LogLevelError
			message = fmt.Sprintf("RPC调用失败: %s -> %s (%dms): %v", 
				info.Method, info.Peer, extra["duration_ms"], err)
			extra["error"] = err.Error()
		} else {
			return
		}
	} else if duration > l.config.SlowThreshold {
		// 慢调用日志
		if l.config.LogSlow && l.config.Logger != nil {
			l.config.Logger.LogSlowCall(ctx, info.Method, info.Peer, duration, retries, err, extra)
			return
		} else if l.config.LogSlow {
			logLevel = log.LogLevelWarn
			message = fmt.Sprintf("RPC慢调用: %s -> %s (%dms)", 
				info.Method, info.Peer, extra["duration_ms"])
		} else {
			logLevel = l.config.LogLevel
			message = fmt.Sprintf("RPC调用成功: %s -> %s (%dms)", 
				info.Method, info.Peer, extra["duration_ms"])
		}
	} else {
		// 正常调用
		logLevel = l.config.LogLevel
		message = fmt.Sprintf("RPC调用成功: %s -> %s (%dms)", 
			info.Method, info.Peer, extra["duration_ms"])
	}
	
	// 记录响应数据
	if l.config.LogResponses && resp != nil {
		extra["response_type"] = fmt.Sprintf("%T", resp)
	}
	
	l.logWithLevel(logLevel, message, extra)
}

func (l *LoggingInterceptor) logWithLevel(level log.LogLevel, message string, extra map[string]interface{}) {
	extraStr := fmt.Sprintf("%+v", extra)
	switch level {
	case log.LogLevelDebug:
		stdlog.Printf("[DEBUG] %s %s", message, extraStr)
	case log.LogLevelInfo:
		stdlog.Printf("[INFO] %s %s", message, extraStr)
	case log.LogLevelWarn:
		stdlog.Printf("[WARN] %s %s", message, extraStr)
	case log.LogLevelError:
		stdlog.Printf("[ERROR] %s %s", message, extraStr)
	}
}

// 工厂函数
func NewServerLoggingInterceptor(config *LoggingConfig) UnaryServerInterceptor {
	interceptor := NewLoggingInterceptor(config)
	return interceptor.ServerInterceptor()
}

func NewClientLoggingInterceptor(config *LoggingConfig) UnaryClientInterceptor {
	interceptor := NewLoggingInterceptor(config)
	return interceptor.ClientInterceptor()
}