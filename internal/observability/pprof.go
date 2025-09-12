package observability

import (
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	_ "net/http/pprof"
	"strconv"
	"strings"
	"sync"
	"time"
)

// PprofConfig pprof性能分析配置
type PprofConfig struct {
	Enabled     bool          `json:"enabled"`      // 是否启用pprof
	Port        int           `json:"port"`         // pprof服务端口，默认6060
	Path        string        `json:"path"`         // pprof路径前缀，默认/debug/pprof
	Token       string        `json:"token"`        // 访问令牌
	AllowList   []string      `json:"allow_list"`   // IP白名单
	LocalOnly   bool          `json:"local_only"`   // 是否仅允许本地访问
	InternalNet bool          `json:"internal_net"` // 是否允许内网访问
	Timeout     time.Duration `json:"timeout"`      // 请求超时时间
}

// DefaultPprofConfig 默认pprof配置
func DefaultPprofConfig() *PprofConfig {
	return &PprofConfig{
		Enabled:     false, // 默认关闭，避免生产环境意外暴露
		Port:        6060,
		Path:        "/debug/pprof",
		Token:       "",
		AllowList:   []string{"127.0.0.1", "::1"},
		LocalOnly:   true,
		InternalNet: false,
		Timeout:     30 * time.Second,
	}
}

// PprofServer pprof性能分析服务器
type PprofServer struct {
	config *PprofConfig
	server *http.Server
	mux    *http.ServeMux
	mutex  sync.RWMutex
	
	// 统计信息
	requestCount int64
	lastAccess   time.Time
	addr         string // 向后兼容
}

// NewPprofServer 创建pprof服务器
func NewPprofServerWithConfig(config *PprofConfig) *PprofServer {
	if config == nil {
		config = DefaultPprofConfig()
	}
	
	ps := &PprofServer{
		config: config,
		mux:    http.NewServeMux(),
		addr:   ":" + strconv.Itoa(config.Port), // 向后兼容
	}
	
	ps.setupHandlers()
	
	return ps
}

// NewPprofServer 创建pprof服务器（向后兼容）
func NewPprofServer(addr string) *PprofServer {
	config := DefaultPprofConfig()
	config.Enabled = true
	config.LocalOnly = false // 向后兼容，原来的实现没有IP限制
	
	// 解析地址和端口
	if strings.Contains(addr, ":") {
		parts := strings.Split(addr, ":")
		if len(parts) == 2 {
			if port, err := strconv.Atoi(parts[1]); err == nil {
				config.Port = port
			}
		}
	}
	
	ps := &PprofServer{
		config: config,
		mux:    http.NewServeMux(),
		addr:   addr,
	}
	
	ps.setupHandlers()
	
	return ps
}

// setupHandlers 设置处理器
func (ps *PprofServer) setupHandlers() {
	// 创建受保护的处理器包装器
	protectedHandler := ps.createProtectedHandler()
	
	// pprof标准端点
	pprofPaths := []string{
		"/debug/pprof/",
		"/debug/pprof/cmdline",
		"/debug/pprof/profile",
		"/debug/pprof/symbol",
		"/debug/pprof/trace",
		"/debug/pprof/allocs",
		"/debug/pprof/block",
		"/debug/pprof/goroutine",
		"/debug/pprof/heap",
		"/debug/pprof/mutex",
		"/debug/pprof/threadcreate",
	}
	
	// 如果配置了自定义路径前缀，更新路径
	if ps.config.Path != "/debug/pprof" && ps.config.Path != "" {
		prefix := strings.TrimSuffix(ps.config.Path, "/")
		for i, path := range pprofPaths {
			pprofPaths[i] = strings.Replace(path, "/debug/pprof", prefix, 1)
		}
	}
	
	// 注册受保护的pprof处理器
	for _, path := range pprofPaths {
		ps.mux.Handle(path, protectedHandler(http.DefaultServeMux))
	}
	
	// 健康检查端点（不需要认证）
	ps.mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "pprof server healthy\n")
	})
	
	// 状态信息端点
	ps.mux.Handle("/status", protectedHandler(http.HandlerFunc(ps.handleStatus)))
}

// createProtectedHandler 创建受保护的处理器包装器
func (ps *PprofServer) createProtectedHandler() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 更新统计信息
			ps.mutex.Lock()
			ps.requestCount++
			ps.lastAccess = time.Now()
			ps.mutex.Unlock()
			
			// IP访问控制
			if !ps.isIPAllowed(r) {
				http.Error(w, "Access denied: IP not allowed", http.StatusForbidden)
				return
			}
			
			// Token认证
			if !ps.isTokenValid(r) {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "Access denied: Invalid token", http.StatusUnauthorized)
				return
			}
			
			// 添加安全头
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			
			next.ServeHTTP(w, r)
		})
	}
}

