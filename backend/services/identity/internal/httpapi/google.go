package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/parity/parity/services/identity/internal/store"
	"golang.org/x/oauth2"
)

func (a *API) googleStart(w http.ResponseWriter, r *http.Request) {
	if a.Google == nil || a.Google.ClientID == "" {
		http.Error(w, "google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}
	state, err := newTicket()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	st := store.OAuthState{
		InviteCode:  r.URL.Query().Get("invite_code"),
		InviteToken: r.URL.Query().Get("invite_token"),
		Username:    r.URL.Query().Get("username"),
	}
	if err := a.Store.SaveOAuthState(r.Context(), state, st, 10*time.Minute); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, a.Google.AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.SetAuthURLParam("prompt", "select_account")), http.StatusFound)
}

func (a *API) googleCallback(w http.ResponseWriter, r *http.Request) {
	if a.Google == nil {
		a.appRedirect(w, r, "/?error=google_unavailable")
		return
	}
	if r.URL.Query().Get("error") != "" {
		a.appRedirect(w, r, "/?error=google_denied")
		return
	}
	st, err := a.Store.TakeOAuthState(r.Context(), r.URL.Query().Get("state"))
	if err != nil {
		a.appRedirect(w, r, "/?error=google_state")
		return
	}
	tok, err := a.Google.Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		a.appRedirect(w, r, "/?error=google_exchange")
		return
	}
	client := a.Google.Client(r.Context(), tok)
	resp, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		a.appRedirect(w, r, "/?error=google_userinfo")
		return
	}
	defer resp.Body.Close()
	var info struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil || info.Sub == "" {
		a.appRedirect(w, r, "/?error=google_userinfo")
		return
	}
	email := store.NormalizeEmail(info.Email)
	userID, err := a.Store.FindUserByGoogleSub(r.Context(), info.Sub)
	if errors.Is(err, store.ErrNotFound) && email != "" && info.EmailVerified {
		userID, err = a.Store.FindUserByEmail(r.Context(), email)
	}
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
	} else if err != nil {
		a.appRedirect(w, r, "/?error=google_lookup")
		return
	}
	_ = a.Store.SetUserGoogleSub(r.Context(), userID, info.Sub)
	if email != "" && info.EmailVerified {
		_ = a.Store.SetUserEmail(r.Context(), userID, email)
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
