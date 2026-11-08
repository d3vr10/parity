package domain

import "time"

const (
	MediaLevelText  = 1
	MediaLevelVoice = 2
	MediaLevelFull  = 3
)

const (
	EscalationKindOffer   = "offer"
	EscalationKindRequest = "request"
	EscalationKindBoth    = "both"
)

const (
	EscalationPending   = "pending"
	EscalationAccepted  = "accepted"
	EscalationDeclined  = "declined"
	EscalationExpired   = "expired"
	EscalationCancelled = "cancelled"
)

// Escalation policy (product defaults).
const (
	EscalationProposalTTL     = 30 * time.Second
	EscalationMinConnected    = 15 * time.Second
	EscalationDeclineCooldown = 90 * time.Second
	EscalationMaxPerUser      = 5
	EscalationDeclineBlockAt  = 2
)
