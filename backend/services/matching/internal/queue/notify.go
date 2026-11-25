package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/pkg/queuevalkey"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) touchPresence(ctx context.Context, userID uuid.UUID, now time.Time) {
	if s != nil && s.Store != nil {
		_ = s.Store.TouchActive(ctx, userID, now)
	}
	if s != nil && s.Valkey != nil {
		_ = s.Valkey.TouchActive(ctx, userID)
	}
}

func (s *Service) clearPresence(ctx context.Context, userID uuid.UUID) {
	if s != nil && s.Valkey != nil {
		_ = s.Valkey.ClearActive(ctx, userID)
	}
}

func (s *Service) NotifyIdle(ctx context.Context, userID uuid.UUID) {
	if s == nil || s.Valkey == nil {
		return
	}
	body, _ := json.Marshal(map[string]any{"state": "idle"})
	_ = s.Valkey.PublishNotify(ctx, queuevalkey.NotifyEvent{
		UserID: userID.String(),
		Kind:   "queue.status",
		Status: body,
	})
}

func (s *Service) NotifyUser(ctx context.Context, userID uuid.UUID) {
	if s == nil || s.Valkey == nil {
		return
	}
	st, err := s.Status(ctx, userID)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			s.NotifyIdle(ctx, userID)
		}
		return
	}
	body, err := json.Marshal(queueStatusJSON(st))
	if err != nil {
		return
	}
	_ = s.Valkey.PublishNotify(ctx, queuevalkey.NotifyEvent{
		UserID: userID.String(),
		Kind:   "queue.status",
		Status: body,
	})
}

func (s *Service) NotifyUsers(ctx context.Context, ids ...uuid.UUID) {
	for _, id := range ids {
		s.NotifyUser(ctx, id)
	}
}

func queueStatusJSON(st Status) map[string]any {
	out := map[string]any{
		"state":                           st.State,
		"wait_seconds":                    st.WaitSeconds,
		"widening_search":                   st.WideningSearch,
		"search_stage":                      st.SearchStage,
		"seconds_until_next_stage":          st.SecondsUntilNextStage,
		"strict_search":                     st.StrictSearch,
		"no_match_suggest_widen":            st.NoMatchSuggestWiden,
		"prefer_soft_match":                 st.PreferSoftMatch,
		"widen_this_search":                 st.PreferSoftMatch,
		"partner_user_id":                   st.PartnerUserID,
		"proposal_id":                       st.ProposalID,
		"decline_cooldown_retry_after_ms":   st.DeclineCooldownRetryAfterMs,
		"decline_cooldown_policy_ms":        st.DeclineCooldownPolicyMs,
	}
	if !st.JoinedAt.IsZero() {
		out["joined_at"] = st.JoinedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if st.DeclineCooldownUntil != nil {
		out["decline_cooldown_until"] = st.DeclineCooldownUntil.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	return out
}
