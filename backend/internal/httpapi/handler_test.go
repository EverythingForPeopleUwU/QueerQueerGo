// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/demodata"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/httpapi"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPublicCatalog(t *testing.T) {
	api := httpapi.New(postgres.NewCatalog(testDatabase(t, true)))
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

func TestFeaturedCollectionAndWork(t *testing.T) {
	api := httpapi.New(postgres.NewCatalog(testDatabase(t, true)))
	request := func(path string, destination any) string {
		t.Helper()
		reply := httptest.NewRecorder()
		api.ServeHTTP(reply, httptest.NewRequest(http.MethodGet, path, nil))
		if reply.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, reply.Code)
		}
		if err := json.Unmarshal(reply.Body.Bytes(), destination); err != nil {
			t.Fatal(err)
		}
		return reply.Body.String()
	}
	var collection catalog.Collection
	body := request("/api/v1/collections/featured", &collection)
	if len(collection.Creators) != 2 || collection.Creators[0].Slug != "lola" || collection.Creators[1].Slug != "kim-kadr" {
		t.Fatalf("unexpected collection order: %+v", collection.Creators)
	}
	var profile catalog.Profile
	request("/api/v1/creators/lola", &profile)
	if profile.Work == nil || len(profile.Work.Paragraphs) == 0 || profile.Work.Title != collection.Creators[0].FeaturedTitle {
		t.Fatalf("work and preview disagree: %+v", profile)
	}
	var result catalog.Result
	listing := request("/api/v1/creators", &result)
	if result.CollectionTitle != collection.Title || strings.Contains(body, `"paragraphs"`) || strings.Contains(listing, `"paragraphs"`) {
		t.Fatal("catalog and collection must list summaries only")
	}
}

func TestErrorsAndEmptyCatalog(t *testing.T) {
	api := httpapi.New(postgres.NewCatalog(testDatabase(t, true)))
	for _, tc := range []struct {
		path, body string
		status     int
	}{
		{"/api/v1/creators/none", "creator_not_found", http.StatusNotFound},
		{"/api/v1/creators?q=" + strings.Repeat("x", 121), "query_too_long", http.StatusBadRequest},
		{"/api/v1/creators?q=no-match", `"creators":[]`, http.StatusOK},
		{"/api/v1/creators?q=%25", `"creators":[]`, http.StatusOK},
		{"/api/v1/creators?q=%00", "invalid_query", http.StatusBadRequest},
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

func TestPostgresSetupAndPersistence(t *testing.T) {
	pool := testDatabase(t, false)
	api := httpapi.New(postgres.NewCatalog(pool))
	ctx := t.Context()
	request := func(api http.Handler, path string, status int, includes string) {
		t.Helper()
		reply := httptest.NewRecorder()
		api.ServeHTTP(reply, httptest.NewRequest(http.MethodGet, path, nil))
		if reply.Code != status || !strings.Contains(reply.Body.String(), includes) {
			t.Fatalf("%s returned %d: %s", path, reply.Code, reply.Body)
		}
	}
	request(api, "/api/v1/creators", http.StatusOK, `"creators":[]`)
	request(api, "/api/v1/collections/featured", http.StatusNotFound, "collection_not_found")
	profiles, collection, err := demodata.Load()
	if err != nil {
		t.Fatal(err)
	}
	invalid := collection
	invalid.CreatorSlugs = append(append([]string{}, collection.CreatorSlugs...), "unknown-creator")
	if err := postgres.SeedDemo(ctx, pool, profiles, invalid); err == nil {
		t.Fatal("invalid demo seed should fail")
	}
	request(api, "/api/v1/creators", http.StatusOK, `"creators":[]`)
	if err := postgres.SeedDemo(ctx, pool, profiles, collection); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE catalog_creators SET name = 'Ёж' WHERE slug = 'lola'`); err != nil {
		t.Fatal(err)
	}
	fresh, err := pgxpool.NewWithConfig(ctx, pool.Config())
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	pool.Close()
	request(api, "/api/v1/creators", http.StatusServiceUnavailable, "catalog_unavailable")
	if err := postgres.Migrate(ctx, fresh); err != nil {
		t.Fatal(err)
	}
	if err := postgres.SeedDemo(ctx, fresh, profiles, collection); err != nil {
		t.Fatal(err)
	}
	api = httpapi.New(postgres.NewCatalog(fresh))
	request(api, "/api/v1/creators?"+url.Values{"q": {"ЕЖ"}}.Encode(), http.StatusOK, `"slug":"lola"`)
	request(api, "/api/v1/creators/lola", http.StatusOK, `"name":"Ёж"`)
	request(api, "/api/v1/collections/featured", http.StatusOK, `"name":"Ёж"`)
}

func testDatabase(t *testing.T, seed bool) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("PostgreSQL integration test omitted in short mode")
	}
	dsn := os.Getenv("QQG_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set QQG_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := t.Context()
	control, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(control.Close)
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	schema := "qqg_test_" + hex.EncodeToString(suffix[:])
	identifier := pgx.Identifier{schema}.Sanitize()
	if _, err := control.Exec(ctx, `CREATE SCHEMA `+identifier); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := control.Exec(cleanup, `DROP SCHEMA `+identifier+` CASCADE`); err != nil {
			t.Error(err)
		}
	})
	config := control.Config()
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := postgres.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if seed {
		profiles, collection, err := demodata.Load()
		if err != nil {
			t.Fatal(err)
		}
		if err := postgres.SeedDemo(ctx, pool, profiles, collection); err != nil {
			t.Fatal(err)
		}
	}
	return pool
}
