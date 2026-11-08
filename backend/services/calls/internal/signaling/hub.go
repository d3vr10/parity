package signaling

import (
	"sync"
)

// Hub relays messages between peers in the same room. Each peer has a typed
// out-channel: legacy opaque signaling bytes, or CallControlPayload frames.
type Hub struct {
	mu    sync.Mutex
	rooms map[string]map[string]chan Out
}

type Out struct {
	Signaling []byte // legacy gateway SignalingPayload (protobuf)
	Control   []byte // parity.calls.v1.CallControlPayload (protobuf)
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[string]chan Out)}
}

// PeerPresent reports whether peerID currently has an active SignalStream inbox for roomID.
func (h *Hub) PeerPresent(roomID, peerID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	peers, ok := h.rooms[roomID]
	if !ok {
		return false
	}
	_, ok = peers[peerID]
	return ok
}

func (h *Hub) Register(roomID, peerID string) (<-chan Out, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	peers, ok := h.rooms[roomID]
	if !ok {
		peers = make(map[string]chan Out)
		h.rooms[roomID] = peers
	}
	ch := make(chan Out, 32)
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

// RelaySignaling forwards a legacy signaling frame to every peer except fromPeerID.
func (h *Hub) RelaySignaling(roomID, fromPeerID string, payload []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	peers, ok := h.rooms[roomID]
	if !ok {
		return
	}
	msg := Out{Signaling: payload}
	for peerID, ch := range peers {
		if peerID == fromPeerID {
			continue
		}
		select {
		case ch <- msg:
		default:
		}
	}
}

// SendControl delivers one control payload to a single peer (drops if inbox full).
func (h *Hub) SendControl(roomID, peerID string, payload []byte) {
	if len(payload) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	peers, ok := h.rooms[roomID]
	if !ok {
		return
	}
	ch, ok := peers[peerID]
	if !ok {
		return
	}
	select {
	case ch <- Out{Control: payload}:
	default:
	}
}

// BroadcastControl sends a possibly different control payload to each peer (viewer-specific media_state).
func (h *Hub) BroadcastControl(roomID string, payloadForPeer func(peerID string) []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	peers, ok := h.rooms[roomID]
	if !ok {
		return
	}
	for peerID, ch := range peers {
		p := payloadForPeer(peerID)
		if len(p) == 0 {
			continue
		}
		select {
		case ch <- Out{Control: p}:
		default:
		}
	}
}
