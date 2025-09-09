package transport

import "sync"

// Mux handles multiple connections
type Mux struct {
	mu     sync.RWMutex
	conns  map[string]interface{}
}

// NewMux creates a new multiplexer
func NewMux() *Mux {
	return &Mux{
		conns: make(map[string]interface{}),
	}
}

// AddConn adds a connection to the multiplexer
func (m *Mux) AddConn(id string, conn interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.conns[id] = conn
}

// GetConn retrieves a connection from the multiplexer
func (m *Mux) GetConn(id string) (interface{}, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	conn, ok := m.conns[id]
	return conn, ok
}

// RemoveConn removes a connection from the multiplexer
func (m *Mux) RemoveConn(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.conns, id)
}