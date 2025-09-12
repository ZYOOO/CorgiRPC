// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 优雅关闭使用示例 - 演示如何使用CorgiRPC的优雅关闭功能
package main

import (
	"fmt"
	"log"
	"math/rand"
	"net"
	"time"

	"corgirpc/pkg/corgirpc"
	"corgirpc/internal/examples/shared"
)

// 示例服务：用户服务
// 模拟一个用户管理服务，包含各种操作
type UserService struct {
	users map[string]*shared.User
}

// GetUser 获取用户信息
// 模拟可能的慢调用：10%概率耗时较长
func (s *UserService) GetUser(args *shared.GetUserArgs, reply *shared.User) error {
	// 随机延迟模拟真实的数据库查询
	delay := time.Duration(rand.Intn(200)) * time.Millisecond
	if rand.Float32() < 0.1 {
		// 10%概率的慢调用
		delay = time.Duration(rand.Intn(2000)+1000) * time.Millisecond
	}
	time.Sleep(delay)
	
	// 模拟用户数据
	*reply = shared.User{
		ID:       args.UserID,
		Username: fmt.Sprintf("user_%s", args.UserID),
		Email:    fmt.Sprintf("user_%s@example.com", args.UserID),
		CreateAt: time.Now().Add(-time.Duration(rand.Intn(365*24)) * time.Hour),
	}
	
	log.Printf("✅ 获取用户成功: %s (耗时: %v)", args.UserID, delay)
	return nil
}

// CreateUser 创建用户
// 模拟可能的长时间操作
func (s *UserService) CreateUser(args *shared.CreateUserArgs, reply *shared.User) error {
	// 模拟数据验证和数据库写入
	delay := time.Duration(rand.Intn(300)) * time.Millisecond
	time.Sleep(delay)
	
	// 3%概率返回错误（用户名已存在等）
	if rand.Float32() < 0.03 {
		return fmt.Errorf("用户名 %s 已存在", args.Username)
	}
	
	// 创建新用户
	userID := fmt.Sprintf("u_%d", rand.Int63())
	*reply = shared.User{
		ID:       userID,
		Username: args.Username,
		Email:    args.Email,
		CreateAt: time.Now(),
	}
	
	log.Printf("✅ 创建用户成功: %s (耗时: %v)", userID, delay)
	return nil
}

// ListUsers 列出用户
func (s *UserService) ListUsers(args *shared.ListUsersArgs, reply *[]shared.User) error {
	delay := time.Duration(rand.Intn(150)) * time.Millisecond
	time.Sleep(delay)
	
	// 模拟返回用户列表
	*reply = []shared.User{
		{ID: "1", Username: "alice", Email: "alice@example.com", CreateAt: time.Now().Add(-24 * time.Hour)},
		{ID: "2", Username: "bob", Email: "bob@example.com", CreateAt: time.Now().Add(-48 * time.Hour)},
		{ID: "3", Username: "charlie", Email: "charlie@example.com", CreateAt: time.Now().Add(-72 * time.Hour)},
	}
	
	log.Printf("✅ 列出用户成功，返回 %d 个用户 (耗时: %v)", len(*reply), delay)
	return nil
}

// LongRunningTask 长时间运行的任务
// 用于测试优雅关闭时的长时间任务处理
func (s *UserService) LongRunningTask(args *struct{}, reply *string) error {
	log.Printf("🔄 开始长时间任务...")
	
	// 模拟5-15秒的长时间任务
	duration := time.Duration(rand.Intn(10)+5) * time.Second
	
	// 分步骤执行，每秒检查一次
	start := time.Now()
	for time.Since(start) < duration {
		time.Sleep(1 * time.Second)
		elapsed := time.Since(start)
		log.Printf("🔄 长时间任务进行中... %.1f%%", float64(elapsed)/float64(duration)*100)
	}
	
	*reply = fmt.Sprintf("长时间任务完成，总耗时: %v", duration)
	log.Printf("✅ 长时间任务完成: %v", duration)
	return nil
}

func main() {
	fmt.Println("=== CorgiRPC 优雅关闭示例 ===")
	
	// 创建服务器
	server := corgirpc.NewServer()
	
	// 注册服务
	userService := &UserService{
		users: make(map[string]*shared.User),
	}
	
	err := server.Register(userService)
	if err != nil {
		log.Fatalf("❌ 注册服务失败: %v", err)
	}
	
	// 监听端口
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("❌ 监听失败: %v", err)
	}
	defer listener.Close()
	
	log.Println("🚀 服务器启动成功，监听地址: :8080")
	log.Println("💡 请在另一个终端运行客户端测试:")
	log.Println("   go run ../graceful_client/main.go")
	log.Println("🛑 发送 Ctrl+C 信号测试优雅关闭")
	
	// 启动服务
	server.Accept(listener)
}