// isIPAllowed 检查IP是否允许访问
func (ps *PprofServer) isIPAllowed(r *http.Request) bool {
	clientIP := ps.getClientIP(r)
	
	// 本地访问检查
	if ps.config.LocalOnly {
		if ps.isLocalIP(clientIP) {
			return true
		}
		if !ps.config.InternalNet {
			return false
		}
	}
	
	// 内网访问检查
	if ps.config.InternalNet && ps.isInternalIP(clientIP) {
		return true
	}
	
	// 白名单检查
	if len(ps.config.AllowList) > 0 {
		for _, allowedIP := range ps.config.AllowList {
			if ps.matchIP(clientIP, allowedIP) {
				return true
			}
		}
		return false
	}
	
	return true // 如果没有配置限制，允许访问
}

// getClientIP 获取客户端IP
func (ps *PprofServer) getClientIP(r *http.Request) string {
	// 检查X-Forwarded-For头
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}
	
	// 检查X-Real-IP头
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	
	// 使用RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	
	return host
}

// isLocalIP 检查是否为本地IP
func (ps *PprofServer) isLocalIP(ip string) bool {
	localIPs := []string{"127.0.0.1", "::1", "localhost"}
	for _, local := range localIPs {
		if ip == local {
			return true
		}
	}
	return false
}

// isInternalIP 检查是否为内网IP
func (ps *PprofServer) isInternalIP(ip string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}
	
	// 内网IP范围
	internalRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"169.254.0.0/16", // 链路本地地址
		"fc00::/7",       // IPv6 ULA
		"fe80::/10",      // IPv6 链路本地地址
	}
	
	for _, cidr := range internalRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(parsedIP) {
			return true
		}
	}
	
	return false
}

// matchIP 匹配IP地址（支持CIDR）
func (ps *PprofServer) matchIP(clientIP, pattern string) bool {
	// 精确匹配
	if clientIP == pattern {
		return true
	}
	
	// CIDR匹配
	if strings.Contains(pattern, "/") {
		_, network, err := net.ParseCIDR(pattern)
		if err != nil {
			return false
		}
		parsedIP := net.ParseIP(clientIP)
		if parsedIP == nil {
			return false
		}
		return network.Contains(parsedIP)
	}
	
	return false
}

// isTokenValid 验证访问令牌
func (ps *PprofServer) isTokenValid(r *http.Request) bool {
	if ps.config.Token == "" {
		return true // 未设置token，不需要验证
	}
	
	// 从Authorization头获取token
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		return ps.constantTimeCompare(token, ps.config.Token)
	}
	
	// 支持查询参数token
	queryToken := r.URL.Query().Get("token")
	if queryToken != "" {
		return ps.constantTimeCompare(queryToken, ps.config.Token)
	}
	
	return false
}

