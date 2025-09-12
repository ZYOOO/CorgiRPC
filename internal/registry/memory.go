// Copyright 2024 CorgiRPC Authors. All rights reserved.
// 内存版注册中心实现 - 用于本地演示和测试
package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// ServiceInstance 服务实例信息
type ServiceInstance struct {
	ID       string            `json:"id"`         // 实例唯一标识
	Name     string            `json:"name"`       // 服务名称
	Address  string            `json:"address"`    // 服务地址 (host:port)
	Port     int               `json:"port"`       // 端口号
	Tags     []string          `json:"tags"`       // 服务标签
	Metadata map[string]string `json:"metadata"`   // 元数据
	Health   HealthStatus      `json:"health"`     // 健康状态
	
	// 内部字段
	RegisterTime time.Time `json:"register_time"` // 注册时间
	LastSeen     time.Time `json:"last_seen"`     // 最后心跳时间
	TTL          time.Duration `json:"ttl"`       // 生存时间
}

// HealthStatus 健康状态
type HealthStatus string

const (
	HealthHealthy   HealthStatus = "healthy"   // 健康
	HealthUnhealthy HealthStatus = "unhealthy" // 不健康
	HealthCritical  HealthStatus = "critical"  // 严重
	HealthUnknown   HealthStatus = "unknown"   // 未知
)

// RegistryEvent 注册中心事件
type RegistryEvent struct {
	Type     EventType        `json:"type"`     // 事件类型
	Service  string          `json:"service"`  // 服务名称
	Instance *ServiceInstance `json:"instance"` // 服务实例
	Time     time.Time       `json:"time"`     // 事件时间
}

// EventType 事件类型
type EventType string

const (
	EventRegister   EventType = "register"   // 服务注册
	EventDeregister EventType = "deregister" // 服务注销
	EventHealthy    EventType = "healthy"    // 服务变健康
	EventUnhealthy  EventType = "unhealthy"  // 服务变不健康
)

// Watcher 监听器接口
type Watcher interface {
	// Events 返回事件通道
	Events() <-chan *RegistryEvent
	
	// Stop 停止监听
	Stop()
}

// Registry 注册中心接口
type Registry interface {
	// Register 注册服务实例
	Register(ctx context.Context, instance *ServiceInstance) error
	
	// Deregister 注销服务实例
	Deregister(ctx context.Context, instanceID string) error
	
	// List 列出服务的所有实例
	List(ctx context.Context, serviceName string) ([]*ServiceInstance, error)
	
	// Watch 监听服务变更
	Watch(ctx context.Context, serviceName string) (Watcher, error)
	
	// GetServices 获取所有服务列表
	GetServices(ctx context.Context) ([]string, error)
	
	// UpdateHealth 更新服务实例健康状态
	UpdateHealth(ctx context.Context, instanceID string, status HealthStatus) error
	
	// Close 关闭注册中心
	Close() error
}

// MemoryRegistry 内存版注册中心
type MemoryRegistry struct {
	// 并发安全的数据结构
	mu        sync.RWMutex
	services  map[string]map[string]*ServiceInstance // serviceName -> instanceID -> instance
	watchers  map[string][]chan *RegistryEvent       // serviceName -> []eventChannel
	
	// 配置
	config *MemoryRegistryConfig
	
	// 生命周期管理
	ctx     context.Context
	cancel  context.CancelFunc
	done    chan struct{}
	
	// HTTP服务器 (兼容老版本API)
	httpServer *http.Server
	
	// 健康检查管理器
	healthManager *HealthCheckManager
	
	// 日志
	logger *log.Logger
}

// MemoryRegistryConfig 内存注册中心配置
type MemoryRegistryConfig struct {
	// TTL配置
	DefaultTTL      time.Duration `json:"default_ttl"`       // 默认TTL
	CleanupInterval time.Duration `json:"cleanup_interval"`  // 清理间隔
	
	// HTTP服务配置 (兼容老版本)
	HTTPAddress string `json:"http_address"` // HTTP监听地址
	HTTPPath    string `json:"http_path"`    // HTTP路径
	
	// 其他配置
	MaxInstances int  `json:"max_instances"` // 单个服务最大实例数
	EnableMetrics bool `json:"enable_metrics"` // 是否启用指标
	
	// 健康检查配置
	HealthCheckConfig *HealthCheckConfig `json:"health_check_config"` // 健康检查配置
}

