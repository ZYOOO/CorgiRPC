package registry

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

// HealthChecker defines the interface for health checking
type HealthChecker interface {
	Check(ctx context.Context, instance *ServiceInstance) HealthStatus
	Name() string
}

// HealthCheckConfig configures health check behavior
type HealthCheckConfig struct {
	// Interval between health checks
	Interval time.Duration `json:"interval"`
	// Timeout for individual health check
	Timeout time.Duration `json:"timeout"`
	// Number of consecutive failures before marking unhealthy
	FailureThreshold int `json:"failure_threshold"`
	// Number of consecutive successes before marking healthy
	SuccessThreshold int `json:"success_threshold"`
	// HTTP path for HTTP health checks
	HTTPPath string `json:"http_path"`
	// Enable different check types
	EnableTCP  bool `json:"enable_tcp"`
	EnableHTTP bool `json:"enable_http"`
}

// DefaultHealthCheckConfig returns default health check configuration
func DefaultHealthCheckConfig() *HealthCheckConfig {
	return &HealthCheckConfig{
		Interval:         30 * time.Second,
		Timeout:          5 * time.Second,
		FailureThreshold: 3,
		SuccessThreshold: 2,
		HTTPPath:         "/health",
		EnableTCP:        true,
		EnableHTTP:       true,
	}
}

// TCPHealthChecker checks if TCP connection can be established
type TCPHealthChecker struct{}

func (c *TCPHealthChecker) Name() string {
	return "tcp"
}

func (c *TCPHealthChecker) Check(ctx context.Context, instance *ServiceInstance) HealthStatus {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", instance.Address, instance.Port), 5*time.Second)
	if err != nil {
		return HealthUnhealthy
	}
	conn.Close()
	return HealthHealthy
}

// HTTPHealthChecker checks HTTP health endpoint
type HTTPHealthChecker struct {
	Path   string
	Client *http.Client
}

func NewHTTPHealthChecker(path string) *HTTPHealthChecker {
	return &HTTPHealthChecker{
		Path: path,
		Client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *HTTPHealthChecker) Name() string {
	return "http"
}

func (c *HTTPHealthChecker) Check(ctx context.Context, instance *ServiceInstance) HealthStatus {
	url := fmt.Sprintf("http://%s:%d%s", instance.Address, instance.Port, c.Path)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return HealthUnhealthy
	}
	
	resp, err := c.Client.Do(req)
	if err != nil {
		return HealthUnhealthy
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return HealthHealthy
	}
	
	return HealthUnhealthy
}

// HealthCheckManager manages health checks for service instances
type HealthCheckManager struct {
	registry    Registry
	config      *HealthCheckConfig
	checkers    []HealthChecker
	instances   map[string]*healthCheckState
	mu          sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
	logger      *log.Logger
}

// healthCheckState tracks health check state for an instance
type healthCheckState struct {
	instance         *ServiceInstance
	consecutiveSuccesses int
	consecutiveFailures  int
	lastCheck           time.Time
	lastStatus          HealthStatus
}

// NewHealthCheckManager creates a new health check manager
func NewHealthCheckManager(registry Registry, config *HealthCheckConfig) *HealthCheckManager {
	if config == nil {
		config = DefaultHealthCheckConfig()
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	manager := &HealthCheckManager{
		registry:  registry,
		config:    config,
		checkers:  make([]HealthChecker, 0),
		instances: make(map[string]*healthCheckState),
		ctx:       ctx,
		cancel:    cancel,
		logger:    log.New(log.Writer(), "[HealthCheck] ", log.LstdFlags),
	}
	
	// Add default checkers
	if config.EnableTCP {
		manager.AddChecker(&TCPHealthChecker{})
	}
	if config.EnableHTTP {
		manager.AddChecker(NewHTTPHealthChecker(config.HTTPPath))
	}
	
	return manager
}

// AddChecker adds a health checker
func (hm *HealthCheckManager) AddChecker(checker HealthChecker) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.checkers = append(hm.checkers, checker)
}

// Start begins health checking
func (hm *HealthCheckManager) Start() {
	go hm.healthCheckLoop()
	hm.logger.Printf("Health check manager started with interval %v", hm.config.Interval)
}

// Stop stops health checking
func (hm *HealthCheckManager) Stop() {
	hm.cancel()
	hm.logger.Println("Health check manager stopped")
}

// RegisterInstance adds an instance for health checking
func (hm *HealthCheckManager) RegisterInstance(instance *ServiceInstance) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	
	hm.instances[instance.ID] = &healthCheckState{
		instance:   instance,
		lastStatus: instance.Health,
		lastCheck:  time.Now(),
	}
	
	hm.logger.Printf("Registered instance %s for health checking", instance.ID)
}

