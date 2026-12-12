// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

const (
	LoginLifetime   = 10 * time.Minute
	SessionLifetime = 8 * time.Hour
)

var (
	ErrLogin   = errors.New("invalid or expired sign-in")
	ErrAccess  = errors.New("account access unavailable")
	ErrSession = errors.New("invalid or expired session")
)

type Config struct {
	Issuer, ClientID, ClientSecret, WebOrigin, EditorACR string
}

type Service struct {
	pool              *pgxpool.Pool
	client            *http.Client
	verifier          *oidc.IDTokenVerifier
	oauth             oauth2.Config
	issuer, editorACR string
}

type Login struct {
	Attempt string `json:"attempt"`
	URL     string `json:"url"`
}

type Session struct {
	Token  string           `json:"token"`
	Role   publication.Role `json:"role"`
	MaxAge int              `json:"maxAge"`
}

func New(ctx context.Context, pool *pgxpool.Pool, cfg Config) (*Service, error) {
	if !validIssuer(cfg.Issuer) || !safeURL(cfg.WebOrigin) || cfg.ClientID == "" || cfg.ClientSecret == "" {
		return nil, errors.New("configure QQG_OIDC_ISSUER, QQG_OIDC_CLIENT_ID, QQG_OIDC_CLIENT_SECRET and QQG_WEB_ORIGIN")
	}
	site, _ := url.Parse(cfg.WebOrigin)
	if cfg.WebOrigin != site.Scheme+"://"+site.Host {
		return nil, errors.New("QQG_WEB_ORIGIN must be a web origin without a trailing slash")
	}
	client := &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, client), cfg.Issuer)
	if err != nil {
		return nil, errors.New("OIDC discovery failed")
	}
	var metadata struct {
		PKCE []string `json:"code_challenge_methods_supported"`
		JWKS string   `json:"jwks_uri"`
	}
	endpoint := provider.Endpoint()
	if provider.Claims(&metadata) != nil || !slices.Contains(metadata.PKCE, "S256") ||
		!safeURL(metadata.JWKS) || !safeURL(endpoint.AuthURL) || !safeURL(endpoint.TokenURL) {
		return nil, errors.New("OIDC provider must advertise S256 PKCE and valid endpoints")
	}
	endpoint.AuthStyle = oauth2.AuthStyleInHeader
	return &Service{
		pool: pool, client: client, verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		issuer: cfg.Issuer, editorACR: cfg.EditorACR,
		oauth: oauth2.Config{
			ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, Endpoint: endpoint,
			RedirectURL: cfg.WebOrigin + "/auth/callback", Scopes: []string{oidc.ScopeOpenID},
		},
	}, nil
}

