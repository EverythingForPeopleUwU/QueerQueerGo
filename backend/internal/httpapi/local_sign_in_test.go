// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/accounts"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
)

func TestLocalAccountLifecycle(t *testing.T) {
	pool := testDatabase(t, false)
	ctx := t.Context()
	const client = "127.0.0.1"
	const password = "amber lamps cross the river"
	const replacement = "new lamps light another river"
	service, err := accounts.New(ctx, pool, accounts.Config{WebOrigin: "http://localhost:5173", LocalKey: strings.Repeat("a", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.RegisterLocal(ctx, "Member.Name", "passwordpassword", client); !errors.Is(err, accounts.ErrPassword) {
		t.Fatal(err)
	}
	type attempt struct {
		reply accounts.LocalRegistration
		err   error
	}
	attempts := make(chan attempt, 2)
	for _, name := range []string{"Member.Name", "member.name"} {
		go func() {
			reply, err := service.RegisterLocal(ctx, name, password, client)
			attempts <- attempt{reply, err}
		}()
	}
	var registration accounts.LocalRegistration
	success := 0
	for range 2 {
		next := <-attempts
		if next.err == nil {
			registration = next.reply
			success++
		} else if !errors.Is(next.err, accounts.ErrUsernameTaken) {
			t.Fatal(next.err)
		}
	}
	if success != 1 || len(registration.Codes) != 8 {
		t.Fatal("expected one account with eight codes")
	}
	actor, err := service.Actor(ctx, registration.Token)
	if err != nil || actor.Role != publication.Member {
		t.Fatalf("local session role: %s, %v", actor.Role, err)
	}
	for _, name := range []string{"unknown-person", "MEMBER.NAME"} {
		if _, err := service.SignInLocal(ctx, name, "wrong input", client); !errors.Is(err, accounts.ErrLogin) {
			t.Fatal(err)
		}
	}
	if _, err := service.RenewRecoveryCodes(ctx, registration.Token, "wrong input", client); !errors.Is(err, accounts.ErrLogin) {
		t.Fatal(err)
	}
	rotated, err := service.RenewRecoveryCodes(ctx, registration.Token, password, client)
	if err != nil || len(rotated) != 8 {
		t.Fatal("failed to replace codes", err)
	}
	if err := service.RecoverLocal(ctx, "member.name", replacement, registration.Codes[0], client); !errors.Is(err, accounts.ErrLogin) {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- service.RecoverLocal(ctx, "member.name", replacement, rotated[0], client) }()
	}
	success = 0
	for range 2 {
		if err := <-results; err == nil {
			success++
		} else if !errors.Is(err, accounts.ErrLogin) {
			t.Fatal(err)
		}
	}
	if success != 1 {
		t.Fatal("recovery code succeeded more or less than once")
	}
	if _, err := service.Actor(ctx, registration.Token); !errors.Is(err, accounts.ErrSession) {
		t.Fatal("old session survived recovery", err)
	}
	if _, err := service.SignInLocal(ctx, "member.name", password, client); !errors.Is(err, accounts.ErrLogin) {
		t.Fatal("old password survived reset", err)
	}
	session, err := service.SignInLocal(ctx, "MEMBER.NAME", replacement, client)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.EndAllSessions(ctx, session.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Actor(ctx, session.Token); !errors.Is(err, accounts.ErrSession) {
		t.Fatal(err)
	}
}

func TestAttachLocalPreservesAccountAndDeletionRemovesItsRecords(t *testing.T) {
	pool := testDatabase(t, false)
	ctx := t.Context()
	const address = "existing@example.org"
	const client = "127.0.0.1"
	const password = "quiet rooms under open skies"
	var code string
	service, err := accounts.New(ctx, pool, accounts.Config{
		WebOrigin: "http://localhost:5173", LocalKey: strings.Repeat("a", 32),
		Email: &accounts.EmailConfig{Key: strings.Repeat("b", 32), Send: func(_ context.Context, _ string, value string) error { code = value; return nil }},
	})
	if err != nil {
		t.Fatal(err)
	}
	attempt, err := service.SendEmailCode(ctx, address, client, "")
	if err != nil {
		t.Fatal(err)
	}
	emailSession, err := service.VerifyEmailCode(ctx, address, attempt, code)
	if err != nil {
		t.Fatal(err)
	}
	prior, err := service.Actor(ctx, emailSession.Token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AttachLocal(ctx, emailSession.Token, "private-name", password, client); err != nil {
		t.Fatal(err)
	}
	session, err := service.SignInLocal(ctx, "PRIVATE-NAME", password, client)
	if err != nil {
		t.Fatal(err)
	}
	actor, err := service.Actor(ctx, session.Token)
	if err != nil || actor != prior {
		t.Fatal("local and legacy sessions identify different accounts", err)
	}
	draft, err := publication.NewDraft(actor, "fixture-private", publication.Fields{
		Name: "Fixture", Description: "An unpublished profile.", Languages: []string{"Русский"}, Topics: []string{"Кино"},
		Platforms: []string{"YouTube"}, Link: "https://example.org/profile", Cover: "cinema",
	})
	if err != nil {
		t.Fatal(err)
	}
	profiles := postgres.NewAccountPublication(pool)
	if _, err := profiles.Create(ctx, draft); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteAccount(ctx, session.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Actor(ctx, emailSession.Token); !errors.Is(err, accounts.ErrSession) {
		t.Fatal("legacy session survived deletion", err)
	}
	if _, err := profiles.Find(ctx, draft.Slug); !errors.Is(err, publication.ErrNotFound) {
		t.Fatal("draft survived deletion", err)
	}
	if _, err := profiles.Create(ctx, draft); !errors.Is(err, publication.ErrForbidden) {
		t.Fatal("deleted account could create a draft", err)
	}
	for _, table := range []string{"publication_accounts", "publication_account_usernames", "publication_local_passwords", "publication_recovery_codes", "publication_sessions"} {
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("%s: count=%d, error=%v", table, count, err)
		}
	}
}

func TestPasswordChangeRotatesCurrentSessionAndRevokesOtherSessions(t *testing.T) {
	pool := testDatabase(t, false)
	ctx := t.Context()
	service, err := accounts.New(ctx, pool, accounts.Config{WebOrigin: "http://localhost:5173", LocalKey: strings.Repeat("a", 32)})
	if err != nil {
		t.Fatal(err)
	}
	const username, client = "password-test", "127.0.0.1"
	const oldPassword, newPassword = "amber lamps cross the river", "new lamps light another river"
	current, err := service.RegisterLocal(ctx, username, oldPassword, client)
	if err != nil {
		t.Fatal(err)
	}
	other, err := service.SignInLocal(ctx, username, oldPassword, client)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ChangePassword(ctx, current.Token, newPassword, oldPassword, client); !errors.Is(err, accounts.ErrLogin) {
		t.Fatalf("incorrect password: %v", err)
	}
	rotated, err := service.ChangePassword(ctx, current.Token, oldPassword, newPassword, client)
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{current.Token, other.Token} {
		if _, err := service.Actor(ctx, token); !errors.Is(err, accounts.ErrSession) {
			t.Fatalf("old session remained active: %v", err)
		}
	}
	if _, err := service.Actor(ctx, rotated.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SignInLocal(ctx, username, oldPassword, client); !errors.Is(err, accounts.ErrLogin) {
		t.Fatalf("old password still accepted: %v", err)
	}
	if _, err := service.SignInLocal(ctx, username, newPassword, client); err != nil {
		t.Fatal(err)
	}
}
