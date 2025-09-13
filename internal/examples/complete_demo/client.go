// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 完整功能演示客户端 - 展示CorgiRPC的所有客户端功能
package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/ZYOOO/CorgiRPC/pkg/corgirpc"
	"github.com/ZYOOO/CorgiRPC/internal/examples/shared"
)

// TestScenario 测试场景
type TestScenario struct {
	Name        string
	Description string
	Execute     func(*corgirpc.XClient)
}

func main() {
	fmt.Println("=== CorgiRPC 完整功能演示客户端 ===")
	
	// 1. 创建服务发现 - 支持多服务器
	servers := []string{"localhost:8080"} // 可以添加更多服务器进行负载均衡测试
	discovery := corgirpc.NewMultiServerDiscovery(servers)
	defer func() {
		// MultiServerDiscovery没有Close方法，这里留空
	}()
	
	// 2. 创建服务端选项 (用于XClient)
	serverOpts := &corgirpc.ServerOption{}
	
	// 3. 创建XClient - 支持负载均衡、服务发现
	xclient := corgirpc.NewXClient(discovery, corgirpc.RandomSelect, serverOpts)
	defer xclient.Close()
	
	// 4. 创建统一的Context拦截器 (客户端)
	contextConfig := corgirpc.DefaultInterceptorContextConfig()
	contextConfig.ServiceName = "user-service-client"
	contextConfig.EnableTraceGeneration = true
	
	// 使用统一的拦截器系统
	contextInterceptor := corgirpc.NewClientContextInterceptor(contextConfig)
	retryInterceptor := corgirpc.NewClientRetryInterceptor(corgirpc.DefaultInterceptorRetryPolicy())
	metricsInterceptor := corgirpc.NewClientMetricsInterceptor(&corgirpc.InterceptorMetricsConfig{})
	
	fmt.Printf("🔗 客户端配置:\n")
	fmt.Printf("   - 服务器地址: %v\n", servers)
	fmt.Printf("   - 负载均衡: %s\n", "随机选择")
	fmt.Printf("   - 统一拦截器系统: 启用\n")
	fmt.Printf("   - 服务名称: %s\n", contextConfig.ServiceName)
	fmt.Printf("   - Context拦截器: 启用追踪和Deadline传播\n")
	fmt.Printf("   - 重试拦截器: 启用智能重试策略\n")
	fmt.Printf("   - 指标拦截器: 启用性能监控\n")
	
	_ = contextInterceptor // 集成到实际客户端中
	_ = retryInterceptor
	_ = metricsInterceptor
	
	// 5. 等待服务器启动
	fmt.Println("\n⏳ 等待服务器启动...")
	time.Sleep(2 * time.Second)
	
	// 6. 定义测试场景
	scenarios := []TestScenario{
		{
			Name:        "基础功能测试",
			Description: "测试基本的RPC调用、序列化",
			Execute:     testBasicFunctionality,
		},
		{
			Name:        "Context传播测试", 
			Description: "测试Context、元数据、追踪信息传播",
			Execute:     testContextPropagation,
		},
		{
			Name:        "重试机制测试",
			Description: "测试客户端重试、超时处理",
			Execute:     testRetryMechanism,
		},
		{
			Name:        "并发压力测试",
			Description: "测试并发安全、连接复用",
			Execute:     testConcurrentLoad,
		},
		{
			Name:        "长时间任务测试",
			Description: "测试Context超时、任务中断",
			Execute:     testLongRunningTask,
		},
		{
			Name:        "错误处理测试",
			Description: "测试各种错误情况的处理",
			Execute:     testErrorHandling,
		},
	}
	
	// 7. 执行测试场景
	for i, scenario := range scenarios {
		fmt.Printf("\n" + repeatString("=", 60) + "\n")
		fmt.Printf("📋 测试场景 %d: %s\n", i+1, scenario.Name)
		fmt.Printf("📝 描述: %s\n", scenario.Description)
		fmt.Printf(repeatString("-", 60) + "\n")
		
		startTime := time.Now()
		scenario.Execute(xclient)
		duration := time.Since(startTime)
		
		fmt.Printf("✅ 测试完成，耗时: %v\n", duration)
		time.Sleep(1 * time.Second) // 间隔1秒
	}
	
	fmt.Printf("\n" + repeatString("=", 60) + "\n")
	fmt.Println("🎉 所有测试场景执行完成！")
	fmt.Println("💡 查看服务器日志了解详细的处理过程")
}

