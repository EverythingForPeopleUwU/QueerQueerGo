// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/demodata"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
)

func main() {
	demo := flag.Bool("demo", false, "install fictional profiles and a featured collection")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := run(ctx, *demo); err != nil {
		slog.Error("Database setup failed", "error", err)
		os.Exit(1)
	}
	slog.Info("Database setup complete", "demo_requested", *demo)
}

func run(ctx context.Context, demo bool) error {
	pool, err := postgres.Open(ctx, os.Getenv("QQG_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate PostgreSQL: %w", err)
	}
	if !demo {
		return nil
	}
	profiles, collection, err := demodata.Load()
	if err != nil {
		return err
	}
	return postgres.SeedDemo(ctx, pool, profiles, collection)
}
