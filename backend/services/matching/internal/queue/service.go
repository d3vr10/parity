package queue

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/expression"
	"github.com/parity/parity/pkg/matchprefs"
	"github.com/parity/parity/pkg/queuevalkey"
	"github.com/parity/parity/services/matching/internal/client"
	"github.com/parity/parity/services/matching/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	Store      *store.Postgres
	Profiles   *client.Profiles
	Moderation *client.Moderation
	Identity *client.Identity
	Valkey   *queuevalkey.Client
	Now      func() time.Time
}

func (s *Service) contactBlocked(ctx context.Context, a, b uuid.UUID) bool {
	if s == nil || s.Store == nil {
		return false
	}
	ok, err := s.Store.ActiveContactBlocked(ctx, a, b)
	return err == nil && ok
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) Join(ctx context.Context, userID uuid.UUID, queueSessionID string, preferSoftMatch bool) (uuid.UUID, error) {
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
	prefProto := p.GetPreferences()
	prefCatalog := matchprefs.CatalogVersion
	primary := matchprefs.IntentChitchat
	var secondary []string
	var topics []string
	matchWith := matchprefs.MatchAnyone
	gender := matchprefs.GenderUnspecified
	if prefProto != nil {
		if prefProto.GetCatalogVersion() != 0 {
			prefCatalog = prefProto.GetCatalogVersion()
		}
		if prefProto.GetPrimaryIntent() != "" {
			primary = prefProto.GetPrimaryIntent()
		}
		secondary = prefProto.GetSecondaryIntents()
		topics = prefProto.GetTopics()
		if prefProto.GetMatchWith() != "" {
			matchWith = prefProto.GetMatchWith()
		}
		if prefProto.GetGender() != "" {
			gender = prefProto.GetGender()
		}
	}
	secondary = matchprefs.NormalizeStringSlice(secondary)
	topics = matchprefs.NormalizeStringSlice(topics)
	qe := store.QueueEntry{
		UserID:             userID,
		QueueSessionID:     queueSessionID,
		CoarseArea:         area,
		WantPreset:         want,
		OfferPreset:        offer,
		RelaxationEnabled:  p.GetRelaxationEnabled(),
		PrefCatalogVersion: prefCatalog,
		PrimaryIntent:      primary,
		SecondaryIntents:   secondary,
		Topics:             topics,
		MatchWith:          matchWith,
		Gender:             gender,
		PreferSoftMatch:    preferSoftMatch,
		JoinedAt:           s.now(),
	}
	id, err := s.Store.UpsertWaiting(ctx, qe)
	if err != nil {
		return uuid.Nil, status.Errorf(codes.Internal, "join queue: %v", err)
	}
	now := s.now()
	_ = s.Store.TouchActive(ctx, userID, now)
	s.touchPresence(ctx, userID, now)
	go s.NotifyUser(context.WithoutCancel(ctx), userID)
	go func() {
		_, _ = s.RunMatchCycle(context.WithoutCancel(ctx))
	}()
	return id, nil
}

func (s *Service) Leave(ctx context.Context, userID uuid.UUID) error {
	if err := s.Store.Leave(ctx, userID); err != nil {
		return err
	}
	s.clearPresence(ctx, userID)
	go s.NotifyIdle(context.WithoutCancel(ctx), userID)
	return nil
}

type Status struct {
	State                        string
	JoinedAt                     time.Time
	WaitSeconds                  int32
	WideningSearch               bool
	NoMatchSuggestWiden         bool
	PreferSoftMatch             bool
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
	st.PreferSoftMatch = e.PreferSoftMatch
	if e.State == store.StateWaiting && wait >= 60*time.Second && !e.PreferSoftMatch {
		if s.Valkey != nil {
			if cached, ok, err := s.Valkey.GetWidenSuggest(ctx, userID); err == nil && ok {
				st.NoMatchSuggestWiden = cached
			} else {
				hintCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
				suggest := !hasHardCandidate(hintCtx, e, s, now)
				cancel()
				st.NoMatchSuggestWiden = suggest
				_ = s.Valkey.SetWidenSuggest(ctx, userID, suggest)
			}
		} else {
			hintCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			st.NoMatchSuggestWiden = !hasHardCandidate(hintCtx, e, s, now)
			cancel()
		}
	}
	if e.PartnerUserID != nil {
		st.PartnerUserID = e.PartnerUserID.String()
	}
	if e.ProposalID != nil {
		st.ProposalID = e.ProposalID.String()
	}
	return st, nil
}

