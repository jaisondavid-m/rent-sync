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

	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		req := httptest.NewRequest(method, "/api/v1/properties/123", nil)
		req.Header.Set("Origin", "https://app.example.com")
		resp := httptest.NewRecorder()
		api.ServeHTTP(resp, req)
		if resp.Code != http.StatusForbidden || called {
			t.Fatalf("%s without CSRF returned %d and reached handler=%v", method, resp.Code, called)
		}
	}
}

func TestCORSAllowsStateChangingMethods(t *testing.T) {
	api := CORS("https://app.example.com")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/properties/123", nil)
	req.Header.Set("Origin", "https://app.example.com")
	resp := httptest.NewRecorder()
	api.ServeHTTP(resp, req)
	if resp.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want 204", resp.Code)
	}
	allowMethods := resp.Header().Get("Access-Control-Allow-Methods")
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
		if !containsWord(allowMethods, method) {
			t.Fatalf("Access-Control-Allow-Methods %q missing %s", allowMethods, method)
		}
	}
}

func containsWord(header, target string) bool {
	for _, part := range splitComma(header) {
		if part == target {
			return true
		}
	}
	return false
}

func splitComma(value string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(value); i++ {
		if i == len(value) || value[i] == ',' {
			item := trimSpace(value[start:i])
			if item != "" {
				out = append(out, item)
			}
			start = i + 1
		}
	}
	return out
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
