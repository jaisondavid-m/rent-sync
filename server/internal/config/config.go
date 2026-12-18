package config

import (
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Address        string
	MySQLDSN       string
	Environment    string
	DebugMode      bool
	DemoMode       bool
	TrustProxy     bool
	MailerMode     string
	FrontendOrigin string
	CookieSecure   bool
	SMTPHost       string
	SMTPPort       int
	SMTPUsername   string
	SMTPPassword   string
	SMTPFrom       string
	AppURL         string
}

func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, fmt.Errorf("load environment file: %w", err)
	}

	cfg := Config{
		Address:        env("ADDR", ":8080"),
		MySQLDSN:       strings.TrimSpace(os.Getenv("MYSQL_DSN")),
		Environment:    env("APP_ENV", "production"),
		MailerMode:     strings.ToLower(env("MAILER_MODE", "smtp")),
		FrontendOrigin: strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN")), "/"),
		SMTPHost:       strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPUsername:   strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		SMTPPassword:   os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:       strings.TrimSpace(os.Getenv("SMTP_FROM")),
		AppURL:         strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/"),
		CookieSecure:   true,
	}

	if value, ok := os.LookupEnv("DEBUG_MODE"); ok {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("DEBUG_MODE must be a boolean: %w", err)
		}
		cfg.DebugMode = parsed
	}
	if value, ok := os.LookupEnv("TRUST_PROXY"); ok {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("TRUST_PROXY must be a boolean: %w", err)
		}
		cfg.TrustProxy = parsed
	}
	if cfg.DebugMode && cfg.Environment != "development" {
		return Config{}, errors.New("DEBUG_MODE=true is only allowed with APP_ENV=development")
	}
	if value, ok := os.LookupEnv("DEMO_MODE"); ok {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("DEMO_MODE must be a boolean: %w", err)
		}
		cfg.DemoMode = parsed
	}
	if cfg.DemoMode && cfg.Environment != "development" {
		return Config{}, errors.New("DEMO_MODE=true is only allowed with APP_ENV=development")
	}

	if value, ok := os.LookupEnv("COOKIE_SECURE"); ok {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("COOKIE_SECURE must be a boolean: %w", err)
		}
		cfg.CookieSecure = parsed
	}
	if !cfg.CookieSecure && cfg.Environment != "development" {
		return Config{}, errors.New("COOKIE_SECURE=false is only allowed with APP_ENV=development")
	}

	if cfg.MailerMode != "smtp" && cfg.MailerMode != "log" {
		return Config{}, errors.New("MAILER_MODE must be smtp or log")
	}
	if cfg.MailerMode == "log" && cfg.Environment != "development" {
		return Config{}, errors.New("MAILER_MODE=log is only allowed with APP_ENV=development")
	}

	port, err := strconv.Atoi(env("SMTP_PORT", "587"))
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("SMTP_PORT must be a valid TCP port")
	}
	cfg.SMTPPort = port

	if cfg.MySQLDSN == "" {
		return Config{}, errors.New("MYSQL_DSN is required")
	}
	if cfg.MailerMode == "smtp" {
		if cfg.SMTPHost == "" || cfg.SMTPFrom == "" {
			return Config{}, errors.New("SMTP_HOST and SMTP_FROM are required")
		}
		if (cfg.SMTPUsername == "") != (cfg.SMTPPassword == "") {
			return Config{}, errors.New("SMTP_USERNAME and SMTP_PASSWORD must be configured together")
		}
	}
	if cfg.FrontendOrigin == "" || cfg.AppURL == "" {
		return Config{}, errors.New("FRONTEND_ORIGIN and APP_URL are required")
	}
	if err := validateOrigin(cfg.FrontendOrigin, true); err != nil {
		return Config{}, fmt.Errorf("FRONTEND_ORIGIN: %w", err)
	}
	if err := validateOrigin(cfg.AppURL, false); err != nil {
		return Config{}, fmt.Errorf("APP_URL: %w", err)
	}
	if cfg.Environment != "development" && (!strings.HasPrefix(cfg.FrontendOrigin, "https://") || !strings.HasPrefix(cfg.AppURL, "https://")) {
		return Config{}, errors.New("FRONTEND_ORIGIN and APP_URL must use HTTPS outside development")
	}
	if cfg.MailerMode == "smtp" {
		from, err := mail.ParseAddress(cfg.SMTPFrom)
		if err != nil || from.Address == "" || strings.ContainsAny(cfg.SMTPFrom, "\r\n") {
			return Config{}, errors.New("SMTP_FROM must be a valid email address")
		}
	}
	if cfg.Address == "" || strings.ContainsAny(cfg.Address, "\r\n") {
		return Config{}, errors.New("ADDR must be a valid listen address")
	}
	if _, _, err := net.SplitHostPort(cfg.Address); err != nil {
		return Config{}, fmt.Errorf("ADDR must include a port: %w", err)
	}

	return cfg, nil
}

func loadDotEnv() error {
	for _, path := range []string{filepath.Join("server", ".env"), ".env"} {
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect %s: %w", path, err)
		}
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", path)
		}
		if err := godotenv.Load(path); err != nil {
			return fmt.Errorf("load %s: %w", path, err)
		}
		return nil
	}
	return nil
}

func validateOrigin(value string, originOnly bool) error {
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" ||
		(originOnly && parsed.Path != "") || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return errors.New("must be an absolute HTTP(S) URL without credentials, query, or fragment")
	}
	return nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
