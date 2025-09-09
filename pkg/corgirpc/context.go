package corgirpc

import (
	"context"
	"time"
)

// ContextKey is the type for context keys
type ContextKey string

const (
	// ContextKeyRequestID is the key for request ID
	ContextKeyRequestID ContextKey = "request_id"
	// ContextKeyTimeout is the key for request timeout
	ContextKeyTimeout ContextKey = "timeout"
	// ContextKeyMetadata is the key for metadata
	ContextKeyMetadata ContextKey = "metadata"
)

// WithRequestID adds a request ID to the context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, ContextKeyRequestID, requestID)
}

// GetRequestID gets the request ID from context
func GetRequestID(ctx context.Context) (string, bool) {
	requestID, ok := ctx.Value(ContextKeyRequestID).(string)
	return requestID, ok
}

// WithTimeout adds a timeout to the context
func WithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, timeout)
}

// WithMetadata adds metadata to the context
func WithMetadata(ctx context.Context, metadata map[string]string) context.Context {
	return context.WithValue(ctx, ContextKeyMetadata, metadata)
}

// GetMetadata gets metadata from context
func GetMetadata(ctx context.Context) (map[string]string, bool) {
	metadata, ok := ctx.Value(ContextKeyMetadata).(map[string]string)
	return metadata, ok
}