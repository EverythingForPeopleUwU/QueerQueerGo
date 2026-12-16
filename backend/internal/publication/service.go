// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package publication

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
)

type Role string

const (
	Member Role = "member"
	Author Role = "author"
	Editor Role = "editor"

	Draft            = "draft"
	Submitted        = "submitted"
	Approved         = "approved"
	ChangesRequested = "changes_requested"
	Rejected         = "rejected"
	Withdrawn        = "withdrawn"

	Unpublished = "unpublished"
	Published   = "published"
	Hidden      = "hidden"
)

var (
	ErrForbidden           = errors.New("publication_forbidden")
	ErrNotFound            = errors.New("publication_not_found")
	ErrConflict            = errors.New("publication_conflict")
	ErrInvalid             = errors.New("publication_invalid")
	ErrConsent             = errors.New("publication_consent_required")
	ErrVerification        = errors.New("publication_verification_required")
	ErrVerificationContact = errors.New("publication_verification_contact_required")
	slugPattern            = regexp.MustCompile(`^[a-z0-9]+([-_][a-z0-9]+)*$`)
)

type Actor struct {
	ID      string
	Role    Role
	Founder bool
}

func (actor Actor) canOwnProfile() bool {
	return actor.ID != "" && (actor.Role == Member || actor.Role == Author)
}

// Fields is the exact snapshot the author reviews and the editor can publish.
type Fields struct {
	SocialLinks         []catalog.SocialLink `json:"socialLinks,omitempty"`
	Name                string               `json:"name"`
	Description         string               `json:"description"`
	About               string               `json:"about"`
	Languages           []string             `json:"languages"`
	Topics              []string             `json:"topics"`
	Platforms           []string             `json:"platforms"`
	Cover               string               `json:"cover"`
	Link                string               `json:"link,omitempty"`
	VerificationChannel string               `json:"verificationChannel,omitempty"`
	VerificationNote    string               `json:"verificationNote,omitempty"`
	SelfLabels          []string             `json:"selfLabels,omitempty"`
}

type Revision struct {
	Number           int        `json:"number"`
	State            string     `json:"state"`
	Fields           Fields     `json:"fields"`
	ConsentAt        *time.Time `json:"consentAt,omitempty"`
	DecidedAt        *time.Time `json:"decidedAt,omitempty"`
	DecidedBy        string     `json:"decidedBy,omitempty"`
	Reason           string     `json:"reason,omitempty"`
	PlatformVerified bool       `json:"platformVerified,omitempty"`
}

type Profile struct {
	Slug              string   `json:"slug"`
	Origin            string   `json:"origin,omitempty"`
	OwnerID           string   `json:"-"`
	Visibility        string   `json:"visibility"`
	PublishedRevision *int     `json:"publishedRevision,omitempty"`
	Revision          Revision `json:"revision"`
}

type Store interface {
	Create(context.Context, Profile) (Profile, error)
	ListOwned(context.Context, string) ([]Profile, error)
	ListSubmitted(context.Context) ([]Profile, error)
	Find(context.Context, string) (Profile, error)
	Update(context.Context, string, func(*Profile) error) (Profile, error)
}

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }

func (s *Service) List(ctx context.Context, actor Actor) ([]Profile, error) {
	switch {
	case actor.canOwnProfile():
		return s.store.ListOwned(ctx, actor.ID)
	case actor.Role == Editor && actor.ID != "":
		return s.store.ListSubmitted(ctx)
	default:
		return nil, ErrForbidden
	}
}

func (s *Service) Get(ctx context.Context, actor Actor, slug string) (Profile, error) {
	if !actor.canOwnProfile() {
		return Profile{}, ErrForbidden
	}
	profile, err := s.store.Find(ctx, slug)
	if err != nil {
		return Profile{}, err
	}
	if profile.OwnerID != actor.ID {
		return Profile{}, ErrNotFound
	}
	return profile, nil
}

func (s *Service) Create(ctx context.Context, actor Actor, slug string, fields Fields) (Profile, error) {
	profile, err := NewDraft(actor, slug, fields)
	if err != nil {
		return Profile{}, err
	}
	return s.store.Create(ctx, profile)
}

