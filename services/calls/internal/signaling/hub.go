package signaling

import (
	"sync"
)

// Hub relays opaque signaling payloads between peers in the same room.
type Hub struct {
	mu    sync.Mutex
	rooms map[string]map[string]chan []byte
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[string]chan []byte)}
}

func (h *Hub) Register(roomID, peerID string) (<-chan []byte, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	peers, ok := h.rooms[roomID]
	if !ok {
		peers = make(map[string]chan []byte)
		h.rooms[roomID] = peers
	}
	ch := make(chan []byte, 16)
	peers[peerID] = ch
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if peers, ok := h.rooms[roomID]; ok {
			if c, ok := peers[peerID]; ok {
				close(c)
				delete(peers, peerID)
			}
			if len(peers) == 0 {
				delete(h.rooms, roomID)
			}
		}
	}
}

func (h *Hub) Relay(roomID, fromPeerID string, payload []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	peers, ok := h.rooms[roomID]
	if !ok {
		return
	}
	for peerID, ch := range peers {
		if peerID == fromPeerID {
			continue
		}
		select {
		case ch <- payload:
		default:
		}
	}
}
