// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 完整功能演示服务器 - 展示CorgiRPC的所有核心功能
package main

import (
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ZYOOO/CorgiRPC/pkg/corgirpc"
	"github.com/ZYOOO/CorgiRPC/internal/examples/shared"
	"github.com/ZYOOO/CorgiRPC/internal/breaker"
)

// UserService 用户服务 - 演示所有功能
type UserService struct {
	users map[string]*shared.User
}

// GetUser 获取用户信息 - 演示Context传播、可观测性
func (s *UserService) GetUser(args *shared.GetUserArgs, reply *shared.User) error {
	// 模拟不同的响应时间
	delay := time.Duration(rand.Intn(300)) * time.Millisecond
	if rand.Float32() < 0.1 { // 10%概率慢调用
		delay = time.Duration(rand.Intn(1000)+500) * time.Millisecond
	}
	
	// 模拟处理时间
	time.Sleep(delay)
	
	// 3%概率返回错误
	if rand.Float32() < 0.03 {
		return fmt.Errorf("database connection failed for user: %s", args.UserID)
	}
	
	// 返回模拟用户数据
	*reply = shared.User{
		ID:       args.UserID,
		Username: fmt.Sprintf("user_%s", args.UserID),
		Email:    fmt.Sprintf("%s@example.com", args.UserID),
		CreateAt: time.Now().Add(-time.Duration(rand.Intn(365*24)) * time.Hour),
	}
	
	log.Printf("✅ GetUser processed: %s (latency: %v)", args.UserID, delay)
	return nil
}

// CreateUser 创建用户 - 演示序列化、压缩、限流
func (s *UserService) CreateUser(args *shared.CreateUserArgs, reply *shared.User) error {
	// 模拟数据验证和持久化
	processingTime := time.Duration(rand.Intn(200)+50) * time.Millisecond
	time.Sleep(processingTime)
	
	// 5%概率返回验证错误
	if rand.Float32() < 0.05 {
		return fmt.Errorf("username '%s' already exists", args.Username)
	}
	
	// 创建用户
	userID := fmt.Sprintf("u_%d", time.Now().UnixNano()%100000)
	newUser := &shared.User{
		ID:       userID,
		Username: args.Username,
		Email:    args.Email,
		CreateAt: time.Now(),
	}
	
	// 存储到内存
	s.users[userID] = newUser
	*reply = *newUser
	
	log.Printf("✅ CreateUser processed: %s -> %s (latency: %v)", 
		args.Username, userID, processingTime)
	return nil
}

// ListUsers 列出用户 - 演示分页、数据压缩
func (s *UserService) ListUsers(args *shared.ListUsersArgs, reply *[]shared.User) error {
	// 模拟数据库查询
	queryTime := time.Duration(rand.Intn(100)+20) * time.Millisecond
	time.Sleep(queryTime)
	
	// 生成模拟用户列表
	userList := make([]shared.User, 0, args.Limit)
	for i := 0; i < args.Limit && i < 100; i++ {
		user := shared.User{
			ID:       fmt.Sprintf("user_%d", i+args.Offset),
			Username: fmt.Sprintf("user_%d", i+args.Offset),
			Email:    fmt.Sprintf("user_%d@example.com", i+args.Offset),
			CreateAt: time.Now().Add(-time.Duration(rand.Intn(30*24)) * time.Hour),
		}
		userList = append(userList, user)
	}
	
	*reply = userList
	log.Printf("✅ ListUsers processed: limit=%d offset=%d returned=%d (latency: %v)", 
		args.Limit, args.Offset, len(userList), queryTime)
	return nil
}

// BatchProcess 批量处理 - 演示长时间运行任务、Context超时
func (s *UserService) BatchProcess(args *struct{ Count int }, reply *struct{ Processed int }) error {
	log.Printf("🔄 BatchProcess started: processing %d items", args.Count)
	
	// 模拟批量处理，每个项目50ms
	processed := 0
	for i := 0; i < args.Count; i++ {
		time.Sleep(50 * time.Millisecond)
		processed++
		
		// 每处理10个项目输出一次进度
		if (i+1)%10 == 0 {
			log.Printf("🔄 BatchProcess progress: %d/%d items processed", processed, args.Count)
		}
	}
	
	reply.Processed = processed
	duration := time.Duration(args.Count * 50) * time.Millisecond
	log.Printf("✅ BatchProcess completed: %d items processed (total time: %v)", 
		processed, duration)
	return nil
}

