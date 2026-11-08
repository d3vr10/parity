package api

import (
	"encoding/json"
	"net/http"
	"strings"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
)

func (h *Handler) getProfile(w http.ResponseWriter, r *http.Request, userID string) {
	resp, err := h.Profiles.GetProfile(r.Context(), &profilesv1.GetProfileRequest{
		TargetUserId: userID,
		ViewerUserId: userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	p := resp.GetProfile()
	out := map[string]any{
		"user_id":            p.GetUserId(),
		"want_preset":        presetToJSON(p.GetWant()),
		"offer_preset":       presetToJSON(p.GetOffer()),
		"coarse_area":        p.GetCoarseArea(),
		"relaxation_enabled": p.GetRelaxationEnabled(),
		"username":           p.GetUsername(),
		"display_name":       p.GetDisplayName(),
		"bio":                p.GetBio(),
		"username_set":       p.GetUsernameSet(),
	}
	if prefs := p.GetPreferences(); prefs != nil {
		out["preferences"] = preferencesToJSON(prefs)
	}
	if t := p.GetUsernameChangeAvailableAt(); t != nil {
		out["username_change_available_at"] = t.AsTime().Format("2006-01-02T15:04:05Z07:00")
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) putSocialProfile(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		Username    *string `json:"username"`
		DisplayName *string `json:"display_name"`
		Bio         *string `json:"bio"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	resp, err := h.Profiles.UpdateSocialProfile(r.Context(), &profilesv1.UpdateSocialProfileRequest{
		UserId:      userID,
		Username:    body.Username,
		DisplayName: body.DisplayName,
		Bio:         body.Bio,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	if resp.GetUsernameError() != profilesv1.UsernameError_USERNAME_ERROR_UNSPECIFIED {
		writeJSON(w, http.StatusConflict, map[string]any{
			"username_error": resp.GetUsernameError().String(),
		})
		return
	}
	p := resp.GetProfile()
	writeJSON(w, http.StatusOK, map[string]any{
		"username":     p.GetUsername(),
		"display_name": p.GetDisplayName(),
		"bio":          p.GetBio(),
		"username_set": p.GetUsernameSet(),
	})
}

func (h *Handler) checkUsername(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("username"))
	if name == "" {
		http.Error(w, "username required", http.StatusBadRequest)
		return
	}
	resp, err := h.Profiles.CheckUsernameAvailability(r.Context(), &profilesv1.CheckUsernameAvailabilityRequest{Username: name})
	if err != nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	out := map[string]any{"available": resp.GetAvailable()}
	if !resp.GetAvailable() {
		out["error"] = resp.GetError().String()
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) listContacts(w http.ResponseWriter, r *http.Request, userID string) {
	resp, err := h.Chat.ListContacts(r.Context(), &chatv1.ListContactsRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	ids := make([]string, 0, len(resp.GetContacts()))
	items := make([]map[string]any, 0, len(resp.GetContacts()))
	for _, c := range resp.GetContacts() {
		ids = append(ids, c.GetPartnerUserId())
		items = append(items, map[string]any{
			"contact_id":      c.GetContactId(),
			"partner_user_id": c.GetPartnerUserId(),
			"thread_id":       c.GetThreadId(),
		})
	}
	labels := h.resolveLabels(r, userID, ids)
	for i, lbl := range labels {
		if i < len(items) {
			items[i]["partner_label"] = lbl
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"contacts": items})
}

func (h *Handler) resolveLabels(r *http.Request, viewer string, targetIDs []string) []string {
	if len(targetIDs) == 0 {
		return nil
	}
	resp, err := h.Profiles.BatchResolveDisplayLabels(r.Context(), &profilesv1.BatchResolveDisplayLabelsRequest{
		ViewerUserId:  viewer,
		TargetUserIds: targetIDs,
	})
	if err != nil {
		out := make([]string, len(targetIDs))
		for i := range out {
			out[i] = "Someone"
		}
		return out
	}
	byID := map[string]string{}
	for _, l := range resp.GetLabels() {
		byID[l.GetUserId()] = l.GetLabel()
	}
	out := make([]string, len(targetIDs))
	for i, id := range targetIDs {
		if lbl, ok := byID[id]; ok && lbl != "" {
			out[i] = lbl
		} else {
			out[i] = "Someone"
		}
	}
	return out
}

func (h *Handler) patchChatState(w http.ResponseWriter, r *http.Request, userID, threadID string) {
	var body struct {
		Pinned       *bool `json:"pinned"`
		Muted        *bool `json:"muted"`
		Archived     *bool `json:"archived"`
		Hidden       *bool `json:"hidden"`
		ClearHistory *bool `json:"clear_history"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	req := &chatv1.UpdateConversationUserStateRequest{
		ThreadId: threadID,
		UserId:   userID,
		Pinned:   body.Pinned,
		Muted:    body.Muted,
		Archived: body.Archived,
		Hidden:   body.Hidden,
	}
	if body.ClearHistory != nil {
		req.ClearHistory = *body.ClearHistory
	}
	resp, err := h.Chat.UpdateConversationUserState(r.Context(), req)
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	st := resp.GetState()
	writeJSON(w, http.StatusOK, map[string]any{
		"pinned":   st.GetPinned(),
		"muted":    st.GetMuted(),
		"archived": st.GetArchived(),
		"hidden":   st.GetHidden(),
	})
}

func (h *Handler) openChat(w http.ResponseWriter, r *http.Request, userID, threadID string) {
	_, err := h.Chat.OpenConversation(r.Context(), &chatv1.OpenConversationRequest{
		ThreadId: threadID,
		UserId:   userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) removeContact(w http.ResponseWriter, r *http.Request, userID, partnerID string) {
	_, err := h.Chat.RemoveContact(r.Context(), &chatv1.RemoveContactRequest{
		UserId:        userID,
		PartnerUserId: partnerID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
