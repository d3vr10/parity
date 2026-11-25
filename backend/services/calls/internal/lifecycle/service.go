package lifecycle

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/parity/parity/pkg/callsvalkey"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/metrics"
	"github.com/parity/parity/services/calls/internal/signaling"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	Store Store
	Hub   signaling.HubPort
	Now   func() time.Time
	// PeerGraceDuration overrides domain.PeerGraceTTL when >0 (tests).
	PeerGraceDuration time.Duration
	Likes             LikeStore
	Moderation        PairModeration
	DecisionWindow    time.Duration
	EarlyFlagTTL      time.Duration

	peerGraceMu sync.Mutex
	peerGrace   map[uuid.UUID]*time.Timer
}

// LikeStore is Valkey-backed private early likes and post-call decisions.
type LikeStore interface {
	ScheduleDecisionWindow(ctx context.Context, callID, userA, userB uuid.UUID, deadline time.Time, ttl time.Duration) error
	ToggleEarlyLike(ctx context.Context, callID, userID uuid.UUID, liked bool, ttl time.Duration) (bool, error)
	GetEarlyLike(ctx context.Context, callID, userID uuid.UUID) (bool, error)
	SetFinalDecision(ctx context.Context, callID, userID uuid.UUID, decision string, ttl time.Duration) (bool, error)
	GetFinalDecision(ctx context.Context, callID, userID uuid.UUID) (string, bool, error)
	BothFinalDecisions(ctx context.Context, callID uuid.UUID) (bool, error)
	Resolve(ctx context.Context, callID uuid.UUID, now time.Time) (callsvalkey.ResolveResult, error)
	GetResult(ctx context.Context, callID uuid.UUID) (callsvalkey.ResolveResult, error)
	IsResolved(ctx context.Context, callID uuid.UUID) (bool, error)
	DueCallIDs(ctx context.Context, now time.Time, limit int64) ([]uuid.UUID, error)
	CancelCall(ctx context.Context, callID, userA, userB uuid.UUID, ttl time.Duration) error
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) StartCall(ctx context.Context, userA, userB uuid.UUID, proposalID *uuid.UUID, idempotencyKey string, callerOffer, partnerOffer int32) (store.Call, string, error) {
	if userA == uuid.Nil || userB == uuid.Nil || userA == userB {
		return store.Call{}, "", status.Error(codes.InvalidArgument, "invalid users")
	}
	a := int(callerOffer)
	b := int(partnerOffer)
	if a == 0 {
		a = domain.MediaLevelText
	}
	if b == 0 {
		b = domain.MediaLevelText
	}
	start := a
	if b < start {
		start = b
	}
	return s.Store.StartCall(ctx, userA, userB, proposalID, idempotencyKey, start, s.now())
}

func (s *Service) ReportConnected(ctx context.Context, callID, userID uuid.UUID) (store.Call, error) {
	c, err := s.Store.ReportConnected(ctx, callID, userID, s.now())
	if err != nil {
		return c, err
	}
	_ = s.broadcastMediaState(ctx, callID)
	return c, nil
}

func (s *Service) EndCall(ctx context.Context, callID, userID uuid.UUID) (store.Call, error) {
	c, applied, err := s.Store.EndCall(ctx, callID, userID, s.now())
	if err != nil {
		return c, err
	}
	if applied {
		s.cancelPeerGrace(callID)
		metrics.RecordPeerExit(ctx, peerExitKind("explicit"))
		s.scheduleDecisionWindow(ctx, c)
		s.broadcastCallEnded(ctx, c.RoomID, &c)
	}
	return c, nil
}

func (s *Service) MintResumeToken(ctx context.Context, callID, userID uuid.UUID) (string, time.Time, error) {
	if err := s.Store.ParticipantCheck(ctx, callID, userID); err != nil {
		return "", time.Time{}, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	expires := s.now().Add(domain.ResumeTTL)
	if err := s.Store.SaveResumeToken(ctx, callID, userID, hash[:], expires); err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

func (s *Service) RedeemResumeToken(ctx context.Context, token string) (uuid.UUID, uuid.UUID, string, string, error) {
	if token == "" {
		return uuid.Nil, uuid.Nil, "", "", status.Error(codes.InvalidArgument, "token required")
	}
	hash := sha256.Sum256([]byte(token))
	callID, userID, room, peer, err := s.Store.RedeemResumeToken(ctx, hash[:], s.now())
	if errors.Is(err, store.ErrNotFound) {
		return uuid.Nil, uuid.Nil, "", "", status.Error(codes.NotFound, "invalid resume token")
	}
	return callID, userID, room, peer, err
}

func (s *Service) CloseExpiredLikeWindows(ctx context.Context) (int, error) {
	return s.ResolveDueCalls(ctx)
}
