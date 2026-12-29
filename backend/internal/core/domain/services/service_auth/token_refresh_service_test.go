package service_auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	models_auth "github.com/KennedyJCodes/ecommerce-platform/internal/core/domain/models/auth"
	"github.com/KennedyJCodes/ecommerce-platform/internal/core/domain/services/service_auth"
	"github.com/golang-jwt/jwt/v5"
)

type refreshTokenServiceMock struct {
	claims        *models_auth.Claims
	validateErr   error
	generated     []models_auth.TokenType
	generateErrAt models_auth.TokenType
}

func (m *refreshTokenServiceMock) ValidateToken(string) (*models_auth.Claims, error) {
	return m.claims, m.validateErr
}

func (m *refreshTokenServiceMock) GenerateToken(_ int, _ string, tokenType models_auth.TokenType) (string, error) {
	m.generated = append(m.generated, tokenType)
	if tokenType == m.generateErrAt {
		return "", errors.New("generation failed")
	}
	if tokenType == models_auth.TokenTypeAccess {
		return "new-access", nil
	}
	return "new-refresh", nil
}

type refreshBlacklistMock struct {
	blacklisted bool
	checkErr    error
	addErr      error
	checkedID   string
	addedID     string
	addedTTL    time.Duration
}

func (m *refreshBlacklistMock) IsBlacklisted(_ context.Context, id string) (bool, error) {
	m.checkedID = id
	return m.blacklisted, m.checkErr
}

func (m *refreshBlacklistMock) Add(_ context.Context, id string, ttl time.Duration) error {
	m.addedID, m.addedTTL = id, ttl
	return m.addErr
}

func validRefreshClaims() *models_auth.Claims {
	return &models_auth.Claims{UserID: 42, UserName: "leon", Type: string(models_auth.TokenTypeRefresh), RegisteredClaims: jwt.RegisteredClaims{ID: "old-jti", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
}

func TestTokenRefreshServiceRefreshRotatesToken(t *testing.T) {
	tokens, blacklist := &refreshTokenServiceMock{claims: validRefreshClaims()}, &refreshBlacklistMock{}
	service := service_auth.NewTokenRefreshService(tokens, blacklist)
	got, err := service.Refresh(context.Background(), "old-token")
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessToken != "new-access" || got.RefreshToken != "new-refresh" {
		t.Fatalf("unexpected tokens: %+v", got)
	}
	if blacklist.checkedID != "old-jti" || blacklist.addedID != "old-jti" {
		t.Fatalf("blacklist IDs: checked=%q added=%q", blacklist.checkedID, blacklist.addedID)
	}
	if blacklist.addedTTL <= 0 || blacklist.addedTTL > time.Hour {
		t.Fatalf("blacklist TTL = %s, want positive and at most one hour", blacklist.addedTTL)
	}
	if len(tokens.generated) != 2 || tokens.generated[0] != models_auth.TokenTypeAccess || tokens.generated[1] != models_auth.TokenTypeRefresh {
		t.Fatalf("generated token types: %v", tokens.generated)
	}
}

func TestTokenRefreshServiceRefreshRejectsInvalidAndRevokedTokens(t *testing.T) {
	tests := []struct {
		name        string
		claims      *models_auth.Claims
		validateErr error
		blacklisted bool
	}{
		{name: "validation error", claims: validRefreshClaims(), validateErr: errors.New("invalid")},
		{name: "wrong token type", claims: func() *models_auth.Claims { c := validRefreshClaims(); c.Type = "access"; return c }()},
		{name: "missing token ID", claims: func() *models_auth.Claims { c := validRefreshClaims(); c.ID = ""; return c }()},
		{name: "missing expiry", claims: func() *models_auth.Claims { c := validRefreshClaims(); c.ExpiresAt = nil; return c }()},
		{name: "revoked token", claims: validRefreshClaims(), blacklisted: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, blacklist := &refreshTokenServiceMock{claims: tt.claims, validateErr: tt.validateErr}, &refreshBlacklistMock{blacklisted: tt.blacklisted}
			got, err := service_auth.NewTokenRefreshService(tokens, blacklist).Refresh(context.Background(), "old-token")
			if err == nil || got != nil {
				t.Fatalf("Refresh() = (%v, %v), want error and nil tokens", got, err)
			}
			if len(tokens.generated) != 0 || blacklist.addedID != "" {
				t.Fatalf("invalid token caused side effects: generated=%v added=%q", tokens.generated, blacklist.addedID)
			}
		})
	}
}

func TestTokenRefreshServiceRefreshPropagatesStorageAndGenerationErrors(t *testing.T) {
	tests := []struct {
		name      string
		tokens    *refreshTokenServiceMock
		blacklist *refreshBlacklistMock
	}{
		{name: "blacklist check", tokens: &refreshTokenServiceMock{claims: validRefreshClaims()}, blacklist: &refreshBlacklistMock{checkErr: errors.New("redis unavailable")}},
		{name: "token generation", tokens: &refreshTokenServiceMock{claims: validRefreshClaims(), generateErrAt: models_auth.TokenTypeAccess}, blacklist: &refreshBlacklistMock{}},
		{name: "blacklist add", tokens: &refreshTokenServiceMock{claims: validRefreshClaims()}, blacklist: &refreshBlacklistMock{addErr: errors.New("redis unavailable")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service_auth.NewTokenRefreshService(tt.tokens, tt.blacklist).Refresh(context.Background(), "old-token")
			if err == nil || got != nil {
				t.Fatalf("Refresh() = (%v, %v), want error and nil tokens", got, err)
			}
		})
	}
}
