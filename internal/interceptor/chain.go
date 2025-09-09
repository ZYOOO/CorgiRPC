package interceptor

// Interceptor defines the interface for interceptors
type Interceptor interface {
	Intercept() error
}

// Chain manages the interceptor chain
type Chain struct {
	interceptors []Interceptor
}

// NewChain creates a new interceptor chain
func NewChain(interceptors ...Interceptor) *Chain {
	return &Chain{
		interceptors: interceptors,
	}
}

// Execute runs all interceptors in the chain
func (c *Chain) Execute() error {
	for _, interceptor := range c.interceptors {
		if err := interceptor.Intercept(); err != nil {
			return err
		}
	}
	return nil
}