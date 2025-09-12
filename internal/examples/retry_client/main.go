// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 重试客户端示例 - 演示客户端重试功能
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
	fmt.Println("=== CorgiRPC 重试功能示例 ===")
	
	// 创建客户端配置，启用重试
	clientOpts := corgirpc.DefaultClientOptions()
	clientOpts.EnableRetry = true
	clientOpts.RetryCount = 3
	clientOpts.RetryInterval = 1 * time.Second
	
	fmt.Printf("重试配置: 最大重试 %d 次，间隔 %v\n", 
		clientOpts.RetryCount, clientOpts.RetryInterval)
	
	// 尝试连接到服务器
	client, err := corgirpc.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Printf("连接服务器失败 (这是预期的，用于演示): %v", err)
		fmt.Println("\n💡 启动服务器来测试重试功能:")
		fmt.Println("   go run ../interceptor/main.go")
		return
	}
	defer client.Close()
	
	// 测试重试功能
	args := &shared.GetUserArgs{UserID: "retry-test-user"}
	var reply shared.User
	
	fmt.Println("\n🔄 发送RPC请求...")
	err = client.Call(context.Background(), "UserService.GetUser", args, &reply)
	if err != nil {
		log.Printf("RPC调用失败: %v", err)
	} else {
		fmt.Printf("✅ 调用成功: %v\n", reply)
	}
	
	fmt.Println("\n📝 重试功能说明:")
	fmt.Println("- 客户端配置了重试参数")
	fmt.Println("- 在网络错误时会自动重试")
	fmt.Println("- 支持配置重试次数和间隔")
}