// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package publication

import (
	"errors"
	"slices"
	"testing"
)

func TestNewDraftRemainsPrivate(t *testing.T) {
	profile, err := NewDraft(Actor{ID: "account-1", Role: Member}, "new-creator", testDraftFields())
	if err != nil {
		t.Fatal(err)
	}

	if profile.OwnerID != "account-1" || profile.Visibility != Unpublished || profile.PublishedRevision != nil {
		t.Fatalf("draft ownership or visibility is incorrect: %+v", profile)
	}
	if profile.Revision.Number != 1 || profile.Revision.State != Draft || profile.Revision.ConsentAt != nil {
		t.Fatalf("new revision must be a draft without consent: %+v", profile.Revision)
	}
	if profile.Revision.Fields.Name != "Review Creator" || !slices.Equal(profile.Revision.Fields.Languages, []string{"Русский"}) {
		t.Fatalf("draft fields were not normalized: %+v", profile.Revision.Fields)
	}
}

func TestNewDraftRejectsInvalidOwnerOrFields(t *testing.T) {
	member := Actor{ID: "account-1", Role: Member}
	tests := []struct {
		name  string
		actor Actor
		slug  string
		link  string
		want  error
	}{
		{name: "guest", slug: "new-creator", want: ErrForbidden},
		{name: "editor", actor: Actor{ID: "editor-1", Role: Editor}, slug: "new-creator", want: ErrForbidden},
		{name: "invalid slug", actor: member, slug: "New Creator", want: ErrInvalid},
		{name: "profile link requires HTTPS", actor: member, slug: "new-creator", link: "http://example.org/creator", want: ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fields := testDraftFields()
			fields.Link = tc.link
			_, err := NewDraft(tc.actor, tc.slug, fields)
			if !errors.Is(err, tc.want) {
				t.Fatalf("NewDraft error = %v, want %v", err, tc.want)
			}
		})
	}
}

func testDraftFields() Fields {
	return Fields{
		Name:        " Review Creator ",
		Description: "A fictional creator for testing.",
		Languages:   []string{" Русский ", "Русский"},
		Topics:      []string{"Кино"},
		Cover:       "cinema",
	}
}
