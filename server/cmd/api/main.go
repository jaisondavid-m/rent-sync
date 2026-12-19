package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"server/internal/config"
	authhttp "server/internal/http/handler"
	"server/internal/repository"
	"server/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	databaseContext, cancelDatabase := context.WithTimeout(context.Background(), 15*time.Second)
	store, err := repository.OpenMySQL(databaseContext, cfg.MySQLDSN, cfg.Environment != "development")
	cancelDatabase()
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.PurgeExpired(context.Background(), time.Now().UTC()); err != nil {
		log.Printf("initial auth data cleanup failed: %v", err)
	}
	go cleanupExpiredAuthData(store)

	var mailer service.Mailer
	if cfg.MailerMode == "log" {
		log.Printf("WARNING: MAILER_MODE=log active (development only); verification links will be logged to stdout")
		mailer = service.NewDevLogMailer(cfg.AppURL)
	} else {
		smtpMailer, err := service.NewSMTPMailer(
			cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom, cfg.AppURL,
		)
		if err != nil {
			return err
		}
		mailer = smtpMailer
	}

	auth := service.NewAuth(store, mailer, cfg.DebugMode)
	properties := service.NewPropertyService(store)
	tenants := service.NewTenantService(store)
	maintenance := service.NewMaintenanceService(store)
	payments := service.NewPaymentService(store)
	inspections := service.NewInspectionService(store)
	vendors := service.NewVendorService(store)
	aiInspector := service.NewAIInspectorService(store)
	server := &http.Server{
		Addr: cfg.Address,
		Handler: authhttp.New(
			auth,
			cfg.FrontendOrigin,
			cfg.CookieSecure,
			authhttp.WithTrustProxy(cfg.TrustProxy),
			authhttp.WithDemoMode(cfg.DemoMode),
			authhttp.WithPropertyService(properties),
			authhttp.WithTenantService(tenants),
			authhttp.WithMaintenanceService(maintenance),
			authhttp.WithPaymentService(payments),
			authhttp.WithDashboardStore(store),
			authhttp.WithTwinStore(store),
			authhttp.WithInspectionService(inspections),
			authhttp.WithNotificationStore(store),
			authhttp.WithVendorService(vendors),
			authhttp.WithAIInspectorService(aiInspector),
		),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("server shutdown failed: %v", err)
		}
	}()

	log.Printf("RentSync API listening on %s", cfg.Address)
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func cleanupExpiredAuthData(store *repository.MySQL) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := store.PurgeExpired(ctx, time.Now().UTC()); err != nil {
			log.Printf("auth data cleanup failed: %v", err)
		}
		cancel()
	}
}
