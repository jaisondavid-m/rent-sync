package config

import (
	"os"
	"path/filepath"
	"testing"
)

func setConfigEnvironment(t *testing.T, environment, secure, frontendOrigin, appURL string) {
	t.Helper()
	t.Setenv("APP_ENV", environment)
	t.Setenv("ADDR", ":8080")
	t.Setenv("MYSQL_DSN", "user:pass@tcp(localhost:3306)/rent_sync")
	t.Setenv("FRONTEND_ORIGIN", frontendOrigin)
	t.Setenv("APP_URL", appURL)
	t.Setenv("COOKIE_SECURE", secure)
	t.Setenv("DEBUG_MODE", "false")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_USERNAME", "")
	t.Setenv("SMTP_PASSWORD", "")
	t.Setenv("SMTP_FROM", "RentSync <noreply@example.com>")
}

func TestDevelopmentAllowsHTTPAndInsecureCookies(t *testing.T) {
	setConfigEnvironment(t, "development", "false", "http://localhost:5173", "http://localhost:5173")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load development config: %v", err)
	}
	if cfg.CookieSecure {
		t.Fatal("development config unexpectedly enabled Secure cookies")
	}
}

func TestMailerModeLogOnlyAllowedInDevelopment(t *testing.T) {
	setConfigEnvironment(t, "development", "false", "http://localhost:5173", "http://localhost:5173")
	t.Setenv("MAILER_MODE", "log")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load development config with MAILER_MODE=log: %v", err)
	}
	if cfg.MailerMode != "log" {
		t.Fatalf("MailerMode = %q, want log", cfg.MailerMode)
	}

	setConfigEnvironment(t, "production", "true", "https://app.example.com", "https://app.example.com")
	t.Setenv("MYSQL_DSN", "user:pass@tcp(db.example.com:3306)/rent_sync?tls=true")
	t.Setenv("MAILER_MODE", "log")
	if _, err := Load(); err == nil {
		t.Fatal("expected MAILER_MODE=log in production to fail")
	}
}

func TestDemoModeDisabledByDefaultAndRejectedInProduction(t *testing.T) {
	setConfigEnvironment(t, "development", "false", "http://localhost:5173", "http://localhost:5173")
	_ = os.Unsetenv("DEMO_MODE")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load development config: %v", err)
	}
	if cfg.DemoMode {
		t.Fatal("expected DemoMode to default to false")
	}

	setConfigEnvironment(t, "production", "true", "https://app.example.com", "https://app.example.com")
	t.Setenv("MYSQL_DSN", "user:pass@tcp(db.example.com:3306)/rent_sync?tls=true")
	t.Setenv("DEMO_MODE", "true")
	if _, err := Load(); err == nil {
		t.Fatal("expected DEMO_MODE=true in production to fail")
	}
}

func TestDebugModeDefaultsDisabled(t *testing.T) {
	setConfigEnvironment(t, "development", "false", "http://localhost:5173", "http://localhost:5173")
	if err := os.Unsetenv("DEBUG_MODE"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load development config: %v", err)
	}
	if cfg.DebugMode {
		t.Fatal("debug mode was enabled without DEBUG_MODE=true")
	}
}

func TestDebugModeIsAvailableOnlyInDevelopment(t *testing.T) {
	setConfigEnvironment(t, "development", "false", "http://localhost:5173", "http://localhost:5173")
	t.Setenv("DEBUG_MODE", "true")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load development debug config: %v", err)
	}
	if !cfg.DebugMode {
		t.Fatal("development config did not enable debug mode")
	}

	setConfigEnvironment(t, "production", "true", "https://app.example.com", "https://app.example.com")
	t.Setenv("DEBUG_MODE", "true")
	if _, err := Load(); err == nil {
		t.Fatal("production config accepted DEBUG_MODE=true")
	}
}

func TestDebugModeMustBeBoolean(t *testing.T) {
	setConfigEnvironment(t, "development", "false", "http://localhost:5173", "http://localhost:5173")
	t.Setenv("DEBUG_MODE", "sometimes")
	if _, err := Load(); err == nil {
		t.Fatal("invalid DEBUG_MODE value was accepted")
	}
}

func TestProductionRejectsInsecureCookiesAndHTTPOrigins(t *testing.T) {
	setConfigEnvironment(t, "production", "false", "https://app.example.com", "https://app.example.com")
	if _, err := Load(); err == nil {
		t.Fatal("production config accepted COOKIE_SECURE=false")
	}

	setConfigEnvironment(t, "production", "true", "http://app.example.com", "https://app.example.com")
	if _, err := Load(); err == nil {
		t.Fatal("production config accepted an HTTP frontend origin")
	}
}

func TestFrontendOriginRejectsPaths(t *testing.T) {
	setConfigEnvironment(t, "development", "false", "http://localhost:5173/app", "http://localhost:5173")
	if _, err := Load(); err == nil {
		t.Fatal("frontend origin containing a path was accepted")
	}
}

func TestLoadReadsServerDotEnvWithoutOverridingEnvironment(t *testing.T) {
	oldWorkingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	t.Cleanup(func() {
		if err := os.Chdir(oldWorkingDirectory); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	serverDirectory := filepath.Join(root, "server")
	if err := os.Mkdir(serverDirectory, 0700); err != nil {
		t.Fatal(err)
	}
	envFile := filepath.Join(serverDirectory, ".env")
	envContent := `APP_ENV=development
ADDR=:8080
MYSQL_DSN=file-dsn
FRONTEND_ORIGIN=http://localhost:5173
APP_URL=http://localhost:5173
COOKIE_SECURE=false
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_FROM="RentSync <noreply@example.com>"
`
	if err := os.WriteFile(envFile, []byte(envContent), 0600); err != nil {
		t.Fatal(err)
	}
	clearConfigEnvironment(t)
	if err := os.Setenv("MYSQL_DSN", "environment-dsn"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load config from server/.env: %v", err)
	}
	if cfg.SMTPHost != "smtp.example.com" {
		t.Fatalf("SMTP_HOST = %q, want value from .env", cfg.SMTPHost)
	}
	if cfg.MySQLDSN != "environment-dsn" {
		t.Fatalf("MYSQL_DSN = %q, want existing environment value", cfg.MySQLDSN)
	}
}

func clearConfigEnvironment(t *testing.T) {
	t.Helper()
	keys := []string{
		"ADDR", "APP_ENV", "APP_URL", "COOKIE_SECURE", "DEBUG_MODE", "FRONTEND_ORIGIN",
		"MYSQL_DSN", "SMTP_FROM", "SMTP_HOST", "SMTP_PASSWORD", "SMTP_PORT", "SMTP_USERNAME",
	}
	for _, key := range keys {
		oldValue, wasSet := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		envKey := key
		envValue := oldValue
		envWasSet := wasSet
		t.Cleanup(func() {
			if envWasSet {
				if err := os.Setenv(envKey, envValue); err != nil {
					t.Errorf("restore environment variable %s: %v", envKey, err)
				}
			} else if err := os.Unsetenv(envKey); err != nil {
				t.Errorf("clear environment variable %s: %v", envKey, err)
			}
		})
	}
}
