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

// NegotiatedLevel is the single call level stored for both want and offer.
func NegotiatedLevel(wantLevel, offerLevel int) int {
	wantLevel = LevelFromInt(wantLevel)
	offerLevel = LevelFromInt(offerLevel)
	if offerLevel < wantLevel {
		return offerLevel
	}
	return wantLevel
}

// LevelDistance is abs gap between two negotiated call levels.
func LevelDistance(aLevel, bLevel int) int {
	d := LevelFromInt(aLevel) - LevelFromInt(bLevel)
	if d < 0 {
		return -d
	}
	return d
}

func levelGap(aWant, aOffer, bWant, bOffer int) int {
	return LevelDistance(NegotiatedLevel(aWant, aOffer), NegotiatedLevel(bWant, bOffer))
}

// MaxLevelDistanceForStage caps call-level gap each side accepts.
func MaxLevelDistanceForStage(stage int) int {
	switch stage {
	case 0: // exact
		return 0
	case 1: // related
		return 1
	default: // anyone
		return LevelFull - LevelText
	}
}

// PairCallLevels checks symmetric feasibility: both users must accept the gap.
func PairCallLevels(aWant, aOffer, bWant, bOffer int, maxDistA, maxDistB int) bool {
	la := NegotiatedLevel(aWant, aOffer)
	lb := NegotiatedLevel(bWant, bOffer)
	if la < LevelText || lb < LevelText {
		return false
	}
	dist := LevelDistance(la, lb)
	return dist <= maxDistA && dist <= maxDistB
}

// OfferShortfall kept for legacy tests / tooling.
func OfferShortfall(wantLevel, offerLevel int) int {
	if offerLevel >= wantLevel {
		return 0
	}
	return wantLevel - offerLevel
}

// MaxShortfallForWait maps wait to max call-level gap (mirrors match stage thresholds).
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
	return LevelFull - LevelText
}

// PairCompatible uses per-person max distance (maxDistA/B from caller).
func PairCompatible(
	aWant, aOffer, bWant, bOffer int,
	maxDistA, maxDistB int,
) bool {
	return PairCallLevels(aWant, aOffer, bWant, bOffer, maxDistA, maxDistB)
}

// WideningSearch is true once the user has waited long enough for related-stage pairing.
func WideningSearch(wait time.Duration, relaxationEnabled bool) bool {
	return relaxationEnabled && wait >= 15*time.Second
}