// UnregisterInstance removes an instance from health checking
func (hm *HealthCheckManager) UnregisterInstance(instanceID string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	
	delete(hm.instances, instanceID)
	hm.logger.Printf("Unregistered instance %s from health checking", instanceID)
}

// GetInstanceHealth returns current health status of an instance
func (hm *HealthCheckManager) GetInstanceHealth(instanceID string) (HealthStatus, bool) {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	
	state, exists := hm.instances[instanceID]
	if !exists {
		return HealthUnknown, false
	}
	
	return state.lastStatus, true
}

// healthCheckLoop runs the health check loop
func (hm *HealthCheckManager) healthCheckLoop() {
	ticker := time.NewTicker(hm.config.Interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-hm.ctx.Done():
			return
		case <-ticker.C:
			hm.performHealthChecks()
		}
	}
}

// performHealthChecks performs health checks on all registered instances
func (hm *HealthCheckManager) performHealthChecks() {
	hm.mu.RLock()
	instances := make([]*healthCheckState, 0, len(hm.instances))
	for _, state := range hm.instances {
		instances = append(instances, state)
	}
	hm.mu.RUnlock()
	
	var wg sync.WaitGroup
	for _, state := range instances {
		wg.Add(1)
		go func(state *healthCheckState) {
			defer wg.Done()
			hm.checkInstance(state)
		}(state)
	}
	wg.Wait()
}

// checkInstance performs health check on a single instance
func (hm *HealthCheckManager) checkInstance(state *healthCheckState) {
	ctx, cancel := context.WithTimeout(hm.ctx, hm.config.Timeout)
	defer cancel()
	
	// Run all checkers
	allHealthy := true
	for _, checker := range hm.checkers {
		status := checker.Check(ctx, state.instance)
		if status != HealthHealthy {
			allHealthy = false
			hm.logger.Printf("Health check %s failed for instance %s", checker.Name(), state.instance.ID)
			break
		}
	}
	
	// Update state based on check results
	hm.mu.Lock()
	defer hm.mu.Unlock()
	
	state.lastCheck = time.Now()
	
	if allHealthy {
		state.consecutiveFailures = 0
		state.consecutiveSuccesses++
		
		// Mark healthy if enough consecutive successes
		if state.lastStatus != HealthHealthy && state.consecutiveSuccesses >= hm.config.SuccessThreshold {
			state.lastStatus = HealthHealthy
			hm.updateInstanceHealth(state.instance.ID, HealthHealthy)
			hm.logger.Printf("Instance %s marked as healthy", state.instance.ID)
		}
	} else {
		state.consecutiveSuccesses = 0
		state.consecutiveFailures++
		
		// Mark unhealthy if enough consecutive failures
		if state.lastStatus == HealthHealthy && state.consecutiveFailures >= hm.config.FailureThreshold {
			state.lastStatus = HealthUnhealthy
			hm.updateInstanceHealth(state.instance.ID, HealthUnhealthy)
			hm.logger.Printf("Instance %s marked as unhealthy", state.instance.ID)
		} else if state.consecutiveFailures >= hm.config.FailureThreshold*2 {
			// Mark critical after extended failures
			state.lastStatus = HealthCritical
			hm.updateInstanceHealth(state.instance.ID, HealthCritical)
			hm.logger.Printf("Instance %s marked as critical", state.instance.ID)
		}
	}
}

// updateInstanceHealth updates the health status in the registry
func (hm *HealthCheckManager) updateInstanceHealth(instanceID string, status HealthStatus) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err := hm.registry.UpdateHealth(ctx, instanceID, status)
	if err != nil {
		hm.logger.Printf("Failed to update health status for instance %s: %v", instanceID, err)
	}
}

// GetHealthCheckStats returns health check statistics
func (hm *HealthCheckManager) GetHealthCheckStats() map[string]interface{} {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	
	stats := map[string]interface{}{
		"total_instances": len(hm.instances),
		"healthy_count":   0,
		"unhealthy_count": 0,
		"critical_count":  0,
		"unknown_count":   0,
	}
	
	for _, state := range hm.instances {
		switch state.lastStatus {
		case HealthHealthy:
			stats["healthy_count"] = stats["healthy_count"].(int) + 1
		case HealthUnhealthy:
			stats["unhealthy_count"] = stats["unhealthy_count"].(int) + 1
		case HealthCritical:
			stats["critical_count"] = stats["critical_count"].(int) + 1
		default:
			stats["unknown_count"] = stats["unknown_count"].(int) + 1
		}
	}
	
	return stats
}