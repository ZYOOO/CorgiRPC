// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Token鉴权拦截器单元测试
package interceptor

import (
	"testing"
	"time"
)

// TestAuthInterceptor_GenerateAndValidateToken 测试Token生成和验证
func TestAuthInterceptor_GenerateAndValidateToken(t *testing.T) {
	// 创建认证拦截器
	ai := NewAuthInterceptor(nil)
	
	// 测试数据
	userID := "test_user_123"
	permissions := []string{"read", "write"}
	extra := map[string]string{
		"role":   "admin",
		"tenant": "test_tenant",
	}
	
	// 生成token
	token, err := ai.GenerateToken(userID, permissions, extra)
	if err != nil {
		t.Fatalf("生成token失败: %v", err)
	}
	
	if token == "" {
		t.Fatal("生成的token为空")
	}
	
	// 验证token
	authCtx, err := ai.ValidateToken(token)
	if err != nil {
		t.Fatalf("验证token失败: %v", err)
	}
	
	// 验证认证上下文
	if !authCtx.Authenticated {
		t.Error("认证状态应为true")
	}
	
	if authCtx.UserID != userID {
		t.Errorf("用户ID不匹配: 期望=%s, 实际=%s", userID, authCtx.UserID)
	}
	
	if len(authCtx.Permissions) != len(permissions) {
		t.Errorf("权限数量不匹配: 期望=%d, 实际=%d", len(permissions), len(authCtx.Permissions))
	}
	
	for i, perm := range permissions {
		if authCtx.Permissions[i] != perm {
			t.Errorf("权限不匹配: 期望=%s, 实际=%s", perm, authCtx.Permissions[i])
		}
	}
	
	// 验证扩展信息
	if authCtx.Token.Extra["role"] != extra["role"] {
		t.Errorf("扩展信息role不匹配: 期望=%s, 实际=%s", extra["role"], authCtx.Token.Extra["role"])
	}
	
	if authCtx.Token.Extra["tenant"] != extra["tenant"] {
		t.Errorf("扩展信息tenant不匹配: 期望=%s, 实际=%s", extra["tenant"], authCtx.Token.Extra["tenant"])
	}
}

// TestAuthInterceptor_TokenExpiry 测试Token过期
func TestAuthInterceptor_TokenExpiry(t *testing.T) {
	// 创建短过期时间的配置
	config := DefaultAuthConfig()
	config.TokenExpiry = 100 * time.Millisecond // 100毫秒过期
	
	ai := NewAuthInterceptor(config)
	
	// 生成token
	token, err := ai.GenerateToken("test_user", []string{"read"}, nil)
	if err != nil {
		t.Fatalf("生成token失败: %v", err)
	}
	
	// 立即验证应该成功
	_, err = ai.ValidateToken(token)
	if err != nil {
		t.Fatalf("立即验证token失败: %v", err)
	}
	
	// 等待过期
	time.Sleep(200 * time.Millisecond)
	
	// 再次验证应该失败
	_, err = ai.ValidateToken(token)
	if err == nil {
		t.Error("过期token验证应该失败")
	}
}

// TestAuthInterceptor_NonceReplay 测试防重放攻击
func TestAuthInterceptor_NonceReplay(t *testing.T) {
	ai := NewAuthInterceptor(nil)
	
	// 生成token
	token, err := ai.GenerateToken("test_user", []string{"read"}, nil)
	if err != nil {
		t.Fatalf("生成token失败: %v", err)
	}
	
	// 第一次验证应该成功
	_, err = ai.ValidateToken(token)
	if err != nil {
		t.Fatalf("第一次验证token失败: %v", err)
	}
	
	// 第二次验证同样的token应该失败（防重放）
	_, err = ai.ValidateToken(token)
	if err == nil {
		t.Error("重放攻击检测失败：重复token验证应该失败")
	}
}

