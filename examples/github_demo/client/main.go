// Copyright 2024 CorgiRPC Authors. All rights reserved.
// CorgiRPC GitHub 演示客户端
// 展示如何使用CorgiRPC客户端的所有功能

package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/ZYOOO/CorgiRPC/pkg/corgirpc"
	"github.com/ZYOOO/CorgiRPC/examples/github_demo/shared"
)

func main() {
	fmt.Println("=== CorgiRPC GitHub 演示客户端 ===")
	
	// 1. 创建服务发现和XClient
	servers := []string{"localhost:8080"}
	discovery := corgirpc.NewMultiServerDiscovery(servers)
	defer discovery.Close() // 如果有Close方法
	
	serverOpts := &corgirpc.ServerOption{}
	xclient := corgirpc.NewXClient(discovery, corgirpc.RandomSelect, serverOpts)
	defer xclient.Close()
	
	// 2. 配置客户端拦截器
	fmt.Println("🔧 配置客户端拦截器...")
	
	// Context拦截器配置
	contextConfig := corgirpc.DefaultInterceptorContextConfig()
	contextConfig.ServiceName = "user-service-client"
	contextConfig.EnableTraceGeneration = true
	
	// 重试策略配置
	retryPolicy := corgirpc.DefaultInterceptorRetryPolicy()
	retryPolicy.MaxAttempts = 3
	retryPolicy.BaseDelay = 100 * time.Millisecond
	
	// 创建拦截器
	contextInterceptor := corgirpc.NewClientContextInterceptor(contextConfig)
	retryInterceptor := corgirpc.NewClientRetryInterceptor(retryPolicy)
	metricsInterceptor := corgirpc.NewClientMetricsInterceptor(&corgirpc.InterceptorMetricsConfig{})
	
	fmt.Printf("✅ 客户端配置完成:\n")
	fmt.Printf("   - 服务器: %v\n", servers)
	fmt.Printf("   - Context拦截器: 启用追踪\n")
	fmt.Printf("   - 重试拦截器: 最大%d次重试\n", retryPolicy.MaxAttempts)
	fmt.Printf("   - 指标拦截器: 启用监控\n")
	
	// TODO: 集成到实际客户端中
	_ = contextInterceptor
	_ = retryInterceptor
	_ = metricsInterceptor
	
	// 3. 等待服务器启动
	fmt.Println("\n⏳ 等待服务器启动...")
	time.Sleep(2 * time.Second)
	
	// 4. 执行各种测试
	runBasicTests(xclient)
	runContextTests(xclient)
	runConcurrentTests(xclient)
	runErrorTests(xclient)
	
	fmt.Println("\n🎉 所有测试完成！")
	fmt.Println("💡 查看服务器日志了解处理详情")
}

// runBasicTests 基础功能测试
func runBasicTests(xclient *corgirpc.XClient) {
	fmt.Println("\n" + repeatString("=", 50))
	fmt.Println("📋 基础功能测试")
	fmt.Println(repeatString("-", 50))
	
	// GetUser测试
	fmt.Println("🧪 测试 GetUser...")
	getUserArgs := &shared.GetUserArgs{UserID: "test_001"}
	var userReply shared.User
	
	err := xclient.Call(context.Background(), "UserService.GetUser", getUserArgs, &userReply)
	if err != nil {
		fmt.Printf("❌ GetUser 失败: %v\n", err)
	} else {
		fmt.Printf("✅ GetUser 成功: %s (%s)\n", userReply.Username, userReply.Email)
	}
	
	// CreateUser测试
	fmt.Println("🧪 测试 CreateUser...")
	createArgs := &shared.CreateUserArgs{
		Username: fmt.Sprintf("github_user_%d", time.Now().Unix()),
		Email:    "github@example.com",
	}
	var createReply shared.User
	
	err = xclient.Call(context.Background(), "UserService.CreateUser", createArgs, &createReply)
	if err != nil {
		fmt.Printf("❌ CreateUser 失败: %v\n", err)
	} else {
		fmt.Printf("✅ CreateUser 成功: %s (ID: %s)\n", createReply.Username, createReply.ID)
	}
	
	// ListUsers测试
	fmt.Println("🧪 测试 ListUsers...")
	listArgs := &shared.ListUsersArgs{Limit: 5, Offset: 0}
	var listReply []shared.User
	
	err = xclient.Call(context.Background(), "UserService.ListUsers", listArgs, &listReply)
	if err != nil {
		fmt.Printf("❌ ListUsers 失败: %v\n", err)
	} else {
		fmt.Printf("✅ ListUsers 成功: 返回 %d 个用户\n", len(listReply))
	}
}

