package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"server/internal/domain"
	"server/internal/http/middleware"
	"server/internal/service"
)

const maxRequestBody = 1 << 20

type AuthService interface {
	Register(context.Context, service.Registration) error
	Login(context.Context, string, string) (service.LoginResult, error)
	Authenticate(context.Context, string) (domain.User, error)
	Logout(context.Context, string) error
	CSRFMatches(context.Context, string, string) (bool, error)
	VerifyEmail(context.Context, string) error
	ResendVerification(context.Context, string) error
	ForgotPassword(context.Context, string) error
	ResetPassword(context.Context, string, string, string) error
	Allow(context.Context, string, string, string, int, time.Duration) (bool, error)
	CreateProperty(context.Context, string, string, string) (domain.Property, error)
	CreateInvitation(context.Context, string, string) (string, error)
}

type Handler struct {
	auth           AuthService
	properties     *service.PropertyService
	tenants        *service.TenantService
	maintenance    *service.MaintenanceService
	payments       *service.PaymentService
	dashboard      DashboardStore
	twin           TwinStore
	inspections    *service.InspectionService
	notifications  NotificationStore
	vendors        *service.VendorService
	aiInspector    *service.AIInspectorService
	frontendOrigin string
	cookieSecure   bool
	trustProxy     bool
	demoMode       bool
}

type Option func(*Handler)

func WithTrustProxy(trust bool) Option {
	return func(h *Handler) {
		h.trustProxy = trust
	}
}

func WithDemoMode(enabled bool) Option {
	return func(h *Handler) {
		h.demoMode = enabled
	}
}

func WithPropertyService(properties *service.PropertyService) Option {
	return func(h *Handler) {
		h.properties = properties
	}
}

func WithTenantService(tenants *service.TenantService) Option {
	return func(h *Handler) {
		h.tenants = tenants
	}
}

func WithMaintenanceService(maintenance *service.MaintenanceService) Option {
	return func(h *Handler) {
		h.maintenance = maintenance
	}
}

func WithPaymentService(payments *service.PaymentService) Option {
	return func(h *Handler) {
		h.payments = payments
	}
}

func WithDashboardStore(dashboard DashboardStore) Option {
	return func(h *Handler) {
		h.dashboard = dashboard
	}
}

func WithTwinStore(twin TwinStore) Option {
	return func(h *Handler) {
		h.twin = twin
	}
}

func WithInspectionService(inspections *service.InspectionService) Option {
	return func(h *Handler) {
		h.inspections = inspections
	}
}

func WithNotificationStore(notifications NotificationStore) Option {
	return func(h *Handler) {
		h.notifications = notifications
	}
}

func WithVendorService(vendors *service.VendorService) Option {
	return func(h *Handler) {
		h.vendors = vendors
	}
}

func WithAIInspectorService(ai *service.AIInspectorService) Option {
	return func(h *Handler) {
		h.aiInspector = ai
	}
}

