package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"

	"server/internal/config"
	"server/internal/domain"
	"server/internal/repository"
)

type demoUser struct {
	ID       string
	FullName string
	Email    string
	Phone    string
	Password string
	Role     string
}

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
	if cfg.Environment != "development" {
		return errors.New("demo seed command is only allowed when APP_ENV=development")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	store, err := repository.OpenMySQL(ctx, cfg.MySQLDSN, false)
	if err != nil {
		return err
	}
	defer store.Close()

	db := store.DB()
	now := time.Now().UTC()

	users := []demoUser{
		{
			ID:       "11111111-1111-4111-8111-111111111101",
			FullName: "Jordan Vance (Propcare NW)",
			Email:    "owner@rentsync.demo",
			Phone:    "+1 206-555-0140",
			Password: "DemoOwner2026!",
			Role:     domain.RoleOwner,
		},
		{
			ID:       "22222222-2222-4222-8222-222222222201",
			FullName: "Maya Lin",
			Email:    "tenant@rentsync.demo",
			Phone:    "+1 206-555-0182",
			Password: "DemoTenant2026!",
			Role:     domain.RoleTenant,
		},
		{
			ID:       "22222222-2222-4222-8222-222222222202",
			FullName: "Marcus Rivera",
			Email:    "tenant2@rentsync.demo",
			Phone:    "+1 206-555-0195",
			Password: "DemoTenant2026!",
			Role:     domain.RoleTenant,
		},
	}

	for _, u := range users {
		if err := upsertDemoUser(ctx, db, u, now); err != nil {
			return fmt.Errorf("seed user %s: %w", u.Email, err)
		}
	}

	log.Println("Demo accounts seeded successfully:")
	log.Println("  Owner : owner@rentsync.demo  / DemoOwner2026!")
	log.Println("  Tenant: tenant@rentsync.demo / DemoTenant2026!")
	log.Println("  Tenant: tenant2@rentsync.demo / DemoTenant2026!")
	return nil
}

func upsertDemoUser(ctx context.Context, db *sql.DB, u demoUser, now time.Time) error {
	var existingID string
	err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE email = ?`, u.Email).Scan(&existingID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), 12)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO users
		(id, full_name, email, phone, password_hash, user_role, status, email_verified_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.FullName, u.Email, u.Phone, string(hash), u.Role, domain.StatusActive, now, now)
	return err
}
