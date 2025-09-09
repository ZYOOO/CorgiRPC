package balancer

import (
	"math/rand"
	"time"
)

// RandomBalancer implements random load balancing
type RandomBalancer struct {
	servers []string
	rnd     *rand.Rand
}

// NewRandomBalancer creates a new random balancer
func NewRandomBalancer(servers []string) *RandomBalancer {
	return &RandomBalancer{
		servers: servers,
		rnd:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Select selects a server using random algorithm
func (r *RandomBalancer) Select() string {
	if len(r.servers) == 0 {
		return ""
	}
	
	index := r.rnd.Intn(len(r.servers))
	return r.servers[index]
}

// UpdateServers updates the server list
func (r *RandomBalancer) UpdateServers(servers []string) {
	r.servers = servers
}