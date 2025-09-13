// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 优雅关闭管理器 - 处理服务器的平滑关闭流程
package server

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/ZYOOO/CorgiRPC/internal/observability"
)

// GracefulShutdownConfig 优雅关闭配置
type GracefulShutdownConfig struct {
	// 关闭超时时间 - 等待in-flight请求完成的最大时间
	ShutdownTimeout time.Duration
	
	// 信号监听列表 - 默认监听SIGINT和SIGTERM
	Signals []os.Signal
	
	// 是否打印详细的关闭日志
	VerboseLogging bool
	
	// 是否在关闭前打印指标快照
	PrintMetricsSnapshot bool
	
	// 是否在关闭前打印慢调用摘要  
	PrintSlowCallSummary bool
	
	// 指标快照间隔 - 用于定期输出运行时指标
	MetricsSnapshotInterval time.Duration
	
	// 可观测性管理器 - 用于获取指标和慢调用数据
	ObservabilityManager *observability.Manager
}

// DefaultGracefulShutdownConfig 返回默认的优雅关闭配置
func DefaultGracefulShutdownConfig() *GracefulShutdownConfig {
	return &GracefulShutdownConfig{
		ShutdownTimeout:         30 * time.Second, // 30秒关闭超时
		Signals:                 []os.Signal{syscall.SIGINT, syscall.SIGTERM},
		VerboseLogging:          true,
		PrintMetricsSnapshot:    true,
		PrintSlowCallSummary:    true,
		MetricsSnapshotInterval: 10 * time.Second,
		ObservabilityManager:    observability.GetDefaultManager(),
	}
}

// GracefulShutdownManager 优雅关闭管理器
// 负责协调服务器的优雅关闭流程，包括：
// 1. 监听系统信号（SIGINT、SIGTERM）
// 2. 停止接收新连接
// 3. 等待进行中的请求完成
// 4. 输出最终的指标快照和慢调用摘要
type GracefulShutdownManager struct {
	config *GracefulShutdownConfig
	
	// 服务器状态控制
	listener net.Listener      // 网络监听器
	
	// 请求计数器 - 用于跟踪进行中的请求数量
	inflightRequests int64     // 原子操作的进行中请求计数器
	
	// 关闭控制信号
	shutdownChan chan struct{} // 关闭信号通道
	shutdownOnce sync.Once     // 确保只执行一次关闭流程
	
	// 等待组 - 用于等待所有goroutine完成
	connectionWG sync.WaitGroup // 连接处理等待组
	shutdownWG   sync.WaitGroup // 关闭流程等待组
	
	// 状态标志
	isShuttingDown int32       // 原子操作的关闭状态标志 (0: 运行中, 1: 关闭中)
	isClosed       int32       // 原子操作的关闭完成标志 (0: 未关闭, 1: 已关闭)
	
	// 日志和监控
	logger           *log.Logger
	startTime        time.Time     // 服务器启动时间
	shutdownStartTime time.Time    // 开始关闭的时间
	
	// 统计信息
	totalConnections    int64     // 总连接数
	activeConnections   int64     // 当前活跃连接数
	rejectedConnections int64     // 拒绝的连接数（关闭过程中）
}

// NewGracefulShutdownManager 创建新的优雅关闭管理器
func NewGracefulShutdownManager(config *GracefulShutdownConfig) *GracefulShutdownManager {
	if config == nil {
		config = DefaultGracefulShutdownConfig()
	}
	
	return &GracefulShutdownManager{
		config:       config,
		shutdownChan: make(chan struct{}),
		logger:       log.New(os.Stdout, "[优雅关闭] ", log.LstdFlags|log.Lshortfile),
		startTime:    time.Now(),
	}
}

// SetListener 设置网络监听器
// 在服务器开始监听之前调用
func (gsm *GracefulShutdownManager) SetListener(listener net.Listener) {
	gsm.listener = listener
	if gsm.config.VerboseLogging {
		gsm.logger.Printf("设置监听器: %s", listener.Addr().String())
	}
}

// StartSignalHandler 启动信号处理器
// 在后台监听系统信号，收到关闭信号时开始优雅关闭流程
func (gsm *GracefulShutdownManager) StartSignalHandler() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, gsm.config.Signals...)
	
	gsm.shutdownWG.Add(1)
	go func() {
		defer gsm.shutdownWG.Done()
		
		// 等待信号
		sig := <-sigChan
		gsm.logger.Printf("收到关闭信号: %v，开始优雅关闭流程", sig)
		
		// 开始关闭流程
		gsm.Shutdown()
	}()
	
	if gsm.config.VerboseLogging {
		gsm.logger.Printf("信号处理器已启动，监听信号: %v", gsm.config.Signals)
	}
}

