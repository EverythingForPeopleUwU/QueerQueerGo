// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package postgres

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrIntakeRate      = errors.New("intake_rate_limited")
	ErrIntakeRecipient = errors.New("intake_recipient_unavailable")
)

type Intake struct{ pool *pgxpool.Pool }

func NewIntake(pool *pgxpool.Pool) *Intake { return &Intake{pool: pool} }

type IntakeRecord struct {
	Transfer        bool               `json:"transfer,omitempty"`
	Transferred     bool               `json:"transferred,omitempty"`
	ID              string             `json:"id"`
	Origin          string             `json:"origin"`
	State           string             `json:"state"`
	Fields          publication.Fields `json:"fields"`
	ExpiresAt       *time.Time         `json:"expiresAt,omitempty"`
	EditorialSlug   string             `json:"editorialSlug,omitempty"`
	EditorialHidden bool               `json:"editorialHidden,omitempty"`
	ProfileSlug     string             `json:"profileSlug,omitempty"`
}

type Invitation struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
}

const intakeColumns = `id::text, origin, state, fields, expires_at, coalesce(profile_slug, ''),
	coalesce((SELECT creator_slug FROM editorial_publication_consent e WHERE e.intake_id=creator_intake.id), ''),
	coalesce((SELECT e.remove_after IS NOT NULL FROM editorial_publication_consent e WHERE e.intake_id=creator_intake.id), false),
	EXISTS (SELECT 1 FROM editorial_publication_consent e JOIN catalog_creators c ON c.slug=e.creator_slug
		WHERE e.intake_id=creator_intake.id AND c.owner_id LIKE 'account:%')`

func scanIntake(row pgx.Row) (IntakeRecord, error) {
	var record IntakeRecord
	err := row.Scan(&record.ID, &record.Origin, &record.State, &record.Fields, &record.ExpiresAt, &record.ProfileSlug, &record.EditorialSlug, &record.EditorialHidden, &record.Transferred)
	return record, intakeError(err)
}

func lockMember(ctx context.Context, tx pgx.Tx, actor string) error {
	var id string
	err := tx.QueryRow(ctx, `SELECT id::text FROM publication_accounts WHERE id::text=$1 AND role IN ('member','author') FOR SHARE`, strings.TrimPrefix(actor, "account:")).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return publication.ErrForbidden
	}
	return err
}

