package matchprefs

import (
	"slices"

	"github.com/parity/parity/pkg/expression"
)

// Snapshot is queue-snapshot preference data (no user ids in logs).
type Snapshot struct {
	CatalogVersion    int32
	PrimaryIntent     string
	SecondaryIntents  []string
	Topics            []string // legacy flat list
	TopicsLove        []string
	TopicsInto        []string
	Languages         []string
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
	if !SharedLanguage(a, b) {
		return false
	}
	return true
}

func SharedLanguage(a, b Snapshot) bool {
	la := NormalizeStringSlice(a.Languages)
	lb := NormalizeStringSlice(b.Languages)
	if len(la) == 0 {
		la = []string{"en"}
	}
	if len(lb) == 0 {
		lb = []string{"en"}
	}
	for _, x := range la {
		for _, y := range lb {
			if x == y {
				return true
			}
		}
	}
	return false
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

// PairOK applies hard gates, call level feasibility, and per-person soft stages.
func PairOK(a, b Snapshot, callDist int, stageA, stageB MatchStage) bool {
	if !HardCompatible(a, b) {
		return false
	}
	maxA := expression.MaxLevelDistanceForStage(int(stageA))
	maxB := expression.MaxLevelDistanceForStage(int(stageB))
	if callDist > maxA || callDist > maxB {
		return false
	}
	if !SoftMatchOK(a, b, stageA, callDist) {
		return false
	}
	if !SoftMatchOK(b, a, stageB, callDist) {
		return false
	}
	return true
}

// PairRankScore orders candidates: wait (higher better), intent fit, interests. Not used for eligibility.
func PairRankScore(a, b Snapshot, waitA, waitB int32) float64 {
	waitPart := float64(waitA+waitB) * 1e6
	return waitPart + IntentRankScore(a, b)*1e3 + InterestOverlapScore(a, b)
}

func IntentRankScore(a, b Snapshot) float64 {
	if a.PrimaryIntent == IntentOpen || b.PrimaryIntent == IntentOpen {
		return 0.85
	}
	setA := intentSet(a)
	setB := intentSet(b)
	var best float64
	for ia := range setA {
		for ib := range setB {
			s := tierScore(ia, ib, a.PrimaryIntent, b.PrimaryIntent)
			if s > best {
				best = s
			}
		}
	}
	if best == 0 {
		for ia := range setA {
			for ib := range setB {
				if intentsAdjacent(ia, ib) && best < 0.5 {
					best = 0.5
				}
			}
		}
	}
	return best
}

func InterestOverlapScore(a, b Snapshot) float64 {
	return weightedInterestOverlap(a, b)
}

func weightedInterestOverlap(a, b Snapshot) float64 {
	weight := func(id string, love bool) float64 {
		if love {
			return 2
		}
		return 1
	}
	build := func(s Snapshot) map[string]float64 {
		m := map[string]float64{}
		for _, id := range s.TopicsLove {
			m[id] = weight(id, true)
		}
		for _, id := range s.allTopics() {
			if _, ok := m[id]; ok {
				continue
			}
			m[id] = weight(id, false)
		}
		return m
	}
	ma := build(a)
	mb := build(b)
	if len(ma) == 0 && len(mb) == 0 {
		return 1
	}
	var inter, union float64
	for id, wa := range ma {
		union += wa
		if wb, ok := mb[id]; ok {
			inter += min(wa, wb)
		}
	}
	for id, wb := range mb {
		if _, ok := ma[id]; ok {
			continue
		}
		union += wb
	}
	if union == 0 {
		return 0
	}
	return inter / union
}

// SoftScore retained for diagnostics / legacy thresholds.
func SoftScore(a, b Snapshot) float64 {
	topicScore := InterestOverlapScore(a, b)
	intentScore := IntentRankScore(a, b)
	return 0.55*intentScore + 0.45*topicScore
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

// NormalizeStringSlice sorts and dedupes ids. Never returns nil (pgx encodes nil as SQL NULL).
func NormalizeStringSlice(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}