// StartMetricsSnapshot 启动定期指标快照输出
// 在服务器运行期间定期输出指标信息
func (gsm *GracefulShutdownManager) StartMetricsSnapshot() {
	if gsm.config.MetricsSnapshotInterval <= 0 || gsm.config.ObservabilityManager == nil {
		return
	}
	
	gsm.shutdownWG.Add(1)
	go func() {
		defer gsm.shutdownWG.Done()
		
		ticker := time.NewTicker(gsm.config.MetricsSnapshotInterval)
		defer ticker.Stop()
		
		for {
			select {
			case <-gsm.shutdownChan:
				return
			case <-ticker.C:
				if atomic.LoadInt32(&gsm.isShuttingDown) == 1 {
					return
				}
				gsm.printRuntimeSnapshot()
			}
		}
	}()
	
	if gsm.config.VerboseLogging {
		gsm.logger.Printf("定期指标快照已启动，间隔: %v", gsm.config.MetricsSnapshotInterval)
	}
}

// OnConnectionStart 在连接开始时调用
// 增加活跃连接计数器
func (gsm *GracefulShutdownManager) OnConnectionStart() bool {
	// 检查是否正在关闭
	if atomic.LoadInt32(&gsm.isShuttingDown) == 1 {
		atomic.AddInt64(&gsm.rejectedConnections, 1)
		return false // 拒绝新连接
	}
	
	// 增加连接计数器
	atomic.AddInt64(&gsm.totalConnections, 1)
	atomic.AddInt64(&gsm.activeConnections, 1)
	gsm.connectionWG.Add(1)
	
	if gsm.config.VerboseLogging {
		total := atomic.LoadInt64(&gsm.totalConnections)
		active := atomic.LoadInt64(&gsm.activeConnections)
		gsm.logger.Printf("新连接建立，总连接: %d，活跃连接: %d", total, active)
	}
	
	return true // 接受连接
}

// OnConnectionEnd 在连接结束时调用
// 减少活跃连接计数器
func (gsm *GracefulShutdownManager) OnConnectionEnd() {
	atomic.AddInt64(&gsm.activeConnections, -1)
	gsm.connectionWG.Done()
	
	if gsm.config.VerboseLogging {
		active := atomic.LoadInt64(&gsm.activeConnections)
		gsm.logger.Printf("连接结束，当前活跃连接: %d", active)
	}
}

// OnRequestStart 在请求开始时调用
// 增加进行中请求计数器
func (gsm *GracefulShutdownManager) OnRequestStart() {
	atomic.AddInt64(&gsm.inflightRequests, 1)
}

// OnRequestEnd 在请求结束时调用  
// 减少进行中请求计数器
func (gsm *GracefulShutdownManager) OnRequestEnd() {
	atomic.AddInt64(&gsm.inflightRequests, -1)
}

// GetInflightRequests 获取当前进行中的请求数量
func (gsm *GracefulShutdownManager) GetInflightRequests() int64 {
	return atomic.LoadInt64(&gsm.inflightRequests)
}

// IsShuttingDown 检查服务器是否正在关闭
func (gsm *GracefulShutdownManager) IsShuttingDown() bool {
	return atomic.LoadInt32(&gsm.isShuttingDown) == 1
}

// IsClosed 检查服务器是否已经关闭
func (gsm *GracefulShutdownManager) IsClosed() bool {
	return atomic.LoadInt32(&gsm.isClosed) == 1
}

