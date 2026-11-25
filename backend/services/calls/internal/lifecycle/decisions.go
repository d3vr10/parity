package lifecycle

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"github.com/parity/parity/pkg/callsvalkey"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PairModeration checks blocks before creating a contact (fail closed on error).
type PairModeration interface {
	PairAllowed(ctx context.Context, userA, userB string) (bool, error)
}

// CallLikeView is the caller-visible like state (never includes partner early choice).
type CallLikeView struct {
	EarlyLike      bool
	YourFinal      string
	DecisionFinal  bool
	Resolution     callsv1.CrewResolution
}

func (s *Service) decisionWindow() time.Duration {
	if s.DecisionWindow > 0 {
		return s.DecisionWindow
	}
	return domain.LikeWindow
}

func (s *Service) earlyTTL() time.Duration {
	if s.EarlyFlagTTL > 0 {
		return s.EarlyFlagTTL
	}
	return 2*time.Hour + s.decisionWindow() + 5*time.Minute
}

func (s *Service) scheduleDecisionWindow(ctx context.Context, c store.Call) {
	if s.Likes == nil || c.LikeWindowEndsAt == nil {
		return
	}
	_ = s.Likes.ScheduleDecisionWindow(ctx, c.ID, c.UserA, c.UserB, *c.LikeWindowEndsAt, s.earlyTTL())
}

// ensureLikeMeta registers call participants in Valkey for in-call early likes (before post-call window exists).
func (s *Service) ensureLikeMeta(ctx context.Context, c store.Call) {
	if s.Likes == nil {
		return
	}
	deadline := s.now().Add(s.earlyTTL())
	if c.LikeWindowEndsAt != nil {
		deadline = *c.LikeWindowEndsAt
	}
	_ = s.Likes.ScheduleDecisionWindow(ctx, c.ID, c.UserA, c.UserB, deadline, s.earlyTTL())
}

func (s *Service) SetEarlyLike(ctx context.Context, callID, userID uuid.UUID, liked bool) (bool, error) {
	if s.Likes == nil {
		return false, status.Error(codes.Unavailable, "like store unavailable")
	}
	if err := s.Store.ParticipantCheck(ctx, callID, userID); err != nil {
		return false, err
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return false, err
	}
	if c.State != domain.CallActive && c.State != domain.CallPending {
		return false, status.Error(codes.FailedPrecondition, "call not active")
	}
	s.ensureLikeMeta(ctx, c)
	on, err := s.Likes.ToggleEarlyLike(ctx, callID, userID, liked, s.earlyTTL())
	if err != nil {
		if errors.Is(err, callsvalkey.ErrUnavailable) {
			return false, status.Error(codes.Unavailable, "retry")
		}
		return false, status.Error(codes.Internal, "like store")
	}
	return on, nil
}

func (s *Service) GetMyEarlyLike(ctx context.Context, callID, userID uuid.UUID) (bool, error) {
	if s.Likes == nil {
		return false, status.Error(codes.Unavailable, "like store unavailable")
	}
	if err := s.Store.ParticipantCheck(ctx, callID, userID); err != nil {
		return false, err
	}
	on, err := s.Likes.GetEarlyLike(ctx, callID, userID)
	if err != nil {
		if errors.Is(err, callsvalkey.ErrUnavailable) {
			return false, status.Error(codes.Unavailable, "retry")
		}
		return false, status.Error(codes.Internal, "like store")
	}
	return on, nil
}

func (s *Service) likeView(ctx context.Context, c store.Call, userID uuid.UUID) (CallLikeView, error) {
	view := CallLikeView{Resolution: callsv1.CrewResolution_CREW_RESOLUTION_PENDING}
	if s.Likes == nil {
		return view, nil
	}
	early, err := s.Likes.GetEarlyLike(ctx, c.ID, userID)
	if err != nil {
		return view, err
	}
	view.EarlyLike = early
	if d, ok, err := s.Likes.GetFinalDecision(ctx, c.ID, userID); err != nil {
		return view, err
	} else if ok {
		view.YourFinal = d
		view.DecisionFinal = true
	}
	resolved, err := s.Likes.IsResolved(ctx, c.ID)
	if err != nil {
		return view, err
	}
	if !resolved {
		return view, nil
	}
	result, err := s.Likes.GetResult(ctx, c.ID)
	if err != nil {
		return view, err
	}
	if result.Mutual {
		view.Resolution = callsv1.CrewResolution_CREW_RESOLUTION_MUTUAL
	} else {
		view.Resolution = callsv1.CrewResolution_CREW_RESOLUTION_NO_MUTUAL
	}
	return view, nil
}

