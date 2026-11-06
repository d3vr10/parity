package queue

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/expression"
	"github.com/parity/parity/services/matching/internal/client"
	"github.com/parity/parity/services/matching/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	Store      *store.Postgres
	Profiles   *client.Profiles
	Moderation *client.Moderation
	Identity   *client.Identity
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) Join(ctx context.Context, userID uuid.UUID, queueSessionID string) (uuid.UUID, error) {
	if queueSessionID == "" {
		return uuid.Nil, status.Error(codes.InvalidArgument, "queue_session_id required")
	}
	entry, err := s.Store.GetByUser(ctx, userID)
	if err == nil {
		now := s.now()
		if entry.DeclineCooldownUntil != nil && now.Before(*entry.DeclineCooldownUntil) {
			return uuid.Nil, cooldownActiveStatus(entry.DeclineCooldownUntil.Sub(now))
		}
	}
	profResp, err := s.Profiles.API.GetQueueProfile(ctx, &profilesv1.GetQueueProfileRequest{UserId: userID.String()})
	if err != nil {
		return uuid.Nil, status.Errorf(codes.FailedPrecondition, "profile required before queue")
	}
	p := profResp.GetProfile()
	want, offer := presetLevels(p.GetWant(), p.GetOffer())
	area := normalizeCoarseArea(p.GetCoarseArea())
	qe := store.QueueEntry{
		UserID:            userID,
		QueueSessionID:    queueSessionID,
		CoarseArea:        area,
		WantPreset:        want,
		OfferPreset:       offer,
		RelaxationEnabled: p.GetRelaxationEnabled(),
		JoinedAt:          s.now(),
	}
	id, err := s.Store.UpsertWaiting(ctx, qe)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *Service) Leave(ctx context.Context, userID uuid.UUID) error {
	return s.Store.Leave(ctx, userID)
}

func (s *Service) EvictAbsent(ctx context.Context) (int, error) {
	return s.Store.EvictInactive(ctx, s.now())
}

type Status struct {
	State                        string
	JoinedAt                     time.Time
	WaitSeconds                  int32
	WideningSearch               bool
	PartnerUserID                string
	ProposalID                   string
	DeclineCooldownUntil         *time.Time
	DeclineCooldownRetryAfterMs  int64
	DeclineCooldownPolicyMs      int64
}

func (s *Service) Status(ctx context.Context, userID uuid.UUID) (Status, error) {
	e, err := s.Store.GetByUser(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return Status{}, status.Error(codes.NotFound, "not in queue")
	}
	if err != nil {
		return Status{}, err
	}
	now := s.now()
	st := Status{
		DeclineCooldownUntil:        e.DeclineCooldownUntil,
		DeclineCooldownRetryAfterMs: cooldownRetryAfter(now, e.DeclineCooldownUntil),
		DeclineCooldownPolicyMs:     declineCooldownPolicyMs(e),
	}
	if e.State == store.StateLeft {
		st.State = store.StateLeft
		return st, nil
	}
	wait := now.Sub(e.JoinedAt)
	st.State = e.State
	st.JoinedAt = e.JoinedAt
	st.WaitSeconds = int32(wait.Seconds())
	st.WideningSearch = expression.WideningSearch(wait, e.RelaxationEnabled)
	if e.PartnerUserID != nil {
		st.PartnerUserID = e.PartnerUserID.String()
	}
	if e.ProposalID != nil {
		st.ProposalID = e.ProposalID.String()
	}
	if e.State == store.StateWaiting || e.State == store.StateProposed || e.State == store.StateCommitted {
		_ = s.Store.TouchActive(ctx, userID, now)
	}
	return st, nil
}

// RunMatchCycle pairs waiting users; safe to call after process restart.
func (s *Service) RunMatchCycle(ctx context.Context) (int, error) {
	now := s.now()
	matched := 0
	for {
		ok, err := s.Store.TryProposeOnce(ctx, now, func(a, b store.QueueEntry) bool {
			if a.CoarseArea != b.CoarseArea {
				return false
			}
			aWait := now.Sub(a.JoinedAt)
			bWait := now.Sub(b.JoinedAt)
			if !expression.PairCompatible(
				a.WantPreset, a.OfferPreset, b.WantPreset, b.OfferPreset,
				aWait, bWait, a.RelaxationEnabled, b.RelaxationEnabled,
			) {
				return false
			}
			okA, err := s.Identity.IsAgeVerified(ctx, a.UserID.String())
			if err != nil || !okA {
				return false
			}
			okB, err := s.Identity.IsAgeVerified(ctx, b.UserID.String())
			if err != nil || !okB {
				return false
			}
			allowed, err := s.Moderation.PairAllowed(ctx, a.UserID.String(), b.UserID.String())
			return err == nil && allowed
		})
		if err != nil {
			return matched, err
		}
		if !ok {
			return matched, nil
		}
		matched++
	}
}

func presetLevels(want, offer profilesv1.ExpressionPreset) (int, int) {
	toLevel := func(p profilesv1.ExpressionPreset) int {
		switch p {
		case profilesv1.ExpressionPreset_EXPRESSION_PRESET_VOICE:
			return expression.LevelVoice
		case profilesv1.ExpressionPreset_EXPRESSION_PRESET_FULL:
			return expression.LevelFull
		default:
			return expression.LevelText
		}
	}
	return toLevel(want), toLevel(offer)
}

func normalizeCoarseArea(area string) string {
	area = strings.TrimSpace(strings.ToLower(area))
	if area == "" {
		return "default"
	}
	return area
}
