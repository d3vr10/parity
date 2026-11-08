package httpapi

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/usertoken"
	"github.com/parity/parity/services/identity/internal/chat"
	"github.com/parity/parity/services/identity/internal/profiles"
	"github.com/parity/parity/services/identity/internal/refresh"
	"github.com/parity/parity/services/identity/internal/store"
	idwebauthn "github.com/parity/parity/services/identity/internal/webauthn"
)

const refreshCookieName = "parity_refresh"

type API struct {
	Store    *store.Postgres
	Refresh  *refresh.Service
	Signer   *usertoken.Signer
	Verifier *usertoken.Verifier
	WebAuthn *idwebauthn.Provider
	Profiles *profiles.Client
	Chat     *chat.Client
}

func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Post("/v1/auth/register/begin", a.registerBegin)
	r.Post("/v1/auth/register/finish", a.registerFinish)
	r.Get("/v1/auth/username/check", a.checkUsername)
	r.Post("/v1/auth/login/begin", a.loginBegin)
	r.Post("/v1/auth/login/finish", a.loginFinish)
	r.Post("/v1/auth/refresh", a.refreshToken)
	r.Post("/v1/auth/logout", a.logout)
	r.Post("/v1/auth/ws-ticket", a.wsTicket)
	return r
}

func (a *API) registerBegin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		InviteCode  string `json:"invite_code"`
		InviteToken string `json:"invite_token"`
		Username    string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" {
		http.Error(w, "username required", http.StatusBadRequest)
		return
	}
	if body.InviteCode == "" && body.InviteToken == "" {
		http.Error(w, "invite_code or invite_token required", http.StatusBadRequest)
		return
	}
	if body.InviteCode != "" && body.InviteToken != "" {
		http.Error(w, "provide only one invite method", http.StatusBadRequest)
		return
	}

	var userID uuid.UUID
	var err error
	if body.InviteToken != "" {
		userID, err = a.WebAuthn.NewUserForInviteSignup(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if a.Chat != nil {
			if err := a.Chat.AuthorizeSignupFromInvite(r.Context(), body.InviteToken, userID.String()); err != nil {
				http.Error(w, "invalid invite", http.StatusForbidden)
				return
			}
		}
	} else {
		userID, err = a.WebAuthn.NewUserForRegistration(r.Context(), body.InviteCode)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				http.Error(w, "invalid invite", http.StatusForbidden)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	if a.Profiles != nil {
		if err := a.Profiles.ReserveUsername(r.Context(), userID.String(), body.Username); err != nil {
			http.Error(w, "username unavailable", http.StatusConflict)
			return
		}
	}
	opts, sessionID, err := a.WebAuthn.BeginRegistration(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"user_id":    userID.String(),
		"session_id": sessionID.String(),
		"username":   body.Username,
		"options":    opts,
	})
}

func (a *API) registerFinish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID    string          `json:"user_id"`
		SessionID string          `json:"session_id"`
		Username  string          `json:"username"`
		Response  json.RawMessage `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	userID, err := uuid.Parse(body.UserID)
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}
	sessionID, err := uuid.Parse(body.SessionID)
	if err != nil {
		http.Error(w, "invalid session_id", http.StatusBadRequest)
		return
	}
	parsed, err := http.NewRequest(http.MethodPost, "/", bytes.NewReader(body.Response))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	parsed.Header.Set("Content-Type", "application/json")
	if _, err := a.WebAuthn.FinishRegistration(r.Context(), userID, sessionID, parsed); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if a.Profiles != nil && body.Username != "" {
		if err := a.Profiles.ConfirmUsername(r.Context(), userID.String(), body.Username); err != nil {
			http.Error(w, "username confirmation failed", http.StatusConflict)
			return
		}
	}
	a.issueSession(w, r, userID, true)
}

func (a *API) checkUsername(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("username"))
	if name == "" {
		http.Error(w, "username required", http.StatusBadRequest)
		return
	}
	if a.Profiles == nil {
		writeJSON(w, map[string]any{"available": true})
		return
	}
	ok, uerr, err := a.Profiles.CheckUsername(r.Context(), name)
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	out := map[string]any{"available": ok}
	if !ok {
		switch uerr {
		case profilesv1.UsernameError_USERNAME_ERROR_TAKEN:
			out["reason"] = "taken"
		case profilesv1.UsernameError_USERNAME_ERROR_RESERVED:
			out["reason"] = "reserved"
		default:
			out["reason"] = "invalid"
		}
	}
	writeJSON(w, out)
}

func (a *API) loginBegin(w http.ResponseWriter, r *http.Request) {
	opts, sessionID, err := a.WebAuthn.BeginLogin(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"session_id": sessionID.String(),
		"options":    opts,
	})
}

func (a *API) loginFinish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SessionID string          `json:"session_id"`
		Response  json.RawMessage `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	sessionID, err := uuid.Parse(body.SessionID)
	if err != nil {
		http.Error(w, "invalid session_id", http.StatusBadRequest)
		return
	}
	finishReq, err := http.NewRequest(http.MethodPost, "/", bytes.NewReader(body.Response))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	finishReq.Header.Set("Content-Type", "application/json")
	userID, err := a.WebAuthn.FinishLogin(r.Context(), sessionID, finishReq)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	verified, err := a.Store.IsAgeVerified(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.issueSession(w, r, userID, verified)
}

func (a *API) refreshToken(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(refreshCookieName)
	if err != nil || c.Value == "" {
		http.Error(w, "missing refresh cookie", http.StatusUnauthorized)
		return
	}
	newRaw, userID, err := a.Refresh.Rotate(r.Context(), c.Value)
	if err != nil {
		if errors.Is(err, refresh.ErrReuseDetected) || errors.Is(err, refresh.ErrFamilyRevoked) {
			clearRefreshCookie(w)
		}
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	setRefreshCookie(w, newRaw)
	verified, _ := a.Store.IsAgeVerified(r.Context(), userID)
	access, _, err := a.Signer.Mint(userID.String(), verified)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"access_token": access})
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) wsTicket(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	if token == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	userID, _, err := a.Verifier.Parse(token)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	raw, err := newTicket()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := a.Store.CreateWSTicket(r.Context(), uid, raw, 2*time.Minute); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"ticket": raw})
}

func (a *API) issueSession(w http.ResponseWriter, r *http.Request, userID uuid.UUID, ageVerified bool) {
	refreshRaw, err := a.Refresh.Issue(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	setRefreshCookie(w, refreshRaw)
	access, _, err := a.Signer.Mint(userID.String(), ageVerified)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"access_token": access})
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return ""
}

func setRefreshCookie(w http.ResponseWriter, raw string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    raw,
		Path:     "/v1/auth",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
	})
}

func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: refreshCookieName, Path: "/v1/auth", MaxAge: -1})
}

func newTicket() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
