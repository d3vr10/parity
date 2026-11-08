package queuerealtime

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	"github.com/parity/parity/services/gateway/internal/presence"
)

type WSHandler struct {
	Identity identityv1.IdentityServiceClient
	Hub      *Hub
	Presence *presence.Tracker
	Log      *slog.Logger
}

func (h *WSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.Hub == nil || h.Identity == nil {
		http.Error(w, "queue realtime unavailable", http.StatusServiceUnavailable)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"*"}})
	if err != nil {
		if h.Log != nil {
			h.Log.Error("queue ws accept", "err", err)
		}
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

	ack := []byte(`{"type":"connected"}`)
	_ = conn.Write(ctx, websocket.MessageText, ack)

	readDone := make(chan error, 1)
	go func() {
		for {
			_, _, err := conn.Read(ctx)
			if err != nil {
				readDone <- err
				return
			}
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
				if h.Log != nil {
					h.Log.Debug("queue ws read ended", "err", err)
				}
			}
			return
		case <-pingTicker.C:
			ping := []byte(`{"type":"ping"}`)
			if err := conn.Write(ctx, websocket.MessageText, ping); err != nil {
				return
			}
		}
	}
}
