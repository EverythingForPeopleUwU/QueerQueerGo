// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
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
	addr := os.Getenv("QQG_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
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