// DefaultMemoryRegistryConfig 返回默认配置
func DefaultMemoryRegistryConfig() *MemoryRegistryConfig {
	return &MemoryRegistryConfig{
		DefaultTTL:        5 * time.Minute,
		CleanupInterval:   30 * time.Second,
		HTTPAddress:       ":8080",
		HTTPPath:          "/_corgi_rpc_/registry",
		MaxInstances:      100,
		EnableMetrics:     true,
		HealthCheckConfig: DefaultHealthCheckConfig(),
	}
}

// NewMemoryRegistry 创建内存注册中心
func NewMemoryRegistry(config *MemoryRegistryConfig) *MemoryRegistry {
	if config == nil {
		config = DefaultMemoryRegistryConfig()
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	mr := &MemoryRegistry{
		services: make(map[string]map[string]*ServiceInstance),
		watchers: make(map[string][]chan *RegistryEvent),
		config:   config,
		ctx:      ctx,
		cancel:   cancel,
		done:     make(chan struct{}),
		logger:   log.New(log.Writer(), "[MemoryRegistry] ", log.LstdFlags),
	}
	
	// 初始化健康检查管理器
	mr.healthManager = NewHealthCheckManager(mr, config.HealthCheckConfig)
	mr.healthManager.Start()
	
	// 启动后台任务
	go mr.backgroundCleanup()
	
	// 启动HTTP服务器 (兼容老版本)
	if config.HTTPAddress != "" {
		mr.startHTTPServer()
	}
	
	return mr
}

// Register 注册服务实例
func (mr *MemoryRegistry) Register(ctx context.Context, instance *ServiceInstance) error {
	if instance == nil {
		return fmt.Errorf("instance不能为nil")
	}
	
	if instance.Name == "" {
		return fmt.Errorf("服务名称不能为空")
	}
	
	if instance.ID == "" {
		instance.ID = fmt.Sprintf("%s-%s-%d", instance.Name, instance.Address, time.Now().UnixNano())
	}
	
	if instance.TTL <= 0 {
		instance.TTL = mr.config.DefaultTTL
	}
	
	if instance.Health == "" {
		instance.Health = HealthHealthy
	}
	
	instance.RegisterTime = time.Now()
	instance.LastSeen = time.Now()
	
	mr.mu.Lock()
	defer mr.mu.Unlock()
	
	// 检查服务实例数限制
	if serviceInstances, exists := mr.services[instance.Name]; exists {
		if len(serviceInstances) >= mr.config.MaxInstances {
			return fmt.Errorf("服务 %s 实例数已达上限 %d", instance.Name, mr.config.MaxInstances)
		}
	} else {
		mr.services[instance.Name] = make(map[string]*ServiceInstance)
	}
	
	// 注册实例
	mr.services[instance.Name][instance.ID] = instance
	
	mr.logger.Printf("服务实例注册成功: %s/%s (%s)", instance.Name, instance.ID, instance.Address)
	
	// 注册到健康检查管理器
	if mr.healthManager != nil {
		mr.healthManager.RegisterInstance(instance)
	}
	
	// 发送事件
	event := &RegistryEvent{
		Type:     EventRegister,
		Service:  instance.Name,
		Instance: instance,
		Time:     time.Now(),
	}
	mr.notifyWatchers(instance.Name, event)
	
	return nil
}

// Deregister 注销服务实例
func (mr *MemoryRegistry) Deregister(ctx context.Context, instanceID string) error {
	if instanceID == "" {
		return fmt.Errorf("实例ID不能为空")
	}
	
	mr.mu.Lock()
	defer mr.mu.Unlock()
	
	// 查找并删除实例
	var removedInstance *ServiceInstance
	var serviceName string
	
	for svcName, instances := range mr.services {
		if instance, exists := instances[instanceID]; exists {
			removedInstance = instance
			serviceName = svcName
			delete(instances, instanceID)
			
			// 如果服务没有实例了，删除服务条目
			if len(instances) == 0 {
				delete(mr.services, svcName)
			}
			break
		}
	}
	
	if removedInstance == nil {
		return fmt.Errorf("实例 %s 不存在", instanceID)
	}
	
	mr.logger.Printf("服务实例注销成功: %s/%s (%s)", serviceName, instanceID, removedInstance.Address)
	
	// 从健康检查管理器中移除
	if mr.healthManager != nil {
		mr.healthManager.UnregisterInstance(instanceID)
	}
	
	// 发送事件
	event := &RegistryEvent{
		Type:     EventDeregister,
		Service:  serviceName,
		Instance: removedInstance,
		Time:     time.Now(),
	}
	mr.notifyWatchers(serviceName, event)
	
	return nil
}

// List 列出服务的所有实例
func (mr *MemoryRegistry) List(ctx context.Context, serviceName string) ([]*ServiceInstance, error) {
	if serviceName == "" {
		return nil, fmt.Errorf("服务名称不能为空")
	}
	
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	
	instances, exists := mr.services[serviceName]
	if !exists {
		return []*ServiceInstance{}, nil
	}
	
	// 复制实例列表，只返回健康的实例
	var result []*ServiceInstance
	for _, instance := range instances {
		if mr.isInstanceAlive(instance) && instance.Health == HealthHealthy {
			// 深拷贝避免数据竞争
			instanceCopy := *instance
			result = append(result, &instanceCopy)
		}
	}
	
	// 按地址排序，保证结果的确定性
	sort.Slice(result, func(i, j int) bool {
		return result[i].Address < result[j].Address
	})
	
	return result, nil
}

// Watch 监听服务变更
func (mr *MemoryRegistry) Watch(ctx context.Context, serviceName string) (Watcher, error) {
	if serviceName == "" {
		return nil, fmt.Errorf("服务名称不能为空")
	}
	
	eventCh := make(chan *RegistryEvent, 100) // 缓冲通道避免阻塞
	
	mr.mu.Lock()
	mr.watchers[serviceName] = append(mr.watchers[serviceName], eventCh)
	mr.mu.Unlock()
	
	watcher := &memoryWatcher{
		serviceName: serviceName,
		eventCh:     eventCh,
		registry:    mr,
	}
	
	mr.logger.Printf("开始监听服务变更: %s", serviceName)
	
	return watcher, nil
}

// GetServices 获取所有服务列表
func (mr *MemoryRegistry) GetServices(ctx context.Context) ([]string, error) {
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	
	services := make([]string, 0, len(mr.services))
	for serviceName := range mr.services {
		services = append(services, serviceName)
	}
	
	sort.Strings(services)
	return services, nil
}

// UpdateHealth 更新服务实例健康状态
func (mr *MemoryRegistry) UpdateHealth(ctx context.Context, instanceID string, status HealthStatus) error {
	if instanceID == "" {
		return fmt.Errorf("实例ID不能为空")
	}
	
	mr.mu.Lock()
	defer mr.mu.Unlock()
	
	// 查找实例
	var targetInstance *ServiceInstance
	var serviceName string
	
	for svcName, instances := range mr.services {
		if instance, exists := instances[instanceID]; exists {
			targetInstance = instance
			serviceName = svcName
			break
		}
	}
	
	if targetInstance == nil {
		return fmt.Errorf("实例 %s 不存在", instanceID)
	}
	
	oldStatus := targetInstance.Health
	targetInstance.Health = status
	targetInstance.LastSeen = time.Now()
	
	mr.logger.Printf("实例健康状态更新: %s/%s %s -> %s", serviceName, instanceID, oldStatus, status)
	
	// 发送健康状态变更事件
	var eventType EventType
	if status == HealthHealthy && oldStatus != HealthHealthy {
		eventType = EventHealthy
	} else if status != HealthHealthy && oldStatus == HealthHealthy {
		eventType = EventUnhealthy
	} else {
		// 状态没有显著变化，不发送事件
		return nil
	}
	
	event := &RegistryEvent{
		Type:     eventType,
		Service:  serviceName,
		Instance: targetInstance,
		Time:     time.Now(),
	}
	mr.notifyWatchers(serviceName, event)
	
	return nil
}

// Close 关闭注册中心
func (mr *MemoryRegistry) Close() error {
	mr.cancel()
	
	// 停止健康检查管理器
	if mr.healthManager != nil {
		mr.healthManager.Stop()
	}
	
	// 关闭HTTP服务器
	if mr.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		mr.httpServer.Shutdown(ctx)
	}
	
	// 关闭所有监听器
	mr.mu.Lock()
	for serviceName, watchers := range mr.watchers {
		for _, ch := range watchers {
			close(ch)
		}
		delete(mr.watchers, serviceName)
	}
	mr.mu.Unlock()
	
	<-mr.done
	mr.logger.Printf("内存注册中心已关闭")
	
	return nil
}

