// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 共享类型定义 - 演示RPC服务接口设计

package shared

import "time"

// User 用户数据结构
type User struct {
	ID       string    `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	CreateAt time.Time `json:"created_at"`
}

// GetUserArgs 获取用户请求参数
type GetUserArgs struct {
	UserID string `json:"user_id"`
}

// CreateUserArgs 创建用户请求参数
type CreateUserArgs struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

// ListUsersArgs 列出用户请求参数
type ListUsersArgs struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// BatchProcessArgs 批处理请求参数
type BatchProcessArgs struct {
	Count int `json:"count"`
}

// BatchProcessReply 批处理响应
type BatchProcessReply struct {
	Processed int `json:"processed"`
}