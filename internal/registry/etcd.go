// Copyright 2024 CorgiRPC Authors. All rights reserved.  
// 基于Etcd的注册中心实现
package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// EtcdRegistry 基于Etcd的注册中心
type EtcdRegistry struct {
	// Etcd客户端
	client *clientv3.Client
	
	// 配置
	config *EtcdRegistryConfig
	
	// 本地缓存
	cache *etcdCache
	
	// 监听器管理
	watchers map[string]*etcdWatcher
	watcherMu sync.RWMutex
	
	// 健康检查管理器
	healthManager *HealthCheckManager
	
	// 生命周期管理
	ctx     context.Context
	cancel  context.CancelFunc
	logger  *log.Logger
}

// EtcdRegistryConfig Etcd注册中心配置
type EtcdRegistryConfig struct {
	// Etcd连接配置
	Endpoints   []string      `json:"endpoints"`   // Etcd端点列表
	DialTimeout time.Duration `json:"dial_timeout"` // 连接超时
	Username    string        `json:"username"`     // 用户名
	Password    string        `json:"password"`     // 密码
	
	// 键值配置
	KeyPrefix   string        `json:"key_prefix"`   // 键前缀，如 /corgirpc/services/
	DefaultTTL  time.Duration `json:"default_ttl"`  // 默认TTL
	
	// 缓存配置
	EnableCache      bool          `json:"enable_cache"`      // 是否启用本地缓存
	CacheRefresh     time.Duration `json:"cache_refresh"`     // 缓存刷新间隔
	CacheSyncTimeout time.Duration `json:"cache_sync_timeout"` // 缓存同步超时
	
	// 健康检查配置
	HealthInterval    time.Duration        `json:"health_interval"`     // 健康检查间隔  
	HealthCheckConfig *HealthCheckConfig   `json:"health_check_config"` // 健康检查配置
}

// DefaultEtcdRegistryConfig 返回默认配置
func DefaultEtcdRegistryConfig() *EtcdRegistryConfig {
	return &EtcdRegistryConfig{
		Endpoints:        []string{"localhost:2379"},
		DialTimeout:      5 * time.Second,
		KeyPrefix:        "/corgirpc/services/",
		DefaultTTL:       30 * time.Second,
		EnableCache:      true,
		CacheRefresh:      10 * time.Second,
		CacheSyncTimeout:  3 * time.Second,
		HealthInterval:    10 * time.Second,
		HealthCheckConfig: DefaultHealthCheckConfig(),
	}
}