func (s *Service) Start(ctx context.Context) (Login, error) {
	attempt, state, nonce, verifier := secret(), secret(), secret(), oauth2.GenerateVerifier()
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM publication_login_attempts WHERE expires_at <= now()`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM publication_sessions WHERE expires_at <= now()`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO publication_login_attempts(token_hash, state, nonce, verifier, expires_at)
			VALUES ($1, $2, $3, $4, $5)`, hash(attempt), state, nonce, verifier, time.Now().Add(LoginLifetime))
		return err
	})
	if err != nil {
		return Login{}, err
	}
	options := []oauth2.AuthCodeOption{oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)}
	if s.issuer == "https://accounts.google.com" {
		options = append(options, oauth2.SetAuthURLParam("claims", `{"id_token":{"amr":{"essential":true}}}`))
	}
	return Login{Attempt: attempt, URL: s.oauth.AuthCodeURL(state, options...)}, nil
}

func (s *Service) Finish(ctx context.Context, attempt, state, code string) (Session, error) {
	if !validSecret(attempt) || !validSecret(state) || code == "" || len(code) > 8192 {
		return Session{}, ErrLogin
	}
	var nonce, verifier string
	err := s.pool.QueryRow(ctx, `
		DELETE FROM publication_login_attempts
		WHERE token_hash=$1 AND state=$2 AND expires_at > now()
		RETURNING nonce, verifier`, hash(attempt), state).Scan(&nonce, &verifier)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrLogin
	}
	if err != nil {
		return Session{}, err
	}
	ctx = oidc.ClientContext(ctx, s.client)
	tokens, err := s.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Session{}, ErrLogin
	}
	raw, _ := tokens.Extra("id_token").(string)
	idToken, err := s.verifier.Verify(ctx, raw)
	if err != nil || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 || !validSubject(idToken.Subject) {
		return Session{}, ErrLogin
	}
	var claims struct {
		AuthorizedParty string   `json:"azp"`
		AMR             []string `json:"amr"`
		ACR             string   `json:"acr"`
	}
	if idToken.Claims(&claims) != nil || ((len(idToken.Audience) > 1 || claims.AuthorizedParty != "") && claims.AuthorizedParty != s.oauth.ClientID) {
		return Session{}, ErrLogin
	}
	token := secret()
	var role publication.Role
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var account string
		if _, err := tx.Exec(ctx, `
			INSERT INTO publication_accounts(issuer, subject, role) VALUES ($1, $2, 'member')
			ON CONFLICT (issuer, subject) DO NOTHING`, s.issuer, idToken.Subject); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			SELECT id::text, role FROM publication_accounts WHERE issuer=$1 AND subject=$2 FOR SHARE`,
			s.issuer, idToken.Subject).Scan(&account, &role)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAccess
		}
		if err != nil {
			return err
		}
		editorMFA := slices.Contains(claims.AMR, "mfa")
		if s.editorACR != "" {
			editorMFA = claims.ACR == s.editorACR
		}
		if role != publication.Member && role != publication.Author && (role != publication.Editor || !editorMFA) {
			return ErrAccess
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO publication_sessions(token_hash, account_id, role, expires_at)
			VALUES ($1, $2, $3, $4)`, hash(token), account, role, time.Now().Add(SessionLifetime))
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, Role: role, MaxAge: int(SessionLifetime.Seconds())}, nil
}

func (s *Service) Actor(ctx context.Context, token string) (publication.Actor, error) {
	if !validSecret(token) {
		return publication.Actor{}, ErrSession
	}
	var actor publication.Actor
	err := s.pool.QueryRow(ctx, `
		SELECT 'account:' || a.id::text, a.role FROM publication_sessions s
		JOIN publication_accounts a ON a.id=s.account_id AND a.role=s.role
		WHERE s.token_hash=$1 AND s.expires_at > now() AND a.issuer=$2`, hash(token), s.issuer).Scan(&actor.ID, &actor.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrSession
	}
	return actor, err
}

func (s *Service) SignOut(ctx context.Context, token string) error {
	if !validSecret(token) {
		return nil
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM publication_sessions WHERE token_hash=$1`, hash(token))
	return err
}

// Assign gives a known OIDC identity a role, or disables it without deleting profile ownership.
func Assign(ctx context.Context, pool *pgxpool.Pool, issuer, subject, role string) error {
	if !validIssuer(issuer) || !validSubject(subject) || !slices.Contains([]string{"author", "editor", "disabled"}, role) {
		return errors.New("provide a valid issuer, OIDC subject and role (author, editor or disabled)")
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var account string
		err := tx.QueryRow(ctx, `
			INSERT INTO publication_accounts(issuer, subject, role) VALUES ($1, $2, $3)
			ON CONFLICT (issuer, subject) DO UPDATE SET role=excluded.role
			RETURNING id::text`, issuer, subject, role).Scan(&account)
		if err != nil {
			return fmt.Errorf("assign account access: %w", err)
		}
		_, err = tx.Exec(ctx, `DELETE FROM publication_sessions WHERE account_id=$1`, account)
		return err
	})
}

func validSubject(value string) bool {
	return value != "" && len(value) <= 255 && utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}

func validIssuer(value string) bool {
	if !safeURL(value) {
		return false
	}
	u, _ := url.Parse(value)
	return u.RawQuery == "" && !u.ForceQuery && u.Fragment == ""
}

func safeURL(value string) bool {
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	return u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback())
}

func secret() string {
	var raw [32]byte
	rand.Read(raw[:])
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

func validSecret(value string) bool {
	if len(value) != 43 {
		return false
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(value)
	return err == nil && len(raw) == 32
}

func hash(value string) []byte {
	digest := sha256.Sum256([]byte(value))
	return digest[:]
}