// constantTimeCompare 常量时间字符串比较（防止时序攻击）
func (ps *PprofServer) constantTimeCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// handleStatus 处理状态查询
func (ps *PprofServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	ps.mutex.RLock()
	requestCount := ps.requestCount
	lastAccess := ps.lastAccess
	ps.mutex.RUnlock()
	
	status := struct {
		Enabled      bool      `json:"enabled"`
		Port         int       `json:"port"`
		Path         string    `json:"path"`
		RequestCount int64     `json:"request_count"`
		LastAccess   time.Time `json:"last_access"`
		Uptime       string    `json:"uptime"`
	}{
		Enabled:      ps.config.Enabled,
		Port:         ps.config.Port,
		Path:         ps.config.Path,
		RequestCount: requestCount,
		LastAccess:   lastAccess,
		Uptime:       time.Since(lastAccess).String(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{
		"enabled": %t,
		"port": %d,
		"path": "%s",
		"request_count": %d,
		"last_access": "%s",
		"uptime": "%s"
	}`, status.Enabled, status.Port, status.Path, status.RequestCount, 
		status.LastAccess.Format(time.RFC3339), status.Uptime)
}

// Start 启动pprof服务器
func (ps *PprofServer) Start() error {
	if !ps.config.Enabled {
		return fmt.Errorf("pprof server is disabled")
	}
	
	ps.mutex.Lock()
	defer ps.mutex.Unlock()
	
	if ps.server != nil {
		return nil // 已经启动
	}
	
	addr := ps.addr
	if addr == "" {
		addr = ":" + strconv.Itoa(ps.config.Port)
		if ps.config.LocalOnly {
			addr = "127.0.0.1:" + strconv.Itoa(ps.config.Port)
		}
	}
	
	ps.server = &http.Server{
		Addr:         addr,
		Handler:      ps.mux,
		ReadTimeout:  ps.config.Timeout,
		WriteTimeout: ps.config.Timeout,
	}
	
	return ps.server.ListenAndServe()
}

// StartAsync 启动pprof服务器（异步，向后兼容）
func (ps *PprofServer) StartAsync() {
	go func() {
		if err := ps.Start(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("pprof server error: %v\n", err)
		}
	}()
}

// Stop 停止pprof服务器
func (ps *PprofServer) Stop() error {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()
	
	if ps.server == nil {
		return nil
	}
	
	err := ps.server.Close()
	ps.server = nil
	return err
}

// GetConfig 获取配置（用于调试）
func (ps *PprofServer) GetConfig() *PprofConfig {
	return ps.config
}

// GetStats 获取统计信息
func (ps *PprofServer) GetStats() PprofStats {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()
	
	return PprofStats{
		RequestCount: ps.requestCount,
		LastAccess:   ps.lastAccess,
		IsRunning:    ps.server != nil,
		Port:         ps.config.Port,
	}
}

// PprofStats pprof统计信息
type PprofStats struct {
	RequestCount int64     `json:"request_count"`
	LastAccess   time.Time `json:"last_access"`
	IsRunning    bool      `json:"is_running"`
	Port         int       `json:"port"`
}

// 全局pprof服务器实例
var (
	defaultPprofServer *PprofServer
	pprofServerOnce    sync.Once
)

// GetDefaultPprofServer 获取默认pprof服务器
func GetDefaultPprofServer() *PprofServer {
	pprofServerOnce.Do(func() {
		defaultPprofServer = NewPprofServerWithConfig(DefaultPprofConfig())
	})
	return defaultPprofServer
}

// InitDefaultPprofServer 初始化默认pprof服务器
func InitDefaultPprofServer(config *PprofConfig) *PprofServer {
	defaultPprofServer = NewPprofServerWithConfig(config)
	return defaultPprofServer
}

// 便捷函数，使用默认实例

// StartPprof 启动pprof服务（便捷函数）
func StartPprof() error {
	GetDefaultPprofServer().StartAsync()
	return nil
}

// StopPprof 停止pprof服务（便捷函数）
func StopPprof() error {
	return GetDefaultPprofServer().Stop()
}

// EnablePprofWithToken 启用pprof并设置token（便捷函数）
func EnablePprofWithToken(port int, token string) error {
	config := DefaultPprofConfig()
	config.Enabled = true
	config.Port = port
	config.Token = token
	
	server := InitDefaultPprofServer(config)
	server.StartAsync()
	return nil
}

// EnablePprofLocalOnly 启用仅本地访问的pprof（便捷函数）
func EnablePprofLocalOnly(port int) error {
	config := DefaultPprofConfig()
	config.Enabled = true
	config.Port = port
	config.LocalOnly = true
	
	server := InitDefaultPprofServer(config)
	server.StartAsync()
	return nil
}

// EnablePprofWithAllowList 启用pprof并设置IP白名单（便捷函数）
func EnablePprofWithAllowList(port int, allowList []string) error {
	config := DefaultPprofConfig()
	config.Enabled = true
	config.Port = port
	config.AllowList = allowList
	config.LocalOnly = false
	
	server := InitDefaultPprofServer(config)
	server.StartAsync()
	return nil
}

// PprofMiddleware pprof中间件，用于集成到现有HTTP服务器
type PprofMiddleware struct {
	server *PprofServer
}

// NewPprofMiddleware 创建pprof中间件
func NewPprofMiddleware(server *PprofServer) *PprofMiddleware {
	if server == nil {
		server = GetDefaultPprofServer()
	}
	return &PprofMiddleware{
		server: server,
	}
}

// Handler 返回pprof处理器，可以集成到现有HTTP服务器
func (pm *PprofMiddleware) Handler() http.Handler {
	return pm.server.mux
}

// Mount 将pprof挂载到现有的HTTP多路复用器
func (pm *PprofMiddleware) Mount(mux *http.ServeMux, prefix string) {
	if prefix == "" {
		prefix = "/debug/pprof"
	}
	
	// 移除末尾的斜杠
	prefix = strings.TrimSuffix(prefix, "/")
	
	// 挂载pprof处理器
	mux.Handle(prefix+"/", http.StripPrefix(prefix, pm.server.mux))
}