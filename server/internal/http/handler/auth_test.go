package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"server/internal/domain"
	"server/internal/service"
)

type handlerAuth struct {
	registerCalls int
	lastRole      string
}

func (a *handlerAuth) Register(_ context.Context, input service.Registration) error {
	a.registerCalls++
	a.lastRole = input.Role
	if input.Role != domain.RoleOwner && input.Role != domain.RoleTenant {
		return service.ErrInvalidInput
	}
	return nil
}

func (*handlerAuth) Login(context.Context, string, string) (service.LoginResult, error) {
	return service.LoginResult{}, service.ErrInvalidCredentials
}

func (*handlerAuth) Authenticate(context.Context, string) (domain.User, error) {
	return domain.User{}, service.ErrUnauthenticated
}

func (*handlerAuth) Logout(context.Context, string) error { return nil }
func (*handlerAuth) CSRFMatches(context.Context, string, string) (bool, error) {
	return false, nil
}
func (*handlerAuth) VerifyEmail(context.Context, string) error        { return service.ErrInvalidToken }
func (*handlerAuth) ResendVerification(context.Context, string) error { return nil }
func (*handlerAuth) ForgotPassword(context.Context, string) error     { return nil }
func (*handlerAuth) ResetPassword(context.Context, string, string, string) error {
	return service.ErrInvalidToken
}
func (*handlerAuth) Allow(context.Context, string, string, string, int, time.Duration) (bool, error) {
	return true, nil
}
func (*handlerAuth) CreateProperty(context.Context, string, string, string) (domain.Property, error) {
	return domain.Property{}, domain.ErrForbidden
}
func (*handlerAuth) CreateInvitation(context.Context, string, string) (string, error) {
	return "", domain.ErrForbidden
}

func TestRegisterRejectsFrontendBypassAndRequiresCSRF(t *testing.T) {
	auth := &handlerAuth{}
	api := New(auth, "http://localhost:5173", false)

	csrfResponse := httptest.NewRecorder()
	api.ServeHTTP(csrfResponse, httptest.NewRequest(http.MethodGet, "/api/v1/auth/csrf", nil))
	if csrfResponse.Code != http.StatusOK {
		t.Fatalf("GET csrf status = %d, want 200", csrfResponse.Code)
	}
	var csrfPayload struct {
		Token string `json:"csrfToken"`
	}
	if err := json.Unmarshal(csrfResponse.Body.Bytes(), &csrfPayload); err != nil {
		t.Fatal(err)
	}
	cookies := csrfResponse.Result().Cookies()
	if csrfPayload.Token == "" || len(cookies) != 1 {
		t.Fatal("CSRF endpoint did not return and set a token")
	}

	body := `{"fullName":"Alex Morgan","email":"alex@example.com","phone":"+1 555-010-1234","password":"A strong passphrase 2026!","confirmPassword":"A strong passphrase 2026!","role":"ADMIN"}`
	missingCSRF := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	missingCSRF.Header.Set("Origin", "http://localhost:5173")
	missingCSRF.Header.Set("Content-Type", "application/json")
	missingResponse := httptest.NewRecorder()
	api.ServeHTTP(missingResponse, missingCSRF)
	if missingResponse.Code != http.StatusForbidden || auth.registerCalls != 0 {
		t.Fatalf("request without CSRF returned %d and reached registration %d times", missingResponse.Code, auth.registerCalls)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	request.Header.Set("Origin", "http://localhost:5173")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-CSRF-Token", csrfPayload.Token)
	request.AddCookie(cookies[0])
	response := httptest.NewRecorder()
	api.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("ADMIN registration status = %d, want 400; response: %s", response.Code, response.Body.String())
	}
	if auth.registerCalls != 1 || auth.lastRole != "ADMIN" {
		t.Fatal("the backend did not validate the supplied role")
	}
}

func TestMeDoesNotTrustClientSuppliedIdentity(t *testing.T) {
	api := New(&handlerAuth{}, "http://localhost:5173", false)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me?userId=owner-id", nil)
	response := httptest.NewRecorder()
	api.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("GET me with client-supplied user id status = %d, want 401", response.Code)
	}
	var payload map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(payload["error"], "sign in") {
		t.Fatalf("unexpected response: %v", payload)
	}
}

func TestWriteServiceErrorMapsNotFoundTo404(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeServiceError(recorder, domain.ErrNotFound)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("ErrNotFound status = %d, want 404", recorder.Code)
	}
}

func TestDemoLoginDisabledByDefaultAndRejectsInvalidRoles(t *testing.T) {
	apiDisabled := New(&handlerAuth{}, "http://localhost:5173", false)
	csrfResp := httptest.NewRecorder()
	apiDisabled.ServeHTTP(csrfResp, httptest.NewRequest(http.MethodGet, "/api/v1/auth/csrf", nil))
	var csrf struct {
		Token string `json:"csrfToken"`
	}
	_ = json.Unmarshal(csrfResp.Body.Bytes(), &csrf)
	cookie := csrfResp.Result().Cookies()[0]

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/demo-login", strings.NewReader(`{"role":"OWNER"}`))
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrf.Token)
	req.AddCookie(cookie)
	resp := httptest.NewRecorder()
	apiDisabled.ServeHTTP(resp, req)
	if resp.Code != http.StatusNotFound {
		t.Fatalf("disabled demo-login status = %d, want 404", resp.Code)
	}

	apiEnabled := New(&handlerAuth{}, "http://localhost:5173", false, WithDemoMode(true))
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/demo-login", strings.NewReader(`{"role":"ADMIN"}`))
	req2.Header.Set("Origin", "http://localhost:5173")
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-CSRF-Token", csrf.Token)
	req2.AddCookie(cookie)
	resp2 := httptest.NewRecorder()
	apiEnabled.ServeHTTP(resp2, req2)
	if resp2.Code != http.StatusBadRequest {
		t.Fatalf("ADMIN demo-login status = %d, want 400", resp2.Code)
	}
}