// 内部辅助方法

// isInstanceAlive 检查实例是否存活
func (mr *MemoryRegistry) isInstanceAlive(instance *ServiceInstance) bool {
	if instance.TTL <= 0 {
		return true // 永不过期
	}
	return time.Since(instance.LastSeen) < instance.TTL
}

// notifyWatchers 通知监听器
func (mr *MemoryRegistry) notifyWatchers(serviceName string, event *RegistryEvent) {
	if watchers, exists := mr.watchers[serviceName]; exists {
		for i := len(watchers) - 1; i >= 0; i-- {
			select {
			case watchers[i] <- event:
				// 发送成功
			default:
				// 通道已满或关闭，移除这个监听器
				close(watchers[i])
				mr.watchers[serviceName] = append(watchers[:i], watchers[i+1:]...)
				mr.logger.Printf("移除无响应的监听器: %s", serviceName)
			}
		}
	}
}

// backgroundCleanup 后台清理过期实例
func (mr *MemoryRegistry) backgroundCleanup() {
	defer close(mr.done)
	
	ticker := time.NewTicker(mr.config.CleanupInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-mr.ctx.Done():
			return
		case <-ticker.C:
			mr.cleanupExpiredInstances()
		}
	}
}

// cleanupExpiredInstances 清理过期实例
func (mr *MemoryRegistry) cleanupExpiredInstances() {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	
	var expiredInstances []*ServiceInstance
	var expiredServices []string
	
	for serviceName, instances := range mr.services {
		for instanceID, instance := range instances {
			if !mr.isInstanceAlive(instance) {
				expiredInstances = append(expiredInstances, instance)
				expiredServices = append(expiredServices, serviceName)
				delete(instances, instanceID)
				
				mr.logger.Printf("清理过期实例: %s/%s (%s)", serviceName, instanceID, instance.Address)
			}
		}
		
		// 删除没有实例的服务
		if len(instances) == 0 {
			delete(mr.services, serviceName)
		}
	}
	
	// 通知监听器实例被移除
	for i, instance := range expiredInstances {
		event := &RegistryEvent{
			Type:     EventDeregister,
			Service:  expiredServices[i],
			Instance: instance,
			Time:     time.Now(),
		}
		mr.notifyWatchers(expiredServices[i], event)
	}
}

