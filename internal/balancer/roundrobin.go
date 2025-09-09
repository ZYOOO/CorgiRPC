package balancer

import "sync"

// RoundRobinBalancer implements round-robin load balancing
type RoundRobinBalancer struct {
	mu      sync.Mutex
	servers []string
	current int
}

// NewRoundRobinBalancer creates a new round-robin balancer
func NewRoundRobinBalancer(servers []string) *RoundRobinBalancer {
	return &RoundRobinBalancer{
		servers: servers,
		current: 0,
	}
}

// Select selects a server using round-robin algorithm
func (r *RoundRobinBalancer) Select() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if len(r.servers) == 0 {
		return ""
	}
	
	server := r.servers[r.current]
	r.current = (r.current + 1) % len(r.servers)
	return server
}

// UpdateServers updates the server list
func (r *RoundRobinBalancer) UpdateServers(servers []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.servers = servers
	r.current = 0
}