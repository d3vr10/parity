package matchprefs

import "sort"

// CatalogVersion is bumped when options change; stored with user rows for migration.
const CatalogVersion int32 = 2

const (
	IntentOpen                 = "intent_open"
	IntentChitchat             = "intent_chitchat"
	IntentDeepTalks            = "intent_deep_talks"
	IntentFriendship           = "intent_friendship"
	IntentChitchatDeep         = "intent_chitchat_deep"
	IntentDatingRomantic       = "intent_dating_romantic"
	IntentLongTermRelationship = "intent_long_term_relationship"

	MatchAnyone       = "match_anyone"
	MatchWomen        = "match_women"
	MatchMen          = "match_men"
	MatchNonbinary    = "match_nonbinary"
	GenderUnspecified = "gender_unspecified"
	GenderWoman       = "gender_woman"
	GenderMan         = "gender_man"
	GenderNonbinary   = "gender_nonbinary"
)

// DatingTypeIntents must match mutually for dating pool (subset of intents).
var DatingTypeIntents = map[string]struct{}{
	IntentDatingRomantic:       {},
	IntentLongTermRelationship: {},
}

func IsDatingIntent(id string) bool {
	_, ok := DatingTypeIntents[id]
	return ok
}

func TopicWeights() map[string]float64 {
	w := map[string]float64{}
	base := 1.0
	rare := []string{"topic_philosophy", "topic_science", "topic_art"}
	for _, id := range AllTopicIDs() {
		w[id] = base
	}
	for _, id := range rare {
		if _, ok := w[id]; ok {
			w[id] = 1.15
		}
	}
	return w
}

func AllIntentIDs() []string {
	return []string{
		IntentOpen, IntentChitchat, IntentDeepTalks, IntentFriendship, IntentChitchatDeep,
		IntentDatingRomantic, IntentLongTermRelationship,
	}
}

func AllTopicIDs() []string {
	out := make([]string, 0, len(topicLabels))
	for id := range topicLabels {
		out = append(out, id)
	}
	return out
}

var topicLabels = map[string]struct{ Label, Group string }{
	"topic_general":    {"General", "lifestyle"},
	"topic_movies":     {"Movies & TV", "media"},
	"topic_music":      {"Music", "media"},
	"topic_games":      {"Games", "media"},
	"topic_books":      {"Books", "media"},
	"topic_tech":       {"Technology", "intellectual"},
	"topic_science":    {"Science", "intellectual"},
	"topic_philosophy": {"Philosophy", "intellectual"},
	"topic_art":        {"Art & design", "creative"},
	"topic_fitness":    {"Fitness & health", "lifestyle"},
	"topic_travel":     {"Travel", "lifestyle"},
	"topic_food":       {"Food & cooking", "lifestyle"},
}

// GenderOptions is stable order for API/catalog.
var GenderOptions = []struct{ ID, Label string }{
	{GenderUnspecified, "Prefer not to say"},
	{GenderWoman, "Woman"},
	{GenderMan, "Man"},
	{GenderNonbinary, "Non-binary"},
}

// MatchWithOptions is stable order for API/catalog.
var MatchWithOptions = []struct{ ID, Label string }{
	{MatchAnyone, "Anyone"},
	{MatchWomen, "Women"},
	{MatchMen, "Men"},
	{MatchNonbinary, "Non-binary people"},
}

func IntentLabel(id string) string {
	switch id {
	case IntentOpen:
		return "Open"
	case IntentChitchat:
		return "Chitchat"
	case IntentDeepTalks:
		return "Deep talks"
	case IntentFriendship:
		return "Long-term friendship"
	case IntentChitchatDeep:
		return "Chitchat + deep talks"
	case IntentDatingRomantic:
		return "Dating / romantic"
	case IntentLongTermRelationship:
		return "Long-term relationship"
	default:
		return id
	}
}

func ValidateGender(id string) bool {
	for _, g := range GenderOptions {
		if g.ID == id {
			return true
		}
	}
	return false
}

func ValidateMatchWith(id string) bool {
	for _, m := range MatchWithOptions {
		if m.ID == id {
			return true
		}
	}
	return false
}

func ValidateIntent(id string) bool {
	for _, x := range AllIntentIDs() {
		if x == id {
			return true
		}
	}
	return false
}

func ValidateTopic(id string) bool {
	_, ok := topicLabels[id]
	return ok
}

func TopicMeta(id string) (label, group string, ok bool) {
	m, ok := topicLabels[id]
	if !ok {
		return "", "", false
	}
	return m.Label, m.Group, true
}

// TopicLabelsSorted returns topic ids in lexicographic order for catalog serialization.
func TopicLabelsSorted() []string {
	ids := AllTopicIDs()
	sort.Strings(ids)
	return ids
}

var languageLabels = map[string]string{
	"en": "English",
	"es": "Español",
	"fr": "Français",
	"de": "Deutsch",
	"pt": "Português",
	"ja": "日本語",
	"zh": "中文",
	"ko": "한국어",
	"ar": "العربية",
	"hi": "हिन्दी",
}

func LanguageLabel(code string) string {
	if lbl, ok := languageLabels[code]; ok {
		return lbl
	}
	return code
}
