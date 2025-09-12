// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 简化的测试示例 - 快速验证基本功能
//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"corgirpc/pkg/corgirpc"
	"corgirpc/internal/examples/shared"
)

func main() {
	fmt.Println("=== CorgiRPC 简化功能测试 ===")
	
	// 等待服务器启动
	time.Sleep(2 * time.Second)
	
	// 创建客户端
	client, err := corgirpc.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Close()
	
	fmt.Println("✅ 连接到服务器成功")
	
	// 1. 测试GetUser
	fmt.Println("\n📋 测试 GetUser...")
	args1 := &shared.GetUserArgs{UserID: "simple_test_user"}
	var reply1 shared.User
	
	err = client.Call(context.Background(), "UserService.GetUser", args1, &reply1)
	if err != nil {
		fmt.Printf("❌ GetUser 失败: %v\n", err)
	} else {
		fmt.Printf("✅ GetUser 成功: ID=%s, Username=%s\n", reply1.ID, reply1.Username)
	}
	
	// 2. 测试CreateUser
	fmt.Println("\n📋 测试 CreateUser...")
	args2 := &shared.CreateUserArgs{
		Username: "simple_test_create",
		Email:    "simple@test.com",
	}
	var reply2 shared.User
	
	err = client.Call(context.Background(), "UserService.CreateUser", args2, &reply2)
	if err != nil {
		fmt.Printf("❌ CreateUser 失败: %v\n", err)
	} else {
		fmt.Printf("✅ CreateUser 成功: ID=%s, Username=%s\n", reply2.ID, reply2.Username)
	}
	
	// 3. 测试ListUsers
	fmt.Println("\n📋 测试 ListUsers...")
	args3 := &shared.ListUsersArgs{Limit: 5, Offset: 0}
	var reply3 []shared.User
	
	err = client.Call(context.Background(), "UserService.ListUsers", args3, &reply3)
	if err != nil {
		fmt.Printf("❌ ListUsers 失败: %v\n", err)
	} else {
		fmt.Printf("✅ ListUsers 成功: 返回 %d 个用户\n", len(reply3))
		for i, user := range reply3 {
			if i < 3 { // 只显示前3个
				fmt.Printf("   - %s: %s\n", user.ID, user.Username)
			}
		}
	}
	
	// 4. 测试带超时的Context
	fmt.Println("\n📋 测试 Context超时...")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	
	args4 := &struct{ Count int }{Count: 30} // 1.5秒任务，应该成功
	var reply4 struct{ Processed int }
	
	start := time.Now()
	err = client.Call(ctx, "UserService.BatchProcess", args4, &reply4)
	duration := time.Since(start)
	
	if err != nil {
		fmt.Printf("❌ BatchProcess 失败: %v (耗时: %v)\n", err, duration)
	} else {
		fmt.Printf("✅ BatchProcess 成功: 处理了 %d 个项目 (耗时: %v)\n", reply4.Processed, duration)
	}
	
	fmt.Println("\n🎉 简化测试完成！")
	fmt.Println("💡 运行完整测试: go run client.go")
}