func New(auth AuthService, frontendOrigin string, cookieSecure bool, opts ...Option) http.Handler {
	h := &Handler{auth: auth, frontendOrigin: strings.TrimRight(frontendOrigin, "/"), cookieSecure: cookieSecure}
	for _, opt := range opts {
		if opt != nil {
			opt(h)
		}
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/auth/csrf", h.csrf)
	mux.HandleFunc("GET /api/v1/auth/demo", h.demoStatus)
	mux.HandleFunc("POST /api/v1/auth/demo-login", h.demoLogin)
	mux.HandleFunc("POST /api/v1/auth/register", h.register)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.HandleFunc("POST /api/v1/auth/logout", h.logout)
	mux.HandleFunc("GET /api/v1/auth/me", h.me)
	mux.HandleFunc("POST /api/v1/auth/verify-email", h.verifyEmail)
	mux.HandleFunc("POST /api/v1/auth/resend-verification", h.resendVerification)
	mux.HandleFunc("POST /api/v1/auth/forgot-password", h.forgotPassword)
	mux.HandleFunc("POST /api/v1/auth/reset-password", h.resetPassword)
	mux.Handle("GET /api/v1/properties", h.requireUser(http.HandlerFunc(h.listProperties)))
	mux.Handle("POST /api/v1/properties", h.requireUser(http.HandlerFunc(h.createPropertyV2)))
	mux.Handle("GET /api/v1/properties/{propertyID}", h.requireUser(http.HandlerFunc(h.getProperty)))
	mux.Handle("GET /api/v1/properties/{propertyID}/twin", h.requireUser(http.HandlerFunc(h.getPropertyTwin)))
	mux.Handle("PATCH /api/v1/properties/{propertyID}", h.requireUser(http.HandlerFunc(h.updateProperty)))
	mux.Handle("DELETE /api/v1/properties/{propertyID}", h.requireUser(http.HandlerFunc(h.deleteProperty)))
	mux.Handle("POST /api/v1/properties/{propertyID}/units", h.requireUser(http.HandlerFunc(h.createUnit)))
	mux.Handle("PATCH /api/v1/properties/{propertyID}/units/{unitID}", h.requireUser(http.HandlerFunc(h.updateUnit)))
	mux.Handle("DELETE /api/v1/properties/{propertyID}/units/{unitID}", h.requireUser(http.HandlerFunc(h.deleteUnit)))
	mux.Handle("POST /api/v1/properties/{propertyID}/invitations", h.requireUser(http.HandlerFunc(h.createInvitation)))
	mux.Handle("GET /api/v1/tenants", h.requireUser(http.HandlerFunc(h.listTenants)))
	mux.Handle("POST /api/v1/invitations/redeem", h.requireUser(http.HandlerFunc(h.redeemInvitation)))
	mux.Handle("POST /api/v1/tenants/assign", h.requireUser(http.HandlerFunc(h.assignTenant)))
	mux.Handle("PATCH /api/v1/leases/{leaseID}", h.requireUser(http.HandlerFunc(h.updateLease)))
	mux.Handle("GET /api/v1/maintenance", h.requireUser(http.HandlerFunc(h.listMaintenance)))
	mux.Handle("POST /api/v1/maintenance", h.requireUser(http.HandlerFunc(h.createMaintenance)))
	mux.Handle("GET /api/v1/maintenance/{requestID}", h.requireUser(http.HandlerFunc(h.getMaintenance)))
	mux.Handle("PATCH /api/v1/maintenance/{requestID}", h.requireUser(http.HandlerFunc(h.updateMaintenance)))
	mux.Handle("GET /api/v1/payments", h.requireUser(http.HandlerFunc(h.listPayments)))
	mux.Handle("POST /api/v1/payments", h.requireUser(http.HandlerFunc(h.createPaymentCharge)))
	mux.Handle("PATCH /api/v1/payments/{paymentID}", h.requireUser(http.HandlerFunc(h.recordPayment)))
	mux.Handle("GET /api/v1/dashboard", h.requireUser(http.HandlerFunc(h.getDashboard)))
	mux.Handle("GET /api/v1/inspections", h.requireUser(http.HandlerFunc(h.listInspections)))
	mux.Handle("POST /api/v1/inspections", h.requireUser(http.HandlerFunc(h.createInspection)))
	mux.Handle("GET /api/v1/notifications", h.requireUser(http.HandlerFunc(h.listNotifications)))
	mux.Handle("PATCH /api/v1/notifications/{notificationID}/read", h.requireUser(http.HandlerFunc(h.markNotificationRead)))
	mux.Handle("POST /api/v1/notifications/read-all", h.requireUser(http.HandlerFunc(h.markAllNotificationsRead)))
	mux.Handle("GET /api/v1/maintenance/{requestID}/comments", h.requireUser(http.HandlerFunc(h.listTicketComments)))
	mux.Handle("POST /api/v1/maintenance/{requestID}/comments", h.requireUser(http.HandlerFunc(h.addTicketComment)))
	mux.Handle("GET /api/v1/vendors", h.requireUser(http.HandlerFunc(h.listVendors)))
	mux.Handle("POST /api/v1/maintenance/{requestID}/assign-vendor", h.requireUser(http.HandlerFunc(h.assignVendor)))
	mux.Handle("GET /api/v1/maintenance/{requestID}/quotations", h.requireUser(http.HandlerFunc(h.listQuotations)))
	mux.Handle("POST /api/v1/maintenance/{requestID}/quotations", h.requireUser(http.HandlerFunc(h.submitQuotation)))
	mux.Handle("PATCH /api/v1/quotations/{quotationID}/review", h.requireUser(http.HandlerFunc(h.reviewQuotation)))
	mux.Handle("GET /api/v1/maintenance/{requestID}/photos", h.requireUser(http.HandlerFunc(h.listPhotos)))
	mux.Handle("POST /api/v1/maintenance/{requestID}/photos", h.requireUser(http.HandlerFunc(h.addPhoto)))
	mux.Handle("POST /api/v1/maintenance/{requestID}/verify", h.requireUser(http.HandlerFunc(h.verifyCompletion)))
	mux.Handle("POST /api/v1/ai-inspections/analyze", h.requireUser(http.HandlerFunc(h.analyzeAIInspection)))
	mux.Handle("GET /api/v1/ai-inspections", h.requireUser(http.HandlerFunc(h.listAIInspections)))
	mux.Handle("POST /api/v1/ai-inspections/{inspectionID}/confirm", h.requireUser(http.HandlerFunc(h.confirmAIInspection)))
	mux.Handle("PATCH /api/v1/ai-inspections/{inspectionID}/review", h.requireUser(http.HandlerFunc(h.reviewAIInspection)))

	return middleware.SecurityHeaders(middleware.CORS(h.frontendOrigin)(
		middleware.CSRFMiddleware(h.auth, h.frontendOrigin, h.sessionCookieName(), h.csrfCookieName())(mux),
	))
}

type userResponse struct {
	ID            string     `json:"id"`
	FullName      string     `json:"fullName"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone"`
	Role          string     `json:"role"`
	EmailVerified bool       `json:"emailVerified"`
	LastLoginAt   *time.Time `json:"lastLoginAt"`
}

func publicUser(user domain.User) userResponse {
	return userResponse{
		ID:            user.ID,
		FullName:      user.FullName,
		Email:         user.Email,
		Phone:         user.Phone,
		Role:          user.Role,
		EmailVerified: user.EmailVerifiedAt != nil,
		LastLoginAt:   user.LastLoginAt,
	}
}

func (h *Handler) csrf(w http.ResponseWriter, r *http.Request) {
	sessionToken := h.readSessionCookie(r)
	if sessionToken != "" {
		candidate, err := r.Cookie(h.csrfCookieName())
		if err == nil {
			valid, err := h.auth.CSRFMatches(r.Context(), sessionToken, candidate.Value)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Unable to initialize request security.")
				return
			}
			if valid {
				writeJSON(w, http.StatusOK, map[string]string{"csrfToken": candidate.Value})
				return
			}
		}
		if _, err := h.auth.Authenticate(r.Context(), sessionToken); err == nil {
			writeError(w, http.StatusUnauthorized, "Session security token is unavailable. Please sign in again.")
			return
		}
	}
	token, _, err := service.NewToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to initialize request security.")
		return
	}
	h.setCSRFCookie(w, token, 24*time.Hour)
	writeJSON(w, http.StatusOK, map[string]string{"csrfToken": token})
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var request struct {
		FullName        string `json:"fullName"`
		Email           string `json:"email"`
		Phone           string `json:"phone"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
		Role            string `json:"role"`
		InvitationCode  string `json:"invitationCode"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.auth.Allow(r.Context(), "register", h.clientIP(r), "", 5, 15*time.Minute)
	if !rateLimitResult(w, allowed, err, 15*time.Minute) {
		return
	}
	err = h.auth.Register(r.Context(), service.Registration{
		FullName: request.FullName, Email: request.Email, Phone: request.Phone,
		Password: request.Password, ConfirmPassword: request.ConfirmPassword,
		Role: request.Role, InvitationCode: request.InvitationCode,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "If registration succeeded, check your email for a verification link.",
	})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.auth.Allow(r.Context(), "login", h.clientIP(r), request.Email, 10, 15*time.Minute)
	if !rateLimitResult(w, allowed, err, 15*time.Minute) {
		return
	}
	result, err := h.auth.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.setSessionCookie(w, result.Session, result.ExpiresAt)
	h.setCSRFCookie(w, result.CSRFToken, time.Until(result.ExpiresAt))
	writeJSON(w, http.StatusOK, map[string]any{
		"user":      publicUser(result.User),
		"csrfToken": result.CSRFToken,
	})
}

