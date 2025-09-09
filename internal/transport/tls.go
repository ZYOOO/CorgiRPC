package transport

import (
	"crypto/tls"
	"net"
)

// TLSConfig holds TLS configuration
type TLSConfig struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

// NewTLSListener creates a new TLS listener
func NewTLSListener(addr string, config *TLSConfig) (net.Listener, error) {
	cert, err := tls.LoadX509KeyPair(config.CertFile, config.KeyFile)
	if err != nil {
		return nil, err
	}
	
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}
	
	return tls.Listen("tcp", addr, tlsConfig)
}