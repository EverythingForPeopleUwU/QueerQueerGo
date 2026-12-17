// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5/pgtype"
)

func registerIntake(mux *http.ServeMux, store *postgres.Intake, authenticate func(*http.Request) (publication.Actor, int)) {
	const prefix = "/api/v1/intake"
	type operation func(context.Context, publication.Actor, http.ResponseWriter, *http.Request) (any, error)
	register := func(method, path string, run operation) {
		mux.HandleFunc(method+" "+prefix+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
			defer cancel()
			actor, status := authenticate(r.WithContext(ctx))
			if status != 0 {
				writeJSON(w, status, map[string]string{"error": "account_sign_in_required"})
				return
			}
			result, err := run(ctx, actor, w, r)
			switch {
			case err == nil:
				writeJSON(w, http.StatusOK, result)
			case errors.Is(err, postgres.ErrIntakeRate):
				w.Header().Set("Retry-After", "3600")
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
			case errors.Is(err, postgres.ErrIntakeRecipient):
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			default:
				writePublicationError(w, err)
			}
		})
	}
	receipt := map[string]bool{"ok": true}
	parseID := func(r *http.Request) (pgtype.UUID, error) {
		var id pgtype.UUID
		if err := id.Scan(r.PathValue("id")); err != nil || !id.Valid {
			return id, publication.ErrNotFound
		}
		return id, nil
	}
	register(http.MethodPost, "/suggestions", func(ctx context.Context, actor publication.Actor, w http.ResponseWriter, r *http.Request) (any, error) {
		var fields publication.Fields
		if err := readPublicationJSON(w, r, &fields); err != nil {
			return nil, err
		}
		return receipt, store.Suggest(ctx, actor, fields)
	})
	register(http.MethodGet, "/queue", func(ctx context.Context, actor publication.Actor, _ http.ResponseWriter, r *http.Request) (any, error) {
		page := 0
		if value := r.URL.Query().Get("page"); value != "" {
			var err error
			page, err = strconv.Atoi(value)
			if err != nil || page < 0 || page > 10000 {
				return nil, publication.ErrInvalid
			}
		}
		return store.Queue(ctx, actor, page)
	})
	register(http.MethodGet, "/queue/{id}", func(ctx context.Context, actor publication.Actor, _ http.ResponseWriter, r *http.Request) (any, error) {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		return store.Get(ctx, actor, id)
	})
	register(http.MethodPost, "/queue/{id}/close", func(ctx context.Context, actor publication.Actor, _ http.ResponseWriter, r *http.Request) (any, error) {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		return receipt, store.Close(ctx, actor, id)
	})
	invite := func(ctx context.Context, actor publication.Actor, w http.ResponseWriter, r *http.Request) (any, error) {
		var id pgtype.UUID
		if r.PathValue("id") != "" {
			var err error
			id, err = parseID(r)
			if err != nil {
				return nil, err
			}
		}
		var input struct {
			publication.Fields
			Recipient string `json:"recipient"`
		}
		if err := readPublicationJSON(w, r, &input); err != nil {
			return nil, err
		}
		var recipient pgtype.UUID
		if err := recipient.Scan(input.Recipient); err != nil || !recipient.Valid {
			return nil, publication.ErrInvalid
		}
		return store.InviteToAccount(ctx, actor, id, recipient, input.Fields)
	}
	publish := func(ctx context.Context, actor publication.Actor, w http.ResponseWriter, r *http.Request) (any, error) {
		if actor.Role != publication.Editor {
			return nil, publication.ErrForbidden
		}
		var id pgtype.UUID
		if r.PathValue("id") != "" {
			var err error
			id, err = parseID(r)
			if err != nil {
				return nil, err
			}
		}
		var input struct {
			Confirmed bool   `json:"confirmed"`
			Preview   string `json:"preview"`
			Proof     string `json:"proof"`
		}
		if err := readPublicationJSONLimit(w, r, &input, 6*1024*1024); err != nil {
			return nil, err
		}
		var preview pgtype.UUID
		if input.Preview != "" && (preview.Scan(input.Preview) != nil || !preview.Valid) {
			return nil, publication.ErrInvalid
		}
		slug, err := store.PublishWithConsent(ctx, actor, id, input.Confirmed, input.Proof, preview)
		return map[string]string{"slug": slug}, err
	}
	prepare := func(ctx context.Context, actor publication.Actor, w http.ResponseWriter, r *http.Request) (any, error) {
		if actor.Role != publication.Editor {
			return nil, publication.ErrForbidden
		}
		var id pgtype.UUID
		if r.PathValue("id") != "" {
			var err error
			id, err = parseID(r)
			if err != nil {
				return nil, err
			}
		}
		var fields publication.Fields
		if err := readPublicationJSONLimit(w, r, &fields, 6*1024*1024); err != nil {
			return nil, err
		}
		preview, fields, err := store.PrepareEditorialPublication(ctx, actor, id, fields)
		return map[string]any{"preview": preview, "fields": fields}, err
	}
	register(http.MethodPost, "/editorial/preview", prepare)
	register(http.MethodPost, "/queue/{id}/preview", prepare)
	register(http.MethodPost, "/queue/{id}/transfer", func(ctx context.Context, actor publication.Actor, w http.ResponseWriter, r *http.Request) (any, error) {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		var input struct {
			Recipient string `json:"recipient"`
		}
		if err := readPublicationJSON(w, r, &input); err != nil {
			return nil, err
		}
		var recipient pgtype.UUID
		if recipient.Scan(input.Recipient) != nil || !recipient.Valid {
			return nil, publication.ErrInvalid
		}
		return store.InviteEditorialTransfer(ctx, actor, id, recipient)
	})
	register(http.MethodPost, "/queue/{id}/cancel-transfer", func(ctx context.Context, actor publication.Actor, _ http.ResponseWriter, r *http.Request) (any, error) {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		return receipt, store.CancelEditorialTransfer(ctx, actor, id)
	})
	register(http.MethodPost, "/editorial", publish)
	register(http.MethodPost, "/queue/{id}/publish", publish)
	register(http.MethodPost, "/queue/{id}/hide-publication", func(ctx context.Context, actor publication.Actor, _ http.ResponseWriter, r *http.Request) (any, error) {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		return receipt, store.HideEditorialPublication(ctx, actor, id)
	})
	mux.HandleFunc("GET "+prefix+"/queue/{id}/evidence", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		actor, status := authenticate(r.WithContext(ctx))
		if status != 0 {
			http.Error(w, http.StatusText(status), status)
			return
		}
		id, err := parseID(r)
		if err != nil {
			writePublicationError(w, err)
			return
		}
		image, err := store.EditorialConsent(ctx, actor, id)
		if err != nil {
			writePublicationError(w, err)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(image)
	})
	register(http.MethodPost, "/invitations", invite)
	register(http.MethodPost, "/queue/{id}/invite", invite)
	register(http.MethodPost, "/invitations/inspect", func(ctx context.Context, actor publication.Actor, w http.ResponseWriter, r *http.Request) (any, error) {
		var request struct {
			Code string `json:"code"`
		}
		if err := readPublicationJSON(w, r, &request); err != nil {
			return nil, err
		}
		return store.Inspect(ctx, actor, request.Code)
	})
	register(http.MethodPost, "/invitations/respond", func(ctx context.Context, actor publication.Actor, w http.ResponseWriter, r *http.Request) (any, error) {
		var request struct {
			Code     string `json:"code"`
			Decision string `json:"decision"`
		}
		if err := readPublicationJSON(w, r, &request); err != nil {
			return nil, err
		}
		if request.Decision != "accept" && request.Decision != "decline" {
			return nil, publication.ErrInvalid
		}
		slug, err := store.Respond(ctx, actor, request.Code, request.Decision == "accept")
		return map[string]string{"slug": slug}, err
	})
}
