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
	"log/slog"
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
	StaffPasswords                                       bool
	StaffOIDCOnly                                        bool
	Issuer, ClientID, ClientSecret, WebOrigin, EditorACR string
	Email                                                *EmailConfig
	LocalKey                                             string
}

type Service struct {
	staffOIDCOnly     bool
	staffPasswords    bool
	pool              *pgxpool.Pool
	client            *http.Client
	verifier          *oidc.IDTokenVerifier
	oauth             oauth2.Config
	issuer, editorACR string
	email             *EmailConfig
	localKey          string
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
	if !safeURL(cfg.WebOrigin) {
		return nil, errors.New("configure QQG_WEB_ORIGIN as a valid HTTPS or loopback origin")
	}
	site, _ := url.Parse(cfg.WebOrigin)
	if cfg.WebOrigin != site.Scheme+"://"+site.Host {
		return nil, errors.New("QQG_WEB_ORIGIN must be a web origin without a trailing slash")
	}
	if cfg.Email != nil && (len(cfg.Email.Key) < 32 || cfg.Email.Send == nil) {
		return nil, errors.New("email sign-in requires QQG_EMAIL_CODE_KEY with at least 32 random characters and a sender")
	}
	if cfg.LocalKey != "" && len(cfg.LocalKey) < 32 {
		return nil, errors.New("local sign-in requires an authentication bridge key of at least 32 characters")
	}
	if cfg.Issuer == "" || cfg.StaffPasswords {
		return &Service{pool: pool, email: cfg.Email, localKey: cfg.LocalKey, staffPasswords: cfg.StaffPasswords && cfg.LocalKey != ""}, nil
	}
	if !validIssuer(cfg.Issuer) || cfg.ClientID == "" || cfg.ClientSecret == "" {
		return nil, errors.New("configure QQG_OIDC_ISSUER, QQG_OIDC_CLIENT_ID and QQG_OIDC_CLIENT_SECRET")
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
		pool: pool, client: client, staffOIDCOnly: cfg.StaffOIDCOnly, verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
		issuer: cfg.Issuer, editorACR: cfg.EditorACR, email: cfg.Email, localKey: cfg.LocalKey,
		oauth: oauth2.Config{
			ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, Endpoint: endpoint,
			RedirectURL: cfg.WebOrigin + "/auth/callback", Scopes: []string{oidc.ScopeOpenID},
		},
	}, nil
}

func (s *Service) Methods() map[string]bool {
	return map[string]bool{
		"google":        s.verifier != nil && !s.staffOIDCOnly,
		"staffGoogle":   s.verifier != nil,
		"staffPassword": s.staffPasswords,
		"email":         s.email != nil,
		"local":         s.localKey != "",
	}
}

func (s *Service) Start(ctx context.Context, editorOnly bool, client string) (Login, error) {
	if s.verifier == nil || (s.staffOIDCOnly && !editorOnly) {
		return Login{}, ErrAccess
	}
	if err := s.limitLocal(ctx, "oidc-start", client, ""); err != nil {
		return Login{}, err
	}
	attempt, state, nonce, verifier := secret(), secret(), secret(), oauth2.GenerateVerifier()
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM publication_login_attempts WHERE expires_at <= now()`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO publication_login_attempts(token_hash, state, nonce, verifier, expires_at, editor_only)
			VALUES ($1, $2, $3, $4, $5, $6)`, hash(attempt), state, nonce, verifier, time.Now().Add(LoginLifetime), editorOnly)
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

