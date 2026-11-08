package server

import (
	"context"
	"io"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	gatewayv1 "github.com/parity/parity/gen/go/parity/gateway/v1"
	"github.com/google/uuid"
	"github.com/parity/parity/services/calls/internal/metrics"
	"github.com/parity/parity/services/calls/internal/sdp"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func (s *Server) SignalStream(stream callsv1.CallsService_SignalStreamServer) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	roomID, peerID := first.GetRoomId(), first.GetPeerId()
	if roomID == "" || peerID == "" {
		return status.Error(codes.InvalidArgument, "room_id and peer_id required")
	}

	callID, err := uuid.Parse(roomID)
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid room_id")
	}

	streamCtx := stream.Context()

	inbox, leave := s.hub.Register(roomID, peerID)
	disconnectedPeer := peerID
	defer func() {
		leave()
		if s.Lifecycle != nil {
			s.Lifecycle.OnPeerSignalDisconnected(streamCtx, callID, roomID, disconnectedPeer)
		}
	}()

	if s.Lifecycle != nil {
		s.Lifecycle.OnPeerSignalConnected(streamCtx, callID, roomID, peerID)
	}

	if len(first.GetPayload()) > 0 || first.GetClientControl() != nil {
		if err := s.handleInboundFrame(streamCtx, callID, roomID, peerID, first); err != nil {
			return err
		}
	}

	recvCtx, recvCancel := context.WithCancel(streamCtx)
	defer recvCancel()

	g := new(errgroup.Group)

	g.Go(func() error {
		defer recvCancel()
		for {
			frame, err := stream.Recv()
			if err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
			if err := s.handleInboundFrame(streamCtx, callID, roomID, peerID, frame); err != nil {
				return err
			}
		}
	})

	g.Go(func() error {
		for {
			select {
			case <-recvCtx.Done():
				return nil
			case out, ok := <-inbox:
				if !ok {
					return nil
				}
				resp := &callsv1.SignalStreamResponse{RoomId: roomID, PeerId: peerID}
				if len(out.Signaling) > 0 {
					resp.Payload = out.Signaling
				}
				if len(out.Control) > 0 {
					var ctrl callsv1.CallControlPayload
					if err := proto.Unmarshal(out.Control, &ctrl); err == nil {
						resp.Control = &ctrl
					}
				}
				if err := stream.Send(resp); err != nil {
					return err
				}
			}
		}
	})

	return g.Wait()
}

func (s *Server) handleInboundFrame(ctx context.Context, callID uuid.UUID, roomID, peerID string, frame *callsv1.SignalStreamRequest) error {
	if frame.GetRoomId() != "" && frame.GetRoomId() != roomID {
		return status.Error(codes.InvalidArgument, "room_id mismatch")
	}

	if cc := frame.GetClientControl(); cc != nil {
		return s.handleClientControl(ctx, callID, frame.GetUserId(), cc)
	}

	if len(frame.GetPayload()) == 0 {
		return nil
	}
	payload := frame.GetPayload()
	gw := &gatewayv1.SignalingPayload{}
	if err := proto.Unmarshal(payload, gw); err == nil {
		if sd := gw.GetSessionDescription(); sd != nil {
			ok, err := s.sdpAllowed(ctx, callID, peerID, sd.GetSdp())
			if err != nil {
				return err
			}
			if !ok {
				metrics.RecordSDPGuardRejection(ctx)
				return nil
			}
		}
	}
	s.hub.RelaySignaling(roomID, peerID, payload)
	return nil
}

func (s *Server) sdpAllowed(ctx context.Context, callID uuid.UUID, fromPeerID, sdpBody string) (bool, error) {
	if s.Lifecycle == nil || s.Lifecycle.Store == nil {
		return true, nil
	}
	sender, err := s.Lifecycle.Store.UserIDForPeer(ctx, callID, fromPeerID)
	if err != nil {
		return false, err
	}
	c, err := s.Lifecycle.Store.GetCall(ctx, callID)
	if err != nil {
		return false, err
	}
	m, err := s.Lifecycle.Store.GetMediaState(ctx, callID)
	if err != nil {
		return false, err
	}
	var partnerRecv int
	if sender == c.UserA {
		partnerRecv = m.BRecv
	} else if sender == c.UserB {
		partnerRecv = m.ARecv
	} else {
		return false, status.Error(codes.PermissionDenied, "not a participant")
	}
	if sdp.ShouldRejectRemoteSDP(sdpBody, int32(partnerRecv)) {
		return false, nil
	}
	return true, nil
}

func (s *Server) handleClientControl(ctx context.Context, callID uuid.UUID, userIDStr string, cc *callsv1.CallControlPayload) error {
	if s.Lifecycle == nil {
		return status.Error(codes.Unimplemented, "lifecycle unavailable")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil || userIDStr == "" {
		return status.Error(codes.InvalidArgument, "user_id required")
	}

	switch m := cc.Msg.(type) {
	case *callsv1.CallControlPayload_Propose:
		if _, err := s.Lifecycle.ProposeEscalation(ctx, callID, userID, m.Propose.GetKind(), m.Propose.GetLevel()); err != nil {
			return err
		}
	case *callsv1.CallControlPayload_Respond:
		pid, parseErr := uuid.Parse(m.Respond.GetProposalId())
		if parseErr != nil {
			return status.Error(codes.InvalidArgument, "invalid proposal_id")
		}
		if err := s.Lifecycle.RespondEscalation(ctx, callID, userID, pid, m.Respond.GetAccept()); err != nil {
			return err
		}
	case *callsv1.CallControlPayload_Cancel:
		pid, parseErr := uuid.Parse(m.Cancel.GetProposalId())
		if parseErr != nil {
			return status.Error(codes.InvalidArgument, "invalid proposal_id")
		}
		if err := s.Lifecycle.CancelEscalation(ctx, callID, userID, pid); err != nil {
			return err
		}
	case *callsv1.CallControlPayload_Lower:
		if err := s.Lifecycle.LowerMediaLevel(ctx, callID, userID, m.Lower.GetDirection(), m.Lower.GetLevel()); err != nil {
			return err
		}
	default:
		return nil
	}
	return nil
}
