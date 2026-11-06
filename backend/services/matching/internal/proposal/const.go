package proposal

import (
	"time"

	"github.com/parity/parity/services/matching/internal/domain"
)

const (
	AcceptWindow = domain.AcceptWindow
)

var DeclineCooldown = domain.DeclineCooldown

const (
	StatePending   = domain.ProposalPending
	StateCommitted = domain.ProposalCommitted
	StateDeclined  = domain.ProposalDeclined
	StateExpired   = domain.ProposalExpired
)

const (
	ActionAccept  = domain.ActionAccept
	ActionDecline = domain.ActionDecline
)

// Keep time import for tests referencing proposal.AcceptWindow
var _ = time.Second