func (h *Handler) demoStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": h.demoMode})
}

func (h *Handler) demoLogin(w http.ResponseWriter, r *http.Request) {
	if !h.demoMode {
		writeError(w, http.StatusNotFound, "Demo access is disabled.")
		return
	}
	var request struct {
		Role string `json:"role"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.auth.Allow(r.Context(), "demo-login", h.clientIP(r), request.Role, 15, 15*time.Minute)
	if !rateLimitResult(w, allowed, err, 15*time.Minute) {
		return
	}
	var email, password string
	switch strings.ToUpper(strings.TrimSpace(request.Role)) {
	case domain.RoleOwner:
		email = "owner@rentsync.demo"
		password = "DemoOwner2026!"
	case domain.RoleTenant:
		email = "tenant@rentsync.demo"
		password = "DemoTenant2026!"
	case domain.RoleContractor:
		email = "contractor@rentsync.demo"
		password = "DemoContractor2026!"
	default:
		writeError(w, http.StatusBadRequest, "Demo role must be OWNER, TENANT, or CONTRACTOR.")
		return
	}
	result, err := h.auth.Login(r.Context(), email, password)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.setSessionCookie(w, result.Session, result.ExpiresAt)
	h.setCSRFCookie(w, result.CSRFToken, time.Until(result.ExpiresAt))
	writeJSON(w, http.StatusOK, map[string]any{
		"user":      publicUser(result.User),
		"csrfToken": result.CSRFToken,
	})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.auth.Logout(r.Context(), h.readSessionCookie(r)); err != nil {
		writeServiceError(w, err)
		return
	}
	h.clearSessionCookie(w)
	h.clearCSRFCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, err := h.auth.Authenticate(r.Context(), h.readSessionCookie(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": publicUser(user)})
}

func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Token string `json:"token"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.auth.Allow(r.Context(), "verify-email", h.clientIP(r), "", 10, 15*time.Minute)
	if !rateLimitResult(w, allowed, err, 15*time.Minute) {
		return
	}
	if err := h.auth.VerifyEmail(r.Context(), request.Token); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Email verified. You can now sign in."})
}

func (h *Handler) resendVerification(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email string `json:"email"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.auth.Allow(r.Context(), "resend-verification", h.clientIP(r), request.Email, 5, time.Hour)
	if !rateLimitResult(w, allowed, err, time.Hour) {
		return
	}
	if err := h.auth.ResendVerification(r.Context(), request.Email); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "If the account needs verification, a new link will be sent.",
	})
}

func (h *Handler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email string `json:"email"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.auth.Allow(r.Context(), "forgot-password", h.clientIP(r), request.Email, 5, time.Hour)
	if !rateLimitResult(w, allowed, err, time.Hour) {
		return
	}
	if err := h.auth.ForgotPassword(r.Context(), request.Email); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "If an account exists for that email, password reset instructions will be sent.",
	})
}

