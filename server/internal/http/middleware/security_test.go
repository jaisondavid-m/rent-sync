package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"server/internal/domain"
)

type sessionSecurityFake struct {
	matches bool
	user    domain.User
	err     error
}

func (s sessionSecurityFake) CSRFMatches(context.Context, string, string) (bool, error) {
	return s.matches, nil
}

func (s sessionSecurityFake) Authenticate(context.Context, string) (domain.User, error) {
	return s.user, s.err
}

func TestCSRFMiddlewareRejectsCrossOriginAndUnboundSessionTokens(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	api := CSRFMiddleware(
		sessionSecurityFake{user: domain.User{ID: "user-1"}, matches: false},
		"https://app.example.com", "session", "csrf",
	)(next)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.Header.Set("Origin", "https://attacker.example")
	request.Header.Set("X-CSRF-Token", "same-token")
	request.AddCookie(&http.Cookie{Name: "csrf", Value: "same-token"})
	request.AddCookie(&http.Cookie{Name: "session", Value: "session-token"})
	response := httptest.NewRecorder()
	api.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || called {
		t.Fatalf("cross-origin request returned %d and reached handler=%v", response.Code, called)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.Header.Set("Origin", "https://app.example.com")
	request.Header.Set("X-CSRF-Token", "same-token")
	request.AddCookie(&http.Cookie{Name: "csrf", Value: "same-token"})
	request.AddCookie(&http.Cookie{Name: "session", Value: "session-token"})
	response = httptest.NewRecorder()
	api.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || called {
		t.Fatalf("unbound session token returned %d and reached handler=%v", response.Code, called)
	}
}
