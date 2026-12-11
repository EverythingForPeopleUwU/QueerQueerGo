// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/httpapi"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	connect, cancel := context.WithTimeout(ctx, 5*time.Second)
	pool, err := postgres.Open(connect, os.Getenv("QQG_DATABASE_URL"))
	cancel()
	if err != nil {
		return err
	}
	defer pool.Close()
	mux := httpapi.New(postgres.NewCatalog(pool))
	if err := httpapi.RegisterLocalPublication(mux, publication.NewService(postgres.NewPublication(pool)),
		os.Getenv("QQG_DEMO_AUTHOR_TOKEN"), os.Getenv("QQG_DEMO_EDITOR_TOKEN")); err != nil {
		return err
	}
	handler, err := withSourceOffer(mux, os.Getenv("QQG_SOURCE_URL"), os.Getenv("QQG_PUBLIC_DEPLOYMENT") == "1")
	if err != nil {
		return err
	}
	addr := os.Getenv("QQG_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	exited := make(chan error, 1)
	go func() {
		slog.Info("catalog API listening", "addr", addr)
		exited <- server.ListenAndServe()
	}()
	select {
	case err := <-exited:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}

func withSourceOffer(next http.Handler, rawURL string, public bool) (http.Handler, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		if public {
			return nil, errors.New("set QQG_SOURCE_URL for a public deployment")
		}
		return next, nil
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") || strings.ContainsAny(rawURL, "<> \t\r\n") {
		return nil, errors.New("QQG_SOURCE_URL must be a public HTTP(S) URL without credentials")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Link", "<"+parsed.String()+">; rel=\"alternate\"; title=\"Corresponding Source\"")
		next.ServeHTTP(w, r)
	}), nil
}