// NewDraft validates the initial, private revision of a profile.
func NewDraft(actor Actor, slug string, fields Fields) (Profile, error) {
	if !actor.canOwnProfile() {
		return Profile{}, ErrForbidden
	}
	if len(slug) > 64 || !slugPattern.MatchString(slug) || !fields.Normalize() {
		return Profile{}, ErrInvalid
	}
	return Profile{
		Slug: slug, OwnerID: actor.ID, Visibility: Unpublished,
		Revision: Revision{Number: 1, State: Draft, Fields: fields},
	}, nil
}

func (s *Service) Edit(ctx context.Context, actor Actor, slug string, version int, fields Fields) (Profile, error) {
	keepCover := fields.Cover == "keep"
	if keepCover {
		fields.Cover = ""
	}
	if !fields.Normalize() {
		return Profile{}, ErrInvalid
	}
	return s.authorUpdate(ctx, actor, slug, func(p *Profile) error {
		if keepCover && strings.HasPrefix(p.Revision.Fields.Cover, coverPrefix) {
			fields.Cover = p.Revision.Fields.Cover
		}
		if p.Revision.Number != version || p.Revision.State == Submitted {
			return ErrConflict
		}
		p.Revision = Revision{Number: version + 1, State: Draft, Fields: fields}
		return nil
	})
}

func (s *Service) Submit(ctx context.Context, actor Actor, slug string, version int, consent bool) (Profile, error) {
	return s.submit(ctx, actor, slug, version, consent, false)
}

func (s *Service) SubmitForVerification(ctx context.Context, actor Actor, slug string, version int, consent bool) (Profile, error) {
	return s.submit(ctx, actor, slug, version, consent, true)
}

func (s *Service) submit(ctx context.Context, actor Actor, slug string, version int, consent bool, requireVerification bool) (Profile, error) {
	return s.authorUpdate(ctx, actor, slug, func(p *Profile) error {
		if p.Revision.Number != version {
			return ErrConflict
		}
		if p.Revision.State == Submitted && consent {
			return nil
		}
		if p.Revision.State != Draft {
			return ErrConflict
		}
		if !consent {
			return ErrConsent
		}
		if requireVerification && !p.Revision.Fields.HasVerificationContact() {
			return ErrVerificationContact
		}
		now := time.Now().UTC()
		p.Revision.State, p.Revision.ConsentAt = Submitted, &now
		return nil
	})
}

func (s *Service) Decide(ctx context.Context, actor Actor, slug string, version int, decision, reason string) (Profile, error) {
	return s.decide(ctx, actor, slug, version, decision, reason, false)
}

func (s *Service) Review(ctx context.Context, actor Actor, slug string, version int, decision, reason string, verified bool) (Profile, error) {
	if actor.Role != Editor || actor.ID == "" {
		return Profile{}, ErrForbidden
	}
	if decision == Approved && !verified {
		return Profile{}, ErrVerification
	}
	return s.decide(ctx, actor, slug, version, decision, reason, verified)
}

func (s *Service) decide(ctx context.Context, actor Actor, slug string, version int, decision, reason string, verified bool) (Profile, error) {
	if actor.Role != Editor || actor.ID == "" {
		return Profile{}, ErrForbidden
	}
	reason = strings.TrimSpace(reason)
	if !slices.Contains([]string{Approved, ChangesRequested, Rejected}, decision) ||
		!valid(reason, 500) || (decision != Approved && reason == "") {
		return Profile{}, ErrInvalid
	}
	return s.store.Update(ctx, slug, func(p *Profile) error {
		if p.Revision.Number != version || p.Revision.State != Submitted || p.Revision.ConsentAt == nil {
			return ErrConflict
		}
		now := time.Now().UTC()
		p.Revision.State, p.Revision.DecidedAt, p.Revision.DecidedBy, p.Revision.Reason = decision, &now, actor.ID, reason
		if decision == Approved {
			p.Visibility = Published
			p.Revision.PlatformVerified = verified
			p.PublishedRevision = &version
		}
		return nil
	})
}

func (s *Service) Hide(ctx context.Context, actor Actor, slug string) (Profile, error) {
	return s.authorUpdate(ctx, actor, slug, func(p *Profile) error {
		if p.Visibility == Hidden {
			return nil
		}
		if p.Visibility != Published {
			return ErrConflict
		}
		p.Visibility = Hidden
		if p.Revision.State == Submitted {
			p.Revision.State = Withdrawn
		}
		return nil
	})
}

