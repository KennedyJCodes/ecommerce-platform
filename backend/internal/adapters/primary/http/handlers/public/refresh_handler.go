// Package http implements HTTP handlers for the ecommerce-platform application.
// This file contains the RefreshHandler, which processes token refresh requests
// by validating the refresh token, revoking the old one, and issuing a new
// access and refresh token pair.
package public_handlers

import (
	"net/http"

	"github.com/KennedyJCodes/ecommerce-platform/internal/core/ports/input"
	"github.com/KennedyJCodes/ecommerce-platform/pkg/errors"
	httpUtil "github.com/KennedyJCodes/ecommerce-platform/pkg/http"
	"github.com/KennedyJCodes/ecommerce-platform/pkg/http/cookies"
)

// RefreshHandler handles HTTP requests for token renewal.
// It validates the refresh token stored in a cookie, checks it against the
// blacklist, revokes the old token (rotation), and issues a fresh token pair.
type RefreshHandler struct {
	refreshService input.TokenRefreshService
	isProduction   bool
}

// NewRefreshHandler creates and returns a new RefreshHandler instance.
// Parameters:
//   - tokenService: the service for JWT generation and validation.
//   - blacklistRepo: an implementation of the TokenBlacklistPort for token revocation.
//   - isProduction: whether the app runs in production (sets Secure flag on cookies).
//
// Returns:
//   - *RefreshHandler: ready-to-use handler for the /refresh endpoint.
func NewRefreshHandler(refreshService input.TokenRefreshService, isProduction bool) *RefreshHandler {
	return &RefreshHandler{refreshService: refreshService, isProduction: isProduction}
}

// Handle processes HTTP POST requests for token refresh.
// The flow follows a strict security sequence:
//  1. Read the refresh_token cookie from the request.
//  2. Validate the refresh token and its claims.
//  3. Ensure the token is a refresh token.
//  4. Check if the refresh token has been revoked.
//  5. Generate a new access token and refresh token.
//  6. Revoke the old refresh token as part of token rotation.
//  7. Set both new tokens as HttpOnly cookies on the response.
//  8. Respond with a JSON success message.
func (h *RefreshHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpUtil.HandleError(w, errors.NewBadRequestError(errors.ErrMethodNotAllowed))
		return
	}

	cookie, err := r.Cookie(cookies.CookieName("refresh_token"))
	if err != nil || cookie.Value == "" {
		httpUtil.HandleError(w, errors.NewAuthError("Refresh token missing"))
		return
	}

	tokens, err := h.refreshService.Refresh(r.Context(), cookie.Value)
	if err != nil {
		httpUtil.HandleError(w, err)
		return
	}

	cookies.SetAuthCookie(w, tokens.AccessToken, h.isProduction)
	cookies.SetRefreshCookie(w, tokens.RefreshToken, h.isProduction)

	httpUtil.SendJSONResponse(w, http.StatusOK, map[string]string{
		"message": "Token refreshed successfully",
	})
}
