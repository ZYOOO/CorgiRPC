// Copyright 2024 CorgiRPC Authors. All rights reserved.
// Token鉴权拦截器实现 - 简单Token鉴权（HMAC + 时间戳 + nonce 防重放）；脱敏日志
package interceptor

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"
)

// AuthConfig 认证配置
type AuthConfig struct {
	// 密钥
	SecretKey []byte `json:"secret_key"`
	
	// Token过期时间
	TokenExpiry time.Duration `json:"token_expiry"`
	
	// 时间戳容忍误差
	TimestampTolerance time.Duration `json:"timestamp_tolerance"`
	
	// 是否启用nonce防重放
	EnableNonceCheck bool `json:"enable_nonce_check"`
	
	// Nonce缓存大小
	NonceCacheSize int `json:"nonce_cache_size"`
	
	// Nonce过期时间
	NonceExpiry time.Duration `json:"nonce_expiry"`
	
	// 是否启用脱敏日志
	EnableSanitizedLogging bool `json:"enable_sanitized_logging"`
	
	// 白名单路径（不需要认证的路径）
	WhitelistPaths []string `json:"whitelist_paths"`
	
	// 管理员Token（具有特殊权限）
	AdminTokens []string `json:"admin_tokens"`
}

// DefaultAuthConfig 默认认证配置
func DefaultAuthConfig() *AuthConfig {
	return &AuthConfig{
		SecretKey:              []byte("corgirpc-default-secret-key"),
		TokenExpiry:            24 * time.Hour,      // 24小时过期
		TimestampTolerance:     5 * time.Minute,    // 5分钟时间容忍
		EnableNonceCheck:       true,
		NonceCacheSize:         10000,              // 最多缓存10000个nonce
		NonceExpiry:            30 * time.Minute,   // nonce 30分钟过期
		EnableSanitizedLogging: true,
		WhitelistPaths: []string{
			"/health",
			"/ping",
			"/version",
		},
		AdminTokens: []string{}, // 默认无管理员Token
	}
}

// AuthToken 认证Token结构
type AuthToken struct {
	// 用户ID
	UserID string `json:"user_id"`
	
	// 时间戳
	Timestamp int64 `json:"timestamp"`
	
	// 随机数（防重放）
	Nonce string `json:"nonce"`
	
	// 签名
	Signature string `json:"signature"`
	
	// 额外权限信息
	Permissions []string `json:"permissions,omitempty"`
	
	// 扩展信息
	Extra map[string]string `json:"extra,omitempty"`
}

// AuthContext 认证上下文
type AuthContext struct {
	// 认证状态
	Authenticated bool `json:"authenticated"`
	
	// 用户ID
	UserID string `json:"user_id"`
	
	// Token信息
	Token *AuthToken `json:"token,omitempty"`
	
	// 权限列表
	Permissions []string `json:"permissions,omitempty"`
	
	// 是否为管理员
	IsAdmin bool `json:"is_admin"`
	
	// 认证时间
	AuthTime time.Time `json:"auth_time"`
}

// NonceEntry nonce缓存条目
type nonceEntry struct {
	timestamp time.Time
	userID    string
}

// AuthInterceptor 认证拦截器
type AuthInterceptor struct {
	// 配置
	config *AuthConfig
	
	// nonce缓存（防重放攻击）
	nonceCache map[string]*nonceEntry
	nonceMu    sync.RWMutex
	
	// 日志
	logger *log.Logger
}

// NewAuthInterceptor 创建认证拦截器
func NewAuthInterceptor(config *AuthConfig) *AuthInterceptor {
	if config == nil {
		config = DefaultAuthConfig()
	}
	
	interceptor := &AuthInterceptor{
		config:     config,
		nonceCache: make(map[string]*nonceEntry),
		logger:     log.New(log.Writer(), "[Auth] ", log.LstdFlags),
	}
	
	// 启动nonce清理协程
	if config.EnableNonceCheck {
		go interceptor.cleanupExpiredNonces()
	}
	
	return interceptor
}

