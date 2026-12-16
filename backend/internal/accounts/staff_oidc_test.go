// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"errors"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
)

func TestStaffOnlyOIDCDisablesPublicFlow(t *testing.T) {
	service := &Service{verifier: new(oidc.IDTokenVerifier), staffOIDCOnly: true}
	methods := service.Methods()
	if methods["google"] || !methods["staffGoogle"] {
		t.Fatal("expected Google to be available to staff only")
	}
	if _, err := service.Start(t.Context(), false, "127.0.0.1"); !errors.Is(err, ErrAccess) {
		t.Fatalf("public OIDC start: %v", err)
	}
	if _, err := service.Finish(t.Context(), secret(), secret(), "test-code", false); !errors.Is(err, ErrLogin) {
		t.Fatalf("public OIDC callback: %v", err)
	}
}
