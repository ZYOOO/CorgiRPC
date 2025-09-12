package log

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// String 返回日志级别字符串
func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "DEBUG"
	case LogLevelInfo:
		return "INFO"
	case LogLevelWarn:
		return "WARN"
	case LogLevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// SlowLogConfig 慢调用日志配置
type SlowLogConfig struct {
	Enabled         bool          `json:"enabled"`          // 是否启用慢调用日志
	Threshold       time.Duration `json:"threshold"`        // 慢调用阈值，默认200ms
	LogLevel        LogLevel      `json:"log_level"`        // 日志级别
	MaxEntries      int           `json:"max_entries"`      // 最大日志条目数（内存中）
	FlushInterval   time.Duration `json:"flush_interval"`   // 刷盘间隔
	FileName        string        `json:"file_name"`        // 日志文件名，空则输出到stdout
	EnableTraceID   bool          `json:"enable_trace_id"`  // 是否启用链路追踪ID
	EnableSampling  bool          `json:"enable_sampling"`  // 是否启用采样
	SamplingRate    float64       `json:"sampling_rate"`    // 采样率 (0.0-1.0)
}

// DefaultSlowLogConfig 默认慢调用日志配置
func DefaultSlowLogConfig() *SlowLogConfig {
	return &SlowLogConfig{
		Enabled:         true,
		Threshold:       200 * time.Millisecond,
		LogLevel:        LogLevelInfo,
		MaxEntries:      1000,
		FlushInterval:   5 * time.Second,
		FileName:        "",
		EnableTraceID:   true,
		EnableSampling:  false,
		SamplingRate:    1.0,
	}
}

// SlowLogEntry 慢调用日志条目
type SlowLogEntry struct {
	Timestamp string  `json:"ts"`        // 时间戳
	TraceID   string  `json:"trace_id"`  // 链路追踪ID
	Method    string  `json:"method"`    // 调用方法
	Peer      string  `json:"peer"`      // 对端地址
	CostMS    int64   `json:"cost_ms"`   // 耗时（毫秒）
	Retries   int     `json:"retries"`   // 重试次数
	Error     string  `json:"error,omitempty"` // 错误信息
	Extra     map[string]interface{} `json:"extra,omitempty"` // 额外信息
}

// SlowLogger 慢调用日志记录器
type SlowLogger struct {
	config    *SlowLogConfig
	entries   []SlowLogEntry
	mutex     sync.RWMutex
	file      *os.File
	logger    *log.Logger
	stopped   int32
	stopCh    chan struct{}
	flushCh   chan struct{}
	
	// 统计信息
	totalCalls    int64
	slowCalls     int64
	sampledCalls  int64
}

// NewSlowLogger 创建慢调用日志记录器
func NewSlowLogger(config *SlowLogConfig) (*SlowLogger, error) {
	if config == nil {
		config = DefaultSlowLogConfig()
	}
	
	sl := &SlowLogger{
		config:  config,
		entries: make([]SlowLogEntry, 0, config.MaxEntries),
		stopCh:  make(chan struct{}),
		flushCh: make(chan struct{}, 1),
	}
	
	// 初始化日志输出
	if err := sl.initLogger(); err != nil {
		return nil, err
	}
	
	// 启动后台刷盘协程
	if config.Enabled {
		go sl.flushLoop()
	}
	
	return sl, nil
}

// initLogger 初始化日志记录器
func (sl *SlowLogger) initLogger() error {
	if sl.config.FileName != "" {
		file, err := os.OpenFile(sl.config.FileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return fmt.Errorf("打开日志文件失败: %w", err)
		}
		sl.file = file
		sl.logger = log.New(file, "", 0)
	} else {
		sl.logger = log.New(os.Stdout, "[SLOWLOG] ", 0)
	}
	
	return nil
}

// LogSlowCall 记录慢调用
func (sl *SlowLogger) LogSlowCall(ctx context.Context, method, peer string, duration time.Duration, retries int, err error, extra map[string]interface{}) {
	if !sl.config.Enabled || atomic.LoadInt32(&sl.stopped) != 0 {
		return
	}
	
	atomic.AddInt64(&sl.totalCalls, 1)
	
	// 检查是否为慢调用
	if duration < sl.config.Threshold {
		return
	}
	
	atomic.AddInt64(&sl.slowCalls, 1)
	
	// 采样检查
	if sl.config.EnableSampling && !sl.shouldSample() {
		return
	}
	
	atomic.AddInt64(&sl.sampledCalls, 1)
	
	// 创建日志条目
	entry := SlowLogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Method:    method,
		Peer:      peer,
		CostMS:    duration.Nanoseconds() / 1e6,
		Retries:   retries,
		Extra:     extra,
	}
	
	// 提取链路追踪ID
	if sl.config.EnableTraceID {
		if traceID := extractTraceID(ctx); traceID != "" {
			entry.TraceID = traceID
		}
	}
	
	// 记录错误信息
	if err != nil {
		entry.Error = err.Error()
	}
	
	// 根据日志级别决定是否记录
	if sl.shouldLog(duration, err) {
		sl.addEntry(entry)
	}
}