// Shutdown 开始优雅关闭流程
// 这是优雅关闭的核心方法，协调整个关闭流程
func (gsm *GracefulShutdownManager) Shutdown() {
	gsm.shutdownOnce.Do(func() {
		gsm.shutdownStartTime = time.Now()
		atomic.StoreInt32(&gsm.isShuttingDown, 1)
		
		gsm.logger.Printf("开始优雅关闭，超时时间: %v", gsm.config.ShutdownTimeout)
		
		// 关闭监听器，停止接收新连接
		if gsm.listener != nil {
			if err := gsm.listener.Close(); err != nil {
				gsm.logger.Printf("关闭监听器失败: %v", err)
			} else {
				gsm.logger.Printf("监听器已关闭，不再接收新连接")
			}
		}
		
		// 发送关闭信号给所有后台goroutine
		close(gsm.shutdownChan)
		
		// 创建超时上下文
		ctx, cancel := context.WithTimeout(context.Background(), gsm.config.ShutdownTimeout)
		defer cancel()
		
		// 在单独的goroutine中等待所有连接完成
		done := make(chan struct{})
		go func() {
			gsm.logger.Printf("等待 %d 个活跃连接完成...", atomic.LoadInt64(&gsm.activeConnections))
			gsm.connectionWG.Wait() // 等待所有连接处理完成
			close(done)
		}()
		
		// 等待连接完成或超时
		select {
		case <-done:
			gsm.logger.Printf("所有连接已完成")
		case <-ctx.Done():
			activeConns := atomic.LoadInt64(&gsm.activeConnections)
			inflightReqs := gsm.GetInflightRequests()
			gsm.logger.Printf("关闭超时！仍有 %d 个活跃连接，%d 个进行中请求", activeConns, inflightReqs)
		}
		
		// 打印最终统计信息
		gsm.printFinalStats()
		
		// 标记为完全关闭
		atomic.StoreInt32(&gsm.isClosed, 1)
		gsm.logger.Printf("优雅关闭完成，总耗时: %v", time.Since(gsm.shutdownStartTime))
	})
}

// Wait 等待优雅关闭完成
// 阻塞直到关闭流程完全完成
func (gsm *GracefulShutdownManager) Wait() {
	gsm.shutdownWG.Wait()
}

// printRuntimeSnapshot 打印运行时指标快照
func (gsm *GracefulShutdownManager) printRuntimeSnapshot() {
	uptime := time.Since(gsm.startTime)
	totalConns := atomic.LoadInt64(&gsm.totalConnections)
	activeConns := atomic.LoadInt64(&gsm.activeConnections)
	inflightReqs := gsm.GetInflightRequests()
	
	gsm.logger.Printf("=== 运行时快照 ===")
	gsm.logger.Printf("运行时间: %v", uptime)
	gsm.logger.Printf("总连接数: %d", totalConns)
	gsm.logger.Printf("活跃连接: %d", activeConns)
	gsm.logger.Printf("进行中请求: %d", inflightReqs)
	
	// 如果有可观测性管理器，打印详细指标
	if gsm.config.ObservabilityManager != nil {
		stats := gsm.config.ObservabilityManager.GetStats()
		gsm.logger.Printf("指标收集状态: %+v", stats)
	}
	
	gsm.logger.Printf("==================")
}

// printFinalStats 打印最终统计信息
func (gsm *GracefulShutdownManager) printFinalStats() {
	totalRuntime := time.Since(gsm.startTime)
	shutdownDuration := time.Since(gsm.shutdownStartTime)
	
	gsm.logger.Printf("========== 最终统计信息 ==========")
	gsm.logger.Printf("服务器总运行时间: %v", totalRuntime)
	gsm.logger.Printf("优雅关闭耗时: %v", shutdownDuration)
	gsm.logger.Printf("总处理连接数: %d", atomic.LoadInt64(&gsm.totalConnections))
	gsm.logger.Printf("关闭期间拒绝连接数: %d", atomic.LoadInt64(&gsm.rejectedConnections))
	gsm.logger.Printf("最终活跃连接数: %d", atomic.LoadInt64(&gsm.activeConnections))
	gsm.logger.Printf("最终进行中请求数: %d", gsm.GetInflightRequests())
	
	// 打印指标快照
	if gsm.config.PrintMetricsSnapshot && gsm.config.ObservabilityManager != nil {
		gsm.printMetricsSnapshot()
	}
	
	// 打印慢调用摘要
	if gsm.config.PrintSlowCallSummary && gsm.config.ObservabilityManager != nil {
		gsm.printSlowCallSummary()
	}
	
	gsm.logger.Printf("================================")
}

// printMetricsSnapshot 打印指标快照
func (gsm *GracefulShutdownManager) printMetricsSnapshot() {
	gsm.logger.Printf("--- 指标快照 ---")
	
	stats := gsm.config.ObservabilityManager.GetStats()
	gsm.logger.Printf("可观测性状态: 已启用=%v, 已启动=%v", stats.Enabled, stats.Started)
	
	if stats.MetricsEnabled {
		gsm.logger.Printf("Prometheus指标端口: %d", stats.MetricsPort)
		
		// 尝试获取具体的指标数据
		metrics := gsm.config.ObservabilityManager.GetMetrics()
		if metrics != nil {
			gsm.logger.Printf("指标收集器状态: 正常")
		}
	}
	
	if stats.SlowLogStats != nil {
		gsm.logger.Printf("慢调用统计: 总数=%d, 阈值=%v", 
			stats.SlowLogStats.TotalCalls, 
			stats.SlowLogStats.Threshold)
	}
	
	if stats.PprofStats != nil && stats.PprofEnabled {
		gsm.logger.Printf("性能分析状态: 端口=%d", stats.PprofStats.Port)
	}
}

