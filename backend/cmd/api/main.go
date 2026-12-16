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

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/accounts"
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
	catalogStore := postgres.NewCatalog(pool)
	mux := httpapi.New(catalogStore)
	httpapi.RegisterPublicationOptions(mux, catalogStore.PublicationOptions)
	public := os.Getenv("QQG_PUBLIC_DEPLOYMENT") == "1"
	authorToken, editorToken := os.Getenv("QQG_DEMO_AUTHOR_TOKEN"), os.Getenv("QQG_DEMO_EDITOR_TOKEN")
	if public && (authorToken != "" || editorToken != "") {
		return errors.New("demo publication roles cannot be enabled for a public deployment")
	}
	if err := httpapi.RegisterLocalPublication(mux, publication.NewService(postgres.NewPublication(pool)),
		authorToken, editorToken); err != nil {
		return err
	}
	staffPasswords := os.Getenv("QQG_STAFF_AUTH") == "password" || (public && os.Getenv("QQG_STAFF_AUTH") != "oidc")
	issuer := os.Getenv("QQG_OIDC_ISSUER")
	if staffPasswords {
		issuer = ""
	}
	if public && issuer != "" && !strings.HasPrefix(issuer, "https://") {
		return errors.New("public OIDC requires an HTTPS issuer")
	}
	var email *accounts.EmailConfig
	if smtpAddress := os.Getenv("QQG_SMTP_ADDRESS"); smtpAddress != "" && (!public || os.Getenv("QQG_ENABLE_PUBLIC_EMAIL") == "1") {
		send, err := accounts.NewSMTP(accounts.SMTPConfig{
			Address: smtpAddress, Mode: os.Getenv("QQG_SMTP_MODE"), Username: os.Getenv("QQG_SMTP_USERNAME"),
			Password: os.Getenv("QQG_SMTP_PASSWORD"), From: os.Getenv("QQG_SMTP_FROM"),
		})
		if err != nil {
			return err
		}
		email = &accounts.EmailConfig{Key: os.Getenv("QQG_EMAIL_CODE_KEY"), Send: send}
	}
	webOrigin := os.Getenv("QQG_WEB_ORIGIN")
	bridgeKey := os.Getenv("QQG_AUTH_BRIDGE_KEY")
	if issuer != "" || email != nil || (bridgeKey != "" && webOrigin != "") {
		if public && !strings.HasPrefix(webOrigin, "https://") {
			return errors.New("public sign-in requires an HTTPS QQG_WEB_ORIGIN")
		}
		discover, cancel := context.WithTimeout(ctx, 7*time.Second)
		sessions, err := accounts.New(discover, pool, accounts.Config{
			StaffPasswords: staffPasswords,
			StaffOIDCOnly:  public && os.Getenv("QQG_ENABLE_PUBLIC_GOOGLE") != "1",
			Issuer:         issuer, ClientID: os.Getenv("QQG_OIDC_CLIENT_ID"), ClientSecret: os.Getenv("QQG_OIDC_CLIENT_SECRET"),
			WebOrigin: webOrigin, EditorACR: os.Getenv("QQG_OIDC_EDITOR_ACR"), Email: email, LocalKey: bridgeKey,
		})
		cancel()
		if err != nil {
			return err
		}
		if err := httpapi.RegisterAccounts(mux, sessions, publication.NewService(postgres.NewAccountPublication(pool)),
			postgres.NewIntake(pool), bridgeKey); err != nil {
			return err
		}
	}
	maintenance, stopMaintenance := context.WithCancel(ctx)
	defer stopMaintenance()
	go pruneExpired(maintenance, func(job context.Context) error { return postgres.PruneExpiredCredentials(job, pool) })
	handler, err := withSourceOffer(mux, os.Getenv("QQG_SOURCE_URL"), public)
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

func pruneExpired(ctx context.Context, prune func(context.Context) error) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for ctx.Err() == nil {
		job, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := prune(job)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("could not prune expired credentials")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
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
