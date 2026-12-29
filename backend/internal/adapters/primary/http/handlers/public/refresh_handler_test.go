package public_handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	models_auth "github.com/KennedyJCodes/ecommerce-platform/internal/core/domain/models/auth"
	"github.com/KennedyJCodes/ecommerce-platform/pkg/http/cookies"
)

type refreshHandlerServiceMock struct {
	token string
	pair  *models_auth.TokenPair
	err   error
}

func (m *refreshHandlerServiceMock) Refresh(_ context.Context, token string) (*models_auth.TokenPair, error) {
	m.token = token
	return m.pair, m.err
}

func TestRefreshHandlerHandleSuccess(t *testing.T) {
	cookies.SetCookiePrefix("")
	service := &refreshHandlerServiceMock{pair: &models_auth.TokenPair{AccessToken: "new-access", RefreshToken: "new-refresh"}}
	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{Name: cookies.CookieName("refresh_token"), Value: "old-refresh"})
	recorder := httptest.NewRecorder()
	NewRefreshHandler(service, false).Handle(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if service.token != "old-refresh" {
		t.Fatalf("service received token %q", service.token)
	}
	got := map[string]*http.Cookie{}
	for _, c := range recorder.Result().Cookies() {
		got[c.Name] = c
	}
	for name, value := range map[string]string{"token": "new-access", "refresh_token": "new-refresh"} {
		if got[name] == nil || got[name].Value != value {
			t.Errorf("cookie %q = %v, want value %q", name, got[name], value)
		}
		if got[name] != nil && !got[name].HttpOnly {
			t.Errorf("cookie %q is not HttpOnly", name)
		}
	}
}

func TestRefreshHandlerHandleRejectsWrongMethodAndMissingCookie(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		addCookie  bool
		wantStatus int
	}{
		{name: "wrong method", method: http.MethodGet, addCookie: true, wantStatus: http.StatusBadRequest},
		{name: "missing cookie", method: http.MethodPost, wantStatus: http.StatusUnauthorized},
		{name: "empty cookie", method: http.MethodPost, addCookie: true, wantStatus: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &refreshHandlerServiceMock{}
			req := httptest.NewRequest(tt.method, "/refresh", nil)
			if tt.addCookie {
				req.AddCookie(&http.Cookie{Name: cookies.CookieName("refresh_token"), Value: ""})
			}
			recorder := httptest.NewRecorder()
			NewRefreshHandler(service, false).Handle(recorder, req)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if service.token != "" {
				t.Fatalf("service called with token %q", service.token)
			}
		})
	}
}

func TestRefreshHandlerHandlePropagatesServiceError(t *testing.T) {
	service := &refreshHandlerServiceMock{err: errors.New("refresh failed")}
	req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	req.AddCookie(&http.Cookie{Name: cookies.CookieName("refresh_token"), Value: "old-refresh"})
	recorder := httptest.NewRecorder()
	NewRefreshHandler(service, false).Handle(recorder, req)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if len(recorder.Result().Cookies()) != 0 {
		t.Fatal("handler set cookies after service error")
	}
}
