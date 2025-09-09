package interceptor

import "errors"

// AuthInterceptor provides authentication functionality
type AuthInterceptor struct {
	token string
}

// NewAuthInterceptor creates a new auth interceptor
func NewAuthInterceptor(token string) *AuthInterceptor {
	return &AuthInterceptor{token: token}
}

// Intercept implements the Interceptor interface
func (a *AuthInterceptor) Intercept() error {
	if a.token == "" {
		return errors.New("authentication token required")
	}
	// TODO: Implement actual authentication logic
	return nil
}