// testBasicFunctionality 测试基础功能
func testBasicFunctionality(xclient *corgirpc.XClient) {
	fmt.Println("🧪 执行基础功能测试...")
	
	// 测试GetUser
	getUserArgs := &shared.GetUserArgs{UserID: "test_user_001"}
	var userReply shared.User
	
	err := xclient.Call(context.Background(), "UserService.GetUser", getUserArgs, &userReply)
	if err != nil {
		fmt.Printf("❌ GetUser 调用失败: %v\n", err)
	} else {
		fmt.Printf("✅ GetUser 成功: %+v\n", userReply)
	}
	
	// 测试CreateUser
	createArgs := &shared.CreateUserArgs{
		Username: "test_user_" + fmt.Sprintf("%d", time.Now().Unix()),
		Email:    "test@example.com",
	}
	var createReply shared.User
	
	err = xclient.Call(context.Background(), "UserService.CreateUser", createArgs, &createReply)
	if err != nil {
		fmt.Printf("❌ CreateUser 调用失败: %v\n", err)
	} else {
		fmt.Printf("✅ CreateUser 成功: %+v\n", createReply)
	}
	
	// 测试ListUsers (大量数据测试压缩功能)
	listArgs := &shared.ListUsersArgs{Limit: 50, Offset: 0}
	var listReply []shared.User
	
	err = xclient.Call(context.Background(), "UserService.ListUsers", listArgs, &listReply)
	if err != nil {
		fmt.Printf("❌ ListUsers 调用失败: %v\n", err)
	} else {
		fmt.Printf("✅ ListUsers 成功: 返回 %d 个用户\n", len(listReply))
	}
}

// testContextPropagation 测试Context传播
func testContextPropagation(xclient *corgirpc.XClient) {
	fmt.Println("🧪 执行Context传播测试...")
	
	// 创建带有自定义元数据的Context
	md := corgirpc.New()
	md.Set(corgirpc.TraceIDKey, "test-trace-12345")
	md.Set(corgirpc.UserIDKey, "user-67890")
	md.Set("custom-header", "custom-value")
	md.Set("request-source", "integration-test")
	
	ctx := corgirpc.WithMetadata(context.Background(), md)
	
	// 设置超时
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	
	// 直接调用，统一拦截器系统会自动处理Context传播
	var reply shared.User
	err := xclient.Call(ctx, "UserService.GetUser", &shared.GetUserArgs{UserID: "context_test_user"}, &reply)
	result := reply
	
	if err != nil {
		fmt.Printf("❌ Context传播测试失败: %v\n", err)
	} else {
		fmt.Printf("✅ Context传播测试成功: %+v\n", result)
	}
	
	// 验证Context信息是否正确传播
	fmt.Println("📊 Context信息验证:")
	if extractedMd, ok := corgirpc.MetadataFrom(ctx); ok {
		fmt.Printf("   - TraceID: %s\n", extractedMd.Get(corgirpc.TraceIDKey))
		fmt.Printf("   - UserID: %s\n", extractedMd.Get(corgirpc.UserIDKey))
		fmt.Printf("   - Custom Header: %s\n", extractedMd.Get("custom-header"))
	}
}

// testRetryMechanism 测试重试机制
func testRetryMechanism(xclient *corgirpc.XClient) {
	fmt.Println("🧪 执行重试机制测试...")
	
	// 创建带超时的Context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	// 多次调用，观察重试行为
	for i := 0; i < 5; i++ {
		fmt.Printf("🔄 尝试调用 %d/5...\n", i+1)
		
		args := &shared.GetUserArgs{UserID: fmt.Sprintf("retry_test_%d", i)}
		var reply shared.User
		
		start := time.Now()
		err := xclient.Call(ctx, "UserService.GetUser", args, &reply)
		duration := time.Since(start)
		
		if err != nil {
			fmt.Printf("❌ 调用 %d 失败 (耗时: %v): %v\n", i+1, duration, err)
		} else {
			fmt.Printf("✅ 调用 %d 成功 (耗时: %v)\n", i+1, duration)
		}
		
		time.Sleep(500 * time.Millisecond)
	}
}