// GenerateToken 生成认证Token
func (ai *AuthInterceptor) GenerateToken(userID string, permissions []string, extra map[string]string) (string, error) {
	// 生成随机nonce
	nonce, err := ai.generateNonce()
	if err != nil {
		return "", fmt.Errorf("生成nonce失败: %v", err)
	}
	
	// 创建token
	token := &AuthToken{
		UserID:      userID,
		Timestamp:   time.Now().Unix(),
		Nonce:       nonce,
		Permissions: permissions,
		Extra:       extra,
	}
	
	// 计算签名
	signature, err := ai.calculateSignature(token)
	if err != nil {
		return "", fmt.Errorf("计算签名失败: %v", err)
	}
	
	token.Signature = signature
	
	// 编码token
	tokenString, err := ai.encodeToken(token)
	if err != nil {
		return "", fmt.Errorf("编码token失败: %v", err)
	}
	
	if ai.config.EnableSanitizedLogging {
		ai.logger.Printf("为用户 %s 生成token (权限: %v)", ai.sanitizeUserID(userID), permissions)
	}
	
	return tokenString, nil
}

// ValidateToken 验证Token
func (ai *AuthInterceptor) ValidateToken(tokenString string) (*AuthContext, error) {
	// 解码token
	token, err := ai.decodeToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("解码token失败: %v", err)
	}
	
	// 验证时间戳
	if err := ai.validateTimestamp(token.Timestamp); err != nil {
		return nil, fmt.Errorf("时间戳验证失败: %v", err)
	}
	
	// 验证nonce（防重放）
	if ai.config.EnableNonceCheck {
		if err := ai.validateNonce(token.Nonce, token.UserID); err != nil {
			return nil, fmt.Errorf("nonce验证失败: %v", err)
		}
	}
	
	// 验证签名
	if err := ai.validateSignature(token); err != nil {
		return nil, fmt.Errorf("签名验证失败: %v", err)
	}
	
	// 检查是否为管理员token
	isAdmin := ai.isAdminToken(tokenString)
	
	authCtx := &AuthContext{
		Authenticated: true,
		UserID:        token.UserID,
		Token:         token,
		Permissions:   token.Permissions,
		IsAdmin:       isAdmin,
		AuthTime:      time.Now(),
	}
	
	// 记录nonce
	if ai.config.EnableNonceCheck {
		ai.recordNonce(token.Nonce, token.UserID)
	}
	
	if ai.config.EnableSanitizedLogging {
		ai.logger.Printf("用户 %s 认证成功 (权限: %v, 管理员: %v)", 
			ai.sanitizeUserID(token.UserID), token.Permissions, isAdmin)
	}
	
	return authCtx, nil
}

// IsPathWhitelisted 检查路径是否在白名单中
func (ai *AuthInterceptor) IsPathWhitelisted(path string) bool {
	for _, whitelistPath := range ai.config.WhitelistPaths {
		if strings.HasPrefix(path, whitelistPath) {
			return true
		}
	}
	return false
}

// HasPermission 检查是否具有指定权限
func (ai *AuthInterceptor) HasPermission(authCtx *AuthContext, permission string) bool {
	if !authCtx.Authenticated {
		return false
	}
	
	// 管理员具有所有权限
	if authCtx.IsAdmin {
		return true
	}
	
	// 检查权限列表
	for _, perm := range authCtx.Permissions {
		if perm == permission || perm == "*" {
			return true
		}
	}
	
	return false
}

