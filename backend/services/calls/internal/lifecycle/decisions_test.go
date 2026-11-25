package lifecycle

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"github.com/parity/parity/pkg/callsvalkey"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type decisionTestStore struct {
	mu           sync.Mutex
	call         store.Call
	outboxEvents []*eventsv1.MutualLikeConfirmed
	closed       bool
}

func (s *decisionTestStore) seedCall(callID, userA, userB uuid.UUID, state string, lw time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.call = store.Call{
		ID:               callID,
		UserA:            userA,
		UserB:            userB,
		State:            state,
		LikeWindowEndsAt: &lw,
	}
	s.outboxEvents = nil
	s.closed = false
}

func (s *decisionTestStore) GetCall(context.Context, uuid.UUID) (store.Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.call, nil
}

func (s *decisionTestStore) ParticipantCheck(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (s *decisionTestStore) CloseFromInCallPass(context.Context, uuid.UUID, uuid.UUID, time.Time) (store.Call, error) {
	panic("not used")
}
func (s *decisionTestStore) CloseResolvedCall(ctx context.Context, callID uuid.UUID, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.call.State = domain.CallClosed
	return nil
}
func (s *decisionTestStore) WriteMutualLikeOutbox(_ context.Context, _ uuid.UUID, ev *eventsv1.MutualLikeConfirmed) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outboxEvents = append(s.outboxEvents, ev)
	return nil
}

