package chatrealtime

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	chatv1 "github.com/parity/parity/gen/go/parity/chat/v1"
	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	"github.com/parity/parity/services/gateway/internal/presence"
)

type WSHandler struct {
	Identity identityv1.IdentityServiceClient
	Chat     chatv1.ChatServiceClient
	Hub      *Hub
	Presence *presence.Tracker
	Log      *slog.Logger
}

type clientFrame struct {
	Type     string `json:"type"`
	ThreadID string `json:"thread_id"`
	Typing   *bool  `json:"typing"`
}

func (h *WSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.Hub == nil || h.Identity == nil {
		http.Error(w, "chat realtime unavailable", http.StatusServiceUnavailable)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
	if err != nil {
		h.Log.Error("chat ws accept", "err", err)
		return
	}

	ctx := r.Context()
	ticket := r.URL.Query().Get("ticket")
	if ticket == "" {
		_ = conn.Close(websocket.StatusPolicyViolation, "ticket required")
		return
	}
	redeem, err := h.Identity.RedeemWSTicket(ctx, &identityv1.RedeemWSTicketRequest{Ticket: ticket})
	if err != nil {
		h.Log.Warn("chat ws ticket redeem failed", "err", err)
		_ = conn.Close(websocket.StatusPolicyViolation, "invalid ticket")
		return
	}
	userID := redeem.GetUserId()
	if userID == "" {
		_ = conn.Close(websocket.StatusPolicyViolation, "invalid ticket")
		return
	}

	unregister := h.Hub.Register(userID, conn)
	defer unregister()
	if h.Presence != nil {
		h.Presence.SocketOpened(userID)
		defer h.Presence.SocketClosed(userID)
	}

	ack, _ := json.Marshal(Event{Type: "connected"})
	_ = conn.Write(ctx, websocket.MessageText, ack)

	readDone := make(chan error, 1)
	go func() {
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				readDone <- err
				return
			}
			h.handleClientFrame(ctx, userID, data)
		}
	}()

	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case err := <-readDone:
			if err != nil && err != io.EOF && websocket.CloseStatus(err) != websocket.StatusNormalClosure {
				h.Log.Debug("chat ws read ended", "err", err)
			}
			return
		case <-pingTicker.C:
			ping, _ := json.Marshal(map[string]string{"type": "ping"})
			if err := conn.Write(ctx, websocket.MessageText, ping); err != nil {
				return
			}
		}
	}
}

func (h *WSHandler) handleClientFrame(ctx context.Context, userID string, data []byte) {
	var frame clientFrame
	if err := json.Unmarshal(data, &frame); err != nil {
		return
	}
	if frame.Type != "typing" || frame.ThreadID == "" || frame.Typing == nil || h.Chat == nil {
		return
	}
	partner, err := h.threadPartner(ctx, userID, frame.ThreadID)
	if err != nil || partner == "" || partner == userID {
		return
	}
	h.Hub.NotifyTyping(partner, TypingEvent{
		Type:     "typing",
		ThreadID: frame.ThreadID,
		UserID:   userID,
		Typing:   *frame.Typing,
	})
}

func (h *WSHandler) threadPartner(ctx context.Context, userID, threadID string) (string, error) {
	resp, err := h.Chat.ListThreads(ctx, &chatv1.ListThreadsRequest{UserId: userID})
	if err != nil {
		return "", err
	}
	for _, t := range resp.GetThreads() {
		if t.GetThreadId() == threadID {
			return t.GetPartnerUserId(), nil
		}
	}
	return "", io.EOF
}
