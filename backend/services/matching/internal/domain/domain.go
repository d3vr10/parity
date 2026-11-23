package domain

import (
	"os"
	"strconv"
	"time"
)

const DefaultDeclineCooldownSeconds = 30

const (
	AcceptWindow = 20 * time.Second
	// MissPenaltyBase is the first missed accept window (2.5 minutes). Doubles each miss, capped.
	MissPenaltyBase = 150 * time.Second
	MissPenaltyCap  = 20 * time.Minute
)

// MissPenalty returns the queue block after n missed accept windows (n >= 1).
func MissPenalty(missCount int) time.Duration {
	if missCount < 1 {
		return 0
	}
	d := MissPenaltyBase
	for i := 1; i < missCount; i++ {
		d *= 2
		if d >= MissPenaltyCap {
			return MissPenaltyCap
		}
	}
	return d
}

const (
	// DeclineFreePasses is how many explicit passes in a streak use only the flat cooldown.
	DeclineFreePasses = 3
	// DeclineStreakWindow resets the streak when the last pass was longer ago than this.
	DeclineStreakWindow = time.Hour
	// DeclineBackoffBase is the first escalated cooldown (pass number DeclineFreePasses+1). Doubles each pass, capped.
	DeclineBackoffBase = 2 * time.Minute
	DeclineBackoffCap  = 30 * time.Minute
)

// DeclineCooldownFor returns the queue cooldown after the streak-th consecutive pass (streak >= 1).
// Up to DeclineFreePasses it is flat; beyond that it backs off exponentially.
func DeclineCooldownFor(streak int, flat time.Duration) time.Duration {
	if streak <= DeclineFreePasses {
		return flat
	}
	d := DeclineBackoffBase
	for i := DeclineFreePasses + 1; i < streak; i++ {
		d *= 2
		if d >= DeclineBackoffCap {
			return DeclineBackoffCap
		}
	}
	if d < flat {
		return flat
	}
	return d
}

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
