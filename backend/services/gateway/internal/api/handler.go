package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	matchingv1 "github.com/parity/parity/gen/go/parity/matching/v1"
	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/services/gateway/internal/chatrealtime"
	"github.com/parity/parity/services/gateway/internal/telemetrytoken"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	Identity     identityv1.IdentityServiceClient
	Matching     matchingv1.MatchingServiceClient
	Profiles     profilesv1.ProfilesServiceClient
	Calls        callsv1.CallsServiceClient
	Chat         chatv1.ChatServiceClient
	Moderation   moderationv1.ModerationServiceClient
	ChatRealtime *chatrealtime.Hub
	Telemetry    *telemetrytoken.Service
	Log          *slog.Logger
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1")
	if path == "/telemetry/verify" && (r.Method == http.MethodGet || r.Method == http.MethodPost) {
		h.verifyTelemetryToken(w, r)
		return
	}
	if h.Identity == nil || h.Matching == nil || h.Profiles == nil || h.Calls == nil || h.Chat == nil || h.Moderation == nil {
		http.Error(w, "api unavailable", http.StatusServiceUnavailable)
		return
	}
	if strings.HasPrefix(path, "/invites") {
		h.serveInvites(w, r, path)
		return
	}
	userID, err := h.authenticate(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	switch {
	case path == "/profile" && r.Method == http.MethodGet:
		h.getProfile(w, r, userID)
	case path == "/profile" && r.Method == http.MethodPut:
		h.putProfile(w, r, userID)
	case path == "/me/preferences" && r.Method == http.MethodGet:
		h.getMePreferences(w, r, userID)
	case path == "/me/preferences" && r.Method == http.MethodPut:
		h.putMePreferences(w, r, userID)
	case path == "/preferences/catalog" && r.Method == http.MethodGet:
		h.getPreferencesCatalog(w, r)
	case path == "/profile/social" && r.Method == http.MethodPut:
		h.putSocialProfile(w, r, userID)
	case path == "/username/check" && r.Method == http.MethodGet:
		h.checkUsername(w, r)
	case path == "/contacts" && r.Method == http.MethodGet:
		h.listContacts(w, r, userID)
	case path == "/profile/avatar" && r.Method == http.MethodPut:
		h.putAvatar(w, r, userID)
	case path == "/profile/avatar" && r.Method == http.MethodDelete:
		h.deleteAvatar(w, r, userID)
	case path == "/privacy" && r.Method == http.MethodGet:
		h.getPrivacy(w, r, userID)
	case path == "/privacy" && r.Method == http.MethodPut:
		h.putPrivacy(w, r, userID)
	case strings.HasPrefix(path, "/users/") && strings.HasSuffix(path, "/avatar") && r.Method == http.MethodGet:
		target := strings.TrimSuffix(strings.TrimPrefix(path, "/users/"), "/avatar")
		h.getUserAvatar(w, r, userID, target)
	case path == "/telemetry/token" && r.Method == http.MethodPost:
		h.mintTelemetryToken(w, r, userID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/quality") && r.Method == http.MethodPost:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/quality")
		h.reportQualitySummary(w, r, userID, callID)
	case path == "/queue/join" && r.Method == http.MethodPost:
		h.joinQueue(w, r, userID)
	case path == "/queue/leave" && r.Method == http.MethodPost:
		h.leaveQueue(w, r, userID)
	case path == "/queue/heartbeat" && r.Method == http.MethodPost:
		h.queueHeartbeat(w, r, userID)
	case path == "/queue/widen" && r.Method == http.MethodPost:
		h.widenQueueSearch(w, r, userID)
	case path == "/queue/status" && r.Method == http.MethodGet:
		h.queueStatus(w, r, userID)
	case path == "/queue/accept" && r.Method == http.MethodPost:
		h.acceptProposal(w, r, userID)
	case path == "/queue/decline" && r.Method == http.MethodPost:
		h.declineProposal(w, r, userID)
	case path == "/calls/start" && r.Method == http.MethodPost:
		h.startCall(w, r, userID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/state") && r.Method == http.MethodGet:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/state")
		h.getCallState(w, r, userID, callID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/media-state") && r.Method == http.MethodGet:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/media-state")
		h.getCallMediaState(w, r, userID, callID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/connected") && r.Method == http.MethodPost:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/connected")
		h.reportConnected(w, r, userID, callID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/end") && r.Method == http.MethodPost:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/end")
		h.endCall(w, r, userID, callID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/decision") && r.Method == http.MethodPost:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/decision")
		h.submitDecision(w, r, userID, callID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/early-like") && r.Method == http.MethodGet:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/early-like")
		h.getEarlyLike(w, r, userID, callID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/early-like") && r.Method == http.MethodPost:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/early-like")
		h.setEarlyLike(w, r, userID, callID)
	case strings.HasPrefix(path, "/calls/") && strings.HasSuffix(path, "/resume-token") && r.Method == http.MethodPost:
		callID := strings.TrimSuffix(strings.TrimPrefix(path, "/calls/"), "/resume-token")
		h.mintResume(w, r, userID, callID)
	case path == "/chat/threads" && r.Method == http.MethodGet:
		h.listChatThreads(w, r, userID)
	case strings.HasPrefix(path, "/chat/threads/") && strings.HasSuffix(path, "/state") && r.Method == http.MethodPatch:
		threadID := strings.TrimSuffix(strings.TrimPrefix(path, "/chat/threads/"), "/state")
		h.patchChatState(w, r, userID, threadID)
	case strings.HasPrefix(path, "/chat/threads/") && strings.HasSuffix(path, "/open") && r.Method == http.MethodPost:
		threadID := strings.TrimSuffix(strings.TrimPrefix(path, "/chat/threads/"), "/open")
		h.openChat(w, r, userID, threadID)
	case strings.HasPrefix(path, "/contacts/") && r.Method == http.MethodDelete:
		partnerID := strings.TrimPrefix(path, "/contacts/")
		h.removeContact(w, r, userID, partnerID)
	case path == "/safety/block" && r.Method == http.MethodPost:
		h.createBlock(w, r, userID)
	case path == "/safety/report" && r.Method == http.MethodPost:
		h.createReport(w, r, userID)
	case strings.HasPrefix(path, "/chat/threads/") && strings.HasSuffix(path, "/messages") && r.Method == http.MethodGet:
		threadID := strings.TrimSuffix(strings.TrimPrefix(path, "/chat/threads/"), "/messages")
		h.listChatMessages(w, r, userID, threadID)
	case strings.HasPrefix(path, "/chat/threads/") && strings.HasSuffix(path, "/messages") && r.Method == http.MethodPost:
		threadID := strings.TrimSuffix(strings.TrimPrefix(path, "/chat/threads/"), "/messages")
		h.sendChatMessage(w, r, userID, threadID)
	case strings.HasPrefix(path, "/chat/threads/") && strings.HasSuffix(path, "/receipts") && r.Method == http.MethodPost:
		threadID := strings.TrimSuffix(strings.TrimPrefix(path, "/chat/threads/"), "/receipts")
		h.ackChatReceipts(w, r, userID, threadID)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) authenticate(r *http.Request) (string, error) {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return "", errString("authorization required")
	}
	token := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	resp, err := h.Identity.ValidateAccessToken(r.Context(), &identityv1.ValidateAccessTokenRequest{AccessToken: token})
	if err != nil {
		return "", errString("invalid token")
	}
	if resp.GetUserId() == "" {
		return "", errString("invalid token")
	}
	return resp.GetUserId(), nil
}

