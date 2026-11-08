package lifecycle

import (
	"context"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

// broadcastMediaState sends viewer-relative media state to both peers.
func (s *Service) broadcastMediaState(ctx context.Context, callID uuid.UUID) error {
	if s.Hub == nil {
		return nil
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return err
	}
	peers, err := s.Store.ParticipantPeerIDs(ctx, callID)
	if err != nil {
		return err
	}
	now := s.now()
	s.Hub.BroadcastControl(c.RoomID, func(peerID string) []byte {
		var viewer uuid.UUID
		for uid, p := range peers {
			if p == peerID {
				viewer = uid
				break
			}
		}
		if viewer == uuid.Nil {
			return nil
		}
		st, err := s.Store.GetMediaStateProto(ctx, callID, viewer, now)
		if err != nil {
			return nil
		}
		b, err := proto.Marshal(&callsv1.CallControlPayload{
			Msg: &callsv1.CallControlPayload_MediaState{MediaState: st},
		})
		if err != nil {
			return nil
		}
		return b
	})
	return nil
}

func (s *Service) broadcastRawControl(ctx context.Context, callID uuid.UUID, body []byte) error {
	if s.Hub == nil {
		return nil
	}
	c, err := s.Store.GetCall(ctx, callID)
	if err != nil {
		return err
	}
	cp := append([]byte(nil), body...)
	s.Hub.BroadcastControl(c.RoomID, func(string) []byte { return cp })
	return nil
}
