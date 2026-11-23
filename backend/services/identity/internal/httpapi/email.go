package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"time"

	"github.com/parity/parity/services/identity/internal/store"
)

func (a *API) emailStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email       string `json:"email"`
		InviteCode  string `json:"invite_code"`
		InviteToken string `json:"invite_token"`
		Username    string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	addr, err := mail.ParseAddress(body.Email)
	if err != nil || addr.Address == "" {
		http.Error(w, "valid email required", http.StatusBadRequest)
		return
	}
	email := store.NormalizeEmail(addr.Address)
	_, lookupErr := a.Store.FindUserByEmail(r.Context(), email)
	if errors.Is(lookupErr, store.ErrNotFound) && body.InviteCode == "" && body.InviteToken == "" {
		http.Error(w, "invite required for new accounts", http.StatusForbidden)
		return
	}
	if lookupErr != nil && !errors.Is(lookupErr, store.ErrNotFound) {
		http.Error(w, lookupErr.Error(), http.StatusInternalServerError)
		return
	}
	raw, err := newTicket()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	st := store.OAuthState{InviteCode: body.InviteCode, InviteToken: body.InviteToken, Username: body.Username}
	if err := a.Store.CreateEmailLoginToken(r.Context(), email, raw, st, 15*time.Minute); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	origin := a.AppOrigin
	if origin == "" {
		origin = "http://localhost:5173"
	}
	link := origin + "/v1/auth/email/finish?token=" + raw
	if a.Mailer != nil {
		if err := a.Mailer.SendMagicLink(r.Context(), email, link); err != nil {
			http.Error(w, "could not send email", http.StatusBadGateway)
			return
		}
	}
	out := map[string]any{"ok": true}
	if a.Mailer == nil || !a.Mailer.Configured() {
		out["dev_link"] = link
	}
	writeJSON(w, out)
}

func (a *API) emailFinish(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		a.appRedirect(w, r, "/?error=email_token")
		return
	}
	email, st, err := a.Store.RedeemEmailLoginToken(r.Context(), token)
	if err != nil {
		a.appRedirect(w, r, "/?error=email_expired")
		return
	}
	userID, err := a.Store.FindUserByEmail(r.Context(), email)
	if errors.Is(err, store.ErrNotFound) {
		userID, err = a.createInvitedUser(r, st.InviteCode, st.InviteToken, st.Username)
		if errors.Is(err, errInviteRequired) {
			a.appRedirect(w, r, "/?error=invite_required")
			return
		}
		if err != nil {
			a.appRedirect(w, r, "/?error=signup_failed")
			return
		}
		_ = a.Store.SetUserEmail(r.Context(), userID, email)
	} else if err != nil {
		a.appRedirect(w, r, "/?error=email_lookup")
		return
	}
	verified, err := a.Store.IsAgeVerified(r.Context(), userID)
	if err != nil {
		a.appRedirect(w, r, "/?error=session")
		return
	}
	if _, err := a.issueSessionCookie(w, r, userID, verified); err != nil {
		a.appRedirect(w, r, "/?error=session")
		return
	}
	a.appRedirect(w, r, "/queue")
}
