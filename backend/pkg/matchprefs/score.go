package matchprefs

import (
	"slices"
)

// Snapshot is queue-snapshot preference data (no user ids in logs).
type Snapshot struct {
	CatalogVersion    int32
	PrimaryIntent     string
	SecondaryIntents  []string
	Topics            []string
	MatchWith         string
	Gender            string
	PreferSoftMatch   bool
	RelaxationEnabled bool
	WaitSeconds       int32
}

// HardCompatible returns false when pair can never match (dating mutual, gender filters).
func HardCompatible(a, b Snapshot) bool {
	if !DatingMutualOK(a, b) {
		return false
	}
	if !MatchWithBothWays(a, b) {
		return false
	}
	return true
}

// DatingMutualOK: if either seeks dating-type, both must include a dating-type intent.
func DatingMutualOK(a, b Snapshot) bool {
	aSeek := seeksDating(a)
	bSeek := seeksDating(b)
	if !aSeek && !bSeek {
		return true
	}
	if aSeek && !hasDatingIntent(b) {
		return false
	}
	if bSeek && !hasDatingIntent(a) {
		return false
	}
	return true
}

func seeksDating(s Snapshot) bool {
	if IsDatingIntent(s.PrimaryIntent) {
		return true
	}
	for _, x := range s.SecondaryIntents {
		if IsDatingIntent(x) {
			return true
		}
	}
	return false
}

func hasDatingIntent(s Snapshot) bool {
	if IsDatingIntent(s.PrimaryIntent) {
		return true
	}
	for _, x := range s.SecondaryIntents {
		if IsDatingIntent(x) {
			return true
		}
	}
	return false
}

// MatchWithBothWays enforces gender filters. Unspecified gender only matches match_anyone partners.
func MatchWithBothWays(a, b Snapshot) bool {
	return matchOneWay(a, b) && matchOneWay(b, a)
}

func matchOneWay(viewer, target Snapshot) bool {
	mw := viewer.MatchWith
	if mw == "" {
		mw = MatchAnyone
	}
	if viewer.Gender == GenderUnspecified && mw != MatchAnyone {
		return false
	}
	switch mw {
	case MatchAnyone:
		return true
	case MatchWomen:
		return target.Gender == GenderWoman
	case MatchMen:
		return target.Gender == GenderMan
	case MatchNonbinary:
		return target.Gender == GenderNonbinary
	default:
		return false
	}
}

// SoftScore returns composite 0–1; breadth does not add a bonus.
func SoftScore(a, b Snapshot) float64 {
	w := TopicWeights()
	topicScore := weightedJaccard(a.Topics, b.Topics, w)
	intentScore := intentOverlapScore(a, b)
	return 0.55*intentScore + 0.45*topicScore
}

func intentOverlapScore(a, b Snapshot) float64 {
	setA := intentSet(a)
	setB := intentSet(b)
	if len(setA) == 0 || len(setB) == 0 {
		return 0
	}
	var best float64
	for ia := range setA {
		for ib := range setB {
			s := tierScore(ia, ib, a.PrimaryIntent, b.PrimaryIntent)
			if s > best {
				best = s
			}
		}
	}
	return best
}

func intentSet(s Snapshot) map[string]struct{} {
	out := make(map[string]struct{})
	if s.PrimaryIntent != "" {
		out[s.PrimaryIntent] = struct{}{}
	}
	for _, x := range s.SecondaryIntents {
		out[x] = struct{}{}
	}
	return out
}

func tierScore(ia, ib string, primA, primB string) float64 {
	if ia == ib {
		if ia == primA && ib == primB {
			return 1.0
		}
		if ia == primA || ib == primB {
			return 0.72
		}
		return 0.45
	}
	if ia == primA && ib != primB {
		return 0.55
	}
	if ib == primB && ia != primA {
		return 0.55
	}
	if ia != primA && ib != primB {
		return 0.35
	}
	return 0.3
}

func weightedJaccard(a, b []string, weights map[string]float64) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	setA := map[string]struct{}{}
	for _, x := range a {
		setA[x] = struct{}{}
	}
	setB := map[string]struct{}{}
	for _, x := range b {
		setB[x] = struct{}{}
	}
	var inter, union float64
	for x := range setA {
		w := weights[x]
		if w == 0 {
			w = 1
		}
		if _, ok := setB[x]; ok {
			inter += w
		}
		union += w
	}
	for x := range setB {
		if _, ok := setA[x]; ok {
			continue
		}
		w := weights[x]
		if w == 0 {
			w = 1
		}
		union += w
	}
	if union == 0 {
		return 0
	}
	return inter / union
}

// PairOK: hard filters always; soft score unless widened or prefer_soft_match.
func PairOK(a, b Snapshot, aWide, bWide bool) bool {
	if !HardCompatible(a, b) {
		return false
	}
	if a.PreferSoftMatch || b.PreferSoftMatch {
		return true
	}
	if aWide || bWide {
		return true
	}
	return SoftScore(a, b) >= 0.15
}

// NormalizeStringSlice sorts and dedupes ids. Never returns nil (pgx encodes nil as SQL NULL).
func NormalizeStringSlice(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}