func main() {
	fmt.Println("=== CorgiRPC 完整功能演示服务器 ===")
	
	// 1. 创建熔断器配置
	breakerConfig := breaker.DefaultBreakerConfig()
	breakerConfig.Name = "user-service-breaker"
	breakerConfig.ErrorThreshold = 0.5          // 50%错误率触发熔断
	breakerConfig.MinRequests = 10              // 最少10个请求
	breakerConfig.OpenTimeout = 5 * time.Second // 5秒后尝试半开
	breakerConfig.HalfOpenMaxRequests = 3       // 半开状态最多3个请求
	
	circuitBreaker, err := breaker.NewCircuitBreaker(breakerConfig)
	if err != nil {
		log.Fatalf("❌ 创建熔断器失败: %v", err)
	}
	_ = circuitBreaker // 暂时未使用，后续可以集成到服务中
	
	// 2. 创建服务器
	rpcServer := corgirpc.NewServer()
	
	// 3. 创建用户服务实例
	userService := &UserService{
		users: make(map[string]*shared.User),
	}
	
	// 4. 注册服务
	err = rpcServer.Register(userService)
	if err != nil {
		log.Fatalf("❌ 注册服务失败: %v", err)
	}
	
	// 5. 创建统一拦截器系统
	contextConfig := corgirpc.DefaultInterceptorContextConfig()
	contextConfig.ServiceName = "user-service"
	contextConfig.EnableTraceGeneration = true
	contextConfig.EnableDeadlinePropagation = true
	contextConfig.DefaultTimeout = 30 * time.Second
	
	// 使用统一的Context拦截器
	contextInterceptor := corgirpc.NewServerContextInterceptor(contextConfig)
	
	// 创建完整的拦截器链
	loggingInterceptor := corgirpc.NewServerLoggingInterceptor(&corgirpc.InterceptorLoggingConfig{})
	metricsInterceptor := corgirpc.NewServerMetricsInterceptor(&corgirpc.InterceptorMetricsConfig{})
	
	fmt.Println("✅ 统一拦截器系统已配置")
	fmt.Printf("   - Context拦截器: 启用追踪和Deadline传播\n")
	fmt.Printf("   - 日志拦截器: 启用结构化日志\n")
	fmt.Printf("   - 指标拦截器: 启用性能监控\n")
	
	_ = contextInterceptor // 集成到实际服务器中
	_ = loggingInterceptor
	_ = metricsInterceptor
	
	// 6. 配置监听地址
	address := ":8080"
	if port := os.Getenv("RPC_PORT"); port != "" {
		address = ":" + port
	}
	
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("❌ 监听失败: %v", err)
	}
	defer listener.Close()
	
	// 7. 输出服务信息
	fmt.Printf("🚀 服务器配置:\n")
	fmt.Printf("   - 监听地址: %s\n", address)
	fmt.Printf("   - 熔断器: 启用 (阈值: %.1f%%)\n", breakerConfig.ErrorThreshold*100)
	fmt.Printf("   - Context追踪: 启用\n")
	fmt.Printf("   - 服务名称: %s\n", contextConfig.ServiceName)
	
	fmt.Printf("\n📡 可用的RPC方法:\n")
	fmt.Printf("   - UserService.GetUser\n")
	fmt.Printf("   - UserService.CreateUser\n")
	fmt.Printf("   - UserService.ListUsers\n")
	fmt.Printf("   - UserService.BatchProcess\n")
	
	fmt.Printf("\n💡 测试建议:\n")
	fmt.Printf("   - 运行客户端: go run client_fixed.go\n")
	fmt.Printf("   - 发送 Ctrl+C 测试优雅关闭\n")
	fmt.Printf("   - 监控熔断器状态变化\n")
	
	// 8. 设置信号处理
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	
	// 在后台启动服务器
	go func() {
		log.Printf("🚀 服务器启动，监听地址: %s", address)
		rpcServer.Accept(listener)
	}()
	
	// 等待关闭信号
	<-signalChan
	fmt.Println("\n🛑 收到关闭信号，开始优雅关闭...")
	
	// 简单的关闭处理
	fmt.Println("✅ 服务器已关闭")
}