package middleware

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"server/internal/domain"
	"server/internal/service"
)

type SessionSecurity interface {
	CSRFMatches(context.Context, string, string) (bool, error)
	Authenticate(context.Context, string) (domain.User, error)
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func CORS(frontendOrigin string) func(http.Handler) http.Handler {
	frontendOrigin = strings.TrimRight(frontendOrigin, "/")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && allowedOrigin(origin, frontendOrigin) {
				w.Header().Set("Access-Control-Allow-Origin", frontendOrigin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Add("Vary", "Origin")
			}
			if r.Method == http.MethodOptions {
				if origin != "" && !allowedOrigin(origin, frontendOrigin) {
					writeError(w, http.StatusForbidden, "Request origin is not allowed.")
					return
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isSafeMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

func CSRFMiddleware(auth SessionSecurity, frontendOrigin, sessionCookieName, csrfCookieName string) func(http.Handler) http.Handler {
	frontendOrigin = strings.TrimRight(frontendOrigin, "/")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isSafeMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" && !allowedOrigin(origin, frontendOrigin) {
				writeError(w, http.StatusForbidden, "Request origin is not allowed.")
				return
			}
			cookie, err := r.Cookie(csrfCookieName)
			if err != nil || cookie.Value == "" {
				writeError(w, http.StatusForbidden, "Request security token is missing.")
				return
			}
			header := r.Header.Get("X-CSRF-Token")
			if header == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
				writeError(w, http.StatusForbidden, "Request security token is invalid.")
				return
			}
			if sessionCookie, err := r.Cookie(sessionCookieName); err == nil && sessionCookie.Value != "" {
				matches, err := auth.CSRFMatches(r.Context(), sessionCookie.Value, cookie.Value)
				if err != nil {
					log.Printf("validate session CSRF token failed: %v", err)
					writeError(w, http.StatusInternalServerError, "Unable to validate request security.")
					return
				}
				_, authErr := auth.Authenticate(r.Context(), sessionCookie.Value)
				if authErr == nil && !matches {
					writeError(w, http.StatusForbidden, "Request security token is invalid.")
					return
				}
				if authErr != nil && !errors.Is(authErr, service.ErrUnauthenticated) {
					log.Printf("validate session for CSRF failed: %v", authErr)
					writeError(w, http.StatusInternalServerError, "Unable to validate request security.")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func allowedOrigin(origin, frontendOrigin string) bool {
	parsed, err := url.Parse(origin)
	return err == nil && parsed.User == nil && parsed.Path == "" && parsed.RawQuery == "" &&
		parsed.Fragment == "" && strings.TrimRight(origin, "/") == frontendOrigin
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Printf("write middleware response failed: %v", err)
	}
}
