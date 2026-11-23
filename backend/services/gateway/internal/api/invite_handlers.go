package api

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *Handler) serveInvites(w http.ResponseWriter, r *http.Request, path string) {
	switch {
	case path == "/invites" && r.Method == http.MethodPost:
		userID, err := h.authenticate(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		h.createInvite(w, r, userID)
	case strings.HasPrefix(path, "/invites/") && r.Method == http.MethodGet:
		token := strings.TrimPrefix(path, "/invites/")
		token = strings.TrimSuffix(token, "/")
		h.previewInvite(w, r, token)
	case strings.HasPrefix(path, "/invites/") && strings.HasSuffix(path, "/redeem") && r.Method == http.MethodPost:
		token := strings.TrimPrefix(path, "/invites/")
		token = strings.TrimSuffix(token, "/redeem")
		token = strings.Trim(token, "/")
		h.redeemInvite(w, r, token)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) createInvite(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		DisplayNameOverride *string `json:"display_name_override"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	req := &chatv1.CreateOrResetInviteRequest{UserId: userID}
	if body.DisplayNameOverride != nil {
		req.DisplayNameOverride = body.DisplayNameOverride
	}
	resp, err := h.Chat.CreateOrResetInvite(r.Context(), req)
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	token := resp.GetToken()
	expires := ""
	if t := resp.GetExpiresAt(); t != nil {
		expires = t.AsTime().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":      token,
		"share_path": "/i/" + token,
		"share_url":  publicInviteURL(r, token),
		"expires_at": expires,
	})
}

func publicInviteURL(r *http.Request, token string) string {
	if base := strings.TrimSpace(os.Getenv("PARITY_PUBLIC_APP_URL")); base != "" {
		return strings.TrimRight(base, "/") + "/i/" + token
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + "/i/" + token
}

func (h *Handler) previewInvite(w http.ResponseWriter, r *http.Request, token string) {
	resp, err := h.Chat.PreviewInvite(r.Context(), &chatv1.PreviewInviteRequest{Token: token})
	if err != nil {
		writeJSON(w, http.StatusOK, neutralInvitePreviewJSON())
		return
	}
	out := neutralInvitePreviewJSON()
	out["message"] = resp.GetMessage()
	if name := resp.GetInviterDisplayName(); name != "" {
		out["inviter_display_name"] = name
	}
	writeJSON(w, http.StatusOK, out)
}

func neutralInvitePreviewJSON() map[string]any {
	return map[string]any{
		"message": "A Parity member invited you to connect.",
	}
}

func (h *Handler) redeemInvite(w http.ResponseWriter, r *http.Request, token string) {
	userID, authErr := h.authenticate(r)
	if authErr != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"needs_signup": true,
			"message":      "A Parity member invited you to connect.",
		})
		return
	}
	resp, err := h.Chat.RedeemInvite(r.Context(), &chatv1.RedeemInviteRequest{
		Token:          token,
		RedeemerUserId: userID,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		grpcToHTTP(w, err)
		return
	}
	inviterID := resp.GetInviterUserId()
	labels := h.resolveLabels(r, userID, []string{inviterID}, true)
	label := "Someone"
	if len(labels) > 0 && labels[0].Label != "" {
		label = labels[0].Label
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"inviter_user_id":  inviterID,
		"partner_username": label,
		"thread_id":        resp.GetThreadId(),
		"contact_id":       resp.GetContactId(),
	})
}