// memoryWatcher 内存版监听器实现
type memoryWatcher struct {
	serviceName string
	eventCh     chan *RegistryEvent
	registry    *MemoryRegistry
}

// Events 返回事件通道
func (w *memoryWatcher) Events() <-chan *RegistryEvent {
	return w.eventCh
}

// Stop 停止监听
func (w *memoryWatcher) Stop() {
	w.registry.mu.Lock()
	defer w.registry.mu.Unlock()
	
	if watchers, exists := w.registry.watchers[w.serviceName]; exists {
		for i, ch := range watchers {
			if ch == w.eventCh {
				close(ch)
				// 从切片中移除
				w.registry.watchers[w.serviceName] = append(watchers[:i], watchers[i+1:]...)
				break
			}
		}
		
		// 如果没有监听器了，删除条目
		if len(w.registry.watchers[w.serviceName]) == 0 {
			delete(w.registry.watchers, w.serviceName)
		}
	}
}

// HTTP兼容接口实现

// startHTTPServer 启动HTTP服务器 (兼容老版本API)
func (mr *MemoryRegistry) startHTTPServer() {
	mux := http.NewServeMux()
	mux.HandleFunc(mr.config.HTTPPath, mr.handleHTTP)
	
	mr.httpServer = &http.Server{
		Addr:    mr.config.HTTPAddress,
		Handler: mux,
	}
	
	go func() {
		mr.logger.Printf("HTTP注册中心启动: http://%s%s", mr.config.HTTPAddress, mr.config.HTTPPath)
		if err := mr.httpServer.ListenAndServe(); err != http.ErrServerClosed {
			mr.logger.Printf("HTTP服务器错误: %v", err)
		}
	}()
}