// TestAuthInterceptor_HasPermission 测试权限检查
func TestAuthInterceptor_HasPermission(t *testing.T) {
	ai := NewAuthInterceptor(nil)
	
	// 创建认证上下文
	authCtx := &AuthContext{
		Authenticated: true,
		UserID:        "test_user",
		Permissions:   []string{"read", "write"},
		IsAdmin:       false,
	}
	
	// 测试具有的权限
	if !ai.HasPermission(authCtx, "read") {
		t.Error("应该具有read权限")
	}
	
	if !ai.HasPermission(authCtx, "write") {
		t.Error("应该具有write权限")
	}
	
	// 测试不具有的权限
	if ai.HasPermission(authCtx, "delete") {
		t.Error("不应该具有delete权限")
	}
	
	// 测试管理员权限
	adminCtx := &AuthContext{
		Authenticated: true,
		UserID:        "admin_user",
		Permissions:   []string{"read"},
		IsAdmin:       true,
	}
	
	// 管理员应该具有所有权限
	if !ai.HasPermission(adminCtx, "delete") {
		t.Error("管理员应该具有所有权限")
	}
	
	if !ai.HasPermission(adminCtx, "admin") {
		t.Error("管理员应该具有admin权限")
	}
}

// TestAuthInterceptor_IsPathWhitelisted 测试路径白名单
func TestAuthInterceptor_IsPathWhitelisted(t *testing.T) {
	ai := NewAuthInterceptor(nil)
	
	// 测试白名单路径
	if !ai.IsPathWhitelisted("/health") {
		t.Error("/health应该在白名单中")
	}
	
	if !ai.IsPathWhitelisted("/ping") {
		t.Error("/ping应该在白名单中")
	}
	
	if !ai.IsPathWhitelisted("/version") {
		t.Error("/version应该在白名单中")
	}
	
	// 测试子路径
	if !ai.IsPathWhitelisted("/health/status") {
		t.Error("/health/status应该在白名单中（子路径）")
	}
	
	// 测试不在白名单的路径
	if ai.IsPathWhitelisted("/api/users") {
		t.Error("/api/users不应该在白名单中")
	}
	
	if ai.IsPathWhitelisted("/admin/config") {
		t.Error("/admin/config不应该在白名单中")
	}
}

// TestAuthInterceptor_SanitizeUserID 测试用户ID脱敏
func TestAuthInterceptor_SanitizeUserID(t *testing.T) {
	ai := NewAuthInterceptor(nil)
	
	tests := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"a", "*"},
		{"abc", "***"},
		{"abcdef", "******"},
		{"abcdefg", "abc*efg"},
		{"abcdefgh", "abc**fgh"},
		{"user123456", "use****456"},
		{"very_long_user_id_12345", "ver****************345"},
	}
	
	for _, test := range tests {
		result := ai.sanitizeUserID(test.input)
		if result != test.expected {
			t.Errorf("用户ID脱敏错误: 输入=%s, 期望=%s, 实际=%s", 
				test.input, test.expected, result)
		}
	}
}

// TestAuthInterceptor_InvalidToken 测试无效token处理
func TestAuthInterceptor_InvalidToken(t *testing.T) {
	ai := NewAuthInterceptor(nil)
	
	// 测试空token
	_, err := ai.ValidateToken("")
	if err == nil {
		t.Error("空token应该验证失败")
	}
	
	// 测试无效的base64
	_, err = ai.ValidateToken("invalid_base64!")
	if err == nil {
		t.Error("无效base64 token应该验证失败")
	}
	
	// 测试格式错误的token
	_, err = ai.ValidateToken("dGVzdA==") // "test" in base64
	if err == nil {
		t.Error("格式错误的token应该验证失败")
	}
}

// BenchmarkAuthInterceptor_GenerateToken 性能测试：Token生成
func BenchmarkAuthInterceptor_GenerateToken(b *testing.B) {
	ai := NewAuthInterceptor(nil)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ai.GenerateToken("test_user", []string{"read", "write"}, nil)
		if err != nil {
			b.Fatalf("生成token失败: %v", err)
		}
	}
}

// BenchmarkAuthInterceptor_ValidateToken 性能测试：Token验证
func BenchmarkAuthInterceptor_ValidateToken(b *testing.B) {
	ai := NewAuthInterceptor(nil)
	
	// 预生成token
	tokens := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		token, err := ai.GenerateToken("test_user", []string{"read", "write"}, nil)
		if err != nil {
			b.Fatalf("生成token失败: %v", err)
		}
		tokens[i] = token
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ai.ValidateToken(tokens[i])
		if err != nil {
			b.Fatalf("验证token失败: %v", err)
		}
	}
}