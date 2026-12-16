// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/httpapi"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
)

func TestPublicationAcrossRoles(t *testing.T) {
	pool := testDatabase(t, true)
	api := httpapi.New(postgres.NewCatalog(pool))
	service := publication.NewService(postgres.NewPublication(pool))
	author, editor := strings.Repeat("a", 32), strings.Repeat("e", 32)
	const path = "/api/v1/demo/publication/profiles"
	const slug = "test-creator"
	profilePath := path + "/" + slug
	const loopback = "127.0.0.1:32100"
	send := func(method, path, token, addr string, input any) *httptest.ResponseRecorder {
		var body []byte
		if input != nil {
			var err error
			body, err = json.Marshal(input)
			if err != nil {
				t.Error(err)
			}
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.RemoteAddr = addr
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		reply := httptest.NewRecorder()
		api.ServeHTTP(reply, req)
		return reply
	}
	request := func(method, uri, token string, payload any, status int) string {
		t.Helper()
		reply := send(method, uri, token, loopback, payload)
		if reply.Code != status {
			t.Fatalf("%s %s = %d, want %d: %s", method, uri, reply.Code, status, reply.Body)
		}
		return reply.Body.String()
	}
	request(http.MethodGet, path, author, nil, http.StatusNotFound)
	if err := httpapi.RegisterLocalPublication(api, service, author, editor); err != nil {
		t.Fatal(err)
	}
	if status := send(http.MethodGet, path, editor, "192.0.2.1:1234", nil).Code; status != http.StatusNotFound {
		t.Fatalf("non-local request = %d", status)
	}
	request(http.MethodGet, path, "", nil, http.StatusUnauthorized)
	const privateNote = "Личная подсказка для редакции"
	fields := publication.Fields{Name: "Тестовая авторка", Description: "Описание черновика", Languages: []string{"Русский"},
		Topics: []string{"Иллюстрация"}, Cover: "culture", VerificationChannel: "public_contact", VerificationNote: privateNote}
	create := map[string]any{"slug": slug, "fields": fields}
	request(http.MethodPost, path, editor, create, http.StatusForbidden)
	request(http.MethodPost, path, author, create, http.StatusCreated)
	request(http.MethodGet, profilePath, editor, nil, http.StatusForbidden)
	request(http.MethodGet, "/api/v1/creators/"+slug, "", nil, http.StatusNotFound)
	request(http.MethodPost, profilePath+"/submit", author, map[string]any{"version": 1, "consent": false}, http.StatusBadRequest)
	if _, err := pool.Exec(t.Context(), `INSERT INTO catalog_collection_members (collection_slug, creator_slug, position) VALUES ('featured',$1,2)`, slug); err != nil {
		t.Fatal(err)
	}
	assertVisibility := func(visible bool) {
		t.Helper()
		for _, uri := range []string{"/api/v1/creators", "/api/v1/collections/featured"} {
			body := request(http.MethodGet, uri, "", nil, http.StatusOK)
			if strings.Contains(body, privateNote) || strings.Contains(body, "verificationChannel") {
				t.Fatalf("private verification details in %s", uri)
			}
			if strings.Contains(body, slug) != visible {
				t.Fatalf("unexpected visibility in %s: %s", uri, body)
			}
		}
	}
	assertVisibility(false)
	submit := func(version int) {
		t.Helper()
		request(http.MethodPost, profilePath+"/submit", author, map[string]any{"version": version, "consent": true}, http.StatusOK)
	}
	decide := func(version int, decision, reason, token string, status int) {
		t.Helper()
		request(http.MethodPost, profilePath+"/decision", token, map[string]any{"version": version, "decision": decision, "reason": reason}, status)
	}
	submit(1)
	submit(1)
	var queue []publication.Profile
	if err := json.Unmarshal([]byte(request(http.MethodGet, path, editor, nil, http.StatusOK)), &queue); err != nil || len(queue) != 1 || queue[0].Revision.ConsentAt == nil {
		t.Fatalf("expected one consented submission: %+v, err=%v", queue, err)
	}
	if queue[0].Revision.Fields.VerificationNote != privateNote || queue[0].Revision.Fields.VerificationChannel != "public_contact" {
		t.Fatalf("editor did not receive verification details: %+v", queue[0].Revision.Fields)
	}
	assertVisibility(false)
	decide(1, publication.Approved, "", author, http.StatusForbidden)
	decide(1, publication.ChangesRequested, "", editor, http.StatusBadRequest)
	decide(1, publication.ChangesRequested, "Уточни описание", editor, http.StatusOK)
	if !strings.Contains(request(http.MethodGet, profilePath, author, nil, http.StatusOK), "Уточни описание") {
		t.Fatal("author cannot see the decision reason")
	}
	fields.Description = "Согласованное описание"
	request(http.MethodPut, profilePath, author, map[string]any{"version": 1, "fields": fields}, http.StatusOK)
	request(http.MethodPost, profilePath+"/submit", author, map[string]any{"version": 1, "consent": true}, http.StatusConflict)
	submit(2)
	decide(1, publication.Approved, "", editor, http.StatusConflict)
	decide(2, publication.Approved, "", editor, http.StatusOK)
	assertVisibility(true)
	var live catalog.Profile
	publicBody := request(http.MethodGet, "/api/v1/creators/"+slug, "", nil, http.StatusOK)
	if strings.Contains(publicBody, privateNote) || strings.Contains(publicBody, "verificationChannel") {
		t.Fatal("public profile contains private verification details")
	}
	if err := json.Unmarshal([]byte(publicBody), &live); err != nil || live.Description != fields.Description {
		t.Fatalf("expected approved revision: %+v, err=%v", live, err)
	}
	fields.Description = "Новая закрытая версия"
	request(http.MethodPut, profilePath, author, map[string]any{"version": 2, "fields": fields}, http.StatusOK)
	submit(3)
	body := request(http.MethodGet, "/api/v1/creators/"+slug, "", nil, http.StatusOK)
	if strings.Contains(body, fields.Description) || !strings.Contains(body, live.Description) {
		t.Fatal("a pending revision replaced the published version")
	}
	request(http.MethodPost, profilePath+"/hide", editor, nil, http.StatusForbidden)
	var group sync.WaitGroup
	approveStatus := make(chan int, 1)
	hideStatus := make(chan int, 1)
	group.Go(func() {
		approveStatus <- send(http.MethodPost, profilePath+"/decision", editor, loopback,
			map[string]any{"version": 3, "decision": publication.Approved}).Code
	})
	group.Go(func() { hideStatus <- send(http.MethodPost, profilePath+"/hide", author, loopback, nil).Code })
	group.Wait()
	if status := <-approveStatus; status != http.StatusOK && status != http.StatusConflict {
		t.Fatalf("concurrent approval returned %d", status)
	}
	if status := <-hideStatus; status != http.StatusOK {
		t.Fatalf("concurrent hide returned %d", status)
	}
	decide(3, publication.Approved, "", editor, http.StatusConflict)
	request(http.MethodGet, "/api/v1/creators/"+slug, "", nil, http.StatusNotFound)
	assertVisibility(false)
	if strings.Contains(request(http.MethodGet, "/api/v1/creators", "", nil, http.StatusOK), "Иллюстрация") {
		t.Fatal("a hidden profile still contributes filter options")
	}
}
