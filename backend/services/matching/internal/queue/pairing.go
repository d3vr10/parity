package queue

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/pkg/expression"
	"github.com/parity/parity/pkg/matchprefs"
	"github.com/parity/parity/services/matching/internal/store"
)

func (s *Service) entriesCanPair(ctx context.Context, a, b store.QueueEntry, now time.Time) bool {
	if a.CoarseArea != b.CoarseArea {
		return false
	}
	aWait := now.Sub(a.JoinedAt)
	bWait := now.Sub(b.JoinedAt)
	stageA := matchprefs.MatchStageFor(aWait, a.RelaxationEnabled, a.PreferSoftMatch)
	stageB := matchprefs.MatchStageFor(bWait, b.RelaxationEnabled, b.PreferSoftMatch)
	maxA := expression.MaxLevelDistanceForStage(int(stageA))
	maxB := expression.MaxLevelDistanceForStage(int(stageB))
	if !expression.PairCallLevels(a.WantPreset, a.OfferPreset, b.WantPreset, b.OfferPreset, maxA, maxB) {
		return false
	}
	la := expression.NegotiatedLevel(a.WantPreset, a.OfferPreset)
	lb := expression.NegotiatedLevel(b.WantPreset, b.OfferPreset)
	dist := expression.LevelDistance(la, lb)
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
	return matchprefs.PairOK(sa, sb, dist, stageA, stageB)
}

func pairRank(a, b store.QueueEntry, now time.Time) float64 {
	aWait := now.Sub(a.JoinedAt)
	bWait := now.Sub(b.JoinedAt)
	sa := prefSnap(a, aWait)
	sb := prefSnap(b, bWait)
	return matchprefs.PairRankScore(sa, sb, int32(aWait.Seconds()), int32(bWait.Seconds()))
}

func negotiatedCallLevel(e store.QueueEntry) int {
	return expression.NegotiatedLevel(e.WantPreset, e.OfferPreset)
}

func negotiatedCallLevelBetween(a, b store.QueueEntry) int {
	la := negotiatedCallLevel(a)
	lb := negotiatedCallLevel(b)
	if lb < la {
		return lb
	}
	return la
}

func PartnerCallLevel(ctx context.Context, st *store.Postgres, viewer, partner uuid.UUID) int {
	viewerE, err := st.GetByUser(ctx, viewer)
	if err != nil {
		return expression.LevelText
	}
	partnerE, err := st.GetByUser(ctx, partner)
	if err != nil {
		return expression.NegotiatedLevel(viewerE.WantPreset, viewerE.OfferPreset)
	}
	return negotiatedCallLevelBetween(viewerE, partnerE)
}