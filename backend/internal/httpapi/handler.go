// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
)

const maxQueryLength = 120

func New(c *catalog.Catalog) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/v1/collections/featured", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, c.FeaturedCollection())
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
		writeJSON(w, http.StatusOK, c.List(filter))
	})
	mux.HandleFunc("GET /api/v1/creators/{slug}", func(w http.ResponseWriter, r *http.Request) {
		creator, ok := c.Find(r.PathValue("slug"))
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "creator_not_found"})
			return
		}
		writeJSON(w, http.StatusOK, creator)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
