// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
)

const demoProfiles = "/api/v1/demo/publication/profiles"

// RegisterLocalPublication exposes the test roles only on loopback when both tokens are configured.
func RegisterLocalPublication(mux *http.ServeMux, service *publication.Service, authorToken, editorToken string) error {
	if authorToken == "" && editorToken == "" {
		return nil
	}
	if len(authorToken) < 32 || len(editorToken) < 32 || authorToken == editorToken || strings.ContainsAny(authorToken+editorToken, " \r\n\t") {
		return errors.New("local publication requires two different demo tokens of at least 32 characters")
	}
	authorHash, editorHash := sha256.Sum256([]byte(authorToken)), sha256.Sum256([]byte(editorToken))
	registerPublication(mux, demoProfiles, service, func(r *http.Request) (publication.Actor, int) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			return publication.Actor{}, http.StatusNotFound
		}
		token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		presented := sha256.Sum256([]byte(token))
		switch {
		case bearer && subtle.ConstantTimeCompare(presented[:], authorHash[:]) == 1:
			return publication.Actor{ID: "demo-author", Role: publication.Author}, 0
		case bearer && subtle.ConstantTimeCompare(presented[:], editorHash[:]) == 1:
			return publication.Actor{ID: "demo-editor", Role: publication.Editor}, 0
		default:
			return publication.Actor{}, http.StatusUnauthorized
		}
	}, false)
	return nil
}

func registerPublication(mux *http.ServeMux, prefix string, service *publication.Service,
	authorize func(*http.Request) (publication.Actor, int), requireVerification bool,
) {
	type operation func(context.Context, http.ResponseWriter, *http.Request, publication.Actor) (any, error)
	register := func(pattern string, status int, run operation) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if !validDatabaseText(r.PathValue("slug")) {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "publication_not_found"})
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
			defer cancel()
			r = r.WithContext(ctx)
			actor, code := authorize(r)
			if code != 0 {
				message := "publication_unavailable"
				if code == http.StatusNotFound {
					message = "publication_not_found"
				} else if code == http.StatusUnauthorized {
					message = "publication_unauthorized"
				}
				writeJSON(w, code, map[string]string{"error": message})
				return
			}
			result, err := run(ctx, w, r, actor)
			if err != nil {
				writePublicationError(w, err)
				return
			}
			writeJSON(w, status, result)
		})
	}
	register("GET "+prefix, http.StatusOK, func(ctx context.Context, _ http.ResponseWriter, _ *http.Request, actor publication.Actor) (any, error) {
		return service.List(ctx, actor)
	})
	register("GET "+prefix+"/{slug}", http.StatusOK, func(ctx context.Context, _ http.ResponseWriter, r *http.Request, actor publication.Actor) (any, error) {
		return service.Get(ctx, actor, r.PathValue("slug"))
	})
	register("POST "+prefix, http.StatusCreated, func(ctx context.Context, w http.ResponseWriter, r *http.Request, actor publication.Actor) (any, error) {
		var input struct {
			Slug   string             `json:"slug"`
			Fields publication.Fields `json:"fields"`
		}
		if err := readPublicationJSONLimit(w, r, &input, 6*1024*1024); err != nil {
			return nil, err
		}
		if requireVerification && !input.Fields.HasVerificationContact() {
			return nil, publication.ErrVerificationContact
		}
		return service.Create(ctx, actor, input.Slug, input.Fields)
	})
	register("PUT "+prefix+"/{slug}", http.StatusOK, func(ctx context.Context, w http.ResponseWriter, r *http.Request, actor publication.Actor) (any, error) {
		var input struct {
			Version int                `json:"version"`
			Fields  publication.Fields `json:"fields"`
		}
		if err := readPublicationJSONLimit(w, r, &input, 6*1024*1024); err != nil {
			return nil, err
		}
		if requireVerification && !input.Fields.HasVerificationContact() {
			return nil, publication.ErrVerificationContact
		}
		return service.Edit(ctx, actor, r.PathValue("slug"), input.Version, input.Fields)
	})
	register("POST "+prefix+"/{slug}/submit", http.StatusOK, func(ctx context.Context, w http.ResponseWriter, r *http.Request, actor publication.Actor) (any, error) {
		var input struct {
			Version int  `json:"version"`
			Consent bool `json:"consent"`
		}
		if err := readPublicationJSON(w, r, &input); err != nil {
			return nil, err
		}
		if requireVerification {
			return service.SubmitForVerification(ctx, actor, r.PathValue("slug"), input.Version, input.Consent)
		}
		return service.Submit(ctx, actor, r.PathValue("slug"), input.Version, input.Consent)
	})
	register("POST "+prefix+"/{slug}/decision", http.StatusOK, func(ctx context.Context, w http.ResponseWriter, r *http.Request, actor publication.Actor) (any, error) {
		var input struct {
			Version  int    `json:"version"`
			Decision string `json:"decision"`
			Reason   string `json:"reason"`
			Verified bool   `json:"verified"`
		}
		if err := readPublicationJSON(w, r, &input); err != nil {
			return nil, err
		}
		if requireVerification {
			return service.Review(ctx, actor, r.PathValue("slug"), input.Version, input.Decision, input.Reason, input.Verified)
		}
		return service.Decide(ctx, actor, r.PathValue("slug"), input.Version, input.Decision, input.Reason)
	})
	register("POST "+prefix+"/{slug}/hide", http.StatusOK, func(ctx context.Context, _ http.ResponseWriter, r *http.Request, actor publication.Actor) (any, error) {
		return service.Hide(ctx, actor, r.PathValue("slug"))
	})
}

func readPublicationJSON(w http.ResponseWriter, r *http.Request, value any) error {
	return readPublicationJSONLimit(w, r, value, 24*1024)
}

func readPublicationJSONLimit(w http.ResponseWriter, r *http.Request, value any, limit int64) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return publication.ErrInvalid
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return publication.ErrInvalid
	}
	return nil
}

func writePublicationError(w http.ResponseWriter, err error) {
	for _, failure := range []struct {
		cause  error
		status int
	}{
		{publication.ErrInvalid, http.StatusBadRequest},
		{publication.ErrConsent, http.StatusBadRequest},
		{publication.ErrVerification, http.StatusBadRequest},
		{publication.ErrVerificationContact, http.StatusBadRequest},
		{publication.ErrForbidden, http.StatusForbidden},
		{publication.ErrNotFound, http.StatusNotFound},
		{publication.ErrConflict, http.StatusConflict},
	} {
		if errors.Is(err, failure.cause) {
			writeJSON(w, failure.status, map[string]string{"error": failure.cause.Error()})
			return
		}
	}
	slog.Error("publication failed")
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "publication_unavailable"})
}
