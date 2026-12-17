// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/accounts"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/httpapi"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
)

func TestStaffPasswordsAndAuthorSubmission(t *testing.T) {
	pool := testDatabase(t, false)
	ctx := t.Context()
	const founder = "founder@example.org"
	const editor = "editor@example.org"
	const staffPassword = "violet paper across the river"
	const prefix = "/api/v1/account/"
	key := strings.Repeat("a", 32)

	sessions, err := accounts.New(ctx, pool, accounts.Config{
		WebOrigin: "http://localhost:5173", LocalKey: key, StaffPasswords: true,
		Issuer: "https://oidc.invalid", // Password mode needs no external discovery.
	})
	if err != nil {
		t.Fatal(err)
	}
	const issuer, subject = "https://accounts.google.com", "123456789012345678901"
	if err := accounts.Assign(ctx, pool, issuer, subject, "founder"); err != nil {
		t.Fatal(err)
	}
	var founderID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM publication_accounts WHERE is_founder`).Scan(&founderID); err != nil {
		t.Fatal(err)
	}
	temp, err := accounts.BootstrapStaffFounder(ctx, pool, founder)
	if err != nil {
		t.Fatal(err)
	}
	api := httpapi.New(postgres.NewCatalog(pool))
	if err := httpapi.RegisterAccounts(api, sessions, publication.NewService(postgres.NewAccountPublication(pool)),
		postgres.NewIntake(pool), key); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, token string, payload any, status int) []byte {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("X-QQG-Auth-Key", key)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		reply := httptest.NewRecorder()
		api.ServeHTTP(reply, req)
		if reply.Code != status || (strings.HasPrefix(path, prefix) && reply.Header().Get("Cache-Control") != "no-store") {
			t.Fatalf("%s %s returned %d, want %d and private account responses", method, path, reply.Code, status)
		}
		return reply.Body.Bytes()
	}
	post := func(route, token string, payload any, status int) []byte {
		t.Helper()
		return request(http.MethodPost, prefix+route, token, payload, status)
	}
	decode := func(data []byte, target any) {
		t.Helper()
		if err := json.Unmarshal(data, target); err != nil {
			t.Fatal(err)
		}
	}
	signIn := func(action, email, password, replacement string, status int) accounts.Session {
		t.Helper()
		var session accounts.Session
		data := post("staff/"+action, "", map[string]string{
			"email": email, "password": password, "newPassword": replacement, "client": "127.0.0.1",
		}, status)
		if status == http.StatusOK {
			decode(data, &session)
		}
		return session
	}
	change := func(action, token, email string, status int) accounts.StaffInvitation {
		t.Helper()
		var invite accounts.StaffInvitation
		data := post("staff/editors/"+action, token, map[string]string{"email": email}, status)
		if status == http.StatusOK && action != "revoke" {
			decode(data, &invite)
		}
		return invite
	}

	var methods map[string]bool
	decode(request(http.MethodGet, prefix+"methods", "", nil, http.StatusOK), &methods)
	if !methods["staffPassword"] || !methods["local"] || methods["staffGoogle"] || methods["google"] || methods["email"] {
		t.Fatal("unexpected production sign-in methods")
	}
	signIn("sign-in", founder, temp.Password, "", http.StatusUnauthorized)
	signIn("activate", founder, temp.Password, "m0ss!lantern", http.StatusBadRequest)
	founderSession := signIn("activate", strings.ToUpper(founder), temp.Password, staffPassword, http.StatusOK)
	signIn("activate", founder, temp.Password, staffPassword, http.StatusUnauthorized)
	actor, err := sessions.Actor(ctx, founderSession.Token)
	if err != nil || !actor.Founder || actor.ID != "account:"+founderID {
		t.Fatal("activation failed to preserve the founder", err)
	}
	for _, action := range []string{"invite", "reset", "revoke"} {
		change(action, founderSession.Token, founder, http.StatusBadRequest)
	}
	invite := change("invite", founderSession.Token, editor, http.StatusOK)
	change("invite", founderSession.Token, editor, http.StatusBadRequest)
	if _, err := pool.Exec(ctx, `UPDATE publication_staff_credentials SET temporary_until=now() WHERE email=$1`, editor); err != nil {
		t.Fatal(err)
	}
	signIn("activate", editor, invite.Password, staffPassword, http.StatusUnauthorized)
	if err := postgres.PruneExpiredCredentials(ctx, pool); err != nil {
		t.Fatal(err)
	}
	invite = change("reset", founderSession.Token, editor, http.StatusOK)
	editorSession := signIn("activate", editor, invite.Password, staffPassword, http.StatusOK)
	change("invite", editorSession.Token, "third@example.org", http.StatusForbidden)
	request(http.MethodGet, prefix+"staff/editors", editorSession.Token, nil, http.StatusForbidden)

	invite = change("reset", founderSession.Token, editor, http.StatusOK)
	request(http.MethodGet, prefix+"session", editorSession.Token, nil, http.StatusUnauthorized)
	signIn("sign-in", editor, staffPassword, "", http.StatusUnauthorized)
	editorSession = signIn("activate", editor, invite.Password, staffPassword, http.StatusOK)

	var author accounts.LocalRegistration
	post("local/register", "", map[string]string{
		"username": "pencil", "password": "m0ss!lantern", "client": "127.0.0.1",
	}, http.StatusOK)
	decode(post("local/sign-in", "", map[string]string{
		"username": "pencil", "password": "m0ss!lantern", "client": "127.0.0.1",
	}, http.StatusOK), &author.Session)
	change("invite", author.Token, "third@example.org", http.StatusForbidden)
	const profiles = "/api/v1/publication/profiles"
	const slug = "first-author"
	fields := publication.Fields{Name: "First author", Description: "An original illustration project",
		Languages: []string{"Русский"}, Topics: []string{"Иллюстрация"}, Cover: "culture", Platforms: []string{"Instagram"},
		VerificationChannel: "public_contact", VerificationNote: "See artist contact", Link: "https://example.org/artist", SocialLinks: []catalog.SocialLink{{Platform: "youtube", URL: "https://youtube.com/@firstauthor"}}}
	request(http.MethodPost, profiles, author.Token, map[string]any{"slug": slug, "fields": fields}, http.StatusCreated)
	request(http.MethodPost, profiles+"/"+slug+"/submit", author.Token, map[string]any{"version": 1, "consent": true}, http.StatusOK)
	queue := request(http.MethodGet, profiles, editorSession.Token, nil, http.StatusOK)
	if !bytes.Contains(queue, []byte(slug)) {
		t.Fatal("submitted profile is missing from the editor queue")
	}

	const publicProfile = "/api/v1/creators/" + slug
	request(http.MethodGet, publicProfile, "", nil, http.StatusNotFound)
	request(http.MethodPost, profiles+"/"+slug+"/decision", editorSession.Token,
		map[string]any{"version": 1, "decision": "approved", "verified": true}, http.StatusOK)
	var public catalog.Profile
	decode(request(http.MethodGet, publicProfile, "", nil, http.StatusOK), &public)
	if public.Link != fields.Link || len(public.SocialLinks) != 1 || public.SocialLinks[0] != fields.SocialLinks[0] {
		t.Fatal("approved social links were not projected into the catalog")
	}

	const intake = "/api/v1/intake"
	editorial := map[string]any{"confirmed": true, "proof": "upload:ZmFrZQ=="}
	request(http.MethodPost, intake+"/editorial", editorSession.Token, editorial, http.StatusBadRequest)
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	editorial["proof"] = "upload:" + base64.StdEncoding.EncodeToString(pngBytes.Bytes())
	request(http.MethodPost, intake+"/editorial", "", editorial, http.StatusUnauthorized)
	request(http.MethodPost, intake+"/editorial", author.Token, editorial, http.StatusForbidden)
	editorial["confirmed"] = false
	request(http.MethodPost, intake+"/editorial", editorSession.Token, editorial, http.StatusBadRequest)
	editorial["confirmed"] = true
	fields.Cover = editorial["proof"].(string)
	var prepared struct {
		Preview string
		Fields  publication.Fields
	}
	decode(request(http.MethodPost, intake+"/editorial/preview", editorSession.Token, fields, http.StatusOK), &prepared)
	if !strings.HasPrefix(prepared.Fields.Cover, "data:image/jpeg;base64,") {
		t.Fatal("avatar was not sanitized for preview")
	}
	editorial["preview"] = prepared.Preview
	editorial["proof"] = "upload:ZmFrZQ=="
	request(http.MethodPost, intake+"/editorial", editorSession.Token, editorial, http.StatusBadRequest)
	editorial["proof"] = fields.Cover
	var published struct{ Slug string }
	decode(request(http.MethodPost, intake+"/editorial", editorSession.Token, editorial, http.StatusOK), &published)
	var entry string
	if err := pool.QueryRow(ctx, `SELECT intake_id::text FROM editorial_publication_consent WHERE creator_slug=$1`, published.Slug).Scan(&entry); err != nil {
		t.Fatal(err)
	}
	evidence := intake + "/queue/" + entry + "/evidence"
	request(http.MethodGet, evidence, author.Token, nil, http.StatusForbidden)
	proof := request(http.MethodGet, evidence, editorSession.Token, nil, http.StatusOK)
	if !bytes.HasPrefix(proof, []byte{0xff, 0xd8}) {
		t.Fatal("consent proof was not stored as a sanitized JPEG")
	}
	url := "/api/v1/creators/" + published.Slug
	var before catalog.Profile
	decode(request(http.MethodGet, url, "", nil, http.StatusOK), &before)
	if before.Cover != prepared.Fields.Cover {
		t.Fatal("published avatar differs from preview")
	}
	actor, err = sessions.Actor(ctx, author.Token)
	if err != nil {
		t.Fatal(err)
	}
	var other accounts.LocalRegistration
	decode(post("local/register", "", map[string]string{"username": "second-user", "password": "bright-white-clouds", "client": "127.0.0.1"}, http.StatusOK), &other)
	transferPath := intake + "/queue/" + entry + "/transfer"
	newTransfer := func() string {
		t.Helper()
		var link struct{ Code string }
		decode(request(http.MethodPost, transferPath, editorSession.Token, map[string]string{"recipient": strings.TrimPrefix(actor.ID, "account:")}, http.StatusOK), &link)
		return link.Code
	}
	link := newTransfer()
	reply := func(code, token string, status int) {
		t.Helper()
		request(http.MethodPost, intake+"/invitations/respond", token, map[string]string{"code": code, "decision": "accept"}, status)
	}
	reply(link, other.Token, http.StatusNotFound)
	request(http.MethodPost, intake+"/queue/"+entry+"/cancel-transfer", editorSession.Token, nil, http.StatusOK)
	reply(link, author.Token, http.StatusNotFound)
	link = newTransfer()
	if _, err := pool.Exec(ctx, `UPDATE editorial_publication_transfers SET expires_at=now() WHERE intake_id=$1`, entry); err != nil {
		t.Fatal(err)
	}
	reply(link, author.Token, http.StatusNotFound)
	link = newTransfer()
	reply(link, author.Token, http.StatusOK)
	reply(link, author.Token, http.StatusNotFound)
	var after catalog.Profile
	decode(request(http.MethodGet, url, "", nil, http.StatusOK), &after)
	if after.Slug != before.Slug || after.Name != before.Name || after.Cover != before.Cover {
		t.Fatal("transfer changed the published card")
	}
	request(http.MethodGet, profiles+"/"+published.Slug, author.Token, nil, http.StatusOK)
	request(http.MethodPost, profiles+"/"+published.Slug+"/hide", author.Token, nil, http.StatusOK)
	request(http.MethodGet, url, "", nil, http.StatusNotFound)
	var cleanupScheduled bool
	if err := pool.QueryRow(ctx, `SELECT remove_after>now() FROM editorial_publication_consent WHERE intake_id=$1`, entry).Scan(&cleanupScheduled); err != nil || !cleanupScheduled {
		t.Fatal("author hide did not schedule evidence cleanup", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE editorial_publication_consent SET remove_after=now() WHERE intake_id=$1`, entry); err != nil {
		t.Fatal(err)
	}
	request(http.MethodGet, evidence, editorSession.Token, nil, http.StatusNotFound)
	if err := postgres.PruneExpiredCredentials(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var removed bool
	if err := pool.QueryRow(ctx, `SELECT image IS NULL FROM editorial_publication_consent WHERE intake_id=$1`, entry).Scan(&removed); err != nil || !removed {
		t.Fatal("expired consent proof was not deleted", err)
	}

	change("revoke", founderSession.Token, editor, http.StatusOK)
	request(http.MethodGet, prefix+"session", editorSession.Token, nil, http.StatusUnauthorized)
	signIn("sign-in", editor, staffPassword, "", http.StatusUnauthorized)
	request(http.MethodGet, profiles+"/"+slug, author.Token, nil, http.StatusOK)

	if _, err := accounts.BootstrapStaffFounder(ctx, pool, "other@example.org"); err == nil {
		t.Fatal("founder email changed")
	}
	rescue, err := accounts.BootstrapStaffFounder(ctx, pool, founder)
	if err != nil {
		t.Fatal(err)
	}
	request(http.MethodGet, prefix+"session", founderSession.Token, nil, http.StatusUnauthorized)
	signIn("activate", founder, rescue.Password, staffPassword, http.StatusOK)
}
