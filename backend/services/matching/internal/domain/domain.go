package domain

import "time"

const (
	AcceptWindow    = 20 * time.Second
	DeclineCooldown = 30 * time.Second
)

const (
	ProposalPending   = "pending"
	ProposalCommitted = "committed"
	ProposalDeclined  = "declined"
	ProposalExpired   = "expired"
)

const (
	ActionAccept  = "accept"
	ActionDecline = "decline"
)
