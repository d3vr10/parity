package lifecycle

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	eventsv1 "github.com/parity/parity/gen/go/parity/events/v1"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/signaling"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/protobuf/proto"
)

// stubStore implements lifecycle.Store for peer-grace tests; unneeded methods panic.
type stubStore struct {
	mu               sync.Mutex
	call             store.Call
	peers            map[uuid.UUID]string
	endIfActiveCount int
}

func (s *stubStore) mustPeerMap() map[uuid.UUID]string {
	if s.peers == nil {
		s.peers = make(map[uuid.UUID]string)
	}
	return s.peers
}

func (s *stubStore) GetCall(ctx context.Context, id uuid.UUID) (store.Call, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.call, nil
}

func (s *stubStore) HasActiveCall(context.Context, uuid.UUID) (bool, error) {
	return false, nil
}

func (s *stubStore) UserIDForPeer(context.Context, uuid.UUID, string) (uuid.UUID, error) {
	panic("stub")
}
func (s *stubStore) GetMediaState(context.Context, uuid.UUID) (store.MediaState, error) {
	panic("stub")
}

func (s *stubStore) ParticipantPeerIDs(ctx context.Context, callID uuid.UUID) (map[uuid.UUID]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[uuid.UUID]string)
	for k, v := range s.mustPeerMap() {
		out[k] = v
	}
	return out, nil
}

func (s *stubStore) EndCallIfActive(ctx context.Context, callID uuid.UUID, now time.Time) (store.Call, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.endIfActiveCount++
	if s.call.State != domain.CallPending && s.call.State != domain.CallActive {
		return s.call, false, nil
	}
	lw := now.Add(domain.LikeWindow)
	s.call.State = domain.CallEnded
	s.call.LikeWindowEndsAt = &lw
	return s.call, true, nil
}

func (s *stubStore) EndCall(ctx context.Context, callID, userID uuid.UUID, now time.Time) (store.Call, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if userID != s.call.UserA && userID != s.call.UserB {
		return store.Call{}, false, store.ErrNotFound
	}
	if s.call.State != domain.CallPending && s.call.State != domain.CallActive {
		return s.call, false, nil
	}
	lw := now.Add(domain.LikeWindow)
	s.call.State = domain.CallEnded
	s.call.LikeWindowEndsAt = &lw
	return s.call, true, nil
}