type errString string

func (e errString) Error() string { return string(e) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func grpcToHTTP(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	switch st.Code() {
	case codes.NotFound:
		http.Error(w, st.Message(), http.StatusNotFound)
	case codes.InvalidArgument:
		http.Error(w, st.Message(), http.StatusBadRequest)
	case codes.ResourceExhausted:
		http.Error(w, st.Message(), http.StatusTooManyRequests)
	case codes.FailedPrecondition, codes.Aborted:
		if st.Code() == codes.FailedPrecondition && st.Message() == "preference change locked" {
			var field string
			var lockedUntil string
			for _, d := range st.Details() {
				if detail, ok := d.(*profilesv1.PreferenceLockError); ok {
					field = detail.GetField()
					if t := detail.GetLockedUntil(); t != nil {
						lockedUntil = t.AsTime().Format(time.RFC3339)
					}
					break
				}
			}
			writeJSON(w, http.StatusConflict, map[string]any{
				"code":         "PREFERENCE_LOCKED",
				"field":        field,
				"locked_until": lockedUntil,
				"message":      st.Message(),
			})
			return
		}
		if st.Code() == codes.FailedPrecondition && st.Message() == "COOLDOWN_ACTIVE" {
			ms := int64(0)
			for _, d := range st.Details() {
				if detail, ok := d.(*matchingv1.CooldownActiveError); ok {
					ms = detail.GetRetryAfterMs()
					break
				}
			}
			sec := (ms + 999) / 1000
			if sec < 1 && ms > 0 {
				sec = 1
			}
			w.Header().Set("Retry-After", strconv.FormatInt(sec, 10))
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"code":           "COOLDOWN_ACTIVE",
				"retry_after_ms": ms,
			})
			return
		}
		msg := st.Message()
		switch msg {
		case "cannot change while in queue", "cannot change while in call":
			writeJSON(w, http.StatusConflict, map[string]any{"code": "PREFERENCE_BLOCKED", "message": msg})
		default:
			http.Error(w, msg, http.StatusConflict)
		}
	default:
		http.Error(w, st.Message(), http.StatusInternalServerError)
	}
}

