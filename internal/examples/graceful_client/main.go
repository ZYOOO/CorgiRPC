// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 优雅关闭客户端测试示例 - 用于测试服务器优雅关闭功能
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"corgirpc/pkg/corgirpc"
	"corgirpc/internal/examples/shared"
)

func main() {
	fmt.Println("=== CorgiRPC 优雅关闭客户端测试 ===")
	
	// 服务器地址
	serverAddr := "localhost:8080"
	
	log.Printf("🔗 连接到服务器: %s", serverAddr)
	log.Printf("💡 此客户端会持续发送请求，请在另一个终端启动服务器")
	log.Printf("⚡ 启动服务器: go run examples/graceful_shutdown_example.go")
	log.Printf("🛑 然后发送 Ctrl+C 信号测试优雅关闭")
	
	// 等待用户确认
	fmt.Println("\n按 Enter 键开始客户端测试...")
	fmt.Scanln()
	
	// 创建多个并发客户端连接
	const clientCount = 5
	var wg sync.WaitGroup
	
	for i := 0; i < clientCount; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()
			runClient(clientID, serverAddr)
		}(i)
	}
	
	// 等待所有客户端完成
	wg.Wait()
	
	fmt.Println("🎉 所有客户端测试完成")
}

// runClient 运行单个客户端
func runClient(clientID int, serverAddr string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("⚠️  客户端 %d panic恢复: %v", clientID, r)
		}
	}()
	
	// 尝试连接到服务器，带重试机制
	var client *corgirpc.Client
	var err error
	
	for retries := 0; retries < 10; retries++ {
		client, err = corgirpc.Dial("tcp", serverAddr)
		if err == nil {
			break
		}
		
		log.Printf("⏳ 客户端 %d 连接失败，%d秒后重试: %v", clientID, retries+1, err)
		time.Sleep(time.Duration(retries+1) * time.Second)
	}
	
	if err != nil {
		log.Printf("❌ 客户端 %d 连接最终失败: %v", clientID, err)
		return
	}
	
	defer func() {
		client.Close()
		log.Printf("🔌 客户端 %d 连接已关闭", clientID)
	}()
	
	log.Printf("✅ 客户端 %d 连接成功", clientID)
	
	// 开始发送请求
	requestCount := 0
	successCount := 0
	errorCount := 0
	
	for {
		requestCount++
		
		// 每隔一段时间输出统计信息
		if requestCount%10 == 0 {
			log.Printf("📊 客户端 %d 统计: 请求 %d, 成功 %d, 失败 %d", 
				clientID, requestCount, successCount, errorCount)
		}
		
		// 随机选择操作类型
		var err error
		switch rand.Intn(5) {
		case 0, 1:
			// 获取用户（高频操作）
			err = callGetUser(client, clientID, requestCount)
		case 2:
			// 创建用户
			err = callCreateUser(client, clientID, requestCount)
		case 3:
			// 列出用户
			err = callListUsers(client, clientID)
		case 4:
			// 长时间任务（低频，用于测试优雅关闭）
			if rand.Float32() < 0.05 { // 5%概率
				err = callLongRunningTask(client, clientID)
			} else {
				continue // 跳过这次请求
			}
		}
		
		if err != nil {
			errorCount++
			log.Printf("❌ 客户端 %d 请求 %d 失败: %v", clientID, requestCount, err)
			
			// 检查是否是连接错误
			if isConnectionError(err) {
				log.Printf("🔌 客户端 %d 连接断开，结束测试", clientID)
				break
			}
		} else {
			successCount++
		}
		
		// 随机间隔（500ms - 3s）
		interval := time.Duration(rand.Intn(2500)+500) * time.Millisecond
		time.Sleep(interval)
	}
	
	log.Printf("📈 客户端 %d 最终统计: 请求 %d, 成功 %d, 失败 %d", 
		clientID, requestCount, successCount, errorCount)
}

// callGetUser 调用获取用户接口
func callGetUser(client *corgirpc.Client, clientID, requestCount int) error {
	args := shared.GetUserArgs{
		UserID: fmt.Sprintf("client%d_req%d", clientID, requestCount),
	}
	var reply shared.User
	
	start := time.Now()
	err := client.Call(context.Background(), "UserService.GetUser", &args, &reply)
	duration := time.Since(start)
	
	if err == nil {
		log.Printf("📱 客户端 %d GetUser 成功: %s (耗时: %v)", clientID, reply.Username, duration)
	}
	
	return err
}

// callCreateUser 调用创建用户接口
func callCreateUser(client *corgirpc.Client, clientID, requestCount int) error {
	args := shared.CreateUserArgs{
		Username: fmt.Sprintf("client%d_user%d_%d", clientID, requestCount, time.Now().Unix()),
		Email:    fmt.Sprintf("client%d_user%d@example.com", clientID, requestCount),
	}
	var reply shared.User
	
	start := time.Now()
	err := client.Call(context.Background(), "UserService.CreateUser", &args, &reply)
	duration := time.Since(start)
	
	if err == nil {
		log.Printf("📱 客户端 %d CreateUser 成功: %s (耗时: %v)", clientID, reply.ID, duration)
	}
	
	return err
}

// callListUsers 调用列出用户接口
func callListUsers(client *corgirpc.Client, clientID int) error {
	args := shared.ListUsersArgs{
		Limit:  rand.Intn(20) + 5, // 5-25个用户
		Offset: rand.Intn(50),      // 随机偏移
	}
	var reply []shared.User
	
	start := time.Now()
	err := client.Call(context.Background(), "UserService.ListUsers", &args, &reply)
	duration := time.Since(start)
	
	if err == nil {
		log.Printf("📱 客户端 %d ListUsers 成功: %d 个用户 (耗时: %v)", clientID, len(reply), duration)
	}
	
	return err
}

// callLongRunningTask 调用长时间任务接口
func callLongRunningTask(client *corgirpc.Client, clientID int) error {
	args := struct{}{}
	var reply string
	
	log.Printf("🔄 客户端 %d 开始长时间任务...", clientID)
	start := time.Now()
	
	err := client.Call(context.Background(), "UserService.LongRunningTask", &args, &reply)
	duration := time.Since(start)
	
	if err == nil {
		log.Printf("✅ 客户端 %d 长时间任务完成: %s (总耗时: %v)", clientID, reply, duration)
	} else {
		log.Printf("❌ 客户端 %d 长时间任务失败 (耗时: %v): %v", clientID, duration, err)
	}
	
	return err
}

// isConnectionError 检查是否为连接错误
func isConnectionError(err error) bool {
	if err == nil {
		return false
	}
	
	errorStr := err.Error()
	
	// 检查常见的连接错误
	connectionErrors := []string{
		"connection refused",
		"broken pipe",
		"connection reset",
		"EOF",
		"use of closed network connection",
		"connection closed",
	}
	
	for _, connErr := range connectionErrors {
		if contains(errorStr, connErr) {
			return true
		}
	}
	
	return false
}

// contains 检查字符串是否包含子字符串（简单实现）
func contains(str, substr string) bool {
	return len(str) >= len(substr) && (substr == "" || 
		(len(str) > 0 && (str[:len(substr)] == substr || 
		len(str) > len(substr) && contains(str[1:], substr))))
}