func (s *Intake) Suggest(ctx context.Context, actor publication.Actor, fields publication.Fields) error {
	if !member(actor) {
		return publication.ErrForbidden
	}
	fields = publication.Fields{
		Name: strings.TrimSpace(fields.Name), Description: strings.TrimSpace(fields.Description),
		Languages: append([]string{}, fields.Languages...), Link: strings.TrimSpace(fields.Link),
	}
	key, err := profileLink(fields.Link)
	if err != nil || !intakeText(fields.Name, 100) || !intakeText(fields.Description, 240) ||
		len(fields.Languages) > 12 {
		return publication.ErrInvalid
	}
	for i, language := range fields.Languages {
		fields.Languages[i] = strings.TrimSpace(language)
		if !intakeText(fields.Languages[i], 60) {
			return publication.ErrInvalid
		}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockMember(ctx, tx, actor.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, actor.ID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM creator_intake
			WHERE submitted_by=$1 AND origin='community' AND created_at > now()-interval '1 hour'`, actor.ID).Scan(&count); err != nil {
			return err
		}
		if count >= 5 {
			return ErrIntakeRate
		}
		// Return the same receipt for duplicate submissions to keep the private queue private.
		_, err := tx.Exec(ctx, `
			INSERT INTO creator_intake (origin, state, fields, link_key, submitted_by)
			VALUES ('community','suggested',$1,$2,$3) ON CONFLICT DO NOTHING`, fields, key, actor.ID)
		return err
	})
}

func (s *Intake) Queue(ctx context.Context, actor publication.Actor, page int) ([]IntakeRecord, error) {
	if !editor(actor) {
		return nil, publication.ErrForbidden
	}
	rows, err := s.pool.Query(ctx, `SELECT `+intakeColumns+` FROM creator_intake
		ORDER BY (state IN ('suggested','invited')) DESC, created_at DESC, id DESC LIMIT 30 OFFSET $1`, page*30)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (IntakeRecord, error) {
		return scanIntake(row)
	})
}

func (s *Intake) Get(ctx context.Context, actor publication.Actor, id pgtype.UUID) (IntakeRecord, error) {
	if !editor(actor) {
		return IntakeRecord{}, publication.ErrForbidden
	}
	return scanIntake(s.pool.QueryRow(ctx, `SELECT `+intakeColumns+` FROM creator_intake WHERE id=$1`, id))
}

func (s *Intake) InviteToAccount(ctx context.Context, actor publication.Actor, id, recipient pgtype.UUID, fields publication.Fields) (Invitation, error) {
	if !editor(actor) {
		return Invitation{}, publication.ErrForbidden
	}
	fields.Cover = ""
	fields.SelfLabels = nil
	fields.VerificationChannel, fields.VerificationNote = "", ""
	if !fields.Normalize() || len(fields.Platforms) != 1 {
		return Invitation{}, publication.ErrInvalid
	}
	key, err := profileLink(fields.Link)
	if err != nil {
		return Invitation{}, err
	}
	if !recipient.Valid {
		return Invitation{}, publication.ErrInvalid
	}
	var secret [32]byte
	rand.Read(secret[:])
	code := base64.RawURLEncoding.EncodeToString(secret[:])
	digest := sha256.Sum256([]byte(code))
	expires := time.Now().UTC().Add(7 * 24 * time.Hour)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var account string
		err := tx.QueryRow(ctx, `SELECT id::text FROM publication_accounts WHERE id=$1 AND role IN ('member','author') FOR SHARE`, recipient).Scan(&account)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrIntakeRecipient
		}
		if err != nil {
			return err
		}
		if !id.Valid {
			_, err = tx.Exec(ctx, `INSERT INTO creator_intake
			(origin,state,fields,link_key,submitted_by,token_hash,expires_at,recipient_id)
			VALUES ('editor','invited',$1,$2,$3,$4,$5,$6)`, fields, key, actor.ID, digest[:], expires, recipient)
		} else {
			var result pgconn.CommandTag
			result, err = tx.Exec(ctx, `UPDATE creator_intake SET state='invited', fields=$2,
			link_key=$3, token_hash=$4, expires_at=$5, recipient_id=$6 WHERE id=$1 AND state IN ('suggested','invited')`,
				id, fields, key, digest[:], expires, recipient)
			if err == nil && result.RowsAffected() == 0 {
				err = publication.ErrNotFound
			}
		}
		return err
	})
	return Invitation{Code: code, ExpiresAt: expires}, intakeError(err)
}

func (s *Intake) Close(ctx context.Context, actor publication.Actor, id pgtype.UUID) error {
	if !editor(actor) {
		return publication.ErrForbidden
	}
	result, err := s.pool.Exec(ctx, `UPDATE creator_intake SET state='closed', token_hash=NULL, expires_at=NULL
		WHERE id=$1 AND state IN ('suggested','invited')`, id)
	if err == nil && result.RowsAffected() == 0 {
		return publication.ErrNotFound
	}
	return err
}

func (s *Intake) Inspect(ctx context.Context, actor publication.Actor, code string) (IntakeRecord, error) {
	if !member(actor) {
		return IntakeRecord{}, publication.ErrForbidden
	}
	if !validCode(code) {
		return IntakeRecord{}, publication.ErrNotFound
	}
	digest := sha256.Sum256([]byte(code))
	record, err := scanIntake(s.pool.QueryRow(ctx, `SELECT `+intakeColumns+` FROM creator_intake
		WHERE token_hash=$1 AND expires_at > now()
		  AND ('account:' || recipient_id::text = $2 OR (recipient_id IS NULL AND state='claimed' AND claimed_by=$2))
		  AND (state='invited' OR (state='claimed' AND claimed_by=$2))`, digest[:], actor.ID))
	if errors.Is(err, publication.ErrNotFound) {
		return s.inspectTransfer(ctx, actor, digest[:])
	}
	return record, err
}

func (s *Intake) Respond(ctx context.Context, actor publication.Actor, code string, accept bool) (string, error) {
	if !member(actor) {
		return "", publication.ErrForbidden
	}
	if !validCode(code) {
		return "", publication.ErrNotFound
	}
	digest := sha256.Sum256([]byte(code))
	var slug string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockMember(ctx, tx, actor.ID); err != nil {
			return err
		}
		record, err := scanIntake(tx.QueryRow(ctx, `SELECT `+intakeColumns+` FROM creator_intake
			WHERE token_hash=$1 AND expires_at > now()
		  AND ('account:' || recipient_id::text = $2 OR (recipient_id IS NULL AND state='claimed' AND claimed_by=$2))
		  AND (state='invited' OR (state='claimed' AND claimed_by=$2)) FOR UPDATE`, digest[:], actor.ID))
		if err != nil {
			return err
		}
		if record.State == "claimed" {
			if !accept {
				return publication.ErrConflict
			}
			slug = record.ProfileSlug
			return nil
		}
		if !accept {
			_, err = tx.Exec(ctx, `UPDATE creator_intake SET state='declined', token_hash=NULL, expires_at=NULL WHERE token_hash=$1`, digest[:])
			return err
		}
		slug = "creator-" + record.ID
		profile, err := publication.NewDraft(actor, slug, record.Fields)
		if err != nil {
			return err
		}
		if err := insertPublication(ctx, tx, profile); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE creator_intake SET state='claimed', profile_slug=$2, claimed_by=$3 WHERE token_hash=$1`, digest[:], slug, actor.ID)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, publication.ErrNotFound) {
		return s.respondTransfer(ctx, actor, digest[:], accept)
	}
	return slug, intakeError(err)
}

func intakeError(err error) error {
	var pgError *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return publication.ErrNotFound
	case errors.As(err, &pgError) && pgError.Code == "23505":
		return publication.ErrConflict
	default:
		return err
	}
}

func editor(actor publication.Actor) bool { return actor.ID != "" && actor.Role == publication.Editor }
func member(actor publication.Actor) bool {
	return actor.ID != "" && (actor.Role == publication.Member || actor.Role == publication.Author)
}

func intakeText(value string, limit int) bool {
	return value != "" && utf8.ValidString(value) && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= limit
}

func profileLink(value string) (string, error) {
	link, err := url.Parse(value)
	if err != nil || !intakeText(value, 480) || strings.ContainsAny(value, "\r\n\t \\") ||
		link.Scheme != "https" || link.Hostname() == "" || link.User != nil {
		return "", publication.ErrInvalid
	}
	link.Host = strings.ToLower(link.Host)
	if link.Port() == "443" {
		link.Host = strings.TrimSuffix(link.Host, ":443")
	}
	link.Fragment = ""
	link.RawFragment = ""
	link.Path = strings.TrimRight(link.Path, "/")
	link.RawPath = strings.TrimRight(link.RawPath, "/")
	return link.String(), nil
}

func validCode(code string) bool {
	if len(code) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(code)
	return err == nil
}