// printSlowCallSummary 打印慢调用摘要
func (gsm *GracefulShutdownManager) printSlowCallSummary() {
	gsm.logger.Printf("--- 慢调用摘要 ---")
	
	slowLogger := gsm.config.ObservabilityManager.GetSlowLog()
	if slowLogger == nil {
		gsm.logger.Printf("慢调用日志记录器未启用")
		return
	}
	
	stats := slowLogger.GetStats()
	gsm.logger.Printf("慢调用总数: %d", stats.TotalCalls)
	gsm.logger.Printf("慢调用阈值: %v", stats.Threshold)
	gsm.logger.Printf("慢调用数: %d", stats.SlowCalls)
	gsm.logger.Printf("缓存条目数: %d", stats.BufferedEntries)
	
	if stats.TotalCalls > 0 {
		gsm.logger.Printf("建议检查慢调用日志以优化性能")
	} else {
		gsm.logger.Printf("未检测到慢调用，性能表现良好")
	}
}

// ShutdownWithContext 使用指定上下文进行优雅关闭
// 支持自定义的关闭超时和取消逻辑
func (gsm *GracefulShutdownManager) ShutdownWithContext(ctx context.Context) error {
	// 开始关闭流程
	gsm.shutdownOnce.Do(func() {
		gsm.shutdownStartTime = time.Now()
		atomic.StoreInt32(&gsm.isShuttingDown, 1)
		
		gsm.logger.Printf("开始优雅关闭（自定义上下文）")
		
		// 关闭监听器
		if gsm.listener != nil {
			if err := gsm.listener.Close(); err != nil {
				gsm.logger.Printf("关闭监听器失败: %v", err)
			}
		}
		
		// 发送关闭信号
		close(gsm.shutdownChan)
	})
	
	// 等待连接完成或上下文取消
	done := make(chan struct{})
	go func() {
		gsm.connectionWG.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		gsm.logger.Printf("所有连接已完成")
	case <-ctx.Done():
		gsm.logger.Printf("关闭被取消或超时: %v", ctx.Err())
		return ctx.Err()
	}
	
	// 打印最终统计信息
	gsm.printFinalStats()
	
	// 标记为完全关闭
	atomic.StoreInt32(&gsm.isClosed, 1)
	return nil
}

// GetStats 获取当前统计信息
// 返回包含各种计数器和状态的快照
func (gsm *GracefulShutdownManager) GetStats() GracefulShutdownStats {
	return GracefulShutdownStats{
		IsShuttingDown:      gsm.IsShuttingDown(),
		IsClosed:            gsm.IsClosed(),
		TotalConnections:    atomic.LoadInt64(&gsm.totalConnections),
		ActiveConnections:   atomic.LoadInt64(&gsm.activeConnections),
		InflightRequests:    gsm.GetInflightRequests(),
		RejectedConnections: atomic.LoadInt64(&gsm.rejectedConnections),
		Uptime:              time.Since(gsm.startTime),
		ShutdownDuration:    func() time.Duration {
			if gsm.shutdownStartTime.IsZero() {
				return 0
			}
			return time.Since(gsm.shutdownStartTime)
		}(),
	}
}

// GracefulShutdownStats 优雅关闭统计信息
type GracefulShutdownStats struct {
	IsShuttingDown      bool          `json:"is_shutting_down"`      // 是否正在关闭
	IsClosed            bool          `json:"is_closed"`             // 是否已经关闭
	TotalConnections    int64         `json:"total_connections"`     // 总连接数
	ActiveConnections   int64         `json:"active_connections"`    // 活跃连接数
	InflightRequests    int64         `json:"inflight_requests"`     // 进行中请求数
	RejectedConnections int64         `json:"rejected_connections"`  // 拒绝连接数
	Uptime              time.Duration `json:"uptime"`                // 运行时间
	ShutdownDuration    time.Duration `json:"shutdown_duration"`     // 关闭耗时
}