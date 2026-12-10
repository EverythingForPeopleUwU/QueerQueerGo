// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/demodata"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/httpapi"
)

func TestPublicCatalog(t *testing.T) {
	fixtures, err := demodata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	api := httpapi.New(fixtures)
	parameters := url.Values{"q": {"ЛОЛА"}, "language": {"Узбекский"}, "topic": {"Кино"}, "platform": {"YouTube"}}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/creators?"+parameters.Encode(), nil)
	reply := httptest.NewRecorder()
	api.ServeHTTP(reply, request)
	if reply.Code != http.StatusOK || reply.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, headers %v", reply.Code, reply.Header())
	}
	var result catalog.Result
	if err := json.Unmarshal(reply.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Creators) != 1 || result.Creators[0].Slug != "lola" || len(result.Facets.Languages) < 2 {
		t.Fatalf("unexpected catalog result: %+v", result)
	}
}

func TestErrorsAndEmptyCatalog(t *testing.T) {
	fixtures, err := demodata.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	api := httpapi.New(fixtures)
	for _, tc := range []struct {
		path, body string
		status     int
	}{
		{"/api/v1/creators/none", "creator_not_found", http.StatusNotFound},
		{"/api/v1/creators?q=" + strings.Repeat("x", 121), "query_too_long", http.StatusBadRequest},
		{"/api/v1/creators?q=no-match", `"creators":[]`, http.StatusOK},
		{"/api/v1/creators/ren-miles", `"slug":"ren-miles"`, http.StatusOK},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) {
				t.Fatalf("status %d, body %s", w.Code, w.Body.String())
			}
		})
	}
}
