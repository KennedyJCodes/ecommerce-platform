// Package input defines interfaces for user authentication, registration, and input validation operations.
// These interfaces serve as contracts for service implementations that handle core application logic.
package input

import (
	"context"

	"github.com/KennedyJCodes/ecommerce-platform/internal/core/domain/dto/auth"
	"github.com/KennedyJCodes/ecommerce-platform/internal/core/domain/models/auth"
)

// UserServiceLogin defines the interface for user authentication operations.
// Implementations should verify user credentials and provide JWT tokens for authenticated sessions.
type UserServiceLogin interface {
	// Login authenticates a user using account credentials.
	// Returns a TokenPair containing access and refresh tokens, the CSRF token,
	// or an error if verification fails.
	Login(ctx context.Context, request dto.LoginRequest) (*models_auth.TokenPair, string, error)
}

// UserServiceRegister defines the interface for user registration operations.
// Implementations should handle new user account creation and provide JWT tokens upon successful registration.
type UserServiceRegister interface {
	// Register stores a pending user and sends its verification code.
	Register(ctx context.Context, request dto.RegisterAccount) (string, error)
}

// TokenRefreshService rotates a valid refresh token and revokes the token it replaces.
type TokenRefreshService interface {
	Refresh(ctx context.Context, refreshToken string) (*models_auth.TokenPair, error)
}
