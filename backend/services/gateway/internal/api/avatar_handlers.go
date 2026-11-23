package api

import (
	"encoding/json"
	"io"
	"net/http"

	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
)

type partnerLabel struct {
	Label          string
	HasAvatar      bool
	AvatarVersion  int64
}

func (h *Handler) resolveLabels(r *http.Request, viewer string, targetIDs []string, contactsOnly bool) []partnerLabel {
	out := make([]partnerLabel, len(targetIDs))
	for i := range out {
		out[i].Label = "Someone"
	}
	if len(targetIDs) == 0 {
		return out
	}
	resp, err := h.Profiles.BatchResolveDisplayLabels(r.Context(), &profilesv1.BatchResolveDisplayLabelsRequest{
		ViewerUserId:  viewer,
		TargetUserIds: targetIDs,
		ContactsOnly:  contactsOnly,
	})
	if err != nil {
		return out
	}
	byID := map[string]*profilesv1.DisplayLabel{}
	for _, l := range resp.GetLabels() {
		byID[l.GetUserId()] = l
	}
	for i, id := range targetIDs {
		if l, ok := byID[id]; ok {
			if l.GetLabel() != "" {
				out[i].Label = l.GetLabel()
			}
			out[i].HasAvatar = l.GetHasAvatar()
			out[i].AvatarVersion = l.GetAvatarVersion()
		}
	}
	return out
}

func (h *Handler) putAvatar(w http.ResponseWriter, r *http.Request, userID string) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	resp, err := h.Profiles.PutAvatar(r.Context(), &profilesv1.PutAvatarRequest{UserId: userID, Jpeg: data})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"avatar_version": resp.GetAvatarVersion()})
}

func (h *Handler) deleteAvatar(w http.ResponseWriter, r *http.Request, userID string) {
	_, err := h.Profiles.DeleteAvatar(r.Context(), &profilesv1.DeleteAvatarRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) getUserAvatar(w http.ResponseWriter, r *http.Request, viewer, target string) {
	resp, err := h.Profiles.GetAvatar(r.Context(), &profilesv1.GetAvatarRequest{
		ViewerUserId: viewer,
		TargetUserId: target,
	})
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=60")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(resp.GetJpeg())
}

func (h *Handler) getPrivacy(w http.ResponseWriter, r *http.Request, userID string) {
	resp, err := h.Profiles.GetPrivacySettings(r.Context(), &profilesv1.GetPrivacySettingsRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, privacyJSON(resp.GetSettings()))
}

func (h *Handler) putPrivacy(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		ShowAvatar    *bool `json:"show_avatar"`
		ShowLastSeen  *bool `json:"show_last_seen"`
		ShowOnline    *bool `json:"show_online"`
		Hides         []struct {
			UserID       string `json:"user_id"`
			HideAvatar   bool   `json:"hide_avatar"`
			HideLastSeen bool   `json:"hide_last_seen"`
			HideOnline   bool   `json:"hide_online"`
		} `json:"hides"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	cur, err := h.Profiles.GetPrivacySettings(r.Context(), &profilesv1.GetPrivacySettingsRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	st := cur.GetSettings()
	if st == nil {
		st = &profilesv1.PrivacySettings{ShowAvatar: true, ShowLastSeen: true, ShowOnline: true}
	}
	if body.ShowAvatar != nil {
		st.ShowAvatar = *body.ShowAvatar
	}
	if body.ShowLastSeen != nil {
		st.ShowLastSeen = *body.ShowLastSeen
	}
	if body.ShowOnline != nil {
		st.ShowOnline = *body.ShowOnline
	}
	if body.Hides != nil {
		st.Hides = nil
		for _, h := range body.Hides {
			st.Hides = append(st.Hides, &profilesv1.PrivacyHide{
				UserId:       h.UserID,
				HideAvatar:   h.HideAvatar,
				HideLastSeen: h.HideLastSeen,
				HideOnline:   h.HideOnline,
			})
		}
	}
	resp, err := h.Profiles.UpdatePrivacySettings(r.Context(), &profilesv1.UpdatePrivacySettingsRequest{
		UserId:   userID,
		Settings: st,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, privacyJSON(resp.GetSettings()))
}

func privacyJSON(s *profilesv1.PrivacySettings) map[string]any {
	if s == nil {
		s = &profilesv1.PrivacySettings{ShowAvatar: true, ShowLastSeen: true, ShowOnline: true}
	}
	hides := make([]map[string]any, 0, len(s.GetHides()))
	for _, h := range s.GetHides() {
		hides = append(hides, map[string]any{
			"user_id":        h.GetUserId(),
			"hide_avatar":    h.GetHideAvatar(),
			"hide_last_seen": h.GetHideLastSeen(),
			"hide_online":    h.GetHideOnline(),
		})
	}
	return map[string]any{
		"show_avatar":     s.GetShowAvatar(),
		"show_last_seen":  s.GetShowLastSeen(),
		"show_online":     s.GetShowOnline(),
		"hides":           hides,
	}
}

func applyPartnerMeta(item map[string]any, lbl partnerLabel) {
	item["partner_label"] = lbl.Label
	item["has_avatar"] = lbl.HasAvatar
	if lbl.HasAvatar {
		item["avatar_version"] = lbl.AvatarVersion
	}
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
	labels := h.resolveLabels(r, userID, ids, true)
	for i, lbl := range labels {
		if i < len(items) {
			applyPartnerMeta(items[i], lbl)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"contacts": items})
}