func (h *Handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Token           string `json:"token"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.auth.Allow(r.Context(), "reset-password", h.clientIP(r), "", 10, time.Hour)
	if !rateLimitResult(w, allowed, err, time.Hour) {
		return
	}
	if err := h.auth.ResetPassword(r.Context(), request.Token, request.Password, request.ConfirmPassword); err != nil {
		writeServiceError(w, err)
		return
	}
	h.clearSessionCookie(w)
	h.clearCSRFCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Password changed. Sign in with your new password."})
}

func (h *Handler) createProperty(w http.ResponseWriter, r *http.Request) {
	user := authenticatedUser(r)
	var request struct {
		Name    string `json:"name"`
		Address string `json:"address"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	property, err := h.auth.CreateProperty(r.Context(), user.ID, request.Name, request.Address)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, property)
}

func (h *Handler) createInvitation(w http.ResponseWriter, r *http.Request) {
	user := authenticatedUser(r)
	code, err := h.auth.CreateInvitation(r.Context(), user.ID, r.PathValue("propertyID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{
		"code":      code,
		"expiresIn": "7 days",
	})
}

func (h *Handler) requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := h.auth.Authenticate(r.Context(), h.readSessionCookie(r))
		if err != nil {
			writeServiceError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey{}, user)))
	})
}