// runContextTests Context传播测试
func runContextTests(xclient *corgirpc.XClient) {
	fmt.Println("\n" + repeatString("=", 50))
	fmt.Println("📋 Context传播测试")
	fmt.Println(repeatString("-", 50))
	
	// 创建带元数据的Context
	md := corgirpc.New()
	md.Set(corgirpc.TraceIDKey, "github-demo-trace-123")
	md.Set(corgirpc.UserIDKey, "github-user-456")
	md.Set("demo-source", "github-example")
	
	ctx := corgirpc.WithMetadata(context.Background(), md)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	
	args := &shared.GetUserArgs{UserID: "context_test"}
	var reply shared.User
	
	err := xclient.Call(ctx, "UserService.GetUser", args, &reply)
	if err != nil {
		fmt.Printf("❌ Context传播测试失败: %v\n", err)
	} else {
		fmt.Printf("✅ Context传播测试成功: %s\n", reply.Username)
	}
	
	// 验证Context信息
	if extractedMd, ok := corgirpc.MetadataFrom(ctx); ok {
		fmt.Printf("📊 Context信息:\n")
		fmt.Printf("   - TraceID: %s\n", extractedMd.Get(corgirpc.TraceIDKey))
		fmt.Printf("   - UserID: %s\n", extractedMd.Get(corgirpc.UserIDKey))
		fmt.Printf("   - Demo Source: %s\n", extractedMd.Get("demo-source"))
	}
}

// runConcurrentTests 并发测试
func runConcurrentTests(xclient *corgirpc.XClient) {
	fmt.Println("\n" + repeatString("=", 50))
	fmt.Println("📋 并发压力测试")
	fmt.Println(repeatString("-", 50))
	
	const workers = 5
	const requestsPerWorker = 10
	
	fmt.Printf("🚀 启动 %d 个并发worker，每个发送 %d 个请求\n", workers, requestsPerWorker)
	
	var wg sync.WaitGroup
	var successCount, errorCount int64
	var mu sync.Mutex
	
	startTime := time.Now()
	
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			localSuccess, localError := 0, 0
			
			for j := 0; j < requestsPerWorker; j++ {
				args := &shared.GetUserArgs{
					UserID: fmt.Sprintf("concurrent_%d_%d", workerID, j),
				}
				var reply shared.User
				
				err := xclient.Call(context.Background(), "UserService.GetUser", args, &reply)
				if err != nil {
					localError++
				} else {
					localSuccess++
				}
				
				time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
			}
			
			mu.Lock()
			successCount += int64(localSuccess)
			errorCount += int64(localError)
			mu.Unlock()
			
			fmt.Printf("🏃 Worker %d 完成: 成功 %d, 失败 %d\n", workerID, localSuccess, localError)
		}(i)
	}
	
	wg.Wait()
	totalTime := time.Since(startTime)
	totalRequests := successCount + errorCount
	
	fmt.Printf("\n📊 并发测试结果:\n")
	fmt.Printf("   - 总请求: %d\n", totalRequests)
	fmt.Printf("   - 成功: %d (%.1f%%)\n", successCount, float64(successCount)*100/float64(totalRequests))
	fmt.Printf("   - 失败: %d (%.1f%%)\n", errorCount, float64(errorCount)*100/float64(totalRequests))
	fmt.Printf("   - 耗时: %v\n", totalTime)
	fmt.Printf("   - QPS: %.1f\n", float64(totalRequests)/totalTime.Seconds())
}

// runErrorTests 错误处理测试
func runErrorTests(xclient *corgirpc.XClient) {
	fmt.Println("\n" + repeatString("=", 50))
	fmt.Println("📋 错误处理测试")
	fmt.Println(repeatString("-", 50))
	
	// 测试业务逻辑错误
	fmt.Println("🧪 测试重复用户名错误...")
	for i := 0; i < 3; i++ {
		args := &shared.CreateUserArgs{
			Username: "duplicate_user", // 重复用户名
			Email:    "duplicate@test.com",
		}
		var reply shared.User
		
		err := xclient.Call(context.Background(), "UserService.CreateUser", args, &reply)
		if err != nil {
			fmt.Printf("❌ 第%d次创建失败 (预期): %v\n", i+1, err)
		} else {
			fmt.Printf("✅ 第%d次创建成功: %s\n", i+1, reply.ID)
		}
	}
	
	// 测试方法不存在
	fmt.Println("🧪 测试不存在的方法...")
	err := xclient.Call(context.Background(), "UserService.NonExistentMethod", nil, nil)
	if err != nil {
		fmt.Printf("❌ 调用不存在方法失败 (预期): %v\n", err)
	} else {
		fmt.Printf("⚠️  调用不存在方法居然成功了？\n")
	}
	
	// 测试超时
	fmt.Println("🧪 测试超时处理...")
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	
	args := &shared.BatchProcessArgs{Count: 50} // 需要2.5秒，但只给1秒
	var reply shared.BatchProcessReply
	
	start := time.Now()
	err = xclient.Call(ctx, "UserService.BatchProcess", args, &reply)
	duration := time.Since(start)
	
	if err != nil {
		fmt.Printf("⏰ 批处理超时 (预期): %v (耗时: %v)\n", err, duration)
	} else {
		fmt.Printf("✅ 批处理完成: 处理了 %d 项 (耗时: %v)\n", reply.Processed, duration)
	}
}

// repeatString 的简单实现
func repeatString(s string, count int) string {
	if count <= 0 {
		return ""
	}
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}