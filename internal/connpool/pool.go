package connpool

import (
	"errors"
	"net"
	"sync"
	"time"
)

// Pool represents a connection pool
type Pool struct {
	mu       sync.Mutex
	conns    []net.Conn
	factory  func() (net.Conn, error)
	maxConns int
	timeout  time.Duration
}

// NewPool creates a new connection pool
func NewPool(maxConns int, timeout time.Duration, factory func() (net.Conn, error)) *Pool {
	return &Pool{
		conns:    make([]net.Conn, 0, maxConns),
		factory:  factory,
		maxConns: maxConns,
		timeout:  timeout,
	}
}

// Get retrieves a connection from the pool
func (p *Pool) Get() (net.Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if len(p.conns) > 0 {
		conn := p.conns[len(p.conns)-1]
		p.conns = p.conns[:len(p.conns)-1]
		return conn, nil
	}
	
	if p.factory == nil {
		return nil, errors.New("connection factory not set")
	}
	
	return p.factory()
}

// Put returns a connection to the pool
func (p *Pool) Put(conn net.Conn) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if len(p.conns) >= p.maxConns {
		return conn.Close()
	}
	
	p.conns = append(p.conns, conn)
	return nil
}

// Close closes all connections in the pool
func (p *Pool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	for _, conn := range p.conns {
		conn.Close()
	}
	p.conns = p.conns[:0]
	
	return nil
}