package safety

import "time"

const (
	StateClear     = "clear"
	StateCooldown  = "cooldown"
	StateExcluded  = "excluded"
)

func MatchEligible(state string, cooldownUntil *time.Time, now time.Time) bool {
	switch state {
	case StateClear:
		return true
	case StateCooldown:
		if cooldownUntil != nil && now.Before(*cooldownUntil) {
			return false
		}
		return true
	case StateExcluded:
		return false
	default:
		return false
	}
}

func IsSevere(category string, severe map[string]struct{}) bool {
	_, ok := severe[category]
	return ok
}
