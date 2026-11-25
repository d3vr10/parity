package matchprefs

import (
	"errors"
	"fmt"
)

const (
	MaxLoveTopics  = 3
	MaxTotalTopics = 8
	MaxSecondary   = 2
)

var (
	ErrIntentOpenExclusive = errors.New("open intent cannot have secondary intents")
	ErrTooManySecondaries  = errors.New("too many secondary intents")
	ErrDuplicateIntent     = errors.New("duplicate intent")
	ErrTooManyLove         = errors.New("too many love interests")
	ErrTooManyInterests    = errors.New("too many interests")
	ErrInvalidLanguage     = errors.New("invalid language")
	ErrLanguagesRequired   = errors.New("at least one language required")
)

// AllLanguageCodes is the fixed spoken-language list (BCP-47 primary tags).
var AllLanguageCodes = []string{"en", "es", "fr", "de", "pt", "ja", "zh", "ko", "ar", "hi"}

func ValidateLanguage(code string) bool {
	for _, c := range AllLanguageCodes {
		if c == code {
			return true
		}
	}
	return false
}

func ValidateLanguages(codes []string) error {
	langs := NormalizeStringSlice(codes)
	if len(langs) == 0 {
		return ErrLanguagesRequired
	}
	for _, c := range langs {
		if !ValidateLanguage(c) {
			return fmt.Errorf("%w: %s", ErrInvalidLanguage, c)
		}
	}
	return nil
}

// NormalizeIntentSelection applies Open exclusivity and deduplication.
func NormalizeIntentSelection(primary string, secondaries []string) (string, []string) {
	sec := NormalizeStringSlice(secondaries)
	if primary == "" {
		primary = IntentOpen
	}
	if primary == IntentOpen {
		return IntentOpen, nil
	}
	out := make([]string, 0, len(sec))
	seen := map[string]struct{}{primary: {}}
	for _, s := range sec {
		if s == "" || s == IntentOpen {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
		if len(out) >= MaxSecondary {
			break
		}
	}
	return primary, out
}

func ValidateIntentSelection(primary string, secondaries []string) error {
	if primary == "" {
		primary = IntentOpen
	}
	if primary == IntentOpen {
		if len(NormalizeStringSlice(secondaries)) > 0 {
			return ErrIntentOpenExclusive
		}
		return nil
	}
	if !ValidateIntent(primary) {
		return fmt.Errorf("invalid primary intent: %s", primary)
	}
	sec := NormalizeStringSlice(secondaries)
	if len(sec) > MaxSecondary {
		return ErrTooManySecondaries
	}
	seen := map[string]struct{}{primary: {}}
	for _, s := range sec {
		if !ValidateIntent(s) {
			return fmt.Errorf("invalid secondary intent: %s", s)
		}
		if _, ok := seen[s]; ok {
			return ErrDuplicateIntent
		}
		seen[s] = struct{}{}
	}
	return nil
}

func ValidateInterestTopics(love, into []string) error {
	lv := NormalizeStringSlice(love)
	in := NormalizeStringSlice(into)
	if len(lv) > MaxLoveTopics {
		return ErrTooManyLove
	}
	if len(lv)+len(in) > MaxTotalTopics {
		return ErrTooManyInterests
	}
	seen := map[string]struct{}{}
	for _, id := range append(append([]string{}, lv...), in...) {
		if !ValidateTopic(id) {
			return fmt.Errorf("invalid topic: %s", id)
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("duplicate topic: %s", id)
		}
		seen[id] = struct{}{}
	}
	return nil
}

// SyncCallLevel returns the negotiated single call level (min of want and offer).
func SyncCallLevel(want, offer int) int {
	if want <= 0 {
		want = 1
	}
	if offer <= 0 {
		offer = 1
	}
	if offer < want {
		return offer
	}
	return want
}