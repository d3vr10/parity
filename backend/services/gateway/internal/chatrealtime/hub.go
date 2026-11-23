package chatrealtime

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type Message struct {
	ID           string `json:"id"`
	SenderUserID string `json:"sender_user_id"`
	Body         string `json:"body"`
	CreatedAt    string `json:"created_at,omitempty"`
}

type Event struct {
	Type     string  `json:"type"`
	ThreadID string  `json:"thread_id,omitempty"`
	Message  Message `json:"message,omitempty"`
}

type ReceiptEvent struct {
	Type         string   `json:"type"`
	ThreadID     string   `json:"thread_id"`
	DeliveredIDs []string `json:"delivered_ids,omitempty"`
	ReadIDs      []string `json:"read_ids,omitempty"`
}

type TypingEvent struct {
	Type     string `json:"type"`
	ThreadID string `json:"thread_id"`
	UserID   string `json:"user_id"`
	Typing   bool   `json:"typing"`
}

type client struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (c *client) write(ctx context.Context, payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return c.conn.Write(writeCtx, websocket.MessageText, payload)
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[string]map[*client]struct{})}
}

func (h *Hub) Register(userID string, conn *websocket.Conn) func() {
	c := &client{conn: conn}
	h.mu.Lock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*client]struct{})
	}
	h.clients[userID][c] = struct{}{}
	h.mu.Unlock()
	return func() {
		h.mu.Lock()
		delete(h.clients[userID], c)
		if len(h.clients[userID]) == 0 {
			delete(h.clients, userID)
		}
		h.mu.Unlock()
		_ = conn.Close(websocket.StatusNormalClosure, "closed")
	}
}

func (h *Hub) Notify(userID string, evt Event) {
	payload, err := json.Marshal(evt)
	if err != nil {
		return
	}
	h.notifyBytes(userID, payload)
}

func (h *Hub) NotifyTyping(partnerUserID string, evt TypingEvent) {
	payload, err := json.Marshal(evt)
	if err != nil {
		return
	}
	h.notifyBytes(partnerUserID, payload)
}

func (h *Hub) notifyBytes(userID string, payload []byte) {
	h.mu.RLock()
	set := h.clients[userID]
	targets := make([]*client, 0, len(set))
	for c := range set {
		targets = append(targets, c)
	}
	h.mu.RUnlock()
	ctx := context.Background()
	for _, c := range targets {
		if err := c.write(ctx, payload); err != nil {
			continue
		}
	}
}

func (h *Hub) NotifyReceipt(userID string, evt ReceiptEvent) {
	payload, err := json.Marshal(evt)
	if err != nil {
		return
	}
	h.notifyBytes(userID, payload)
}

func (h *Hub) NotifyPair(userA, userB string, evt Event) {
	if userA != "" {
		h.Notify(userA, evt)
	}
	if userB != "" && userB != userA {
		h.Notify(userB, evt)
	}
}
