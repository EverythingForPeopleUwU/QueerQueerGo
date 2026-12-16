// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi_test

import (
	"testing"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/accounts"
)

func TestFounderProvisioningIsPermanent(t *testing.T) {
	pool := testDatabase(t, false)
	ctx := t.Context()
	const issuer = "https://oidc.example"
	if err := accounts.Assign(ctx, pool, issuer, "legacy-editor", "editor"); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for _, subject := range []string{"first", "second"} {
		go func() { results <- accounts.Assign(ctx, pool, issuer, subject, "founder") }()
	}
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatalf("expected exactly one successful founder assignment: %v, %v", first, second)
	}
	var subject, role string
	if err := pool.QueryRow(ctx, `SELECT subject, role FROM publication_accounts WHERE is_founder`).Scan(&subject, &role); err != nil || role != "editor" {
		t.Fatalf("expected a founder with editorial access, got %q: %v", role, err)
	}
	if err := accounts.Assign(ctx, pool, issuer, subject, "founder"); err != nil {
		t.Fatalf("assigning the same founder again: %v", err)
	}
	if err := accounts.Assign(ctx, pool, issuer, subject, "disabled"); err == nil {
		t.Fatal("the access command disabled the founder")
	}
	if err := accounts.Assign(ctx, pool, issuer, "legacy-editor", "disabled"); err == nil {
		t.Fatal("the access command revoked an editor after founder provisioning")
	}
	if err := accounts.Assign(ctx, pool, issuer, "another-editor", "editor"); err == nil {
		t.Fatal("the access command granted editorial access after founder provisioning")
	}
	if _, err := pool.Exec(ctx, `DELETE FROM publication_accounts WHERE is_founder`); err == nil {
		t.Fatal("the database allowed deleting the founder")
	}
}