func (s *Service) authorUpdate(ctx context.Context, actor Actor, slug string, update func(*Profile) error) (Profile, error) {
	if !actor.canOwnProfile() {
		return Profile{}, ErrForbidden
	}
	return s.store.Update(ctx, slug, func(profile *Profile) error {
		if profile.OwnerID != actor.ID {
			return ErrNotFound
		}
		return update(profile)
	})
}

// HasVerificationContact also accepts old revisions whose public profile was the default contact.
func (fields Fields) HasVerificationContact() bool {
	return strings.TrimSpace(fields.Link) != "" && len(fields.Platforms) == 1 && strings.TrimSpace(fields.Platforms[0]) != "" &&
		(fields.VerificationChannel != "public_contact" || strings.TrimSpace(fields.VerificationNote) != "")
}

// Normalize trims and validates fields shared by draft and invitation forms.
func (fields *Fields) Normalize() bool {
	if len(fields.SelfLabels) > 3 {
		return false
	}
	for _, label := range fields.SelfLabels {
		if !slices.Contains([]string{"queer", "friendly", "ally"}, label) {
			return false
		}
	}
	fields.Name = strings.TrimSpace(fields.Name)
	fields.Description = strings.TrimSpace(fields.Description)
	fields.About = strings.TrimSpace(fields.About)
	fields.Link = strings.TrimSpace(fields.Link)
	fields.VerificationNote = strings.TrimSpace(fields.VerificationNote)
	if !slices.Contains([]string{"", "platform", "public_contact"}, fields.VerificationChannel) ||
		!valid(fields.VerificationNote, 300) {
		return false
	}
	if !fields.normalizeSocialLinks() {
		return false
	}
	if fields.Link != "" {
		link, err := url.Parse(fields.Link)
		if err != nil || link.Scheme != "https" || link.Hostname() == "" || link.User != nil ||
			!valid(fields.Link, 480) || strings.ContainsAny(fields.Link, " \r\n\t\\") {
			return false
		}
	}
	if fields.Name == "" || fields.Description == "" || !valid(fields.Name, 100) ||
		!valid(fields.Description, 240) || !valid(fields.About, 3000) {
		return false
	}
	var coverOK bool
	fields.Cover, coverOK = normalizeCover(fields.Cover)
	if !coverOK {
		return false
	}
	for _, values := range []*[]string{&fields.Languages, &fields.Topics, &fields.Platforms} {
		if len(*values) > 12 {
			return false
		}
		clean := make([]string, 0, len(*values))
		for _, value := range *values {
			value = strings.TrimSpace(value)
			if !valid(value, 60) {
				return false
			}
			if value != "" && !slices.Contains(clean, value) {
				clean = append(clean, value)
			}
		}
		*values = clean
	}
	return len(fields.Languages) > 0 && len(fields.Topics) > 0
}

// The primary link is retained separately as the verification contact for existing revisions.
func (fields *Fields) normalizeSocialLinks() bool {
	if len(fields.SocialLinks) > 7 || (len(fields.SocialLinks) > 0 && fields.Link == "") {
		return false
	}
	linkKey := func(u *url.URL) string {
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		return host + "/" + strings.Trim(u.EscapedPath(), "/") + "?" + u.Query().Encode()
	}
	seen := make(map[string]bool, len(fields.SocialLinks)+1)
	if primary, err := url.Parse(fields.Link); err == nil {
		seen[linkKey(primary)] = true
	}
	for i := range fields.SocialLinks {
		link := &fields.SocialLinks[i]
		link.URL = strings.TrimSpace(link.URL)
		u, err := url.Parse(link.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Port() != "" ||
			!valid(link.URL, 480) || strings.ContainsAny(link.URL, " \r\n\t\\") {
			return false
		}
		host := strings.ToLower(u.Hostname())
		switch link.Platform {
		case "instagram", "tiktok", "youtube":
			domain := link.Platform + ".com"
			if host != domain && !strings.HasSuffix(host, "."+domain) && !(link.Platform == "youtube" && host == "youtu.be") {
				return false
			}
		case "other":
		default:
			return false
		}
		key := linkKey(u)
		if seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func valid(text string, maximum int) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0) && utf8.RuneCountInString(text) <= maximum
}