// generateNonce 生成随机nonce
func (ai *AuthInterceptor) generateNonce() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// calculateSignature 计算签名
func (ai *AuthInterceptor) calculateSignature(token *AuthToken) (string, error) {
	// 构建待签名数据
	data := fmt.Sprintf("%s:%d:%s:%s:%s", 
		token.UserID, 
		token.Timestamp, 
		token.Nonce,
		strings.Join(token.Permissions, ","),
		ai.encodeExtra(token.Extra))
	
	// 使用HMAC-SHA256计算签名
	mac := hmac.New(sha256.New, ai.config.SecretKey)
	mac.Write([]byte(data))
	
	return base64.URLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// validateSignature 验证签名
func (ai *AuthInterceptor) validateSignature(token *AuthToken) error {
	expectedSignature, err := ai.calculateSignature(token)
	if err != nil {
		return err
	}
	
	if !hmac.Equal([]byte(token.Signature), []byte(expectedSignature)) {
		return fmt.Errorf("签名验证失败")
	}
	
	return nil
}

// validateTimestamp 验证时间戳
func (ai *AuthInterceptor) validateTimestamp(timestamp int64) error {
	now := time.Now().Unix()
	tokenTime := time.Unix(timestamp, 0)
	
	// 检查token是否过期
	if time.Since(tokenTime) > ai.config.TokenExpiry {
		return fmt.Errorf("token已过期")
	}
	
	// 检查时间戳容忍误差
	timeDiff := time.Duration(abs(now-timestamp)) * time.Second
	if timeDiff > ai.config.TimestampTolerance {
		return fmt.Errorf("时间戳误差过大: %v", timeDiff)
	}
	
	return nil
}

// validateNonce 验证nonce（防重放）
func (ai *AuthInterceptor) validateNonce(nonce, userID string) error {
	ai.nonceMu.RLock()
	_, exists := ai.nonceCache[nonce]
	ai.nonceMu.RUnlock()
	
	if exists {
		return fmt.Errorf("nonce重复使用，可能存在重放攻击")
	}
	
	return nil
}

// recordNonce 记录nonce
func (ai *AuthInterceptor) recordNonce(nonce, userID string) {
	ai.nonceMu.Lock()
	defer ai.nonceMu.Unlock()
	
	// 检查缓存大小
	if len(ai.nonceCache) >= ai.config.NonceCacheSize {
		// 清理一些过期的nonce
		ai.cleanupExpiredNoncesLocked()
	}
	
	ai.nonceCache[nonce] = &nonceEntry{
		timestamp: time.Now(),
		userID:    userID,
	}
}

// cleanupExpiredNonces 清理过期的nonce
func (ai *AuthInterceptor) cleanupExpiredNonces() {
	ticker := time.NewTicker(time.Minute) // 每分钟清理一次
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			ai.nonceMu.Lock()
			ai.cleanupExpiredNoncesLocked()
			ai.nonceMu.Unlock()
		}
	}
}

// cleanupExpiredNoncesLocked 清理过期的nonce（需要持有锁）
func (ai *AuthInterceptor) cleanupExpiredNoncesLocked() {
	now := time.Now()
	for nonce, entry := range ai.nonceCache {
		if now.Sub(entry.timestamp) > ai.config.NonceExpiry {
			delete(ai.nonceCache, nonce)
		}
	}
}

// isAdminToken 检查是否为管理员token
func (ai *AuthInterceptor) isAdminToken(tokenString string) bool {
	for _, adminToken := range ai.config.AdminTokens {
		if tokenString == adminToken {
			return true
		}
	}
	return false
}

// encodeToken 编码token
func (ai *AuthInterceptor) encodeToken(token *AuthToken) (string, error) {
	// 简单的编码实现，实际应用中可能使用JWT等标准格式
	data := fmt.Sprintf("%s:%d:%s:%s:%s:%s", 
		token.UserID,
		token.Timestamp,
		token.Nonce,
		token.Signature,
		strings.Join(token.Permissions, ","),
		ai.encodeExtra(token.Extra))
	
	return base64.URLEncoding.EncodeToString([]byte(data)), nil
}

