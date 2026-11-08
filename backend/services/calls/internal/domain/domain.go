package domain

import "time"

const (
	LikeWindow = 2 * time.Minute
	ResumeTTL  = 15 * time.Minute
	// PeerGraceTTL is how long the partner waits for signaling reconnect before the call auto-ends.
	PeerGraceTTL = 8 * time.Second
)

const (
	CallPending = "pending"
	CallActive  = "active"
	CallEnded   = "ended"
	CallClosed  = "closed"
)

const (
	DecisionLike = "like"
	DecisionPass = "pass"
)
