// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/accounts"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/postgres"
	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
)

const authPrefix = "/api/v1/account"

// RegisterAccounts connects the web server's sign-in bridge and the authenticated publication API.
func RegisterAccounts(mux *http.ServeMux, sessions *accounts.Service, service *publication.Service, intake *postgres.Intake, bridgeKey string) error {
	if len(bridgeKey) < 32 || strings.ContainsAny(bridgeKey, " \r\n\t") {
		return errors.New("QQG_AUTH_BRIDGE_KEY requires a random secret of at least 32 characters")
	}
	want := sha256.Sum256([]byte(bridgeKey))
	type operation func(context.Context, http.ResponseWriter, *http.Request) (any, error)
	register := func(pattern string, run operation) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			key := sha256.Sum256([]byte(r.Header.Get("X-QQG-Auth-Key")))
			if subtle.ConstantTimeCompare(key[:], want[:]) != 1 {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "account_not_found"})
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 9*time.Second)
			defer cancel()
			result, err := run(ctx, w, r)
			switch {
			case err == nil:
				writeJSON(w, http.StatusOK, result)
			case errors.Is(err, accounts.ErrLogin), errors.Is(err, accounts.ErrSession):
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "account_sign_in_required"})
			case errors.Is(err, accounts.ErrEditorTarget):
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account_invalid_editor_target"})
			case errors.Is(err, accounts.ErrUsername):
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account_invalid_username"})
			case errors.Is(err, accounts.ErrPassword):
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account_invalid_password"})
			case errors.Is(err, accounts.ErrUsernameTaken):
				writeJSON(w, http.StatusConflict, map[string]string{"error": "account_username_taken"})
			case errors.Is(err, accounts.ErrRecentSignIn):
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "account_recent_sign_in"})
			case errors.Is(err, accounts.ErrEmail):
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account_invalid_email"})
			case errors.Is(err, accounts.ErrRateLimit):
				writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "account_rate_limited"})
			case errors.Is(err, accounts.ErrAccess):
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "account_access_denied"})
			default:
				slog.Error("account request failed", "route", r.Pattern)
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "account_unavailable"})
			}
		})
	}
	register("POST "+authPrefix+"/start", func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
		var data struct {
			EditorOnly bool   `json:"editorOnly"`
			Client     string `json:"client"`
		}
		if readPublicationJSON(w, r, &data) != nil {
			return nil, accounts.ErrLogin
		}
		return sessions.Start(ctx, data.EditorOnly, data.Client)
	})
	register("POST "+authPrefix+"/finish", func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
		var data struct {
			Attempt    string `json:"attempt"`
			State      string `json:"state"`
			Code       string `json:"code"`
			EditorOnly bool   `json:"editorOnly"`
		}
		if readPublicationJSON(w, r, &data) != nil {
			return nil, accounts.ErrLogin
		}
		return sessions.Finish(ctx, data.Attempt, data.State, data.Code, data.EditorOnly)
	})
	register("GET "+authPrefix+"/methods", func(_ context.Context, _ http.ResponseWriter, _ *http.Request) (any, error) {
		return sessions.Methods(), nil
	})
	register("POST "+authPrefix+"/email/send", func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
		var data struct {
			Address  string `json:"address"`
			Client   string `json:"client"`
			Previous string `json:"previous"`
		}
		if err := readPublicationJSON(w, r, &data); err != nil {
			return nil, accounts.ErrEmail
		}
		attempt, err := sessions.SendEmailCode(ctx, data.Address, data.Client, data.Previous)
		return map[string]string{"attempt": attempt}, err
	})
	register("POST "+authPrefix+"/email/verify", func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
		var data struct {
			Address string `json:"address"`
			Attempt string `json:"attempt"`
			Code    string `json:"code"`
		}
		if err := readPublicationJSON(w, r, &data); err != nil {
			return nil, accounts.ErrLogin
		}
		return sessions.VerifyEmailCode(ctx, data.Address, data.Attempt, data.Code)
	})
	register("GET "+authPrefix+"/session", func(ctx context.Context, _ http.ResponseWriter, r *http.Request) (any, error) {
		actor, err := sessions.Actor(ctx, bearer(r))
		return map[string]any{"role": actor.Role, "invitationID": strings.TrimPrefix(actor.ID, "account:"), "founder": actor.Founder}, err
	})
	register("GET "+authPrefix+"/editors", func(ctx context.Context, _ http.ResponseWriter, r *http.Request) (any, error) {
		return sessions.Editors(ctx, bearer(r))
	})
	for _, action := range []string{"invite", "revoke"} {
		register("POST "+authPrefix+"/editors/"+action, func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
			var data struct {
				Code string `json:"code"`
			}
			if readPublicationJSON(w, r, &data) != nil {
				return nil, accounts.ErrEditorTarget
			}
			return map[string]bool{"ok": true}, sessions.ChangeEditor(ctx, bearer(r), data.Code, action == "invite")
		})
	}
	for _, action := range []string{"sign-in", "activate"} {
		register("POST "+authPrefix+"/staff/"+action, func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
			var data struct {
				Email       string `json:"email"`
				Password    string `json:"password"`
				NewPassword string `json:"newPassword"`
				Client      string `json:"client"`
			}
			if readPublicationJSON(w, r, &data) != nil {
				return nil, accounts.ErrLogin
			}
			return sessions.StaffSignIn(ctx, data.Email, data.Password, data.NewPassword, data.Client, action == "activate")
		})
	}
	register("GET "+authPrefix+"/staff/editors", func(ctx context.Context, _ http.ResponseWriter, r *http.Request) (any, error) {
		return sessions.StaffEditors(ctx, bearer(r))
	})
	for _, action := range []string{"invite", "reset", "revoke"} {
		register("POST "+authPrefix+"/staff/editors/"+action, func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
			var data struct {
				Email string `json:"email"`
			}
			if readPublicationJSON(w, r, &data) != nil {
				return nil, accounts.ErrEmail
			}
			invite, err := sessions.ChangeStaffEditor(ctx, bearer(r), data.Email, action)
			if action == "revoke" {
				return map[string]bool{"ok": true}, err
			}
			return invite, err
		})
	}
	register("POST "+authPrefix+"/sign-out", func(ctx context.Context, _ http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]bool{"ok": true}, sessions.SignOut(ctx, bearer(r))
	})
	register("GET "+authPrefix+"/settings", func(ctx context.Context, _ http.ResponseWriter, r *http.Request) (any, error) {
		username, err := sessions.PrivateUsername(ctx, bearer(r))
		return map[string]string{"username": username}, err
	})
	type localInput struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		NewPassword string `json:"newPassword"`
		Client      string `json:"client"`
		Code        string `json:"code"`
	}
	localRoutes := map[string]func(context.Context, string, localInput) (any, error){
		"register": func(ctx context.Context, _ string, in localInput) (any, error) {
			return sessions.RegisterLocal(ctx, in.Username, in.Password, in.Client)
		},
		"sign-in": func(ctx context.Context, _ string, in localInput) (any, error) {
			return sessions.SignInLocal(ctx, in.Username, in.Password, in.Client)
		},
		"recover": func(ctx context.Context, _ string, in localInput) (any, error) {
			return map[string]bool{"ok": true}, sessions.RecoverLocal(ctx, in.Username, in.Password, in.Code, in.Client)
		},
		"attach": func(ctx context.Context, token string, in localInput) (any, error) {
			codes, err := sessions.AttachLocal(ctx, token, in.Username, in.Password, in.Client)
			return map[string][]string{"codes": codes}, err
		},
		"change-password": func(ctx context.Context, token string, in localInput) (any, error) {
			return sessions.ChangePassword(ctx, token, in.Password, in.NewPassword, in.Client)
		},
		"codes": func(ctx context.Context, token string, in localInput) (any, error) {
			codes, err := sessions.RenewRecoveryCodes(ctx, token, in.Password, in.Client)
			return map[string][]string{"codes": codes}, err
		},
	}
	for path, run := range localRoutes {
		register("POST "+authPrefix+"/local/"+path, func(ctx context.Context, w http.ResponseWriter, r *http.Request) (any, error) {
			var in localInput
			if readPublicationJSON(w, r, &in) != nil {
				return nil, accounts.ErrLogin
			}
			return run(ctx, bearer(r), in)
		})
	}
	register("POST "+authPrefix+"/sign-out-all", func(ctx context.Context, _ http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]bool{"ok": true}, sessions.EndAllSessions(ctx, bearer(r))
	})
	register("POST "+authPrefix+"/delete", func(ctx context.Context, _ http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]bool{"ok": true}, sessions.DeleteAccount(ctx, bearer(r))
	})
	authenticate := func(r *http.Request) (publication.Actor, int) {
		actor, err := sessions.Actor(r.Context(), bearer(r))
		switch {
		case err == nil:
			return actor, 0
		case errors.Is(err, accounts.ErrSession):
			return publication.Actor{}, http.StatusUnauthorized
		default:
			slog.Error("publication session lookup failed")
			return publication.Actor{}, http.StatusServiceUnavailable
		}
	}
	registerPublication(mux, "/api/v1/publication/profiles", service, authenticate, true)
	registerIntake(mux, intake, authenticate)
	return nil
}

func bearer(r *http.Request) string {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return token
}