// handleHTTP 处理HTTP请求 (兼容老版本API)
func (mr *MemoryRegistry) handleHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		// 获取服务列表
		serviceName := r.URL.Query().Get("service")
		if serviceName == "" {
			// 返回所有服务
			services, _ := mr.GetServices(r.Context())
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(services)
		} else {
			// 返回指定服务的实例列表  
			instances, err := mr.List(r.Context(), serviceName)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			
			// 兼容老版本，返回地址列表
			var addresses []string
			for _, instance := range instances {
				addresses = append(addresses, instance.Address)
			}
			w.Header().Set("X-CorgiRpc-Servers", strings.Join(addresses, ","))
		}
		
	case "POST":
		// 注册服务实例 (兼容老版本)
		addr := r.Header.Get("X-CorgiRpc-Server")
		serviceName := r.Header.Get("X-CorgiRpc-Service")
		if addr == "" {
			http.Error(w, "缺少X-CorgiRpc-Server头", http.StatusBadRequest)
			return
		}
		
		if serviceName == "" {
			serviceName = "default" // 默认服务名
		}
		
		instance := &ServiceInstance{
			Name:    serviceName,
			Address: addr,
			Health:  HealthHealthy,
			Tags:    []string{},
			Metadata: map[string]string{
				"source": "http",
			},
		}
		
		if err := mr.Register(r.Context(), instance); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.WriteHeader(http.StatusOK)
		
	case "DELETE":
		// 注销服务实例
		instanceID := r.Header.Get("X-CorgiRpc-Instance-ID")
		if instanceID == "" {
			http.Error(w, "缺少X-CorgiRpc-Instance-ID头", http.StatusBadRequest)
			return
		}
		
		if err := mr.Deregister(r.Context(), instanceID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.WriteHeader(http.StatusOK)
		
	default:
		http.Error(w, "不支持的方法", http.StatusMethodNotAllowed)
	}
}

// Heartbeat 心跳函数 (兼容老版本API)
func (mr *MemoryRegistry) Heartbeat(serviceName, address string, interval time.Duration) error {
	instance := &ServiceInstance{
		Name:    serviceName,
		Address: address,
		Health:  HealthHealthy,
		TTL:     interval * 3, // TTL设为心跳间隔的3倍
		Metadata: map[string]string{
			"heartbeat_interval": interval.String(),
		},
	}
	
	// 首次注册
	ctx := context.Background()
	if err := mr.Register(ctx, instance); err != nil {
		return err
	}
	
	// 定期发送心跳
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		
		for {
			select {
			case <-mr.ctx.Done():
				return
			case <-ticker.C:
				// 更新最后心跳时间
				mr.mu.Lock()
				if serviceInstances, exists := mr.services[serviceName]; exists {
					for _, inst := range serviceInstances {
						if inst.Address == address {
							inst.LastSeen = time.Now()
							break
						}
					}
				}
				mr.mu.Unlock()
			}
		}
	}()
	
	return nil
}