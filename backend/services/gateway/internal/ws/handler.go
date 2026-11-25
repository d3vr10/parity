package ws

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	gatewayv1 "github.com/parity/parity/gen/go/parity/gateway/v1"
	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	"github.com/parity/parity/services/gateway/internal/presence"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

var protoJSON = protojson.MarshalOptions{UseProtoNames: true}

type Handler struct {
	Calls         callsv1.CallsServiceClient
	Identity      identityv1.IdentityServiceClient
	Presence      *presence.Tracker
	Log           *slog.Logger
	limits        *userLimiter
	controlLimits *userLimiter
}

func (h *Handler) limiter() *userLimiter {
	if h.limits == nil {
		h.limits = newUserLimiter(600, time.Minute)
	}
	return h.limits
}

func (h *Handler) controlLimiter() *userLimiter {
	if h.controlLimits == nil {
		// Tighter than signaling: escalation/control is security-sensitive.
		h.controlLimits = newUserLimiter(30, time.Minute)
	}
	return h.controlLimits
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.Calls == nil {
		http.Error(w, "calls client unavailable", http.StatusServiceUnavailable)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
	if err != nil {
		h.Log.Error("websocket accept", "err", err)
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "done")

	ctx := r.Context()
	ticket := r.URL.Query().Get("ticket")
	if ticket == "" {
		_ = conn.Close(websocket.StatusPolicyViolation, "ticket required")
		return
	}
	var wsUserID string
	if h.Identity != nil {
		redeem, err := h.Identity.RedeemWSTicket(ctx, &identityv1.RedeemWSTicketRequest{Ticket: ticket})
		if err != nil {
			h.Log.Warn("ticket redeem failed", "err", err)
			_ = conn.Close(websocket.StatusPolicyViolation, "invalid ticket")
			return
		}
		wsUserID = redeem.GetUserId()
	}
	if h.Presence != nil && wsUserID != "" {
		h.Presence.SocketOpened(wsUserID)
		defer h.Presence.SocketClosed(wsUserID)
	}

	var join *gatewayv1.Join
	if resumeToken := r.URL.Query().Get("resume"); resumeToken != "" {
		res, err := h.Calls.RedeemResumeToken(ctx, &callsv1.RedeemResumeTokenRequest{Token: resumeToken})
		if err != nil {
			h.Log.Warn("resume redeem failed", "err", err)
			_ = conn.Close(websocket.StatusPolicyViolation, "invalid resume")
			return
		}
		if wsUserID != "" && res.GetUserId() != wsUserID {
			_ = conn.Close(websocket.StatusPolicyViolation, "resume user mismatch")
			return
		}
		join = &gatewayv1.Join{RoomId: res.GetRoomId(), PeerId: res.GetPeerId()}
	} else {
		var err error
		join, err = h.readJoin(ctx, conn)
		if err != nil {
			h.Log.Warn("join failed", "err", err)
			_ = conn.Close(websocket.StatusPolicyViolation, "join required")
			return
		}
	}

	stream, err := h.Calls.SignalStream(ctx)
	if err != nil {
		h.Log.Error("signal stream", "err", err)
		return
	}
	joinPayload := &gatewayv1.SignalingPayload{Msg: &gatewayv1.SignalingPayload_Join{Join: join}}
	joinBytes, err := proto.Marshal(joinPayload)
	if err != nil {
		return
	}
	if err := stream.Send(&callsv1.SignalStreamRequest{
		RoomId:  join.RoomId,
		PeerId:  join.PeerId,
		Payload: joinBytes,
	}); err != nil {
		h.Log.Error("stream send join", "err", err)
		return
	}

	turn, err := h.Calls.GetTurnCredentials(ctx, &callsv1.GetTurnCredentialsRequest{
		RoomId: join.RoomId,
		PeerId: join.PeerId,
	})
	if err != nil {
		h.Log.Error("turn credentials", "err", err)
		return
	}
	if err := h.writeSignalingEnvelope(ctx, conn, &gatewayv1.SignalingPayload{
		Msg: &gatewayv1.SignalingPayload_TurnCredentials{
			TurnCredentials: &gatewayv1.TurnCredentials{
				Urls:       turn.GetUrls(),
				Username:   turn.GetUsername(),
				Credential: turn.GetCredential(),
				TtlSeconds: turn.GetTtlSeconds(),
			},
		},
	}); err != nil {
		return
	}

	errCh := make(chan error, 2)
	go func() { errCh <- h.pumpWSToStream(ctx, conn, stream, join.RoomId, join.PeerId, wsUserID) }()
	go func() { errCh <- h.pumpStreamToWS(ctx, stream, conn) }()
	if err := <-errCh; err != nil && err != context.Canceled && err != io.EOF {
		h.Log.Debug("session ended", "err", err)
	}
}

func (h *Handler) readJoin(ctx context.Context, conn *websocket.Conn) (*gatewayv1.Join, error) {
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return nil, err
		}
		env := &gatewayv1.Envelope{}
		if err := protojson.Unmarshal(data, env); err != nil {
			return nil, err
		}
		if env.GetType() != gatewayv1.Type_TYPE_SIGNALING {
			continue
		}
		payload := &gatewayv1.SignalingPayload{}
		if err := proto.Unmarshal(env.GetPayload(), payload); err != nil {
			return nil, err
		}
		join := payload.GetJoin()
		if join == nil || join.RoomId == "" || join.PeerId == "" {
			return nil, io.ErrUnexpectedEOF
		}
		return join, nil
	}
}

