package observability

import (
	"net/http"
	_ "net/http/pprof"
)

// PprofServer provides pprof debugging endpoints
type PprofServer struct {
	addr string
}

// NewPprofServer creates a new pprof server
func NewPprofServer(addr string) *PprofServer {
	return &PprofServer{addr: addr}
}

// Start starts the pprof server
func (p *PprofServer) Start() error {
	return http.ListenAndServe(p.addr, nil)
}

// StartAsync starts the pprof server in a goroutine
func (p *PprofServer) StartAsync() {
	go func() {
		if err := p.Start(); err != nil {
			// Log error but don't crash the main application
		}
	}()
}