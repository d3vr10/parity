package lifecycle

import (
	"context"
	"time"

	"github.com/google/uuid"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/parity/parity/services/calls/internal/domain"
	"github.com/parity/parity/services/calls/internal/metrics"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var peerExitKindMap = map[string]string{
	"explicit":  "explicit",
	"dropped":   "dropped",
	"recovered": "recovered",
}

func peerExitKind(k string) string {
	if v, ok := peerExitKindMap[k]; ok {
		return v
	}
	return "unspecified"
}

func (s *Service) initPeerGrace() {
	if s.peerGrace == nil {
		s.peerGrace = make(map[uuid.UUID]*time.Timer)
	}
}

func (s *Service) cancelPeerGrace(callID uuid.UUID) {
	if s == nil {
		return
	}
	s.peerGraceMu.Lock()
	defer s.peerGraceMu.Unlock()
	s.initPeerGrace()
	if t := s.peerGrace[callID]; t != nil {
		t.Stop()
		delete(s.peerGrace, callID)
	}
}

func (s *Service) peerGraceTTL() time.Duration {
	if s != nil && s.PeerGraceDuration > 0 {
		return s.PeerGraceDuration
	}
	return domain.PeerGraceTTL
}

func (s *Service) schedulePeerGrace(callID uuid.UUID, roomID string) {
	if s == nil || s.Hub == nil || s.Store == nil {
		return
	}
	s.cancelPeerGrace(callID)
	s.peerGraceMu.Lock()
	defer s.peerGraceMu.Unlock()
	s.initPeerGrace()
	ttl := s.peerGraceTTL()
	s.peerGrace[callID] = time.AfterFunc(ttl, func() {
		s.onPeerGraceExpired(callID, roomID)
	})
}

func (s *Service) onPeerGraceExpired(callID uuid.UUID, roomID string) {
	ctx := context.Background()
	s.peerGraceMu.Lock()
	delete(s.peerGrace, callID)
	s.peerGraceMu.Unlock()

	c, applied, err := s.Store.EndCallIfActive(ctx, callID, s.now())
	if err != nil || !applied {
		return
	}
	metrics.RecordPeerExit(ctx, peerExitKind("dropped"))
	s.scheduleDecisionWindow(ctx, c)
	s.broadcastCallEnded(ctx, roomID, &c)
}

// OnPeerSignalConnected is called after a peer registers on the signaling hub (including resume).
func (s *Service) OnPeerSignalConnected(ctx context.Context, callID uuid.UUID, roomID, peerID string) {
	if s == nil || s.Hub == nil || s.Store == nil {
		return
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return
	}
	if c.State != domain.CallPending && c.State != domain.CallActive {
		return
	}
	s.peerGraceMu.Lock()
	hadGrace := s.peerGrace[callID] != nil
	s.peerGraceMu.Unlock()
	if hadGrace {
		s.cancelPeerGrace(callID)
		metrics.RecordPeerExit(ctx, peerExitKind("recovered"))
	}
	peers, err := s.Store.ParticipantPeerIDs(ctx, callID)
	if err != nil {
		return
	}
	var partnerPeer string
	for _, p := range peers {
		if p != peerID {
			partnerPeer = p
			break
		}
	}
	if partnerPeer == "" {
		return
	}
	body, err := proto.Marshal(&callsv1.CallControlPayload{
		Msg: &callsv1.CallControlPayload_PeerState{
			PeerState: &callsv1.ServerPeerState{State: callsv1.PeerState_PEER_STATE_CONNECTED},
		},
	})
	if err != nil {
		return
	}
	s.Hub.SendControl(roomID, partnerPeer, body)
}

// OnPeerSignalDisconnected runs after the peer has left the hub (channel removed).
func (s *Service) OnPeerSignalDisconnected(ctx context.Context, callID uuid.UUID, roomID, disconnectedPeerID string) {
	if s == nil || s.Hub == nil || s.Store == nil {
		return
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return
	}
	if c.State != domain.CallPending && c.State != domain.CallActive {
		return
	}
	peers, err := s.Store.ParticipantPeerIDs(ctx, callID)
	if err != nil {
		return
	}
	var partnerPeer string
	for _, p := range peers {
		if p != disconnectedPeerID {
			partnerPeer = p
			break
		}
	}
	if partnerPeer == "" || !s.Hub.PeerPresent(roomID, partnerPeer) {
		return
	}
	graceEnd := s.now().Add(s.peerGraceTTL())
	body, err := proto.Marshal(&callsv1.CallControlPayload{
		Msg: &callsv1.CallControlPayload_PeerState{
			PeerState: &callsv1.ServerPeerState{
				State:       callsv1.PeerState_PEER_STATE_RECONNECTING,
				GraceEndsAt: timestamppb.New(graceEnd),
			},
		},
	})
	if err != nil {
		return
	}
	s.Hub.SendControl(roomID, partnerPeer, body)
	s.schedulePeerGrace(callID, roomID)
}

func (s *Service) broadcastCallEnded(ctx context.Context, roomID string, c *store.Call) {
	if s == nil || s.Hub == nil || c == nil {
		return
	}
	payload := callEndedProto(c)
	body, err := proto.Marshal(&callsv1.CallControlPayload{
		Msg: &callsv1.CallControlPayload_CallEnded{CallEnded: payload},
	})
	if err != nil {
		return
	}
	s.Hub.BroadcastControl(roomID, func(string) []byte { return body })
}

func callEndedProto(c *store.Call) *callsv1.ServerCallEnded {
	msg := &callsv1.ServerCallEnded{}
	if c.State == domain.CallEnded && c.LikeWindowEndsAt != nil {
		msg.LikeWindowEndsAt = timestamppb.New(*c.LikeWindowEndsAt)
	}
	return msg
}