func callLevelJSON(level int32) string {
	switch level {
	case 1:
		return "text"
	case 2:
		return "voice"
	case 3:
		return "full"
	default:
		return "text"
	}
}

func presetToJSON(p profilesv1.ExpressionPreset) string {
	switch p {
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_TEXT:
		return "text"
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_VOICE:
		return "voice"
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_FULL:
		return "full"
	default:
		return ""
	}
}

func presetLevelFromProto(p profilesv1.ExpressionPreset) int32 {
	switch p {
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_TEXT:
		return 1
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_VOICE:
		return 2
	case profilesv1.ExpressionPreset_EXPRESSION_PRESET_FULL:
		return 3
	default:
		return 0
	}
}

func presetLevelFromJSON(s string) int32 {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return 0
	case "text":
		return 1
	case "voice":
		return 2
	case "full":
		return 3
	default:
		return 0
	}
}

func minMediaLevel(vals ...int32) int32 {
	m := int32(3)
	any := false
	for _, v := range vals {
		if v <= 0 {
			continue
		}
		any = true
		if v < m {
			m = v
		}
	}
	if !any {
		return 1
	}
	return m
}

func presetFromJSON(s string) profilesv1.ExpressionPreset {
	switch strings.ToLower(s) {
	case "text":
		return profilesv1.ExpressionPreset_EXPRESSION_PRESET_TEXT
	case "voice":
		return profilesv1.ExpressionPreset_EXPRESSION_PRESET_VOICE
	case "full":
		return profilesv1.ExpressionPreset_EXPRESSION_PRESET_FULL
	default:
		return profilesv1.ExpressionPreset_EXPRESSION_PRESET_UNSPECIFIED
	}
}

func normalizeCoarseArea(area string) string {
	area = strings.TrimSpace(strings.ToLower(area))
	if area == "" {
		return "default"
	}
	return area
}