// shouldSample 判断是否应该采样
func (sl *SlowLogger) shouldSample() bool {
	if !sl.config.EnableSampling {
		return true
	}
	
	// 简单的伪随机采样
	return time.Now().UnixNano()%1000 < int64(sl.config.SamplingRate*1000)
}

// shouldLog 根据日志级别判断是否应该记录
func (sl *SlowLogger) shouldLog(duration time.Duration, err error) bool {
	switch sl.config.LogLevel {
	case LogLevelError:
		return err != nil
	case LogLevelWarn:
		return err != nil || duration > sl.config.Threshold*2
	case LogLevelInfo:
		return duration > sl.config.Threshold
	case LogLevelDebug:
		return true
	default:
		return true
	}
}

// addEntry 添加日志条目
func (sl *SlowLogger) addEntry(entry SlowLogEntry) {
	sl.mutex.Lock()
	defer sl.mutex.Unlock()
	
	// 如果达到最大条目数，移除最旧的条目
	if len(sl.entries) >= sl.config.MaxEntries {
		copy(sl.entries, sl.entries[1:])
		sl.entries = sl.entries[:len(sl.entries)-1]
	}
	
	sl.entries = append(sl.entries, entry)
	
	// 触发异步刷盘
	select {
	case sl.flushCh <- struct{}{}:
	default:
	}
}

// flushLoop 后台刷盘循环
func (sl *SlowLogger) flushLoop() {
	ticker := time.NewTicker(sl.config.FlushInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			sl.flush()
		case <-sl.flushCh:
			sl.flush()
		case <-sl.stopCh:
			sl.flush() // 最后一次刷盘
			return
		}
	}
}

// flush 刷盘操作
func (sl *SlowLogger) flush() {
	sl.mutex.Lock()
	entries := make([]SlowLogEntry, len(sl.entries))
	copy(entries, sl.entries)
	sl.entries = sl.entries[:0] // 清空缓存
	sl.mutex.Unlock()
	
	// 批量写入日志
	for _, entry := range entries {
		if data, err := json.Marshal(entry); err == nil {
			sl.logger.Println(string(data))
		}
	}
}

// Stop 停止慢调用日志记录器
func (sl *SlowLogger) Stop() error {
	if !atomic.CompareAndSwapInt32(&sl.stopped, 0, 1) {
		return nil // 已经停止
	}
	
	close(sl.stopCh)
	
	// 等待刷盘完成
	time.Sleep(100 * time.Millisecond)
	
	if sl.file != nil {
		return sl.file.Close()
	}
	
	return nil
}

// GetStats 获取统计信息
func (sl *SlowLogger) GetStats() SlowLogStats {
	return SlowLogStats{
		TotalCalls:   atomic.LoadInt64(&sl.totalCalls),
		SlowCalls:    atomic.LoadInt64(&sl.slowCalls),
		SampledCalls: atomic.LoadInt64(&sl.sampledCalls),
		Threshold:    sl.config.Threshold,
		BufferedEntries: func() int {
			sl.mutex.RLock()
			defer sl.mutex.RUnlock()
			return len(sl.entries)
		}(),
	}
}

// SlowLogStats 慢调用日志统计信息
type SlowLogStats struct {
	TotalCalls      int64         `json:"total_calls"`      // 总调用数
	SlowCalls       int64         `json:"slow_calls"`       // 慢调用数
	SampledCalls    int64         `json:"sampled_calls"`    // 采样调用数
	Threshold       time.Duration `json:"threshold"`        // 慢调用阈值
	BufferedEntries int           `json:"buffered_entries"` // 缓存中的条目数
}

// extractTraceID 从上下文提取链路追踪ID
func extractTraceID(ctx context.Context) string {
	// 尝试多种常见的trace ID key
	traceKeys := []string{
		"trace_id", "traceId", "trace-id",
		"x-trace-id", "x-request-id", "request_id",
	}
	
	for _, key := range traceKeys {
		if value := ctx.Value(key); value != nil {
			if str, ok := value.(string); ok && str != "" {
				return str
			}
		}
	}
	
	// 生成简单的trace ID（基于时间和随机数）
	return fmt.Sprintf("trace-%d", time.Now().UnixNano())
}