// NewEtcdRegistry 创建Etcd注册中心
func NewEtcdRegistry(config *EtcdRegistryConfig) (*EtcdRegistry, error) {
	if config == nil {
		config = DefaultEtcdRegistryConfig()
	}
	
	// 创建Etcd客户端
	etcdConfig := clientv3.Config{
		Endpoints:   config.Endpoints,
		DialTimeout: config.DialTimeout,
	}
	
	if config.Username != "" {
		etcdConfig.Username = config.Username
		etcdConfig.Password = config.Password
	}
	
	client, err := clientv3.New(etcdConfig)
	if err != nil {
		return nil, fmt.Errorf("连接Etcd失败: %v", err)
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	registry := &EtcdRegistry{
		client:   client,
		config:   config,
		watchers: make(map[string]*etcdWatcher),
		ctx:      ctx,
		cancel:   cancel,
		logger:   log.New(log.Writer(), "[EtcdRegistry] ", log.LstdFlags),
	}
	
	// 初始化本地缓存
	if config.EnableCache {
		registry.cache = newEtcdCache(registry, config.CacheRefresh)
	}
	
	// 初始化健康检查管理器
	registry.healthManager = NewHealthCheckManager(registry, config.HealthCheckConfig)
	registry.healthManager.Start()
	
	// 测试连接
	ctx, cancel = context.WithTimeout(context.Background(), config.DialTimeout)
	defer cancel()
	if _, err := client.Status(ctx, config.Endpoints[0]); err != nil {
		client.Close()
		return nil, fmt.Errorf("Etcd连接测试失败: %v", err)
	}
	
	registry.logger.Printf("Etcd注册中心初始化成功，连接到: %v", config.Endpoints)
	
	return registry, nil
}

// Register 注册服务实例
func (er *EtcdRegistry) Register(ctx context.Context, instance *ServiceInstance) error {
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
		instance.TTL = er.config.DefaultTTL
	}
	
	if instance.Health == "" {
		instance.Health = HealthHealthy
	}
	
	instance.RegisterTime = time.Now()
	instance.LastSeen = time.Now()
	
	// 序列化实例信息
	instanceData, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("序列化实例信息失败: %v", err)
	}
	
	// 构建键
	key := er.buildInstanceKey(instance.Name, instance.ID)
	
	// 创建租约
	lease, err := er.client.Grant(ctx, int64(instance.TTL.Seconds()))
	if err != nil {
		return fmt.Errorf("创建租约失败: %v", err)
	}
	
	// 注册实例
	_, err = er.client.Put(ctx, key, string(instanceData), clientv3.WithLease(lease.ID))
	if err != nil {
		return fmt.Errorf("注册实例失败: %v", err)
	}
	
	// 启动租约续期
	ch, kaerr := er.client.KeepAlive(ctx, lease.ID)
	if kaerr != nil {
		return fmt.Errorf("启动租约续期失败: %v", kaerr)
	}
	
	// 异步处理租约续期响应
	go func() {
		for ka := range ch {
			if ka != nil {
				er.logger.Printf("租约续期成功: %s/%s (TTL: %d秒)", instance.Name, instance.ID, ka.TTL)
			}
		}
	}()
	
	er.logger.Printf("服务实例注册成功: %s/%s (%s)", instance.Name, instance.ID, instance.Address)
	
	// 注册到健康检查管理器
	if er.healthManager != nil {
		er.healthManager.RegisterInstance(instance)
	}
	
	// 更新本地缓存
	if er.cache != nil {
		er.cache.updateInstance(instance.Name, instance)
	}
	
	return nil
}

// Deregister 注销服务实例
func (er *EtcdRegistry) Deregister(ctx context.Context, instanceID string) error {
	if instanceID == "" {
		return fmt.Errorf("实例ID不能为空")
	}
	
	// 查找实例所属服务（遍历所有服务查找）
	services, err := er.GetServices(ctx)
	if err != nil {
		return fmt.Errorf("获取服务列表失败: %v", err)
	}
	
	var targetKey string
	var serviceName string
	
	for _, service := range services {
		key := er.buildInstanceKey(service, instanceID)
		resp, err := er.client.Get(ctx, key)
		if err != nil {
			continue
		}
		
		if len(resp.Kvs) > 0 {
			targetKey = key
			serviceName = service
			break
		}
	}
	
	if targetKey == "" {
		return fmt.Errorf("实例 %s 不存在", instanceID)
	}
	
	// 删除实例
	_, err = er.client.Delete(ctx, targetKey)
	if err != nil {
		return fmt.Errorf("删除实例失败: %v", err)
	}
	
	er.logger.Printf("服务实例注销成功: %s/%s", serviceName, instanceID)
	
	// 从健康检查管理器中移除
	if er.healthManager != nil {
		er.healthManager.UnregisterInstance(instanceID)
	}
	
	// 更新本地缓存
	if er.cache != nil {
		er.cache.removeInstance(serviceName, instanceID)
	}
	
	return nil
}

// List 列出服务的所有实例
func (er *EtcdRegistry) List(ctx context.Context, serviceName string) ([]*ServiceInstance, error) {
	if serviceName == "" {
		return nil, fmt.Errorf("服务名称不能为空")
	}
	
	// 优先从本地缓存获取
	if er.cache != nil {
		if instances, ok := er.cache.getInstances(serviceName); ok {
			return instances, nil
		}
	}
	
	// 从Etcd获取
	return er.listFromEtcd(ctx, serviceName)
}

