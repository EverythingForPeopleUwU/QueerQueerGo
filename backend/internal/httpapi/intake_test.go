// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestInvitationClaimIsAtomic(t *testing.T) {
	pool := testDatabase(t, false)
	ctx := t.Context()
	store := postgres.NewIntake(pool)
	staff := publication.Actor{ID: "account:editor", Role: publication.Editor}
	members := make([]publication.Actor, 2)
	for i, subject := range []string{"first", "second"} {
		var accountID string
		if err := pool.QueryRow(ctx, `INSERT INTO publication_accounts (issuer,subject,role)
           VALUES ('https://example.org',$1,'member') RETURNING id::text`, subject).Scan(&accountID); err != nil {
			t.Fatal(err)
		}
		members[i] = publication.Actor{ID: "account:" + accountID, Role: publication.Member}
	}
	fields := publication.Fields{
		Name: "Fixture", Description: "A fictional creator.", Languages: []string{"Русский"},
		Topics: []string{"Кино"}, Platforms: []string{"YouTube"}, Cover: "cinema", Link: "https://example.org/fixture",
	}
	if err := store.Suggest(ctx, members[0], fields); err != nil {
		t.Fatal(err)
	}
	duplicate := fields
	duplicate.Link += "/#about"
	if err := store.Suggest(ctx, members[1], duplicate); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Queue(ctx, members[0], 0); !errors.Is(err, publication.ErrForbidden) {
		t.Fatalf("member queue lookup: %v", err)
	}
	queue, err := store.Queue(ctx, staff, 0)
	if err != nil || len(queue) != 1 || queue[0].Origin != "community" {
		t.Fatalf("unexpected queue: %v, %v", queue, err)
	}
	var id pgtype.UUID
	if err := id.Scan(queue[0].ID); err != nil {
		t.Fatal(err)
	}
	var recipient pgtype.UUID
	if err := recipient.Scan(strings.TrimPrefix(members[1].ID, "account:")); err != nil {
		t.Fatal(err)
	}
	old, err := store.InviteToAccount(ctx, staff, id, recipient, fields)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE creator_intake SET recipient_id=NULL WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Respond(ctx, members[1], old.Code, true); !errors.Is(err, publication.ErrNotFound) {
		t.Fatalf("unbound invitation was claimable: %v", err)
	}
	fields.SelfLabels = []string{"queer"}
	invite, err := store.InviteToAccount(ctx, staff, id, recipient, fields)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Inspect(ctx, members[1], old.Code); !errors.Is(err, publication.ErrNotFound) {
		t.Fatalf("replaced invitation lookup: %v", err)
	}
	if _, err := store.Inspect(ctx, members[0], invite.Code); !errors.Is(err, publication.ErrNotFound) {
		t.Fatalf("wrong account could inspect invite: %v", err)
	}
	type result struct {
		actor publication.Actor
		slug  string
		err   error
	}
	attempts := make(chan result, len(members))
	start := make(chan struct{})
	for _, actor := range members {
		go func() {
			<-start
			slug, err := store.Respond(ctx, actor, invite.Code, true)
			attempts <- result{actor, slug, err}
		}()
	}
	close(start)
	var winner result
	successes := 0
	for range members {
		claim := <-attempts
		if claim.err == nil {
			successes++
			winner = claim
		} else if !errors.Is(claim.err, publication.ErrNotFound) {
			t.Errorf("unexpected claim error: %v", claim.err)
		}
	}
	if successes != 1 || winner.actor != members[1] {
		t.Fatalf("expected only the specified recipient, got %d successful claims, winner: %v", successes, winner.actor)
	}
	retry, err := store.Respond(ctx, winner.actor, invite.Code, true)
	if err != nil || retry != winner.slug {
		t.Fatalf("unexpected successful claim retry: %q, %v", retry, err)
	}
	service := publication.NewService(postgres.NewAccountPublication(pool))
	draft, err := service.Get(ctx, winner.actor, winner.slug)
	if err != nil || draft.Visibility != publication.Unpublished || draft.Origin != "community" || draft.Revision.ConsentAt != nil || len(draft.Revision.Fields.SelfLabels) != 0 {
		t.Fatalf("claim must create an unconsented draft: %v, %v", draft, err)
	}
	if records, err := service.List(ctx, staff); err != nil || len(records) != 0 {
		t.Fatalf("claim must not submit a draft: %v, %v", records, err)
	}
}
