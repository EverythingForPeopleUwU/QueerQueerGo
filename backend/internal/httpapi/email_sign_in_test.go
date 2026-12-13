// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/accounts"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
)

func TestEmailCodeLifecycle(t *testing.T) {
	pool := testDatabase(t, false)
	ctx := t.Context()
	const address = "fixture@example.org"
	const client = "127.0.0.1"
	var delivered []string
	service, err := accounts.New(ctx, pool, accounts.Config{
		WebOrigin: "http://127.0.0.1:5173",
		Email: &accounts.EmailConfig{
			Key: "a random enough fixture key for unit tests only",
			Send: func(_ context.Context, to, code string) error {
				if to != address {
					t.Fatalf("unexpected recipient %q", to)
				}
				delivered = append(delivered, code)
				return nil
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ageIssuance := func(attempt string, expire bool) {
		t.Helper()
		digest := sha256.Sum256([]byte(attempt))
		_, err := pool.Exec(ctx, `UPDATE publication_email_codes SET issued_at=now()-interval '2 minutes',
			expires_at=CASE WHEN $2 THEN now()-interval '1 second' ELSE expires_at END WHERE token_hash=$1`, digest[:], expire)
		if err != nil {
			t.Fatal(err)
		}
	}
	request := func(previous string) string {
		t.Helper()
		attempt, err := service.SendEmailCode(ctx, address, client, previous)
		if err != nil {
			t.Fatal(err)
		}
		return attempt
	}
	checkRejected := func(attempt, code string) {
		t.Helper()
		if _, err := service.VerifyEmailCode(ctx, address, attempt, code); !errors.Is(err, accounts.ErrLogin) {
			t.Fatalf("expected invalid code, got %v", err)
		}
	}
	first := request("")
	if _, err := service.SendEmailCode(ctx, address, client, first); !errors.Is(err, accounts.ErrRateLimit) || len(delivered) != 1 {
		t.Fatalf("immediate resend reached delivery: %d deliveries, %v", len(delivered), err)
	}
	ageIssuance(first, true)
	checkRejected(first, delivered[0])
	second := request(first)
	wrong := "000000"
	if delivered[1] == wrong {
		wrong = "999999"
	}
	for range 5 {
		checkRejected(second, wrong)
	}
	checkRejected(second, delivered[1])
	ageIssuance(second, false)
	third := request(second)
	ageIssuance(third, false)
	fourth := request(third)
	checkRejected(third, delivered[2])

	type result struct {
		session accounts.Session
		err     error
	}
	attempts := make(chan result, 2)
	for range 2 {
		go func() {
			session, err := service.VerifyEmailCode(ctx, address, fourth, delivered[3])
			attempts <- result{session, err}
		}()
	}
	var signedIn accounts.Session
	accepted := 0
	for range 2 {
		result := <-attempts
		if result.err == nil {
			signedIn = result.session
			accepted++
		} else if !errors.Is(result.err, accounts.ErrLogin) {
			t.Fatal(result.err)
		}
	}
	if accepted != 1 || signedIn.Role != publication.Member {
		t.Fatalf("expected one member session, got %d sessions with role %s", accepted, signedIn.Role)
	}
	actor, err := service.Actor(ctx, signedIn.Token)
	if err != nil || actor.Role != publication.Member {
		t.Fatalf("unexpected email actor: %v, %v", actor, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE publication_accounts SET role='editor' WHERE subject=$1`, address); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Actor(ctx, signedIn.Token); !errors.Is(err, accounts.ErrSession) {
		t.Fatalf("edited role must invalidate email session: %v", err)
	}
	ageIssuance(fourth, false)
	fifth := request("")
	checkRejected(fifth, delivered[4])
}