// listFromEtcd 从Etcd获取服务实例列表
func (er *EtcdRegistry) listFromEtcd(ctx context.Context, serviceName string) ([]*ServiceInstance, error) {
	// 构建服务键前缀
	keyPrefix := er.buildServiceKey(serviceName)
	
	// 获取服务下的所有实例
	resp, err := er.client.Get(ctx, keyPrefix, clientv3.WithPrefix())
	if err != nil {
		return nil, fmt.Errorf("获取服务实例失败: %v", err)
	}
	
	var instances []*ServiceInstance
	for _, kv := range resp.Kvs {
		var instance ServiceInstance
		if err := json.Unmarshal(kv.Value, &instance); err != nil {
			er.logger.Printf("解析实例数据失败: %v", err)
			continue
		}
		
		// 只返回健康的实例
		if instance.Health == HealthHealthy {
			instances = append(instances, &instance)
		}
	}
	
	// 更新本地缓存
	if er.cache != nil {
		er.cache.setInstances(serviceName, instances)
	}
	
	return instances, nil
}

// Watch 监听服务变更
func (er *EtcdRegistry) Watch(ctx context.Context, serviceName string) (Watcher, error) {
	if serviceName == "" {
		return nil, fmt.Errorf("服务名称不能为空")
	}
	
	er.watcherMu.Lock()
	defer er.watcherMu.Unlock()
	
	// 检查是否已有监听器
	if watcher, exists := er.watchers[serviceName]; exists {
		return watcher, nil
	}
	
	// 创建新的监听器
	watcher := newEtcdWatcher(er, serviceName)
	er.watchers[serviceName] = watcher
	
	// 启动监听
	go watcher.watch(ctx)
	
	er.logger.Printf("开始监听服务变更: %s", serviceName)
	
	return watcher, nil
}

// GetServices 获取所有服务列表
func (er *EtcdRegistry) GetServices(ctx context.Context) ([]string, error) {
	// 获取所有服务键
	resp, err := er.client.Get(ctx, er.config.KeyPrefix, clientv3.WithPrefix(), clientv3.WithKeysOnly())
	if err != nil {
		return nil, fmt.Errorf("获取服务列表失败: %v", err)
	}
	
	serviceSet := make(map[string]struct{})
	for _, kv := range resp.Kvs {
		// 解析服务名称
		key := string(kv.Key)
		if strings.HasPrefix(key, er.config.KeyPrefix) {
			parts := strings.Split(strings.TrimPrefix(key, er.config.KeyPrefix), "/")
			if len(parts) >= 1 && parts[0] != "" {
				serviceSet[parts[0]] = struct{}{}
			}
		}
	}
	
	services := make([]string, 0, len(serviceSet))
	for service := range serviceSet {
		services = append(services, service)
	}
	
	return services, nil
}

// UpdateHealth 更新服务实例健康状态
func (er *EtcdRegistry) UpdateHealth(ctx context.Context, instanceID string, status HealthStatus) error {
	if instanceID == "" {
		return fmt.Errorf("实例ID不能为空")
	}
	
	// 查找实例
	services, err := er.GetServices(ctx)
	if err != nil {
		return fmt.Errorf("获取服务列表失败: %v", err)
	}
	
	var targetKey string
	var serviceName string
	var instance *ServiceInstance
	
	for _, service := range services {
		key := er.buildInstanceKey(service, instanceID)
		resp, err := er.client.Get(ctx, key)
		if err != nil {
			continue
		}
		
		if len(resp.Kvs) > 0 {
			targetKey = key
			serviceName = service
			
			// 解析实例信息
			if err := json.Unmarshal(resp.Kvs[0].Value, &instance); err != nil {
				return fmt.Errorf("解析实例信息失败: %v", err)
			}
			break
		}
	}
	
	if instance == nil {
		return fmt.Errorf("实例 %s 不存在", instanceID)
	}
	
	// 更新健康状态
	oldStatus := instance.Health
	instance.Health = status
	instance.LastSeen = time.Now()
	
	// 序列化更新后的实例信息
	instanceData, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("序列化实例信息失败: %v", err)
	}
	
	// 更新到Etcd
	_, err = er.client.Put(ctx, targetKey, string(instanceData))
	if err != nil {
		return fmt.Errorf("更新实例健康状态失败: %v", err)
	}
	
	er.logger.Printf("实例健康状态更新: %s/%s %s -> %s", serviceName, instanceID, oldStatus, status)
	
	// 更新本地缓存
	if er.cache != nil {
		er.cache.updateInstance(serviceName, instance)
	}
	
	return nil
}