func (h *Handler) putProfile(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		WantPreset        string `json:"want_preset"`
		OfferPreset       string `json:"offer_preset"`
		CoarseArea        string `json:"coarse_area"`
		RelaxationEnabled bool   `json:"relaxation_enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	area := normalizeCoarseArea(body.CoarseArea)
	resp, err := h.Profiles.UpsertProfile(r.Context(), &profilesv1.UpsertProfileRequest{
		Profile: &profilesv1.Profile{
			UserId:            userID,
			Want:              presetFromJSON(body.WantPreset),
			Offer:             presetFromJSON(body.OfferPreset),
			CoarseArea:        area,
			RelaxationEnabled: body.RelaxationEnabled,
		},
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
	}
	if prefs := p.GetPreferences(); prefs != nil {
		out["preferences"] = preferencesToJSON(prefs)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) joinQueue(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		QueueSessionID  string `json:"queue_session_id"`
		PreferSoftMatch bool   `json:"prefer_soft_match"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	resp, err := h.Matching.JoinQueue(r.Context(), &matchingv1.JoinQueueRequest{
		UserId:          userID,
		QueueSessionId:  body.QueueSessionID,
		PreferSoftMatch: body.PreferSoftMatch,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"entry_id": resp.GetEntryId(),
		"state":    queueStateJSON(resp.GetState()),
	})
}

func (h *Handler) widenQueueSearch(w http.ResponseWriter, r *http.Request, userID string) {
	resp, err := h.Matching.WidenQueueSearch(r.Context(), &matchingv1.WidenQueueSearchRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"widen_this_search": resp.GetWidenThisSearch(),
		"search_stage":      resp.GetSearchStage(),
	})
}

