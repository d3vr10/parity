package domain

import (
	"os"
	"strconv"
	"time"
)

const DefaultDeclineCooldownSeconds = 30

const (
	AcceptWindow = 20 * time.Second
)

// DeclineCooldown is the default flat decline cooldown when no per-entry policy is stored.
var DeclineCooldown = time.Duration(DefaultDeclineCooldownSeconds) * time.Second

func init() {
	if v := os.Getenv("PARITY_MATCHING_DECLINE_COOLDOWN_SECONDS"); v != "" {
		if sec, err := strconv.Atoi(v); err == nil && sec > 0 {
			DeclineCooldown = time.Duration(sec) * time.Second
		}
	}
	// TODO: tune from the simulator and the pilot.
	if v := os.Getenv("PARITY_MATCHING_PAIR_SUPPRESSION_PERIOD"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			PairSuppressionPeriod = d
		}
	}
}

// PairSuppressionPeriod is the deployment policy pair_suppression_period (PLACEHOLDER default).
// TODO: tune from the simulator and the pilot.
var PairSuppressionPeriod = 30 * time.Minute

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