// Close 关闭注册中心
func (er *EtcdRegistry) Close() error {
	er.cancel()
	
	// 停止健康检查管理器
	if er.healthManager != nil {
		er.healthManager.Stop()
	}
	
	// 关闭所有监听器
	er.watcherMu.Lock()
	for serviceName, watcher := range er.watchers {
		watcher.Stop()
		delete(er.watchers, serviceName)
	}
	er.watcherMu.Unlock()
	
	// 关闭缓存
	if er.cache != nil {
		er.cache.close()
	}
	
	// 关闭Etcd客户端
	err := er.client.Close()
	if err != nil {
		er.logger.Printf("关闭Etcd客户端失败: %v", err)
	}
	
	er.logger.Printf("Etcd注册中心已关闭")
	
	return err
}

// 内部辅助方法

// buildServiceKey 构建服务键
func (er *EtcdRegistry) buildServiceKey(serviceName string) string {
	return filepath.Join(er.config.KeyPrefix, serviceName) + "/"
}

// buildInstanceKey 构建实例键
func (er *EtcdRegistry) buildInstanceKey(serviceName, instanceID string) string {
	return filepath.Join(er.config.KeyPrefix, serviceName, instanceID)
}

// etcdWatcher Etcd监听器实现
type etcdWatcher struct {
	registry    *EtcdRegistry
	serviceName string
	eventCh     chan *RegistryEvent
	cancel      context.CancelFunc
}

// newEtcdWatcher 创建新的Etcd监听器
func newEtcdWatcher(registry *EtcdRegistry, serviceName string) *etcdWatcher {
	return &etcdWatcher{
		registry:    registry,
		serviceName: serviceName,
		eventCh:     make(chan *RegistryEvent, 100),
	}
}

// Events 返回事件通道
func (w *etcdWatcher) Events() <-chan *RegistryEvent {
	return w.eventCh
}

// Stop 停止监听
func (w *etcdWatcher) Stop() {
	if w.cancel != nil {
		w.cancel()
	}
	close(w.eventCh)
	
	// 从注册表中移除
	w.registry.watcherMu.Lock()
	delete(w.registry.watchers, w.serviceName)
	w.registry.watcherMu.Unlock()
}

// watch 开始监听
func (w *etcdWatcher) watch(ctx context.Context) {
	watchCtx, cancel := context.WithCancel(ctx)
	w.cancel = cancel
	defer cancel()
	
	keyPrefix := w.registry.buildServiceKey(w.serviceName)
	
	// 监听服务键变化
	watchChan := w.registry.client.Watch(watchCtx, keyPrefix, clientv3.WithPrefix())
	
	for {
		select {
		case <-watchCtx.Done():
			return
		case wresp, ok := <-watchChan:
			if !ok {
				w.registry.logger.Printf("监听通道关闭: %s", w.serviceName)
				return
			}
			
			if wresp.Err() != nil {
				w.registry.logger.Printf("监听错误: %s, %v", w.serviceName, wresp.Err())
				continue
			}
			
			// 处理事件
			for _, event := range wresp.Events {
				w.handleEtcdEvent(event)
			}
		}
	}
}

// handleEtcdEvent 处理Etcd事件
func (w *etcdWatcher) handleEtcdEvent(event *clientv3.Event) {
	var registryEvent *RegistryEvent
	
	switch event.Type {
	case clientv3.EventTypePut:
		// 实例注册或更新
		var instance ServiceInstance
		if err := json.Unmarshal(event.Kv.Value, &instance); err != nil {
			w.registry.logger.Printf("解析实例数据失败: %v", err)
			return
		}
		
		registryEvent = &RegistryEvent{
			Type:     EventRegister,
			Service:  w.serviceName,
			Instance: &instance,
			Time:     time.Now(),
		}
		
		// 更新本地缓存
		if w.registry.cache != nil {
			w.registry.cache.updateInstance(w.serviceName, &instance)
		}
		
	case clientv3.EventTypeDelete:
		// 实例注销
		// 从键中解析实例ID
		key := string(event.Kv.Key)
		parts := strings.Split(key, "/")
		if len(parts) == 0 {
			return
		}
		instanceID := parts[len(parts)-1]
		
		registryEvent = &RegistryEvent{
			Type:    EventDeregister,
			Service: w.serviceName,
			Instance: &ServiceInstance{
				ID: instanceID,
			},
			Time: time.Now(),
		}
		
		// 更新本地缓存
		if w.registry.cache != nil {
			w.registry.cache.removeInstance(w.serviceName, instanceID)
		}
	}
	
	if registryEvent != nil {
		select {
		case w.eventCh <- registryEvent:
		default:
			w.registry.logger.Printf("事件通道已满，丢弃事件: %s", w.serviceName)
		}
	}
}