// 全局慢调用日志记录器
var (
	defaultSlowLogger *SlowLogger
	slowLoggerOnce    sync.Once
	slowLoggerErr     error
)

// GetDefaultSlowLogger 获取默认慢调用日志记录器
func GetDefaultSlowLogger() *SlowLogger {
	slowLoggerOnce.Do(func() {
		defaultSlowLogger, slowLoggerErr = NewSlowLogger(DefaultSlowLogConfig())
	})
	return defaultSlowLogger
}

// InitDefaultSlowLogger 初始化默认慢调用日志记录器
func InitDefaultSlowLogger(config *SlowLogConfig) (*SlowLogger, error) {
	var err error
	defaultSlowLogger, err = NewSlowLogger(config)
	slowLoggerErr = err
	return defaultSlowLogger, err
}

// GetSlowLoggerError 获取默认慢调用日志记录器的初始化错误
func GetSlowLoggerError() error {
	GetDefaultSlowLogger() // 确保初始化
	return slowLoggerErr
}

// 便捷函数，使用默认实例

// LogSlowCallDefault 记录慢调用（便捷函数）
func LogSlowCallDefault(ctx context.Context, method, peer string, duration time.Duration, retries int, err error) {
	if logger := GetDefaultSlowLogger(); logger != nil {
		logger.LogSlowCall(ctx, method, peer, duration, retries, err, nil)
	}
}

// LogSlowCallWithExtra 记录慢调用并携带额外信息（便捷函数）
func LogSlowCallWithExtra(ctx context.Context, method, peer string, duration time.Duration, retries int, err error, extra map[string]interface{}) {
	if logger := GetDefaultSlowLogger(); logger != nil {
		logger.LogSlowCall(ctx, method, peer, duration, retries, err, extra)
	}
}

// SlowLogMiddleware 慢调用日志中间件
type SlowLogMiddleware struct {
	logger *SlowLogger
}

// NewSlowLogMiddleware 创建慢调用日志中间件
func NewSlowLogMiddleware(logger *SlowLogger) *SlowLogMiddleware {
	if logger == nil {
		logger = GetDefaultSlowLogger()
	}
	return &SlowLogMiddleware{
		logger: logger,
	}
}

// WrapCall 包装RPC调用以记录慢调用日志
func (m *SlowLogMiddleware) WrapCall(ctx context.Context, method, peer string, call func() error) error {
	start := time.Now()
	err := call()
	duration := time.Since(start)
	
	// 从上下文获取重试次数
	retries := 0
	if retriesVal := ctx.Value("retries"); retriesVal != nil {
		if r, ok := retriesVal.(int); ok {
			retries = r
		}
	}
	
	m.logger.LogSlowCall(ctx, method, peer, duration, retries, err, nil)
	return err
}

// SetTraceID 设置链路追踪ID到上下文
func SetTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, "trace_id", traceID)
}

// GetTraceID 从上下文获取链路追踪ID
func GetTraceID(ctx context.Context) string {
	return extractTraceID(ctx)
}

// SetRetries 设置重试次数到上下文
func SetRetries(ctx context.Context, retries int) context.Context {
	return context.WithValue(ctx, "retries", retries)
}

// GetRetries 从上下文获取重试次数
func GetRetries(ctx context.Context) int {
	if retriesVal := ctx.Value("retries"); retriesVal != nil {
		if r, ok := retriesVal.(int); ok {
			return r
		}
	}
	return 0
}

// ParseLogLevel 解析日志级别字符串
func ParseLogLevel(level string) LogLevel {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return LogLevelDebug
	case "INFO":
		return LogLevelInfo
	case "WARN", "WARNING":
		return LogLevelWarn
	case "ERROR":
		return LogLevelError
	default:
		return LogLevelInfo
	}
}

// 向后兼容的方法

// LogIfSlow 记录慢调用（向后兼容）
func (s *SlowLogger) LogIfSlow(method string, duration time.Duration, args interface{}) {
	ctx := context.Background()
	extra := map[string]interface{}{"args": args}
	s.LogSlowCall(ctx, method, "unknown", duration, 0, nil, extra)
}

// SetThreshold 更新慢调用阈值（向后兼容）
func (s *SlowLogger) SetThreshold(threshold time.Duration) {
	s.config.Threshold = threshold
}