// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 拦截器示例 - 演示基本的拦截器功能
package main

import (
	"fmt"
	"log"
	"net"
	"time"

	"corgirpc/pkg/corgirpc"
	"corgirpc/internal/examples/shared"
)

// 示例服务：简化版用户服务
type UserService struct {
	users map[string]*shared.User
}

// GetUser 获取用户信息
func (s *UserService) GetUser(args *shared.GetUserArgs, reply *shared.User) error {
	time.Sleep(50 * time.Millisecond) // 模拟处理时间
	
	*reply = shared.User{
		ID:       args.UserID,
		Username: fmt.Sprintf("user_%s", args.UserID),
		Email:    fmt.Sprintf("user_%s@example.com", args.UserID),
		CreateAt: time.Now(),
	}
	
	log.Printf("✅ 获取用户成功: %s", args.UserID)
	return nil
}

func main() {
	fmt.Println("=== CorgiRPC 拦截器示例 ===")
	
	// 创建服务器
	server := corgirpc.NewServer()
	
	// 注册服务
	userService := &UserService{
		users: make(map[string]*shared.User),
	}
	
	err := server.Register(userService)
	if err != nil {
		log.Fatalf("注册服务失败: %v", err)
	}
	
	// 监听端口
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("监听失败: %v", err)
	}
	defer listener.Close()
	
	log.Println("🚀 服务器启动成功，监听地址: :8080")
	log.Println("📝 可以运行客户端示例来测试")
	
	// 启动服务
	server.Accept(listener)
}