// etcdCache 本地缓存实现
type etcdCache struct {
	registry *EtcdRegistry
	cache    map[string][]*ServiceInstance // serviceName -> instances
	mu       sync.RWMutex
	
	refreshInterval time.Duration
	ctx             context.Context
	cancel          context.CancelFunc
}

// newEtcdCache 创建新的Etcd缓存
func newEtcdCache(registry *EtcdRegistry, refreshInterval time.Duration) *etcdCache {
	ctx, cancel := context.WithCancel(context.Background())
	
	cache := &etcdCache{
		registry:        registry,
		cache:           make(map[string][]*ServiceInstance),
		refreshInterval: refreshInterval,
		ctx:             ctx,
		cancel:          cancel,
	}
	
	// 启动后台刷新
	go cache.backgroundRefresh()
	
	return cache
}

// getInstances 获取缓存的实例列表
func (c *etcdCache) getInstances(serviceName string) ([]*ServiceInstance, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	instances, exists := c.cache[serviceName]
	if !exists {
		return nil, false
	}
	
	// 返回副本
	result := make([]*ServiceInstance, len(instances))
	for i, instance := range instances {
		instanceCopy := *instance
		result[i] = &instanceCopy
	}
	
	return result, true
}

// setInstances 设置缓存的实例列表
func (c *etcdCache) setInstances(serviceName string, instances []*ServiceInstance) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.cache[serviceName] = instances
}

// updateInstance 更新缓存中的实例
func (c *etcdCache) updateInstance(serviceName string, instance *ServiceInstance) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	instances, exists := c.cache[serviceName]
	if !exists {
		c.cache[serviceName] = []*ServiceInstance{instance}
		return
	}
	
	// 查找并更新现有实例
	found := false
	for i, existing := range instances {
		if existing.ID == instance.ID {
			instances[i] = instance
			found = true
			break
		}
	}
	
	// 如果没找到，添加新实例
	if !found {
		c.cache[serviceName] = append(instances, instance)
	}
}

// removeInstance 从缓存中移除实例
func (c *etcdCache) removeInstance(serviceName, instanceID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	instances, exists := c.cache[serviceName]
	if !exists {
		return
	}
	
	// 移除指定实例
	for i, instance := range instances {
		if instance.ID == instanceID {
			c.cache[serviceName] = append(instances[:i], instances[i+1:]...)
			break
		}
	}
	
	// 如果服务没有实例了，删除缓存条目
	if len(c.cache[serviceName]) == 0 {
		delete(c.cache, serviceName)
	}
}

// backgroundRefresh 后台刷新缓存
func (c *etcdCache) backgroundRefresh() {
	ticker := time.NewTicker(c.refreshInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.refreshCache()
		}
	}
}

// refreshCache 刷新缓存
func (c *etcdCache) refreshCache() {
	c.mu.RLock()
	services := make([]string, 0, len(c.cache))
	for serviceName := range c.cache {
		services = append(services, serviceName)
	}
	c.mu.RUnlock()
	
	// 刷新每个已缓存的服务
	for _, serviceName := range services {
		ctx, cancel := context.WithTimeout(c.ctx, c.registry.config.CacheSyncTimeout)
		instances, err := c.registry.listFromEtcd(ctx, serviceName)
		cancel()
		
		if err != nil {
			c.registry.logger.Printf("刷新缓存失败: %s, %v", serviceName, err)
			continue
		}
		
		c.setInstances(serviceName, instances)
	}
}

// close 关闭缓存
func (c *etcdCache) close() {
	c.cancel()
}