func (s *stubStore) StartCall(context.Context, uuid.UUID, uuid.UUID, *uuid.UUID, string, int, time.Time) (store.Call, string, error) {
	panic("stub")
}
func (s *stubStore) ReportConnected(context.Context, uuid.UUID, uuid.UUID, time.Time) (store.Call, error) {
	panic("stub")
}
func (s *stubStore) ClearDecisionsBetweenUsers(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (s *stubStore) SubmitDecision(context.Context, uuid.UUID, uuid.UUID, string, string, time.Time) (store.Call, bool, error) {
	panic("stub")
}
func (s *stubStore) CloseFromInCallPass(context.Context, uuid.UUID, uuid.UUID, time.Time) (store.Call, error) {
	panic("stub")
}
func (s *stubStore) CloseResolvedCall(context.Context, uuid.UUID, time.Time) error { return nil }
func (s *stubStore) WriteMutualLikeOutbox(context.Context, uuid.UUID, *eventsv1.MutualLikeConfirmed) error {
	return nil
}
func (s *stubStore) ParticipantCheck(context.Context, uuid.UUID, uuid.UUID) error { panic("stub") }
func (s *stubStore) GetDecision(context.Context, uuid.UUID, uuid.UUID) (string, bool, error) {
	panic("stub")
}
func (s *stubStore) SaveResumeToken(context.Context, uuid.UUID, uuid.UUID, []byte, time.Time) error {
	panic("stub")
}
func (s *stubStore) RedeemResumeToken(context.Context, []byte, time.Time) (uuid.UUID, uuid.UUID, string, string, error) {
	panic("stub")
}
func (s *stubStore) CloseExpiredLikeWindows(context.Context, time.Time) (int, error) { panic("stub") }
func (s *stubStore) GetMediaStateProto(context.Context, uuid.UUID, uuid.UUID, time.Time) (*callsv1.ServerMediaState, error) {
	panic("stub")
}
func (s *stubStore) ProposeEscalation(context.Context, uuid.UUID, uuid.UUID, callsv1.EscalationKind, int32, time.Time) (uuid.UUID, bool, error) {
	panic("stub")
}
func (s *stubStore) RespondEscalation(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, bool, time.Time) (store.RespondEscalationResult, error) {
	panic("stub")
}
func (s *stubStore) GetEscalation(context.Context, uuid.UUID) (store.EscalationRow, error) {
	panic("stub")
}
func (s *stubStore) CancelEscalation(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, time.Time) error {
	panic("stub")
}
func (s *stubStore) LowerMediaLevel(context.Context, uuid.UUID, uuid.UUID, callsv1.LowerDirection, int32, time.Time) error {
	panic("stub")
}
func (s *stubStore) ExpireStaleEscalations(context.Context, uuid.UUID, time.Time) ([]store.ExpiredEscalationRow, error) {
	panic("stub")
}

// raceStore allows only one of EndCall or EndCallIfActive to transition to ended.
type raceStore struct {
	mu                   sync.Mutex
	call                 store.Call
	peers                map[uuid.UUID]string
	endCallApplied       bool
	endIfActiveApplied   bool
	endCallCalls         int
	endCallIfActiveCalls int
}

func (r *raceStore) GetCall(context.Context, uuid.UUID) (store.Call, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.call, nil
}

func (r *raceStore) HasActiveCall(context.Context, uuid.UUID) (bool, error) {
	return false, nil
}

func (r *raceStore) UserIDForPeer(context.Context, uuid.UUID, string) (uuid.UUID, error) {
	panic("stub")
}
func (r *raceStore) GetMediaState(context.Context, uuid.UUID) (store.MediaState, error) {
	panic("stub")
}

func (r *raceStore) ParticipantPeerIDs(context.Context, uuid.UUID) (map[uuid.UUID]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[uuid.UUID]string)
	for k, v := range r.peers {
		out[k] = v
	}
	return out, nil
}

func (r *raceStore) tryEnd(now time.Time) (store.Call, bool) {
	if r.call.State != domain.CallPending && r.call.State != domain.CallActive {
		return r.call, false
	}
	lw := now.Add(domain.LikeWindow)
	r.call.State = domain.CallEnded
	r.call.LikeWindowEndsAt = &lw
	return r.call, true
}

func (r *raceStore) EndCall(ctx context.Context, callID, userID uuid.UUID, now time.Time) (store.Call, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.endCallCalls++
	if userID != r.call.UserA && userID != r.call.UserB {
		return store.Call{}, false, store.ErrNotFound
	}
	c, ok := r.tryEnd(now)
	if ok {
		r.endCallApplied = true
	}
	return c, ok, nil
}

func (r *raceStore) EndCallIfActive(ctx context.Context, callID uuid.UUID, now time.Time) (store.Call, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.endCallIfActiveCalls++
	c, ok := r.tryEnd(now)
	if ok {
		r.endIfActiveApplied = true
	}
	return c, ok, nil
}