// RunMatchCycle pairs waiting users; safe to call after process restart.
func (s *Service) RunMatchCycle(ctx context.Context) (int, error) {
	now := s.now()
	matched := 0
	pgPresence := !s.usesValkeyPresence()
	for {
		batch, berr := s.waitingBatch(ctx, now, 32)
		if berr != nil {
			return matched, berr
		}
		res, err := s.Store.TryProposeOnce(ctx, now, pgPresence, batch,
			func(a, b store.QueueEntry) bool {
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
				if err != nil || !allowed {
					return false
				}
				if s.contactBlocked(ctx, a.UserID, b.UserID) {
					return false
				}
				sa := prefSnap(a, aWait)
				sb := prefSnap(b, bWait)
				aWide := expression.WideningSearch(aWait, a.RelaxationEnabled)
				bWide := expression.WideningSearch(bWait, b.RelaxationEnabled)
				return matchprefs.PairOK(sa, sb, aWide, bWide)
			},
			func(a, b store.QueueEntry) float64 {
				aWait := now.Sub(a.JoinedAt)
				bWait := now.Sub(b.JoinedAt)
				sa := prefSnap(a, aWait)
				sb := prefSnap(b, bWait)
				aWide := expression.WideningSearch(aWait, a.RelaxationEnabled)
				bWide := expression.WideningSearch(bWait, b.RelaxationEnabled)
				if a.PreferSoftMatch || b.PreferSoftMatch || (aWide && bWide) {
					return 1
				}
				return matchprefs.SoftScore(sa, sb)
			},
		)
		if err != nil {
			return matched, err
		}
		if !res.Created {
			return matched, nil
		}
		matched++
		go s.NotifyUsers(context.WithoutCancel(ctx), res.UserA, res.UserB)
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

func prefSnap(e store.QueueEntry, wait time.Duration) matchprefs.Snapshot {
	return matchprefs.Snapshot{
		CatalogVersion:    e.PrefCatalogVersion,
		PrimaryIntent:     e.PrimaryIntent,
		SecondaryIntents:  e.SecondaryIntents,
		Topics:            e.Topics,
		MatchWith:         e.MatchWith,
		Gender:            e.Gender,
		PreferSoftMatch:   e.PreferSoftMatch,
		RelaxationEnabled: e.RelaxationEnabled,
		WaitSeconds:       int32(wait.Seconds()),
	}
}

func hasHardCandidate(ctx context.Context, viewer store.QueueEntry, s *Service, now time.Time) bool {
	if ctx.Err() != nil {
		return true
	}
	if s == nil || s.Store == nil || s.Identity == nil || s.Moderation == nil {
		return true
	}
	rows, err := s.waitingBatch(ctx, now, 64)
	if err != nil || len(rows) == 0 {
		return true
	}
	vWait := now.Sub(viewer.JoinedAt)
	sv := prefSnap(viewer, vWait)
	vWide := expression.WideningSearch(vWait, viewer.RelaxationEnabled)
	for _, o := range rows {
		if ctx.Err() != nil {
			return true
		}
		if o.UserID == viewer.UserID || o.CoarseArea != viewer.CoarseArea {
			continue
		}
		oWait := now.Sub(o.JoinedAt)
		if !expression.PairCompatible(
			viewer.WantPreset, viewer.OfferPreset, o.WantPreset, o.OfferPreset,
			vWait, oWait, viewer.RelaxationEnabled, o.RelaxationEnabled,
		) {
			continue
		}
		okA, err := s.Identity.IsAgeVerified(ctx, viewer.UserID.String())
		if err != nil || !okA {
			continue
		}
		okB, err := s.Identity.IsAgeVerified(ctx, o.UserID.String())
		if err != nil || !okB {
			continue
		}
		allowed, err := s.Moderation.PairAllowed(ctx, viewer.UserID.String(), o.UserID.String())
		if err != nil || !allowed {
			continue
		}
		if s.contactBlocked(ctx, viewer.UserID, o.UserID) {
			continue
		}
		so := prefSnap(o, oWait)
		oWide := expression.WideningSearch(oWait, o.RelaxationEnabled)
		if matchprefs.HardCompatible(sv, so) && matchprefs.PairOK(sv, so, vWide, oWide) {
			return true
		}
	}
	return false
}
