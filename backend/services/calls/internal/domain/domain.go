package domain

import "time"

const (
	LikeWindow = 2 * time.Minute
	ResumeTTL  = 15 * time.Minute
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
