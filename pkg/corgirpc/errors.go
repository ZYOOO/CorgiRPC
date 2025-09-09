package corgirpc

import "fmt"

// Error types
const (
	ErrTypeNetwork     = "NETWORK_ERROR"
	ErrTypeTimeout     = "TIMEOUT_ERROR"
	ErrTypeCodec       = "CODEC_ERROR"
	ErrTypeService     = "SERVICE_ERROR"
	ErrTypeAuth        = "AUTH_ERROR"
	ErrTypeRateLimit   = "RATE_LIMIT_ERROR"
	ErrTypeCircuit     = "CIRCUIT_BREAKER_ERROR"
)

// RPCError represents an RPC error
type RPCError struct {
	Type    string
	Code    int
	Message string
	Cause   error
}

// Error implements the error interface
func (e *RPCError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Type, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Type, e.Message)
}

// Unwrap returns the underlying error
func (e *RPCError) Unwrap() error {
	return e.Cause
}

// NewRPCError creates a new RPC error
func NewRPCError(errorType string, code int, message string, cause error) *RPCError {
	return &RPCError{
		Type:    errorType,
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// IsNetworkError checks if the error is a network error
func IsNetworkError(err error) bool {
	if rpcErr, ok := err.(*RPCError); ok {
		return rpcErr.Type == ErrTypeNetwork
	}
	return false
}

// IsTimeoutError checks if the error is a timeout error
func IsTimeoutError(err error) bool {
	if rpcErr, ok := err.(*RPCError); ok {
		return rpcErr.Type == ErrTypeTimeout
	}
	return false
}

// IsRetryableError checks if the error is retryable
func IsRetryableError(err error) bool {
	return IsNetworkError(err) || IsTimeoutError(err)
}