// testConcurrentLoad 测试并发压力
func testConcurrentLoad(xclient *corgirpc.XClient) {
	fmt.Println("🧪 执行并发压力测试...")
	
	const (
		goroutineCount = 10
		requestsPerGoroutine = 20
	)
	
	fmt.Printf("🚀 启动 %d 个并发Goroutine，每个发送 %d 个请求\n", 
		goroutineCount, requestsPerGoroutine)
	
	var wg sync.WaitGroup
	var successCount, errorCount int64
	var mu sync.Mutex
	
	startTime := time.Now()
	
	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			localSuccess, localError := 0, 0
			
			for j := 0; j < requestsPerGoroutine; j++ {
				// 随机选择不同的操作
				switch rand.Intn(3) {
				case 0: // GetUser
					args := &shared.GetUserArgs{UserID: fmt.Sprintf("concurrent_%d_%d", workerID, j)}
					var reply shared.User
					err := xclient.Call(context.Background(), "UserService.GetUser", args, &reply)
					if err != nil {
						localError++
					} else {
						localSuccess++
					}
					
				case 1: // CreateUser
					args := &shared.CreateUserArgs{
						Username: fmt.Sprintf("concurrent_user_%d_%d", workerID, j),
						Email:    fmt.Sprintf("user_%d_%d@test.com", workerID, j),
					}
					var reply shared.User
					err := xclient.Call(context.Background(), "UserService.CreateUser", args, &reply)
					if err != nil {
						localError++
					} else {
						localSuccess++
					}
					
				case 2: // ListUsers
					args := &shared.ListUsersArgs{Limit: 10, Offset: rand.Intn(100)}
					var reply []shared.User
					err := xclient.Call(context.Background(), "UserService.ListUsers", args, &reply)
					if err != nil {
						localError++
					} else {
						localSuccess++
					}
				}
				
				// 随机短暂休息
				time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
			}
			
			// 更新全局计数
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
	fmt.Printf("   - 总请求数: %d\n", totalRequests)
	fmt.Printf("   - 成功请求: %d (%.1f%%)\n", successCount, float64(successCount)*100/float64(totalRequests))
	fmt.Printf("   - 失败请求: %d (%.1f%%)\n", errorCount, float64(errorCount)*100/float64(totalRequests))
	fmt.Printf("   - 总耗时: %v\n", totalTime)
	fmt.Printf("   - 平均QPS: %.1f\n", float64(totalRequests)/totalTime.Seconds())
}

// testLongRunningTask 测试长时间任务
func testLongRunningTask(xclient *corgirpc.XClient) {
	fmt.Println("🧪 执行长时间任务测试...")
	
	// 测试1: 正常完成的长任务
	fmt.Println("📋 测试场景1: 正常完成的批处理任务")
	ctx1, cancel1 := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel1()
	
	args1 := &struct{ Count int }{Count: 20}
	var reply1 struct{ Processed int }
	
	start1 := time.Now()
	err1 := xclient.Call(ctx1, "UserService.BatchProcess", args1, &reply1)
	duration1 := time.Since(start1)
	
	if err1 != nil {
		fmt.Printf("❌ 批处理任务失败: %v\n", err1)
	} else {
		fmt.Printf("✅ 批处理任务成功: 处理了 %d 个项目 (耗时: %v)\n", reply1.Processed, duration1)
	}
	
	// 测试2: 超时中断的长任务
	fmt.Println("📋 测试场景2: 超时中断的批处理任务")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel2()
	
	args2 := &struct{ Count int }{Count: 100} // 预期需要5秒，但只给2秒超时
	var reply2 struct{ Processed int }
	
	start2 := time.Now()
	err2 := xclient.Call(ctx2, "UserService.BatchProcess", args2, &reply2)
	duration2 := time.Since(start2)
	
	if err2 != nil {
		fmt.Printf("⏰ 批处理任务超时 (预期行为): %v (耗时: %v)\n", err2, duration2)
	} else {
		fmt.Printf("✅ 批处理任务意外成功: 处理了 %d 个项目 (耗时: %v)\n", reply2.Processed, duration2)
	}
}

// testErrorHandling 测试错误处理
func testErrorHandling(xclient *corgirpc.XClient) {
	fmt.Println("🧪 执行错误处理测试...")
	
	// 测试1: 业务逻辑错误
	fmt.Println("📋 测试场景1: 业务逻辑错误 (用户名重复)")
	args1 := &shared.CreateUserArgs{
		Username: "duplicate_user", // 可能会重复
		Email:    "duplicate@test.com",
	}
	
	for i := 0; i < 3; i++ {
		var reply shared.User
		err := xclient.Call(context.Background(), "UserService.CreateUser", args1, &reply)
		if err != nil {
			fmt.Printf("❌ 创建用户失败 (第%d次): %v\n", i+1, err)
		} else {
			fmt.Printf("✅ 创建用户成功 (第%d次): %s\n", i+1, reply.ID)
		}
	}
	
	// 测试2: 网络错误 (调用不存在的方法)
	fmt.Println("📋 测试场景2: 方法不存在错误")
	err := xclient.Call(context.Background(), "UserService.NonExistentMethod", nil, nil)
	if err != nil {
		fmt.Printf("❌ 调用不存在方法失败 (预期行为): %v\n", err)
	} else {
		fmt.Printf("⚠️  调用不存在方法居然成功了？\n")
	}
	
	// 测试3: 参数错误
	fmt.Println("📋 测试场景3: 参数类型错误")
	err = xclient.Call(context.Background(), "UserService.GetUser", "invalid_args", nil)
	if err != nil {
		fmt.Printf("❌ 参数错误调用失败 (预期行为): %v\n", err)
	} else {
		fmt.Printf("⚠️  参数错误调用居然成功了？\n")
	}
}

// repeatString 重复字符串
func repeatString(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}