package registry

import (
	"sync"
	"time"
)

// MemoryRegistry implements an in-memory service registry
type MemoryRegistry struct {
	mu       sync.RWMutex
	services map[string][]string
	timeouts map[string]time.Time
	timeout  time.Duration
}

// NewMemoryRegistry creates a new memory-based registry
func NewMemoryRegistry(timeout time.Duration) *MemoryRegistry {
	return &MemoryRegistry{
		services: make(map[string][]string),
		timeouts: make(map[string]time.Time),
		timeout:  timeout,
	}
}

// Register registers a service
func (m *MemoryRegistry) Register(service, addr string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, ok := m.services[service]; !ok {
		m.services[service] = make([]string, 0)
	}
	
	// Check if address already exists
	for _, existing := range m.services[service] {
		if existing == addr {
			m.timeouts[service+"@"+addr] = time.Now().Add(m.timeout)
			return nil
		}
	}
	
	m.services[service] = append(m.services[service], addr)
	m.timeouts[service+"@"+addr] = time.Now().Add(m.timeout)
	
	return nil
}

// Discover discovers services
func (m *MemoryRegistry) Discover(service string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	m.cleanExpired(service)
	
	if addrs, ok := m.services[service]; ok {
		result := make([]string, len(addrs))
		copy(result, addrs)
		return result, nil
	}
	
	return []string{}, nil
}

// Heartbeat updates the service heartbeat
func (m *MemoryRegistry) Heartbeat(service, addr string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	key := service + "@" + addr
	if _, ok := m.timeouts[key]; ok {
		m.timeouts[key] = time.Now().Add(m.timeout)
	}
	
	return nil
}

func (m *MemoryRegistry) cleanExpired(service string) {
	now := time.Now()
	validAddrs := make([]string, 0)
	
	for _, addr := range m.services[service] {
		key := service + "@" + addr
		if timeout, ok := m.timeouts[key]; ok && now.Before(timeout) {
			validAddrs = append(validAddrs, addr)
		} else {
			delete(m.timeouts, key)
		}
	}
	
	m.services[service] = validAddrs
}