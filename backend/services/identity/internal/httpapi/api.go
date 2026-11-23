package httpapi

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/usertoken"
	"github.com/parity/parity/services/identity/internal/chat"
	"github.com/parity/parity/services/identity/internal/mailer"
	"github.com/parity/parity/services/identity/internal/profiles"
	"github.com/parity/parity/services/identity/internal/refresh"
	"github.com/parity/parity/services/identity/internal/store"
	idwebauthn "github.com/parity/parity/services/identity/internal/webauthn"
	"golang.org/x/oauth2"
)

const refreshCookieName = "parity_refresh"

type API struct {
	Store      *store.Postgres
	Refresh    *refresh.Service
	Signer     *usertoken.Signer
	Verifier   *usertoken.Verifier
	WebAuthn   *idwebauthn.Provider
	Profiles   *profiles.Client
	Chat       *chat.Client
	Google     *oauth2.Config
	Mailer     mailer.Sender
	AppOrigin  string
	Log        *slog.Logger
}

func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Post("/v1/auth/register/begin", a.registerBegin)
	r.Post("/v1/auth/register/finish", a.registerFinish)
	r.Get("/v1/auth/username/check", a.checkUsername)
	r.Post("/v1/auth/login/begin", a.loginBegin)
	r.Post("/v1/auth/login/finish", a.loginFinish)
	r.Post("/v1/auth/passkeys/begin", a.passkeyAddBegin)
	r.Post("/v1/auth/passkeys/finish", a.passkeyAddFinish)
	r.Post("/v1/auth/device-link/create", a.deviceLinkCreate)
	r.Post("/v1/auth/device-link/redeem", a.deviceLinkRedeem)
	r.Post("/v1/auth/refresh", a.refreshToken)
	r.Post("/v1/auth/logout", a.logout)
	r.Post("/v1/auth/ws-ticket", a.wsTicket)
	r.Get("/v1/auth/google/start", a.googleStart)
	r.Get("/v1/auth/google/callback", a.googleCallback)
	r.Post("/v1/auth/email/start", a.emailStart)
	r.Get("/v1/auth/email/finish", a.emailFinish)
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

func (a *API) deviceLinkCreate(w http.ResponseWriter, r *http.Request) {
	userID, err := a.userIDFromFullBearer(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	code, expiresAt, err := a.Store.CreateDeviceLinkCode(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"code":       code,
		"expires_at": expiresAt.Format(time.RFC3339),
	})
}

func (a *API) deviceLinkRedeem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Code == "" {
		http.Error(w, "code required", http.StatusBadRequest)
		return
	}
	code := strings.ToUpper(strings.TrimSpace(body.Code))
	userID, err := a.Store.RedeemDeviceLinkCode(r.Context(), code)
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "invalid or expired code", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	verified, err := a.Store.IsAgeVerified(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	access, exp, err := a.Signer.MintPasskeyEnrollment(userID.String(), verified)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"access_token": access,
		"expires_at":   exp.Format(time.RFC3339),
		"scope":        usertoken.ScopePasskeyEnroll,
	})
}

func (a *API) passkeyAddBegin(w http.ResponseWriter, r *http.Request) {
	userID, _, err := a.userIDFromPasskeyBearer(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if _, err := a.Store.IsAgeVerified(r.Context(), userID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	opts, sessionID, err := a.WebAuthn.BeginRegistration(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"session_id": sessionID.String(),
		"options":    opts,
	})
}

func (a *API) passkeyAddFinish(w http.ResponseWriter, r *http.Request) {
	userID, scope, err := a.userIDFromPasskeyBearer(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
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
	if _, err := a.WebAuthn.FinishRegistration(r.Context(), userID, sessionID, finishReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if scope == usertoken.ScopePasskeyEnroll {
		verified, err := a.Store.IsAgeVerified(r.Context(), userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.issueSession(w, r, userID, verified)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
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
	claims, err := a.Verifier.ParseClaims(token)
	if err != nil || claims.Scope != "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	uid, err := uuid.Parse(claims.Subject)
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
	access, err := a.issueSessionCookie(w, r, userID, ageVerified)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"access_token": access})
}

func (a *API) issueSessionCookie(w http.ResponseWriter, r *http.Request, userID uuid.UUID, ageVerified bool) (string, error) {
	refreshRaw, err := a.Refresh.Issue(r.Context(), userID)
	if err != nil {
		return "", err
	}
	setRefreshCookie(w, refreshRaw)
	access, _, err := a.Signer.Mint(userID.String(), ageVerified)
	return access, err
}

func (a *API) appRedirect(w http.ResponseWriter, r *http.Request, path string) {
	origin := strings.TrimRight(a.AppOrigin, "/")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	http.Redirect(w, r, origin+path, http.StatusFound)
}

func (a *API) createInvitedUser(r *http.Request, inviteCode, inviteToken, username string) (uuid.UUID, error) {
	if inviteCode == "" && inviteToken == "" {
		return uuid.Nil, errInviteRequired
	}
	var userID uuid.UUID
	var err error
	if inviteToken != "" {
		userID, err = a.WebAuthn.NewUserForInviteSignup(r.Context())
		if err != nil {
			return uuid.Nil, err
		}
		if a.Chat != nil {
			if err := a.Chat.AuthorizeSignupFromInvite(r.Context(), inviteToken, userID.String()); err != nil {
				return uuid.Nil, errInviteRequired
			}
		}
	} else {
		userID, err = a.WebAuthn.NewUserForRegistration(r.Context(), inviteCode)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return uuid.Nil, errInviteRequired
			}
			return uuid.Nil, err
		}
	}
	if a.Profiles != nil && username != "" {
		if err := a.Profiles.ReserveUsername(r.Context(), userID.String(), username); err != nil {
			return uuid.Nil, err
		}
		_ = a.Profiles.ConfirmUsername(r.Context(), userID.String(), username)
	}
	return userID, nil
}

var errInviteRequired = errors.New("invite required")

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return ""
}

func (a *API) userIDFromFullBearer(r *http.Request) (uuid.UUID, error) {
	claims, err := a.bearerClaims(r)
	if err != nil {
		return uuid.Nil, err
	}
	if claims.Scope != "" {
		return uuid.Nil, errors.New("limited token")
	}
	return uuid.Parse(claims.Subject)
}

func (a *API) userIDFromPasskeyBearer(r *http.Request) (uuid.UUID, string, error) {
	claims, err := a.bearerClaims(r)
	if err != nil {
		return uuid.Nil, "", err
	}
	if claims.Scope != "" && claims.Scope != usertoken.ScopePasskeyEnroll {
		return uuid.Nil, "", errors.New("invalid scope")
	}
	uid, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, "", err
	}
	return uid, claims.Scope, nil
}

func (a *API) bearerClaims(r *http.Request) (*usertoken.Claims, error) {
	token := bearerToken(r)
	if token == "" {
		return nil, errors.New("missing token")
	}
	return a.Verifier.ParseClaims(token)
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