func (r *raceStore) StartCall(context.Context, uuid.UUID, uuid.UUID, *uuid.UUID, string, int, time.Time) (store.Call, string, error) {
	panic("stub")
}
func (r *raceStore) ReportConnected(context.Context, uuid.UUID, uuid.UUID, time.Time) (store.Call, error) {
	panic("stub")
}
func (r *raceStore) ClearDecisionsBetweenUsers(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (r *raceStore) SubmitDecision(context.Context, uuid.UUID, uuid.UUID, string, string, time.Time) (store.Call, bool, error) {
	panic("stub")
}
func (r *raceStore) CloseFromInCallPass(context.Context, uuid.UUID, uuid.UUID, time.Time) (store.Call, error) {
	panic("stub")
}
func (r *raceStore) CloseResolvedCall(context.Context, uuid.UUID, time.Time) error { return nil }
func (r *raceStore) WriteMutualLikeOutbox(context.Context, uuid.UUID, *eventsv1.MutualLikeConfirmed) error {
	return nil
}
func (r *raceStore) ParticipantCheck(context.Context, uuid.UUID, uuid.UUID) error { panic("stub") }
func (r *raceStore) GetDecision(context.Context, uuid.UUID, uuid.UUID) (string, bool, error) {
	panic("stub")
}
func (r *raceStore) SaveResumeToken(context.Context, uuid.UUID, uuid.UUID, []byte, time.Time) error {
	panic("stub")
}
func (r *raceStore) RedeemResumeToken(context.Context, []byte, time.Time) (uuid.UUID, uuid.UUID, string, string, error) {
	panic("stub")
}
func (r *raceStore) CloseExpiredLikeWindows(context.Context, time.Time) (int, error) { panic("stub") }
func (r *raceStore) GetMediaStateProto(context.Context, uuid.UUID, uuid.UUID, time.Time) (*callsv1.ServerMediaState, error) {
	panic("stub")
}
func (r *raceStore) ProposeEscalation(context.Context, uuid.UUID, uuid.UUID, callsv1.EscalationKind, int32, time.Time) (uuid.UUID, bool, error) {
	panic("stub")
}
func (r *raceStore) RespondEscalation(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, bool, time.Time) (store.RespondEscalationResult, error) {
	panic("stub")
}
func (r *raceStore) GetEscalation(context.Context, uuid.UUID) (store.EscalationRow, error) {
	panic("stub")
}
func (r *raceStore) CancelEscalation(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, time.Time) error {
	panic("stub")
}
func (r *raceStore) LowerMediaLevel(context.Context, uuid.UUID, uuid.UUID, callsv1.LowerDirection, int32, time.Time) error {
	panic("stub")
}
func (r *raceStore) ExpireStaleEscalations(context.Context, uuid.UUID, time.Time) ([]store.ExpiredEscalationRow, error) {
	panic("stub")
}

type countingHub struct {
	inner      signaling.HubPort
	broadcastN int
}

func (h *countingHub) Register(roomID, peerID string) (<-chan signaling.Out, func()) {
	return h.inner.Register(roomID, peerID)
}
func (h *countingHub) PeerPresent(roomID, peerID string) bool {
	return h.inner.PeerPresent(roomID, peerID)
}
func (h *countingHub) RelaySignaling(roomID, fromPeerID string, payload []byte) {
	h.inner.RelaySignaling(roomID, fromPeerID, payload)
}
func (h *countingHub) SendControl(roomID, peerID string, payload []byte) {
	h.inner.SendControl(roomID, peerID, payload)
}
func (h *countingHub) BroadcastControl(roomID string, payloadForPeer func(string) []byte) {
	h.broadcastN++
	h.inner.BroadcastControl(roomID, payloadForPeer)
}

func recvControl(t *testing.T, inbox <-chan signaling.Out, timeout time.Duration) *callsv1.CallControlPayload {
	t.Helper()
	select {
	case out := <-inbox:
		if len(out.Control) == 0 {
			t.Fatal("expected control frame")
		}
		var cp callsv1.CallControlPayload
		if err := proto.Unmarshal(out.Control, &cp); err != nil {
			t.Fatal(err)
		}
		return &cp
	case <-time.After(timeout):
		t.Fatal("timeout waiting for control")
		return nil
	}
}

func TestGraceDropSendsReconnectingToPartner(t *testing.T) {
	ctx := context.Background()
	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	roomID := callID.String()

	hub := signaling.NewHub()
	bIn, bLeave := hub.Register(roomID, "peer-b")
	defer bLeave()

	st := &stubStore{
		call: store.Call{
			ID: callID, RoomID: roomID, State: domain.CallActive,
			UserA: userA, UserB: userB,
		},
		peers: map[uuid.UUID]string{userA: "peer-a", userB: "peer-b"},
	}
	svc := &Service{Store: st, Hub: hub, PeerGraceDuration: time.Hour}

	svc.OnPeerSignalDisconnected(ctx, callID, roomID, "peer-a")

	cp := recvControl(t, bIn, time.Second)
	if cp.GetPeerState() == nil || cp.GetPeerState().GetState() != callsv1.PeerState_PEER_STATE_RECONNECTING {
		t.Fatalf("got %v", cp.GetPeerState())
	}
	if st.endIfActiveCount != 0 {
		t.Fatal("no system end yet")
	}
}

func TestGraceResumeWithinWindowCancelsTimer(t *testing.T) {
	ctx := context.Background()
	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	roomID := callID.String()

	hub := signaling.NewHub()
	bIn, bLeave := hub.Register(roomID, "peer-b")
	defer bLeave()

	st := &stubStore{
		call: store.Call{
			ID: callID, RoomID: roomID, State: domain.CallActive,
			UserA: userA, UserB: userB,
		},
		peers: map[uuid.UUID]string{userA: "peer-a", userB: "peer-b"},
	}
	svc := &Service{Store: st, Hub: hub, PeerGraceDuration: 40 * time.Millisecond}

	svc.OnPeerSignalDisconnected(ctx, callID, roomID, "peer-a")
	_ = recvControl(t, bIn, time.Second)

	svc.OnPeerSignalConnected(ctx, callID, roomID, "peer-a")
	cp := recvControl(t, bIn, time.Second)
	if cp.GetPeerState() == nil || cp.GetPeerState().GetState() != callsv1.PeerState_PEER_STATE_CONNECTED {
		t.Fatalf("got %v", cp.GetPeerState())
	}

	time.Sleep(120 * time.Millisecond)
	if st.endIfActiveCount != 0 {
		t.Fatalf("timer should be cancelled, EndCallIfActive calls=%d", st.endIfActiveCount)
	}
}

func TestGraceTimeoutEndsCallOnceAndBroadcastsCallEnded(t *testing.T) {
	ctx := context.Background()
	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	roomID := callID.String()

	hub := signaling.NewHub()
	bIn, bLeave := hub.Register(roomID, "peer-b")
	defer bLeave()

	st := &stubStore{
		call: store.Call{
			ID: callID, RoomID: roomID, State: domain.CallActive,
			UserA: userA, UserB: userB,
		},
		peers: map[uuid.UUID]string{userA: "peer-a", userB: "peer-b"},
	}
	svc := &Service{Store: st, Hub: hub, PeerGraceDuration: 25 * time.Millisecond}

	svc.OnPeerSignalDisconnected(ctx, callID, roomID, "peer-a")
	_ = recvControl(t, bIn, time.Second)

	time.Sleep(100 * time.Millisecond)

	if st.endIfActiveCount != 1 {
		t.Fatalf("EndCallIfActive calls want 1 got %d", st.endIfActiveCount)
	}
	if st.call.State != domain.CallEnded {
		t.Fatalf("state %s", st.call.State)
	}

	cp := recvControl(t, bIn, time.Second)
	if cp.GetCallEnded() == nil {
		t.Fatalf("expected call_ended, got %v", cp)
	}
	if cp.GetCallEnded().GetLikeWindowEndsAt() == nil {
		t.Fatal("system end should set like window on call row")
	}
}

func TestRaceManualEndConcurrentWithGraceTimerSingleBroadcast(t *testing.T) {
	callID := uuid.New()
	userA, userB := uuid.New(), uuid.New()
	roomID := callID.String()
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

	inner := signaling.NewHub()
	hub := &countingHub{inner: inner}
	st := &raceStore{
		call: store.Call{
			ID: callID, RoomID: roomID, State: domain.CallActive,
			UserA: userA, UserB: userB,
		},
		peers: map[uuid.UUID]string{userA: "peer-a", userB: "peer-b"},
	}
	svc := &Service{Store: st, Hub: hub, Now: func() time.Time { return now }}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		svc.onPeerGraceExpired(callID, roomID)
	}()
	go func() {
		defer wg.Done()
		_, _ = svc.EndCall(context.Background(), callID, userA)
	}()
	wg.Wait()

	if hub.broadcastN != 1 {
		t.Fatalf("broadcastCallEnded want 1 got %d", hub.broadcastN)
	}
}