func (h *Handler) pumpWSToStream(ctx context.Context, conn *websocket.Conn, stream callsv1.CallsService_SignalStreamClient, roomID, peerID, userID string) error {
	lim := h.limiter()
	ctrlLim := h.controlLimiter()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		env := &gatewayv1.Envelope{}
		if err := protojson.Unmarshal(data, env); err != nil {
			continue
		}
		switch env.GetType() {
		case gatewayv1.Type_TYPE_SIGNALING:
			payload := &gatewayv1.SignalingPayload{}
			if err := proto.Unmarshal(env.GetPayload(), payload); err != nil {
				continue
			}
			if payload.GetJoin() != nil {
				continue
			}
			// Offers and answers must not be dropped or the peer video never starts.
			if payload.GetSessionDescription() == nil && !lim.allow(userID) {
				h.Log.Warn("signaling rate limit", "user_id", userID)
				continue
			}
			body, err := proto.Marshal(payload)
			if err != nil {
				return err
			}
			if err := stream.Send(&callsv1.SignalStreamRequest{RoomId: roomID, PeerId: peerID, Payload: body, UserId: userID}); err != nil {
				return err
			}
		case gatewayv1.Type_TYPE_CALL_CONTROL:
			cc := &callsv1.CallControlPayload{}
			if err := proto.Unmarshal(env.GetPayload(), cc); err != nil {
				continue
			}
			if userID == "" {
				continue
			}
			if !ctrlLim.allow(userID) {
				h.Log.Warn("call control rate limit", "user_id", userID)
				continue
			}
			if err := stream.Send(&callsv1.SignalStreamRequest{
				RoomId:        roomID,
				PeerId:        peerID,
				ClientControl: cc,
				UserId:        userID,
			}); err != nil {
				return err
			}
		default:
			continue
		}
	}
}

// wsOut supports writing server→client frames (signaling JSON + call_control); implemented by *websocket.Conn.
type wsOut interface {
	Write(ctx context.Context, typ websocket.MessageType, data []byte) error
}

// streamRecv is the subset of the gRPC stream used here (for tests).
type streamRecv interface {
	Recv() (*callsv1.SignalStreamResponse, error)
}

func (h *Handler) pumpStreamToWS(ctx context.Context, stream streamRecv, conn wsOut) error {
	for {
		frame, err := stream.Recv()
		if err != nil {
			return err
		}
		if ctrl := frame.GetControl(); ctrl != nil {
			if err := h.writeCallControl(ctx, conn, ctrl); err != nil {
				return err
			}
			continue
		}
		if len(frame.GetPayload()) == 0 {
			continue
		}
		payload := &gatewayv1.SignalingPayload{}
		if err := proto.Unmarshal(frame.GetPayload(), payload); err != nil {
			continue
		}
		if err := h.writeSignalingEnvelope(ctx, conn, payload); err != nil {
			return err
		}
	}
}

func (h *Handler) writeSignalingEnvelope(ctx context.Context, conn wsOut, payload *gatewayv1.SignalingPayload) error {
	body, err := proto.Marshal(payload)
	if err != nil {
		return err
	}
	env := &gatewayv1.Envelope{
		Type:    gatewayv1.Type_TYPE_SIGNALING,
		Payload: body,
	}
	out, err := protoJSON.Marshal(env)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, out)
}

func (h *Handler) writeCallControl(ctx context.Context, conn wsOut, ctrl *callsv1.CallControlPayload) error {
	body, err := proto.Marshal(ctrl)
	if err != nil {
		return err
	}
	env := &gatewayv1.Envelope{
		Type:    gatewayv1.Type_TYPE_CALL_CONTROL,
		Payload: body,
	}
	out, err := protoJSON.Marshal(env)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, out)
}
