package spi

// RegistryInterface defines the service registry interface
type RegistryInterface interface {
	Register(service, addr string) error
	Discover(service string) ([]string, error)
	Heartbeat(service, addr string) error
}

// CodecInterface defines the codec interface  
type CodecInterface interface {
	ReadHeader(h interface{}) error
	ReadBody(body interface{}) error
	Write(h interface{}, body interface{}) error
	Close() error
}

// CompressorInterface defines the compressor interface
type CompressorInterface interface {
	Compress([]byte) ([]byte, error)
	Decompress([]byte) ([]byte, error)
}