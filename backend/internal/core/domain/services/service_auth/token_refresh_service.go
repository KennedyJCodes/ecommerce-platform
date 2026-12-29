package service_auth

import (
	"context"
	"time"

	models_auth "github.com/KennedyJCodes/ecommerce-platform/internal/core/domain/models/auth"
	"github.com/KennedyJCodes/ecommerce-platform/internal/core/ports/input"
	"github.com/KennedyJCodes/ecommerce-platform/internal/core/ports/output"
	"github.com/KennedyJCodes/ecommerce-platform/pkg/errors"
)

type TokenRefreshService struct {
	tokenService  output.TokenService
	blacklistRepo output.TokenBlacklistPort
}

func NewTokenRefreshService(tokenService output.TokenService, blacklistRepo output.TokenBlacklistPort) input.TokenRefreshService {
	return &TokenRefreshService{tokenService: tokenService, blacklistRepo: blacklistRepo}
}

func (s *TokenRefreshService) Refresh(ctx context.Context, refreshToken string) (*models_auth.TokenPair, error) {
	claims, err := s.tokenService.ValidateToken(refreshToken)
	if err != nil {
		return nil, errors.NewAuthError("Invalid or expired refresh token").WithError(err)
	}
	if claims.Type != string(models_auth.TokenTypeRefresh) || claims.ID == "" || claims.ExpiresAt == nil {
		return nil, errors.NewAuthError("Invalid refresh token")
	}

	blacklisted, err := s.blacklistRepo.IsBlacklisted(ctx, claims.ID)
	if err != nil {
		return nil, errors.NewInternalError("Error checking refresh token revocation").WithError(err)
	}
	if blacklisted {
		return nil, errors.NewAuthError("Refresh token revoked")
	}

	tokens, err := (&BaseAuthService{TokenService: s.tokenService}).GenerateTokenPair(claims.UserID, claims.UserName)
	if err != nil {
		return nil, err
	}

	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl < 0 {
		ttl = 0
	}
	if err := s.blacklistRepo.Add(ctx, claims.ID, ttl); err != nil {
		return nil, errors.NewInternalError("Error revoking refresh token").WithError(err)
	}

	return tokens, nil
}
