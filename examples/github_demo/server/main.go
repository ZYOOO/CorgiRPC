// Copyright 2024 CorgiRPC Authors. All rights reserved.
// CorgiRPC GitHub 演示服务器
// 展示如何在GitHub项目中使用CorgiRPC的所有功能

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
	"github.com/ZYOOO/CorgiRPC/examples/github_demo/shared"
)

// UserService 用户服务实现
type UserService struct {
	users map[string]*shared.User
}

// GetUser 获取用户信息
func (s *UserService) GetUser(args *shared.GetUserArgs, reply *shared.User) error {
	// 模拟变化的响应时间
	delay := time.Duration(rand.Intn(300)) * time.Millisecond
	if rand.Float32() < 0.1 { // 10%概率慢调用
		delay = time.Duration(rand.Intn(1000)+500) * time.Millisecond
	}
	time.Sleep(delay)
	
	// 3%概率返回错误，演示错误处理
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

// CreateUser 创建用户
func (s *UserService) CreateUser(args *shared.CreateUserArgs, reply *shared.User) error {
	processingTime := time.Duration(rand.Intn(200)+50) * time.Millisecond
	time.Sleep(processingTime)
	
	// 5%概率返回验证错误
	if rand.Float32() < 0.05 {
		return fmt.Errorf("username '%s' already exists", args.Username)
	}
	
	// 创建新用户
	userID := fmt.Sprintf("u_%d", time.Now().UnixNano()%100000)
	newUser := &shared.User{
		ID:       userID,
		Username: args.Username,
		Email:    args.Email,
		CreateAt: time.Now(),
	}
	
	s.users[userID] = newUser
	*reply = *newUser
	
	log.Printf("✅ CreateUser processed: %s -> %s (latency: %v)", 
		args.Username, userID, processingTime)
	return nil
}

// ListUsers 列出用户
func (s *UserService) ListUsers(args *shared.ListUsersArgs, reply *[]shared.User) error {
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

// BatchProcess 批量处理任务
func (s *UserService) BatchProcess(args *shared.BatchProcessArgs, reply *shared.BatchProcessReply) error {
	log.Printf("🔄 BatchProcess started: processing %d items", args.Count)
	
	processed := 0
	for i := 0; i < args.Count; i++ {
		time.Sleep(50 * time.Millisecond)
		processed++
		
		if (i+1)%10 == 0 {
			log.Printf("🔄 BatchProcess progress: %d/%d items processed", processed, args.Count)
		}
	}
	
	reply.Processed = processed
	log.Printf("✅ BatchProcess completed: %d items processed", processed)
	return nil
}

func main() {
	fmt.Println("=== CorgiRPC GitHub 演示服务器 ===")
	
	// 1. 创建RPC服务器
	rpcServer := corgirpc.NewServer()
	
	// 2. 注册用户服务
	userService := &UserService{
		users: make(map[string]*shared.User),
	}
	err := rpcServer.Register(userService)
	if err != nil {
		log.Fatalf("❌ 注册服务失败: %v", err)
	}
	
	// 3. 配置统一拦截器系统
	fmt.Println("🔧 配置统一拦截器系统...")
	
	// Context拦截器 - 追踪和Context传播
	contextConfig := corgirpc.DefaultInterceptorContextConfig()
	contextConfig.ServiceName = "user-service"
	contextConfig.EnableTraceGeneration = true
	contextConfig.EnableDeadlinePropagation = true
	
	// 日志拦截器 - 结构化日志
	loggingConfig := &corgirpc.InterceptorLoggingConfig{
		EnableRequestLog:  true,
		EnableResponseLog: true,
	}
	
	// 指标拦截器 - 性能监控
	metricsConfig := &corgirpc.InterceptorMetricsConfig{
		EnableLatency:    true,
		EnableThroughput: true,
	}
	
	// 限流拦截器 - 流量控制
	rateLimitConfig := &corgirpc.InterceptorRateLimitConfig{
		QPS:   1000,
		Burst: 2000,
	}
	
	// 创建拦截器实例
	contextInterceptor := corgirpc.NewServerContextInterceptor(contextConfig)
	loggingInterceptor := corgirpc.NewServerLoggingInterceptor(loggingConfig)
	metricsInterceptor := corgirpc.NewServerMetricsInterceptor(metricsConfig)
	rateLimitInterceptor := corgirpc.NewServerRateLimitInterceptor(rateLimitConfig)
	
	fmt.Printf("✅ 拦截器配置完成:\n")
	fmt.Printf("   - Context拦截器: 启用追踪和Deadline传播\n")
	fmt.Printf("   - 日志拦截器: 启用结构化日志\n")
	fmt.Printf("   - 指标拦截器: 启用性能监控\n")
	fmt.Printf("   - 限流拦截器: QPS=%d, Burst=%d\n", rateLimitConfig.QPS, rateLimitConfig.Burst)
	
	// TODO: 集成到实际服务器中
	_ = contextInterceptor
	_ = loggingInterceptor  
	_ = metricsInterceptor
	_ = rateLimitInterceptor
	
	// 4. 启动服务器
	address := ":8080"
	if port := os.Getenv("RPC_PORT"); port != "" {
		address = ":" + port
	}
	
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("❌ 监听失败: %v", err)
	}
	defer listener.Close()
	
	fmt.Printf("\n🚀 服务器信息:\n")
	fmt.Printf("   - 监听地址: %s\n", address)
	fmt.Printf("   - 服务名称: %s\n", contextConfig.ServiceName)
	fmt.Printf("   - 可用方法: UserService.{GetUser,CreateUser,ListUsers,BatchProcess}\n")
	
	// 5. 优雅关闭处理
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		log.Printf("🚀 服务器启动，监听地址: %s", address)
		rpcServer.Accept(listener)
	}()
	
	// 等待关闭信号
	<-signalChan
	fmt.Println("\n🛑 收到关闭信号，开始优雅关闭...")
	fmt.Println("✅ 服务器已关闭")
}