func (s *Service) SubmitDecision(ctx context.Context, callID, userID uuid.UUID, decision, idempotencyKey string) (store.Call, error) {
	if decision != domain.DecisionLike && decision != domain.DecisionPass {
		return store.Call{}, status.Error(codes.InvalidArgument, "decision required")
	}
	if err := s.Store.ParticipantCheck(ctx, callID, userID); err != nil {
		return store.Call{}, err
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return store.Call{}, err
	}
	now := s.now()

	if c.State == domain.CallActive || c.State == domain.CallPending {
		if decision == domain.DecisionLike {
			return store.Call{}, status.Error(codes.FailedPrecondition, "use SetEarlyLike during the call")
		}
		closed, err := s.Store.CloseFromInCallPass(ctx, callID, userID, now)
		if err != nil {
			return closed, err
		}
		if s.Likes != nil {
			_ = s.Likes.CancelCall(ctx, callID, closed.UserA, closed.UserB, s.earlyTTL())
		}
		s.cancelPeerGrace(callID)
		s.broadcastCallEnded(ctx, closed.RoomID, &closed)
		return closed, nil
	}
	if c.State != domain.CallEnded {
		return c, nil
	}
	if c.LikeWindowEndsAt != nil && now.After(*c.LikeWindowEndsAt) {
		return c, status.Error(codes.FailedPrecondition, "decision window closed")
	}
	if s.Likes == nil {
		return store.Call{}, status.Error(codes.Unavailable, "retry")
	}
	if _, err := s.Likes.SetFinalDecision(ctx, callID, userID, decision, s.earlyTTL()); err != nil {
		if errors.Is(err, callsvalkey.ErrUnavailable) {
			return store.Call{}, status.Error(codes.Unavailable, "retry")
		}
		return store.Call{}, status.Error(codes.Internal, "like store")
	}
	both, err := s.Likes.BothFinalDecisions(ctx, callID)
	if err != nil {
		return store.Call{}, status.Error(codes.Unavailable, "retry")
	}
	if both {
		if _, err := s.resolveCall(ctx, callID, now); err != nil {
			return store.Call{}, err
		}
	}
	updated, err := s.Store.GetCall(ctx, callID)
	return updated, err
}

func (s *Service) resolveCall(ctx context.Context, callID uuid.UUID, now time.Time) (callsvalkey.ResolveResult, error) {
	if s.Likes == nil {
		return callsvalkey.ResolveResult{}, callsvalkey.ErrUnavailable
	}
	result, err := s.Likes.Resolve(ctx, callID, now)
	if err != nil {
		if errors.Is(err, callsvalkey.ErrCancelled) {
			return result, nil
		}
		return result, err
	}
	if result.Mutual {
		if err := s.persistMutualLike(ctx, callID, result, now); err != nil {
			return result, err
		}
	} else if err := s.Store.CloseResolvedCall(ctx, callID, now); err != nil {
		return result, err
	}
	return result, nil
}

func (s *Service) persistMutualLike(ctx context.Context, callID uuid.UUID, result callsvalkey.ResolveResult, now time.Time) error {
	if s.Moderation != nil {
		allowed, err := s.Moderation.PairAllowed(ctx, result.UserLow, result.UserHigh)
		if err != nil || !allowed {
			return s.Store.CloseResolvedCall(ctx, callID, now)
		}
	}
	ev := &eventsv1.MutualLikeConfirmed{
		CallId:      callID.String(),
		UserLow:     result.UserLow,
		UserHigh:    result.UserHigh,
		SourceLow:   result.SourceLow,
		SourceHigh:  result.SourceHigh,
		ResolvedAt:  timestamppb.New(now),
	}
	for {
		err := s.Store.WriteMutualLikeOutbox(ctx, callID, ev)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return s.Store.CloseResolvedCall(ctx, callID, now)
}

// ResolveDueCalls resolves decision windows that have expired (worker).
func (s *Service) ResolveDueCalls(ctx context.Context) (int, error) {
	if s.Likes == nil {
		return 0, nil
	}
	now := s.now()
	ids, err := s.Likes.DueCallIDs(ctx, now, 32)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		c, err := s.Store.GetCall(ctx, id)
		if err != nil || c.State != domain.CallEnded {
			_, _ = s.Likes.Resolve(ctx, id, now)
			continue
		}
		if _, err := s.resolveCall(ctx, id, now); err != nil {
			continue
		}
		n++
	}
	return n, nil
}

func (s *Service) GetCallLikeView(ctx context.Context, callID, userID uuid.UUID) (store.Call, CallLikeView, error) {
	if err := s.Store.ParticipantCheck(ctx, callID, userID); err != nil {
		return store.Call{}, CallLikeView{}, err
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return store.Call{}, CallLikeView{}, err
	}
	view, err := s.likeView(ctx, c, userID)
	return c, view, err
}

func (s *Service) ClearDecisionsBetweenUsers(ctx context.Context, userA, userB uuid.UUID) error {
	if userA == uuid.Nil || userB == uuid.Nil || userA == userB {
		return status.Error(codes.InvalidArgument, "invalid users")
	}
	return s.Store.ClearDecisionsBetweenUsers(ctx, userA, userB)
}