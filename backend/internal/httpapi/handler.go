// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
)

const maxQueryLength = 120
const readTimeout = 3 * time.Second

type CatalogReader interface {
	List(context.Context, catalog.Filter) (catalog.Result, error)
	Find(context.Context, string) (catalog.Profile, bool, error)
	FeaturedCollection(context.Context) (catalog.Collection, bool, error)
}

func RegisterPublicationOptions(mux *http.ServeMux, read func(context.Context) (catalog.Facets, error)) {
	mux.HandleFunc("GET /api/v1/publication/options", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
		defer cancel()
		options, err := read(ctx)
		if err != nil {
			writeCatalogError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, options)
	})
}

func New(c CatalogReader) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/v1/collections/featured", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
		defer cancel()
		collection, found, err := c.FeaturedCollection(ctx)
		if err != nil {
			writeCatalogError(w, err)
			return
		}
		if !found {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "collection_not_found"})
			return
		}
		writeJSON(w, http.StatusOK, collection)
	})
	mux.HandleFunc("GET /api/v1/creators", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		filter := catalog.Filter{
			Query:    strings.TrimSpace(q.Get("q")),
			Language: strings.TrimSpace(q.Get("language")),
			Topic:    strings.TrimSpace(q.Get("topic")),
			Platform: strings.TrimSpace(q.Get("platform")),
		}
		if utf8.RuneCountInString(filter.Query) > maxQueryLength {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "query_too_long"})
			return
		}
		for _, value := range []string{filter.Query, filter.Language, filter.Topic, filter.Platform} {
			if !validDatabaseText(value) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_query"})
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
		defer cancel()
		result, err := c.List(ctx, filter)
		if err != nil {
			writeCatalogError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	mux.HandleFunc("GET /api/v1/creators/{slug}", func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		if !validDatabaseText(slug) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "creator_not_found"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), readTimeout)
		defer cancel()
		creator, ok, err := c.Find(ctx, slug)
		if err != nil {
			writeCatalogError(w, err)
			return
		}
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "creator_not_found"})
			return
		}
		writeJSON(w, http.StatusOK, creator)
	})
	return mux
}

func validDatabaseText(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}

func writeCatalogError(w http.ResponseWriter, err error) {
	slog.Error("catalog read failed", "error", err)
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "catalog_unavailable"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
