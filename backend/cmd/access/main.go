// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/accounts"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
)

func main() {
	subject := flag.String("subject", "", "stable subject from the configured identity provider")
	role := flag.String("role", "", "author, editor, disabled or founder")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := run(ctx, *subject, *role); err != nil {
		slog.Error("Account access update failed", "error", err)
		os.Exit(1)
	}
	slog.Info("Account access updated")
}

func run(ctx context.Context, subject, role string) error {
	pool, err := postgres.Open(ctx, os.Getenv("QQG_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	return accounts.Assign(ctx, pool, os.Getenv("QQG_OIDC_ISSUER"), subject, role)
}