type userContextKey struct{}

func authenticatedUser(r *http.Request) domain.User {
	user, _ := r.Context().Value(userContextKey{}).(domain.User)
	return user
}

func (h *Handler) sessionCookieName() string {
	if h.cookieSecure {
		return "__Host-rentsync_session"
	}
	return "rentsync_session"
}

func (h *Handler) csrfCookieName() string {
	if h.cookieSecure {
		return "__Host-rentsync_csrf"
	}
	return "rentsync_csrf"
}

func (h *Handler) readSessionCookie(r *http.Request) string {
	cookie, err := r.Cookie(h.sessionCookieName())
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: h.sessionCookieName(), Value: value, Path: "/", Expires: expires.UTC(),
		MaxAge: int(time.Until(expires).Seconds()), HttpOnly: true, Secure: h.cookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
}

func (h *Handler) setCSRFCookie(w http.ResponseWriter, value string, lifetime time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: h.csrfCookieName(), Value: value, Path: "/", Expires: time.Now().Add(lifetime).UTC(),
		MaxAge: int(lifetime.Seconds()), Secure: h.cookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

func (h *Handler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: h.sessionCookieName(), Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: h.cookieSecure, SameSite: http.SameSiteStrictMode})
}

func (h *Handler) clearCSRFCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: h.csrfCookieName(), Value: "", Path: "/", MaxAge: -1,
		Secure: h.cookieSecure, SameSite: http.SameSiteStrictMode})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeError(w, http.StatusBadRequest, "Request body is invalid.")
		return false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "Request body must contain one JSON object.")
		return false
	}
	return true
}

func rateLimitResult(w http.ResponseWriter, allowed bool, err error, window time.Duration) bool {
	if err != nil {
		writeServiceError(w, err)
		return false
	}
	if !allowed {
		w.Header().Set("Retry-After", strconv.FormatInt(int64(window.Seconds()), 10))
		writeServiceError(w, service.ErrRateLimited)
		return false
	}
	return true
}

func (h *Handler) clientIP(r *http.Request) string {
	if h.trustProxy {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			if first, _, ok := strings.Cut(xff, ","); ok {
				xff = first
			}
			if ip := net.ParseIP(strings.TrimSpace(xff)); ip != nil {
				return ip.String()
			}
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			if ip := net.ParseIP(xri); ip != nil {
				return ip.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "Please check the information you entered.")
	case errors.Is(err, domain.ErrEmailTaken):
		writeError(w, http.StatusConflict, "An account with that email already exists.")
	case errors.Is(err, domain.ErrInvalidInvitation):
		writeError(w, http.StatusBadRequest, "The invitation code is invalid or expired.")
	case errors.Is(err, service.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "Invalid email or password.")
	case errors.Is(err, service.ErrEmailUnverified):
		writeError(w, http.StatusForbidden, "Verify your email before signing in.")
	case errors.Is(err, service.ErrAccountUnavailable):
		writeError(w, http.StatusForbidden, "This account is unavailable.")
	case errors.Is(err, service.ErrInvalidToken):
		writeError(w, http.StatusBadRequest, "This link is invalid or has expired.")
	case errors.Is(err, service.ErrRateLimited):
		writeError(w, http.StatusTooManyRequests, err.Error())
	case errors.Is(err, service.ErrEmailDelivery):
		log.Printf("email delivery failed: %v", err)
		writeError(w, http.StatusServiceUnavailable, "Email delivery is temporarily unavailable. Please try again later.")
	case errors.Is(err, service.ErrUnauthenticated):
		writeError(w, http.StatusUnauthorized, "Please sign in to continue.")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "You are not allowed to perform this action.")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "The requested resource was not found.")
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, "This operation conflicts with existing records.")
	default:
		log.Printf("request failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Something went wrong. Please try again.")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response failed: %v", err)
	}
}
