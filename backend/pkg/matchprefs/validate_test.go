package matchprefs

import (
	"errors"
	"testing"
)

func TestNormalizeIntentOpenExclusive(t *testing.T) {
	p, s := NormalizeIntentSelection(IntentOpen, []string{IntentChitchat})
	if p != IntentOpen || len(s) != 0 {
		t.Fatalf("open: primary=%s sec=%v", p, s)
	}
	p, s = NormalizeIntentSelection(IntentChitchat, []string{IntentDeepTalks, IntentFriendship})
	if p != IntentChitchat || len(s) != 2 {
		t.Fatalf("specific: %+v", s)
	}
}

func TestValidateIntentOpenExclusive(t *testing.T) {
	if err := ValidateIntentSelection(IntentOpen, []string{IntentChitchat}); !errors.Is(err, ErrIntentOpenExclusive) {
		t.Fatal(err)
	}
	if err := ValidateIntentSelection(IntentChitchat, nil); err != nil {
		t.Fatal(err)
	}
}

func TestValidateInterestLimits(t *testing.T) {
	love := []string{"topic_music", "topic_movies", "topic_games", "topic_books"}
	if err := ValidateInterestTopics(love, nil); !errors.Is(err, ErrTooManyLove) {
		t.Fatal(err)
	}
	into := make([]string, 0, 8)
	for _, id := range AllTopicIDs() {
		if id == "topic_music" {
			continue
		}
		into = append(into, id)
		if len(into) >= 6 {
			break
		}
	}
	love3 := []string{"topic_music", "topic_movies", "topic_games"}
	if err := ValidateInterestTopics(love3, into); err != ErrTooManyInterests {
		t.Fatalf("want too many total, got %v", err)
	}
}

func TestSyncCallLevelMin(t *testing.T) {
	if SyncCallLevel(3, 1) != 1 {
		t.Fatal("expected min")
	}
	if SyncCallLevel(2, 3) != 2 {
		t.Fatal("expected min")
	}
}

func TestValidateLanguages(t *testing.T) {
	if err := ValidateLanguages(nil); !errors.Is(err, ErrLanguagesRequired) {
		t.Fatal(err)
	}
	if err := ValidateLanguages([]string{"en", "xx"}); !errors.Is(err, ErrInvalidLanguage) {
		t.Fatal(err)
	}
}