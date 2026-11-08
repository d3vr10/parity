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

	peerGraceMu sync.Mutex
	peerGrace   map[uuid.UUID]*time.Timer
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
		s.broadcastCallEnded(ctx, c.RoomID, &c)
	}
	return c, nil
}

func (s *Service) SubmitDecision(ctx context.Context, callID, userID uuid.UUID, decision, idempotencyKey string) (store.Call, bool, error) {
	if decision != domain.DecisionLike && decision != domain.DecisionPass {
		return store.Call{}, false, status.Error(codes.InvalidArgument, "decision required")
	}
	prev, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return store.Call{}, false, err
	}
	c, mutual, err := s.Store.SubmitDecision(ctx, callID, userID, decision, idempotencyKey, s.now())
	if err != nil {
		return c, mutual, err
	}
	if c.State == domain.CallClosed {
		s.cancelPeerGrace(callID)
	}
	// Pass closes active/pending without a like window — notify partner. If the call was already
	// ended (like window), EndCall already broadcast call_ended; do not send again. Mutual-like
	// close does not use this path for call_ended (prior ended broadcast covered it).
	if decision == domain.DecisionPass && c.State == domain.CallClosed && prev.State != domain.CallEnded {
		metrics.RecordPeerExit(ctx, peerExitKind("explicit"))
		s.broadcastCallEnded(ctx, c.RoomID, &c)
	}
	return c, mutual, nil
}

func (s *Service) GetCall(ctx context.Context, callID, userID uuid.UUID) (store.Call, map[uuid.UUID]string, error) {
	if err := s.Store.ParticipantCheck(ctx, callID, userID); err != nil {
		return store.Call{}, nil, err
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return store.Call{}, nil, err
	}
	decisions, err := s.loadDecisions(ctx, callID)
	return c, decisions, err
}

func (s *Service) loadDecisions(ctx context.Context, callID uuid.UUID) (map[uuid.UUID]string, error) {
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]string)
	for _, uid := range []uuid.UUID{c.UserA, c.UserB} {
		if d, ok, err := s.Store.GetDecision(ctx, callID, uid); err != nil {
			return nil, err
		} else if ok {
			out[uid] = d
		}
	}
	return out, nil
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
	return s.Store.CloseExpiredLikeWindows(ctx, s.now())
}
