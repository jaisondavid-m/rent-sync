package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"time"

	"server/internal/config"
	"server/internal/repository"
	"server/internal/repository/seeds"
)

func main() {
	reset := flag.Bool("reset", false, "Reset only deterministic demo records before re-seeding")
	flag.Parse()
	if err := run(*reset); err != nil {
		log.Fatal(err)
	}
}

func run(reset bool) error {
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

	return seeds.Run(ctx, store.DB(), reset)
}