// decodeToken 解码token
func (ai *AuthInterceptor) decodeToken(tokenString string) (*AuthToken, error) {
	// 解码base64
	data, err := base64.URLEncoding.DecodeString(tokenString)
	if err != nil {
		return nil, fmt.Errorf("base64解码失败: %v", err)
	}
	
	// 解析字段
	parts := strings.Split(string(data), ":")
	if len(parts) < 6 {
		return nil, fmt.Errorf("token格式错误")
	}
	
	timestamp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("时间戳格式错误: %v", err)
	}
	
	permissions := []string{}
	if parts[4] != "" {
		permissions = strings.Split(parts[4], ",")
	}
	
	extra := ai.decodeExtra(parts[5])
	
	return &AuthToken{
		UserID:      parts[0],
		Timestamp:   timestamp,
		Nonce:       parts[2],
		Signature:   parts[3],
		Permissions: permissions,
		Extra:       extra,
	}, nil
}

// encodeExtra 编码额外信息
func (ai *AuthInterceptor) encodeExtra(extra map[string]string) string {
	if len(extra) == 0 {
		return ""
	}
	
	var parts []string
	for k, v := range extra {
		parts = append(parts, fmt.Sprintf("%s=%s", k, v))
	}
	
	return strings.Join(parts, "&")
}

// decodeExtra 解码额外信息
func (ai *AuthInterceptor) decodeExtra(data string) map[string]string {
	extra := make(map[string]string)
	
	if data == "" {
		return extra
	}
	
	parts := strings.Split(data, "&")
	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			extra[kv[0]] = kv[1]
		}
	}
	
	return extra
}

// sanitizeUserID 脱敏用户ID
func (ai *AuthInterceptor) sanitizeUserID(userID string) string {
	if len(userID) <= 6 {
		return strings.Repeat("*", len(userID))
	}
	
	// 只显示前3位和后3位
	return userID[:3] + strings.Repeat("*", len(userID)-6) + userID[len(userID)-3:]
}

// abs 计算绝对值
func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// AuthContextKey 认证上下文键
var AuthContextKey = contextKey("auth")

type contextKey string

// WithAuthContext 将认证上下文添加到context中
func WithAuthContext(ctx context.Context, authCtx *AuthContext) context.Context {
	return context.WithValue(ctx, AuthContextKey, authCtx)
}

// GetAuthContext 从context中获取认证上下文
func GetAuthContext(ctx context.Context) (*AuthContext, bool) {
	authCtx, ok := ctx.Value(AuthContextKey).(*AuthContext)
	return authCtx, ok
}

// RequireAuth 要求认证的中间件函数
func RequireAuth(ai *AuthInterceptor) func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
	return func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 从请求中提取token（这里是示例，实际实现需要根据协议格式）
			token := ai.extractTokenFromRequest(req)
			if token == "" {
				return nil, fmt.Errorf("缺少认证token")
			}
			
			// 验证token
			authCtx, err := ai.ValidateToken(token)
			if err != nil {
				return nil, fmt.Errorf("认证失败: %v", err)
			}
			
			// 将认证上下文添加到context
			ctx = WithAuthContext(ctx, authCtx)
			
			return next(ctx, req)
		}
	}
}

// extractTokenFromRequest 从请求中提取token（示例实现）
func (ai *AuthInterceptor) extractTokenFromRequest(req interface{}) string {
	// 这里是示例实现，实际需要根据请求格式提取token
	// 可以从HTTP头部、RPC metadata等位置提取
	return ""
}

// RequirePermission 要求特定权限的中间件
func RequirePermission(ai *AuthInterceptor, permission string) func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
	return func(next func(context.Context, interface{}) (interface{}, error)) func(context.Context, interface{}) (interface{}, error) {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 获取认证上下文
			authCtx, ok := GetAuthContext(ctx)
			if !ok || !authCtx.Authenticated {
				return nil, fmt.Errorf("未认证")
			}
			
			// 检查权限
			if !ai.HasPermission(authCtx, permission) {
				return nil, fmt.Errorf("权限不足，需要权限: %s", permission)
			}
			
			return next(ctx, req)
		}
	}
}