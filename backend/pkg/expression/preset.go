package expression

import "time"

// Preset levels nest: Text < Voice < Full.
const (
	LevelText  = 1
	LevelVoice = 2
	LevelFull  = 3
)

func LevelFromInt(v int) int {
	switch v {
	case LevelText, LevelVoice, LevelFull:
		return v
	default:
		return LevelText
	}
}

// OfferShortfall is how many steps the partner's offer falls short of this user's want.
func OfferShortfall(wantLevel, offerLevel int) int {
	if offerLevel >= wantLevel {
		return 0
	}
	return wantLevel - offerLevel
}

// MaxShortfallForWait returns allowed shortfall for a user based on their queue wait.
func MaxShortfallForWait(wait time.Duration, relaxationEnabled bool) int {
	if !relaxationEnabled {
		return 0
	}
	if wait < 15*time.Second {
		return 0
	}
	if wait < 35*time.Second {
		return 1
	}
	return 1 << 30 // effectively unlimited; text always satisfies at distance 2 max
}

// PairCompatible checks soft expression criteria for both directions.
func PairCompatible(
	aWant, aOffer, bWant, bOffer int,
	aWait, bWait time.Duration,
	aRelax, bRelax bool,
) bool {
	maxA := MaxShortfallForWait(aWait, aRelax)
	maxB := MaxShortfallForWait(bWait, bRelax)
	dAB := OfferShortfall(aWant, bOffer)
	dBA := OfferShortfall(bWant, aOffer)
	return dAB <= maxA && dBA <= maxB
}

// WideningSearch is true once the user has waited long enough for distance-1 pairing.
func WideningSearch(wait time.Duration, relaxationEnabled bool) bool {
	return relaxationEnabled && wait >= 15*time.Second
}