func (h *Handler) leaveQueue(w http.ResponseWriter, r *http.Request, userID string) {
	_, err := h.Matching.LeaveQueue(r.Context(), &matchingv1.LeaveQueueRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) queueHeartbeat(w http.ResponseWriter, r *http.Request, userID string) {
	_, err := h.Matching.QueueHeartbeat(r.Context(), &matchingv1.QueueHeartbeatRequest{UserId: userID})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			writeJSON(w, http.StatusNotFound, map[string]any{"state": "idle"})
			return
		}
		grpcToHTTP(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func queueStateJSON(s matchingv1.QueueState) string {
	switch s {
	case matchingv1.QueueState_QUEUE_STATE_WAITING:
		return "waiting"
	case matchingv1.QueueState_QUEUE_STATE_PROPOSED:
		return "proposed"
	case matchingv1.QueueState_QUEUE_STATE_COMMITTED:
		return "committed"
	default:
		return "idle"
	}
}

func (h *Handler) queueStatus(w http.ResponseWriter, r *http.Request, userID string) {
	resp, err := h.Matching.GetQueueStatus(r.Context(), &matchingv1.GetQueueStatusRequest{UserId: userID})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			writeJSON(w, http.StatusOK, map[string]any{"state": "idle"})
			return
		}
		grpcToHTTP(w, err)
		return
	}
	out := map[string]any{
		"state":                      queueStateJSON(resp.GetState()),
		"wait_seconds":               resp.GetWaitSeconds(),
		"widening_search":            resp.GetWideningSearch(),
		"search_stage":               resp.GetSearchStage(),
		"seconds_until_next_stage":   resp.GetSecondsUntilNextStage(),
		"strict_search":              resp.GetStrictSearch(),
		"no_match_suggest_widen":     resp.GetNoMatchSuggestWiden(),
		"prefer_soft_match":          resp.GetPreferSoftMatch(),
		"widen_this_search":          resp.GetPreferSoftMatch(),
		"partner_user_id":        resp.GetPartnerUserId(),
		"proposal_id":            resp.GetProposalId(),
	}
	if t := resp.GetJoinedAt(); t != nil {
		out["joined_at"] = t.AsTime().Format(time.RFC3339)
	}
	if t := resp.GetDeclineCooldownUntil(); t != nil {
		out["decline_cooldown_until"] = t.AsTime().Format(time.RFC3339)
	}
	out["decline_cooldown_retry_after_ms"] = resp.GetDeclineCooldownRetryAfterMs()
	out["decline_cooldown_policy_ms"] = resp.GetDeclineCooldownPolicyMs()
	if resp.GetState() == matchingv1.QueueState_QUEUE_STATE_PROPOSED {
		card, err := h.Matching.GetAcceptCard(r.Context(), &matchingv1.GetAcceptCardRequest{UserId: userID})
		if err == nil && card.GetCard() != nil {
			c := card.GetCard()
			cardOut := map[string]any{
				"proposal_id":      c.GetProposalId(),
				"seconds_left":       c.GetAcceptSecondsRemaining(),
				"you_accepted":       c.GetYouAccepted(),
				"partner_accepted":   c.GetPartnerAccepted(),
			}
			if lv := c.GetCallLevel(); lv > 0 {
				cardOut["call_level"] = callLevelJSON(lv)
			}
			out["accept_card"] = cardOut
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) acceptProposal(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		ProposalID     string `json:"proposal_id"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	resp, err := h.Matching.AcceptProposal(r.Context(), &matchingv1.AcceptProposalRequest{
		UserId:         userID,
		ProposalId:     body.ProposalID,
		IdempotencyKey: body.IdempotencyKey,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"proposal_state": proposalStateJSON(resp.GetState()),
		"queue_state":    queueStateJSON(resp.GetQueueState()),
	})
}

func (h *Handler) declineProposal(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		ProposalID     string `json:"proposal_id"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	resp, err := h.Matching.DeclineProposal(r.Context(), &matchingv1.DeclineProposalRequest{
		UserId:         userID,
		ProposalId:     body.ProposalID,
		IdempotencyKey: body.IdempotencyKey,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	out := map[string]any{"proposal_state": proposalStateJSON(resp.GetState())}
	if t := resp.GetDeclineCooldownUntil(); t != nil {
		out["decline_cooldown_until"] = t.AsTime().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}

func proposalStateJSON(s matchingv1.ProposalState) string {
	switch s {
	case matchingv1.ProposalState_PROPOSAL_STATE_PENDING:
		return "pending"
	case matchingv1.ProposalState_PROPOSAL_STATE_COMMITTED:
		return "committed"
	case matchingv1.ProposalState_PROPOSAL_STATE_DECLINED:
		return "declined"
	case matchingv1.ProposalState_PROPOSAL_STATE_EXPIRED:
		return "expired"
	default:
		return "unspecified"
	}
}

func (h *Handler) startCall(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		PartnerUserID  string `json:"partner_user_id"`
		ProposalID     string `json:"proposal_id"`
		IdempotencyKey string `json:"idempotency_key"`
		CallLevel      string `json:"call_level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	key := body.IdempotencyKey
	if key == "" && body.ProposalID != "" {
		key = "proposal:" + body.ProposalID
	}
	negotiated := presetLevelFromJSON(body.CallLevel)
	if negotiated == 0 && h.Matching != nil {
		card, err := h.Matching.GetAcceptCard(r.Context(), &matchingv1.GetAcceptCardRequest{UserId: userID})
		if err == nil && card.GetCard() != nil && card.GetCard().GetCallLevel() > 0 {
			negotiated = card.GetCard().GetCallLevel()
		}
	}
	if negotiated == 0 && h.Profiles != nil {
		cp, err := h.Profiles.GetQueueProfile(r.Context(), &profilesv1.GetQueueProfileRequest{UserId: userID})
		if err == nil && cp.GetProfile() != nil {
			negotiated = minMediaLevel(
				presetLevelFromProto(cp.GetProfile().GetWant()),
				presetLevelFromProto(cp.GetProfile().GetOffer()),
			)
		}
	}
	if negotiated == 0 {
		negotiated = 1
	}
	start := negotiated
	resp, err := h.Calls.StartCall(r.Context(), &callsv1.StartCallRequest{
		UserId:         userID,
		PartnerUserId:  body.PartnerUserID,
		ProposalId:     body.ProposalID,
		IdempotencyKey: key,
		CallerOffer:    start,
		PartnerOffer:   start,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	out := map[string]any{
		"call_id": resp.GetCallId(),
		"room_id": resp.GetRoomId(),
		"peer_id": resp.GetPeerId(),
	}
	if body.PartnerUserID != "" {
		labels := h.resolveLabels(r, userID, []string{body.PartnerUserID}, false)
		if len(labels) > 0 {
			out["partner_label"] = labels[0].Label
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func callStateJSON(s callsv1.CallState) string {
	switch s {
	case callsv1.CallState_CALL_STATE_PENDING:
		return "pending"
	case callsv1.CallState_CALL_STATE_ACTIVE:
		return "active"
	case callsv1.CallState_CALL_STATE_ENDED:
		return "ended"
	case callsv1.CallState_CALL_STATE_CLOSED:
		return "closed"
	default:
		return "unspecified"
	}
}

func decisionJSON(d callsv1.Decision) string {
	switch d {
	case callsv1.Decision_DECISION_LIKE:
		return "like"
	case callsv1.Decision_DECISION_PASS:
		return "pass"
	default:
		return ""
	}
}

func crewResolutionJSON(r callsv1.CrewResolution) string {
	switch r {
	case callsv1.CrewResolution_CREW_RESOLUTION_MUTUAL:
		return "mutual"
	case callsv1.CrewResolution_CREW_RESOLUTION_NO_MUTUAL:
		return "no_mutual"
	case callsv1.CrewResolution_CREW_RESOLUTION_PENDING:
		return "pending"
	default:
		return ""
	}
}

func (h *Handler) getEarlyLike(w http.ResponseWriter, r *http.Request, userID, callID string) {
	resp, err := h.Calls.GetMyEarlyLike(r.Context(), &callsv1.GetMyEarlyLikeRequest{
		CallId: callID,
		UserId: userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"early_like": resp.GetEarlyLike()})
}

func (h *Handler) setEarlyLike(w http.ResponseWriter, r *http.Request, userID, callID string) {
	var body struct {
		Liked bool `json:"liked"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	resp, err := h.Calls.SetEarlyLike(r.Context(), &callsv1.SetEarlyLikeRequest{
		CallId: callID,
		UserId: userID,
		Liked:  body.Liked,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"early_like": resp.GetEarlyLike()})
}

func (h *Handler) getCallMediaState(w http.ResponseWriter, r *http.Request, userID, callID string) {
	resp, err := h.Calls.GetMediaState(r.Context(), &callsv1.GetMediaStateRequest{
		CallId: callID,
		UserId: userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	st := resp.GetState()
	if st == nil {
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":       st.GetVersion(),
		"my_send":       st.GetMySend(),
		"my_recv":       st.GetMyRecv(),
		"partner_send":  st.GetPartnerSend(),
		"partner_recv":  st.GetPartnerRecv(),
		"effective_out": st.GetEffectiveOut(),
		"effective_in":  st.GetEffectiveIn(),
		"can_propose":   st.GetCanPropose(),
	})
}

func (h *Handler) getCallState(w http.ResponseWriter, r *http.Request, userID, callID string) {
	resp, err := h.Calls.GetCallState(r.Context(), &callsv1.GetCallStateRequest{
		CallId: callID,
		UserId: userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	out := map[string]any{
		"state":           callStateJSON(resp.GetState()),
		"your_decision":   decisionJSON(resp.GetYourDecision()),
		"early_like":      resp.GetEarlyLike(),
		"decision_final":  resp.GetDecisionFinal(),
		"resolution":      crewResolutionJSON(resp.GetResolution()),
	}
	if t := resp.GetLikeWindowEndsAt(); t != nil {
		out["like_window_ends_at"] = t.AsTime().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) reportConnected(w http.ResponseWriter, r *http.Request, userID, callID string) {
	resp, err := h.Calls.ReportConnected(r.Context(), &callsv1.ReportConnectedRequest{
		CallId: callID,
		UserId: userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": callStateJSON(resp.GetState())})
}

func (h *Handler) endCall(w http.ResponseWriter, r *http.Request, userID, callID string) {
	resp, err := h.Calls.EndCall(r.Context(), &callsv1.EndCallRequest{
		CallId: callID,
		UserId: userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	out := map[string]any{"state": callStateJSON(resp.GetState())}
	if t := resp.GetLikeWindowEndsAt(); t != nil {
		out["like_window_ends_at"] = t.AsTime().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) submitDecision(w http.ResponseWriter, r *http.Request, userID, callID string) {
	var body struct {
		Decision       string `json:"decision"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	var dec callsv1.Decision
	switch body.Decision {
	case "like":
		dec = callsv1.Decision_DECISION_LIKE
	case "pass":
		dec = callsv1.Decision_DECISION_PASS
	default:
		http.Error(w, "decision required", http.StatusBadRequest)
		return
	}
	resp, err := h.Calls.SubmitDecision(r.Context(), &callsv1.SubmitDecisionRequest{
		CallId:         callID,
		UserId:         userID,
		Decision:       dec,
		IdempotencyKey: body.IdempotencyKey,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"state":    callStateJSON(resp.GetState()),
		"recorded": resp.GetRecorded(),
	})
}

func (h *Handler) mintResume(w http.ResponseWriter, r *http.Request, userID, callID string) {
	resp, err := h.Calls.MintResumeToken(r.Context(), &callsv1.MintResumeTokenRequest{
		CallId: callID,
		UserId: userID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	out := map[string]any{"token": resp.GetToken()}
	if t := resp.GetExpiresAt(); t != nil {
		out["expires_at"] = t.AsTime().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) listChatThreads(w http.ResponseWriter, r *http.Request, userID string) {
	resp, err := h.Chat.ListThreads(r.Context(), &chatv1.ListThreadsRequest{UserId: userID})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	partnerIDs := make([]string, 0, len(resp.GetThreads()))
	for _, t := range resp.GetThreads() {
		partnerIDs = append(partnerIDs, t.GetPartnerUserId())
	}
	labels := h.resolveLabels(r, userID, partnerIDs, true)
	threads := make([]map[string]any, 0, len(resp.GetThreads()))
	for i, t := range resp.GetThreads() {
		item := map[string]any{
			"thread_id":       t.GetThreadId(),
			"call_id":         t.GetCallId(),
			"partner_user_id": t.GetPartnerUserId(),
		}
		if i < len(labels) {
			applyPartnerMeta(item, labels[i])
		} else {
			item["partner_label"] = "Someone"
		}
		if ts := t.GetCreatedAt(); ts != nil {
			item["created_at"] = ts.AsTime().Format(time.RFC3339)
		}
		if st := t.GetState(); st != nil {
			item["pinned"] = st.GetPinned()
			item["muted"] = st.GetMuted()
			item["archived"] = st.GetArchived()
		}
		threads = append(threads, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"threads": threads})
}

func (h *Handler) listChatMessages(w http.ResponseWriter, r *http.Request, userID, threadID string) {
	limit := int32(50)
	resp, err := h.Chat.ListMessages(r.Context(), &chatv1.ListMessagesRequest{
		ThreadId: threadID,
		UserId:   userID,
		Limit:    limit,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	msgs := make([]map[string]any, 0, len(resp.GetMessages()))
	for _, m := range resp.GetMessages() {
		item := map[string]any{
			"id":             m.GetId(),
			"sender_user_id": m.GetSenderUserId(),
			"body":           m.GetBody(),
		}
		if ts := m.GetCreatedAt(); ts != nil {
			item["created_at"] = ts.AsTime().Format(time.RFC3339)
		}
		if ts := m.GetDeliveredAt(); ts != nil {
			item["delivered_at"] = ts.AsTime().Format(time.RFC3339)
		}
		if ts := m.GetReadAt(); ts != nil {
			item["read_at"] = ts.AsTime().Format(time.RFC3339)
		}
		msgs = append(msgs, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})
	h.ackAndNotify(r.Context(), userID, threadID, true, false)
}

func (h *Handler) sendChatMessage(w http.ResponseWriter, r *http.Request, userID, threadID string) {
	var body struct {
		Body           string `json:"body"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.Body == "" {
		http.Error(w, "body required", http.StatusBadRequest)
		return
	}
	resp, err := h.Chat.SendMessage(r.Context(), &chatv1.SendMessageRequest{
		ThreadId:       threadID,
		UserId:         userID,
		Body:           body.Body,
		IdempotencyKey: body.IdempotencyKey,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)
	if h.ChatRealtime != nil {
		evt := chatrealtime.Event{
			Type:     "chat_message",
			ThreadID: threadID,
			Message: chatrealtime.Message{
				ID:           resp.GetMessageId(),
				SenderUserID: userID,
				Body:         body.Body,
				CreatedAt:    createdAt,
			},
		}
		partner, err := h.chatPartnerID(r.Context(), userID, threadID)
		if err == nil {
			h.ChatRealtime.NotifyPair(userID, partner, evt)
		} else {
			h.ChatRealtime.Notify(userID, evt)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message_id": resp.GetMessageId(),
		"created_at": createdAt,
	})
}

func (h *Handler) ackChatReceipts(w http.ResponseWriter, r *http.Request, userID, threadID string) {
	var body struct {
		Delivered bool `json:"delivered"`
		Read      bool `json:"read"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if !body.Delivered && !body.Read {
		http.Error(w, "delivered or read required", http.StatusBadRequest)
		return
	}
	resp, err := h.ackAndNotify(r.Context(), userID, threadID, body.Delivered, body.Read)
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"delivered_ids": resp.GetDeliveredIds(),
		"read_ids":      resp.GetReadIds(),
	})
}

func (h *Handler) ackAndNotify(ctx context.Context, userID, threadID string, delivered, read bool) (*chatv1.AckThreadReceiptsResponse, error) {
	resp, err := h.Chat.AckThreadReceipts(ctx, &chatv1.AckThreadReceiptsRequest{
		ThreadId:  threadID,
		UserId:    userID,
		Delivered: delivered,
		Read:      read,
	})
	if err != nil {
		return nil, err
	}
	if h.ChatRealtime != nil && (len(resp.GetDeliveredIds()) > 0 || len(resp.GetReadIds()) > 0) {
		if partner, perr := h.chatPartnerID(ctx, userID, threadID); perr == nil {
			h.ChatRealtime.NotifyReceipt(partner, chatrealtime.ReceiptEvent{
				Type:         "chat_receipt",
				ThreadID:     threadID,
				DeliveredIDs: resp.GetDeliveredIds(),
				ReadIDs:      resp.GetReadIds(),
			})
		}
	}
	return resp, nil
}

func (h *Handler) chatPartnerID(ctx context.Context, userID, threadID string) (string, error) {
	resp, err := h.Chat.ListThreads(ctx, &chatv1.ListThreadsRequest{UserId: userID})
	if err != nil {
		return "", err
	}
	for _, t := range resp.GetThreads() {
		if t.GetThreadId() == threadID {
			return t.GetPartnerUserId(), nil
		}
	}
	return "", errString("thread not found")
}

func (h *Handler) createBlock(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		BlockedUserID string `json:"blocked_user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.BlockedUserID == "" {
		http.Error(w, "blocked_user_id required", http.StatusBadRequest)
		return
	}
	_, err := h.Moderation.CreateBlock(r.Context(), &moderationv1.CreateBlockRequest{
		BlockerId: userID,
		BlockedId: body.BlockedUserID,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) createReport(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		ReportedUserID string `json:"reported_user_id"`
		Category       string `json:"category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.ReportedUserID == "" || body.Category == "" {
		http.Error(w, "reported_user_id and category required", http.StatusBadRequest)
		return
	}
	resp, err := h.Moderation.CreateReport(r.Context(), &moderationv1.CreateReportRequest{
		ReporterId: userID,
		ReportedId: body.ReportedUserID,
		Category:   body.Category,
	})
	if err != nil {
		grpcToHTTP(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"safety_state": resp.GetSafetyState()})
}
