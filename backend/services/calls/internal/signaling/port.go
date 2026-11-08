package signaling

// HubPort is implemented by *Hub for lifecycle broadcast and tests.
type HubPort interface {
	Register(roomID, peerID string) (<-chan Out, func())
	PeerPresent(roomID, peerID string) bool
	RelaySignaling(roomID, fromPeerID string, payload []byte)
	SendControl(roomID, peerID string, payload []byte)
	BroadcastControl(roomID string, payloadForPeer func(peerID string) []byte)
}