func (s *Service) Finish(ctx context.Context, attempt, state, code string, editorOnly bool) (Session, error) {
	logRejected := func(stage string) {
		if editorOnly {
			slog.Info("staff OIDC sign-in rejected", "stage", stage)
		}
	}
	if s.verifier == nil || (s.staffOIDCOnly && !editorOnly) || !validSecret(attempt) || !validSecret(state) || code == "" || len(code) > 8192 {
		logRejected("callback_input")
		return Session{}, ErrLogin
	}
	var nonce, verifier string
	err := s.pool.QueryRow(ctx, `
		DELETE FROM publication_login_attempts
		WHERE token_hash=$1 AND state=$2 AND expires_at > now() AND editor_only=$3
		RETURNING nonce, verifier`, hash(attempt), state, editorOnly).Scan(&nonce, &verifier)
	if errors.Is(err, pgx.ErrNoRows) {
		logRejected("attempt")
		return Session{}, ErrLogin
	}
	if err != nil {
		return Session{}, err
	}
	ctx = oidc.ClientContext(ctx, s.client)
	tokens, err := s.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		logRejected("token_exchange")
		return Session{}, ErrLogin
	}
	raw, _ := tokens.Extra("id_token").(string)
	idToken, err := s.verifier.Verify(ctx, raw)
	if err != nil || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 || !validSubject(idToken.Subject) {
		logRejected("token_validation")
		return Session{}, ErrLogin
	}
	var claims struct {
		AuthorizedParty string   `json:"azp"`
		AMR             []string `json:"amr"`
		ACR             string   `json:"acr"`
	}
	if idToken.Claims(&claims) != nil || ((len(idToken.Audience) > 1 || claims.AuthorizedParty != "") && claims.AuthorizedParty != s.oauth.ClientID) {
		logRejected("claims_validation")
		return Session{}, ErrLogin
	}
	editorMFA := slices.Contains(claims.AMR, "mfa")
	if s.editorACR != "" {
		editorMFA = claims.ACR == s.editorACR
	}
	if editorOnly && !editorMFA {
		slog.Info("staff OIDC MFA was not confirmed",
			"amr_present", len(claims.AMR) != 0,
			"acr_present", claims.ACR != "",
			"acr_required", s.editorACR != "")
		return Session{}, ErrAccess
	}
	var session Session
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if editorOnly && editorMFA {
			if err := acceptEditorInvitation(ctx, tx, s.issuer, idToken.Subject); err != nil {
				return err
			}
		}
		session, err = createSession(ctx, tx, s.issuer, idToken.Subject, func(role publication.Role) bool {
			if role == publication.Editor {
				return editorOnly && editorMFA
			}
			return !editorOnly && (role == publication.Member || role == publication.Author)
		})
		return err
	})
	if err != nil {
		if errors.Is(err, ErrAccess) {
			logRejected("role")
		}
		return Session{}, err
	}
	return session, nil
}

func createSession(ctx context.Context, tx pgx.Tx, issuer, subject string, allowed func(publication.Role) bool) (Session, error) {
	if _, err := tx.Exec(ctx, `
		INSERT INTO publication_accounts(issuer, subject, role) VALUES ($1, $2, 'member')
		ON CONFLICT (issuer, subject) DO NOTHING`, issuer, subject); err != nil {
		return Session{}, err
	}
	var account string
	var role publication.Role
	err := tx.QueryRow(ctx, `
		SELECT id::text, role FROM publication_accounts WHERE issuer=$1 AND subject=$2 FOR SHARE`,
		issuer, subject).Scan(&account, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrAccess
	}
	if err != nil {
		return Session{}, err
	}
	if !allowed(role) {
		return Session{}, ErrAccess
	}
	return issueSession(ctx, tx, account, role, false)
}

func issueSession(ctx context.Context, tx pgx.Tx, account string, role publication.Role, local bool) (Session, error) {
	if _, err := tx.Exec(ctx, `DELETE FROM publication_sessions WHERE expires_at <= now()`); err != nil {
		return Session{}, err
	}
	token := secret()
	_, err := tx.Exec(ctx, `
		INSERT INTO publication_sessions(token_hash, account_id, role, expires_at, local_auth, authenticated_at)
		VALUES ($1, $2, $3, $4, $5, now())`, hash(token), account, role, time.Now().Add(SessionLifetime), local)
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
		SELECT 'account:' || a.id::text, a.role, a.is_founder FROM publication_sessions s
		JOIN publication_accounts a ON a.id=s.account_id AND a.role=s.role
		WHERE s.token_hash=$1 AND s.expires_at > now() AND (
            (s.local_auth AND $5 AND a.role IN ('member','author')) OR
            (s.staff_auth AND $6 AND a.role='editor' AND EXISTS (
                SELECT 1 FROM publication_staff_credentials c WHERE c.account_id=a.id AND c.temporary_until IS NULL
            )) OR
            (NOT s.local_auth AND NOT s.staff_auth AND ((a.issuer=$2 AND $2<>'') OR (a.issuer=$3 AND $4 AND a.role='member')))
        )`,
		hash(token), s.issuer, emailIssuer, s.email != nil, s.localKey != "", s.staffPasswords).Scan(&actor.ID, &actor.Role, &actor.Founder)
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