func (s *decisionTestStore) StartCall(context.Context, uuid.UUID, uuid.UUID, *uuid.UUID, string, int, time.Time) (store.Call, string, error) {
	panic("stub")
}
func (s *decisionTestStore) ReportConnected(context.Context, uuid.UUID, uuid.UUID, time.Time) (store.Call, error) {
	panic("stub")
}
func (s *decisionTestStore) EndCall(context.Context, uuid.UUID, uuid.UUID, time.Time) (store.Call, bool, error) {
	panic("stub")
}
func (s *decisionTestStore) EndCallIfActive(context.Context, uuid.UUID, time.Time) (store.Call, bool, error) {
	panic("stub")
}
func (s *decisionTestStore) SubmitDecision(context.Context, uuid.UUID, uuid.UUID, string, string, time.Time) (store.Call, bool, error) {
	panic("stub")
}
func (s *decisionTestStore) HasActiveCall(context.Context, uuid.UUID) (bool, error) { return false, nil }
func (s *decisionTestStore) UserIDForPeer(context.Context, uuid.UUID, string) (uuid.UUID, error) {
	panic("stub")
}
func (s *decisionTestStore) GetMediaState(context.Context, uuid.UUID) (store.MediaState, error) {
	panic("stub")
}
func (s *decisionTestStore) GetDecision(context.Context, uuid.UUID, uuid.UUID) (string, bool, error) {
	return "", false, nil
}
func (s *decisionTestStore) SaveResumeToken(context.Context, uuid.UUID, uuid.UUID, []byte, time.Time) error {
	panic("stub")
}
func (s *decisionTestStore) RedeemResumeToken(context.Context, []byte, time.Time) (uuid.UUID, uuid.UUID, string, string, error) {
	panic("stub")
}
func (s *decisionTestStore) CloseExpiredLikeWindows(context.Context, time.Time) (int, error) { return 0, nil }
func (s *decisionTestStore) ParticipantPeerIDs(context.Context, uuid.UUID) (map[uuid.UUID]string, error) {
	return nil, nil
}
func (s *decisionTestStore) GetMediaStateProto(context.Context, uuid.UUID, uuid.UUID, time.Time) (*callsv1.ServerMediaState, error) {
	panic("stub")
}
func (s *decisionTestStore) ProposeEscalation(context.Context, uuid.UUID, uuid.UUID, callsv1.EscalationKind, int32, time.Time) (uuid.UUID, bool, error) {
	panic("stub")
}
func (s *decisionTestStore) RespondEscalation(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, bool, time.Time) (store.RespondEscalationResult, error) {
	panic("stub")
}
func (s *decisionTestStore) GetEscalation(context.Context, uuid.UUID) (store.EscalationRow, error) {
	panic("stub")
}
func (s *decisionTestStore) CancelEscalation(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, time.Time) error {
	panic("stub")
}
func (s *decisionTestStore) LowerMediaLevel(context.Context, uuid.UUID, uuid.UUID, callsv1.LowerDirection, int32, time.Time) error {
	panic("stub")
}
func (s *decisionTestStore) ExpireStaleEscalations(context.Context, uuid.UUID, time.Time) ([]store.ExpiredEscalationRow, error) {
	panic("stub")
}
func (s *decisionTestStore) ClearDecisionsBetweenUsers(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func valkeyTestClient(t *testing.T) (*callsvalkey.Client, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	c, err := callsvalkey.Dial(mr.Addr(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	return c, mr
}

func TestGetCallLikeViewEarlyLikePrivacy(t *testing.T) {
	st := &decisionTestStore{}
	likes, mr := valkeyTestClient(t)
	defer mr.Close()
	defer likes.Close()

	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	lw := now.Add(2 * time.Minute)
	st.seedCall(callID, userA, userB, domain.CallActive, lw)
	ctx := context.Background()
	ttl := time.Hour
	if err := likes.ScheduleDecisionWindow(ctx, callID, userA, userB, lw, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := likes.ToggleEarlyLike(ctx, callID, userB, true, ttl); err != nil {
		t.Fatal(err)
	}

	svc := &Service{Store: st, Likes: likes, Now: func() time.Time { return now }}

	_, viewA, err := svc.GetCallLikeView(ctx, callID, userA)
	if err != nil {
		t.Fatal(err)
	}
	if viewA.EarlyLike {
		t.Fatal("user A must not see partner early like")
	}
	if viewA.Resolution != callsv1.CrewResolution_CREW_RESOLUTION_PENDING {
		t.Fatalf("resolution=%v", viewA.Resolution)
	}

	_, viewB, err := svc.GetCallLikeView(ctx, callID, userB)
	if err != nil {
		t.Fatal(err)
	}
	if !viewB.EarlyLike {
		t.Fatal("user B should see own early like")
	}
}

func TestSubmitDecisionRejectsInCallLike(t *testing.T) {
	st := &decisionTestStore{}
	likes, mr := valkeyTestClient(t)
	defer mr.Close()
	defer likes.Close()

	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	now := time.Now()
	st.seedCall(callID, userA, userB, domain.CallActive, now.Add(time.Minute))
	svc := &Service{Store: st, Likes: likes, Now: func() time.Time { return now }}

	_, err := svc.SubmitDecision(context.Background(), callID, userA, domain.DecisionLike, "k")
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("expected FailedPrecondition, got %v", err)
	}
}

func TestResolveDueCallsWritesMutualOutbox(t *testing.T) {
	st := &decisionTestStore{}
	likes, mr := valkeyTestClient(t)
	defer mr.Close()
	defer likes.Close()

	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	pastWindow := now.Add(-time.Second)
	st.seedCall(callID, userA, userB, domain.CallEnded, now.Add(time.Minute))
	ctx := context.Background()
	ttl := time.Hour
	if err := likes.ScheduleDecisionWindow(ctx, callID, userA, userB, pastWindow, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := likes.ToggleEarlyLike(ctx, callID, userA, true, ttl); err != nil {
		t.Fatal(err)
	}
	if _, err := likes.ToggleEarlyLike(ctx, callID, userB, true, ttl); err != nil {
		t.Fatal(err)
	}

	svc := &Service{Store: st, Likes: likes, Now: func() time.Time { return now }}
	n, err := svc.ResolveDueCalls(ctx)
	if err != nil || n != 1 {
		t.Fatalf("resolved count=%d err=%v", n, err)
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if len(st.outboxEvents) != 1 {
		t.Fatalf("outbox events=%d", len(st.outboxEvents))
	}
	if !st.closed {
		t.Fatal("expected call closed after mutual resolve")
	}
	ev := st.outboxEvents[0]
	if ev.SourceLow != callsvalkey.SourceDefault || ev.SourceHigh != callsvalkey.SourceDefault {
		t.Fatalf("sources low=%q high=%q", ev.SourceLow, ev.SourceHigh)
	}
}

func TestSetEarlyLikeRequiresActiveCall(t *testing.T) {
	st := &decisionTestStore{}
	likes, mr := valkeyTestClient(t)
	defer mr.Close()
	defer likes.Close()

	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	now := time.Now()
	st.seedCall(callID, userA, userB, domain.CallClosed, now)
	svc := &Service{Store: st, Likes: likes, Now: func() time.Time { return now }}

	_, err := svc.SetEarlyLike(context.Background(), callID, userA, true)
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("expected FailedPrecondition, got %v", err)
	}
}