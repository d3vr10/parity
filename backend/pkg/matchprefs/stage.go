package matchprefs

import "time"

// Search stage schedule (per person).
const (
	StageExactSec   = 15
	StageRelatedSec = 35
)

type MatchStage int

const (
	StageExact MatchStage = iota
	StageRelated
	StageAnyone
)

// MatchStageFor returns the current widening stage for one queue entry.
// preferSoftMatch is the per-search widen flag (strict override for this join only).
func MatchStageFor(wait time.Duration, relaxationEnabled, preferSoftMatch bool) MatchStage {
	if preferSoftMatch {
		return StageAnyone
	}
	if !relaxationEnabled {
		return StageExact
	}
	secs := int(wait.Seconds())
	if secs < StageExactSec {
		return StageExact
	}
	if secs < StageRelatedSec {
		return StageRelated
	}
	return StageAnyone
}

// SecondsUntilNextStage is 0 when already at StageAnyone or strict.
func SecondsUntilNextStage(wait time.Duration, relaxationEnabled, preferSoftMatch bool) int32 {
	if preferSoftMatch || !relaxationEnabled {
		return 0
	}
	secs := int(wait.Seconds())
	if secs < StageExactSec {
		return int32(StageExactSec - secs)
	}
	if secs < StageRelatedSec {
		return int32(StageRelatedSec - secs)
	}
	return 0
}

func StageName(s MatchStage) string {
	switch s {
	case StageExact:
		return "exact"
	case StageRelated:
		return "related"
	case StageAnyone:
		return "anyone"
	default:
		return "exact"
	}
}

// IntentAdjacency is a placeholder; extend via product config.
var IntentAdjacency = map[string][]string{
	IntentChitchat:       {IntentChitchatDeep, IntentFriendship, IntentDeepTalks},
	IntentDeepTalks:      {IntentChitchat, IntentChitchatDeep, IntentFriendship},
	IntentFriendship:     {IntentChitchat, IntentDeepTalks},
	IntentChitchatDeep:   {IntentChitchat, IntentDeepTalks},
	IntentDatingRomantic: {IntentLongTermRelationship},
	IntentLongTermRelationship: {IntentDatingRomantic},
}

func intentsAdjacent(a, b string) bool {
	if a == b {
		return true
	}
	for _, x := range IntentAdjacency[a] {
		if x == b {
			return true
		}
	}
	for _, x := range IntentAdjacency[b] {
		if x == a {
			return true
		}
	}
	return false
}

func intentSetOverlap(a, b Snapshot) bool {
	if a.PrimaryIntent == IntentOpen || b.PrimaryIntent == IntentOpen {
		return true
	}
	setA := intentSet(a)
	setB := intentSet(b)
	for k := range setA {
		if _, ok := setB[k]; ok {
			return true
		}
	}
	return false
}

func shareInterestGroup(a, b Snapshot) bool {
	ga := map[string]struct{}{}
	gb := map[string]struct{}{}
	for _, id := range a.allTopics() {
		_, grp, ok := TopicMeta(id)
		if ok {
			ga[grp] = struct{}{}
		}
	}
	for _, id := range b.allTopics() {
		_, grp, ok := TopicMeta(id)
		if ok {
			gb[grp] = struct{}{}
		}
	}
	for g := range ga {
		if _, ok := gb[g]; ok {
			return true
		}
	}
	return false
}

func (s Snapshot) allTopics() []string {
	out := append([]string{}, s.TopicsLove...)
	out = append(out, s.TopicsInto...)
	if len(out) == 0 {
		return s.Topics
	}
	return out
}

// SoftMatchOK enforces per-person stage rules (after hard gates and call-level distance).
func SoftMatchOK(viewer, partner Snapshot, viewerStage MatchStage, callLevelDistance int) bool {
	if viewer.PreferSoftMatch || viewerStage == StageAnyone {
		return true
	}
	switch viewerStage {
	case StageExact:
		if !intentSetOverlap(viewer, partner) {
			return false
		}
		return callLevelDistance <= 0
	case StageRelated:
		if callLevelDistance > 1 {
			return false
		}
		return intentSetOverlap(viewer, partner) ||
			intentsOverlapOrAdjacent(viewer, partner) ||
			shareInterestGroup(viewer, partner)
	default:
		return true
	}
}

func intentsOverlapOrAdjacent(viewer, partner Snapshot) bool {
	if intentSetOverlap(viewer, partner) {
		return true
	}
	setA := intentSet(viewer)
	setB := intentSet(partner)
	for ia := range setA {
		for ib := range setB {
			if intentsAdjacent(ia, ib) {
				return true
			}
		}
	}
	return false
}