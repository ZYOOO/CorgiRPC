package balancer

import (
	"sync"
	"time"
)

// ServerStats holds statistics for a server
type ServerStats struct {
	addr         string
	avgLatency   time.Duration
	totalRequests int64
	alpha        float64 // EWMA smoothing factor
}

// EWMABalancer implements EWMA (Exponentially Weighted Moving Average) load balancing
type EWMABalancer struct {
	mu    sync.RWMutex
	stats map[string]*ServerStats
}

// NewEWMABalancer creates a new EWMA balancer
func NewEWMABalancer(servers []string) *EWMABalancer {
	stats := make(map[string]*ServerStats)
	for _, server := range servers {
		stats[server] = &ServerStats{
			addr:  server,
			alpha: 0.2, // Default smoothing factor
		}
	}
	
	return &EWMABalancer{
		stats: stats,
	}
}

// Select selects a server with lowest average latency
func (e *EWMABalancer) Select() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	
	if len(e.stats) == 0 {
		return ""
	}
	
	var bestServer string
	var minLatency time.Duration = time.Hour // Initialize with a high value
	
	for addr, stats := range e.stats {
		if stats.avgLatency < minLatency || bestServer == "" {
			minLatency = stats.avgLatency
			bestServer = addr
		}
	}
	
	return bestServer
}

// UpdateLatency updates the latency for a server using EWMA
func (e *EWMABalancer) UpdateLatency(server string, latency time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	stats, ok := e.stats[server]
	if !ok {
		return
	}
	
	if stats.totalRequests == 0 {
		stats.avgLatency = latency
	} else {
		// EWMA formula: new_avg = alpha * new_value + (1-alpha) * old_avg
		newAvg := time.Duration(float64(stats.alpha)*float64(latency) + (1-stats.alpha)*float64(stats.avgLatency))
		stats.avgLatency = newAvg
	}
	
	stats.totalRequests++
}